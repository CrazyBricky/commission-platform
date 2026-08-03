package service

import (
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"gorm.io/gorm"
)

// DeliverableService 交付物服务
type DeliverableService struct {
	db                  *gorm.DB
	uploadService       *UploadService
	notificationService *NotificationService // 通知服务（埋点用）
}

// NewDeliverableService 创建交付物服务实例
func NewDeliverableService(db *gorm.DB, uploadService *UploadService, notificationService *NotificationService) *DeliverableService {
	return &DeliverableService{
		db:                  db,
		uploadService:       uploadService,
		notificationService: notificationService,
	}
}

// ==================== 上传交付物 ====================

// UploadDeliverable 上传交付物（画师专用）
func (s *DeliverableService) UploadDeliverable(
	artistUID int64,
	orderID string,
	req *dto.UploadDeliverableRequest,
	fileHeader *multipart.FileHeader,
) (*dto.UploadDeliverableResponse, error) {
	// 1. 校验订单存在且当前用户是该订单的画师
	var order models.CommissionOrder
	if err := s.db.Where("order_no = ?", orderID).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("订单不存在")
		}
		return nil, fmt.Errorf("查询订单失败: %w", err)
	}

	// 校验权限：必须是该订单的画师
	if order.ArtistID != artistUID {
		return nil, fmt.Errorf("无权操作：您不是该订单的画师")
	}

	// 校验订单状态：草稿和终稿必须遵循订单状态机，过程图不改变订单状态。
	if !canUploadDeliverable(order.Status, req.Stage) {
		return nil, fmt.Errorf("当前订单状态不允许上传交付物")
	}

	// 交付物上传同样计入用户配额（次数与字节）
	if err := s.uploadService.CheckUploadQuota(artistUID, fileHeader.Size); err != nil {
		return nil, err
	}

	// 2. 保存原图
	originalPath, err := s.uploadService.SaveOriginalImage(fileHeader)
	if err != nil {
		if errors.Is(err, ErrInvalidUpload) {
			return nil, err
		}
		return nil, fmt.Errorf("保存原图失败: %w", err)
	}

	// 3. 生成水印预览图
	watermarkPath, err := s.uploadService.GenerateWatermarkImage(originalPath)
	if err != nil {
		_ = os.Remove(originalPath)
		if errors.Is(err, ErrInvalidUpload) {
			return nil, err
		}
		return nil, fmt.Errorf("生成水印图失败: %w", err)
	}

	// 4. 转换为 URL 路径（用于前端访问）
	originalURL := "/uploads/originals/" + filepath.Base(originalPath)
	watermarkURL := "/uploads/watermarks/" + filepath.Base(watermarkPath)

	// 5. 创建交付物记录
	deliverable := &models.Deliverable{
		OrderID:      orderID,
		ArtistUID:    artistUID,
		Stage:        req.Stage,
		OriginalURL:  originalURL,
		WatermarkURL: watermarkURL,
		Status:       models.DeliverableStatusPending,
	}

	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(deliverable).Error; err != nil {
			return fmt.Errorf("创建交付物记录失败: %w", err)
		}

		var targetStatus models.OrderStatus
		updates := map[string]interface{}{}
		now := time.Now()
		switch req.Stage {
		case models.DeliverableStageDraft:
			targetStatus = models.OrderStatusDraftDelivered
			updates["draft_delivered_at"] = &now
		case models.DeliverableStageFinal:
			targetStatus = models.OrderStatusFinalDelivered
			updates["final_delivered_at"] = &now
		}
		if targetStatus == "" {
			return nil
		}

		updates["status"] = targetStatus
		updates["version"] = order.Version + 1
		result := tx.Model(&models.CommissionOrder{}).
			Where("id = ? AND version = ? AND status = ?", order.ID, order.Version, order.Status).
			Updates(updates)
		if result.Error != nil {
			return fmt.Errorf("更新订单状态失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("订单已被其他人修改，请刷新后重试")
		}
		return nil
	}); err != nil {
		_ = os.Remove(originalPath)
		_ = os.Remove(watermarkPath)
		return nil, err
	}

	// 6. 发送通知给客户（异步埋点）
	go s.sendDeliveryNotification(order.ClientID, order.OrderNo, req.Stage)

	// 7. 上传成功，记录本次字节数
	s.uploadService.RecordUploadBytes(artistUID, fileHeader.Size)

	return &dto.UploadDeliverableResponse{
		ID:           deliverable.ID,
		Stage:        deliverable.Stage,
		OriginalURL:  fmt.Sprintf("/api/v1/deliverables/%d/original", deliverable.ID),
		WatermarkURL: watermarkURL,
		Status:       deliverable.Status,
		CreatedAt:    deliverable.CreatedAt.Format(time.RFC3339),
	}, nil
}

func canUploadDeliverable(status models.OrderStatus, stage models.DeliverableStage) bool {
	switch stage {
	case models.DeliverableStageDraft:
		return status == models.OrderStatusInProgress
	case models.DeliverableStageFinal:
		return status == models.OrderStatusInProgress || status == models.OrderStatusDraftDelivered
	case models.DeliverableStageColor:
		return status == models.OrderStatusInProgress || status == models.OrderStatusDraftDelivered
	default:
		return false
	}
}

// ==================== 获取交付物列表 ====================

// GetDeliverables 获取订单的交付物列表
// 核心风控逻辑：未付款客户只能看到水印图
func (s *DeliverableService) GetDeliverables(
	userID int64,
	userRole models.UserRole,
	orderID string,
) (*dto.GetDeliverablesResponse, error) {
	// 1. 校验订单存在
	var order models.CommissionOrder
	if err := s.db.Where("order_no = ?", orderID).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("订单不存在")
		}
		return nil, fmt.Errorf("查询订单失败: %w", err)
	}

	// 2. 校验权限：必须是该订单的画师或客户
	if userRole != models.UserRoleAdmin && order.ArtistID != userID && order.ClientID != userID {
		return nil, fmt.Errorf("无权查看：您不是该订单的参与方")
	}

	// 3. 查询该订单的所有交付物
	var deliverables []models.Deliverable
	if err := s.db.Where("order_id = ?", orderID).
		Order("created_at DESC").
		Find(&deliverables).Error; err != nil {
		return nil, fmt.Errorf("查询交付物失败: %w", err)
	}

	// 4. 判断是否需要隐藏原图（核心风控逻辑）
	// 条件：当前用户是 CLIENT（老板），且订单支付状态不是 PAID。
	// 订单流程完成不等于支付完成，不能据此解锁原图。
	hideOriginal := false
	if userRole == models.UserRoleClient {
		if order.PaymentStatus != models.PaymentStatusPaid {
			hideOriginal = true
		}
	}

	// 5. 组装响应
	items := make([]dto.DeliverableItem, 0, len(deliverables))
	for _, d := range deliverables {
		item := dto.DeliverableItem{
			ID:           d.ID,
			OrderID:      d.OrderID,
			Stage:        d.Stage,
			WatermarkURL: d.WatermarkURL,
			Status:       d.Status,
			CreatedAt:    d.CreatedAt.Format(time.RFC3339),
			UpdatedAt:    d.UpdatedAt.Format(time.RFC3339),
		}

		// 风控：未付款客户只能看到水印图，原图置空
		if hideOriginal {
			item.OriginalURL = "" // 强制置空，防止白嫖
		} else {
			item.OriginalURL = fmt.Sprintf("/api/v1/deliverables/%d/original", d.ID)
		}

		items = append(items, item)
	}

	return &dto.GetDeliverablesResponse{
		Deliverables: items,
	}, nil
}

// GetOriginalPath 校验下载权限并返回原图在服务端的路径。
func (s *DeliverableService) GetOriginalPath(userID int64, role models.UserRole, deliverableID uint64) (string, string, error) {
	var deliverable models.Deliverable
	if err := s.db.First(&deliverable, deliverableID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", fmt.Errorf("交付物不存在")
		}
		return "", "", fmt.Errorf("查询交付物失败: %w", err)
	}

	var order models.CommissionOrder
	if err := s.db.Where("order_no = ?", deliverable.OrderID).First(&order).Error; err != nil {
		return "", "", fmt.Errorf("查询订单失败: %w", err)
	}

	allowed := role == models.UserRoleAdmin || order.ArtistID == userID
	if order.ClientID == userID && order.PaymentStatus == models.PaymentStatusPaid {
		allowed = true
	}
	if !allowed {
		return "", "", fmt.Errorf("无权下载：订单未付款或您不是订单参与方")
	}

	filename := filepath.Base(deliverable.OriginalURL)
	path := filepath.Join(OriginalDir, filename)
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return "", "", fmt.Errorf("原图文件不存在")
		}
		return "", "", fmt.Errorf("读取原图失败: %w", err)
	}
	return path, filename, nil
}

// ==================== 更新交付物状态 ====================

// sendDeliveryNotification 发送交付物通知（异步）
func (s *DeliverableService) sendDeliveryNotification(clientUID int64, orderNo string, stage models.DeliverableStage) {
	if s.notificationService == nil {
		return
	}
	s.notificationService.CreateDeliveryNotification(clientUID, orderNo, stage)
}

// UpdateDeliverableStatus 更新交付物状态（客户确认/驳回）
func (s *DeliverableService) UpdateDeliverableStatus(
	clientID int64,
	deliverableID uint64,
	req *dto.UpdateDeliverableStatusRequest,
) error {
	// 1. 查询交付物
	var deliverable models.Deliverable
	if err := s.db.First(&deliverable, deliverableID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("交付物不存在")
		}
		return fmt.Errorf("查询交付物失败: %w", err)
	}

	// 2. 查询关联订单
	var order models.CommissionOrder
	if err := s.db.Where("order_no = ?", deliverable.OrderID).First(&order).Error; err != nil {
		return fmt.Errorf("查询订单失败: %w", err)
	}

	// 3. 校验权限：必须是该订单的客户
	if order.ClientID != clientID {
		return fmt.Errorf("无权操作：只有订单客户可以确认交付物")
	}

	// 4. 原子更新交付物和关联订单，避免重复确认与状态错位。
	return s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.Deliverable{}).
			Where("id = ? AND status = ?", deliverable.ID, models.DeliverableStatusPending).
			Update("status", req.Status)
		if result.Error != nil {
			return fmt.Errorf("更新交付物状态失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("交付物已处理，请刷新后重试")
		}

		targetStatus, expectedStatus := deliverableOrderTransition(deliverable.Stage, req.Status)
		updates := map[string]interface{}{}
		if targetStatus == "" || order.Status != expectedStatus {
			return nil
		}
		if targetStatus == models.OrderStatusCompleted {
			now := time.Now()
			updates["completed_at"] = &now
		}

		updates["status"] = targetStatus
		updates["version"] = order.Version + 1
		orderResult := tx.Model(&models.CommissionOrder{}).
			Where("id = ? AND version = ? AND status = ?", order.ID, order.Version, expectedStatus).
			Updates(updates)
		if orderResult.Error != nil {
			return fmt.Errorf("更新订单状态失败: %w", orderResult.Error)
		}
		if orderResult.RowsAffected == 0 {
			return fmt.Errorf("订单已被其他人修改，请刷新后重试")
		}
		return nil
	})
}

func deliverableOrderTransition(stage models.DeliverableStage, status models.DeliverableStatus) (models.OrderStatus, models.OrderStatus) {
	switch {
	case stage == models.DeliverableStageDraft && status == models.DeliverableStatusRejected:
		return models.OrderStatusInProgress, models.OrderStatusDraftDelivered
	case stage == models.DeliverableStageFinal && status == models.DeliverableStatusAccepted:
		return models.OrderStatusCompleted, models.OrderStatusFinalDelivered
	case stage == models.DeliverableStageFinal && status == models.DeliverableStatusRejected:
		return models.OrderStatusInProgress, models.OrderStatusFinalDelivered
	default:
		return "", ""
	}
}
