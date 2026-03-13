package service

import (
	"errors"
	"fmt"
	"mime/multipart"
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

	// 校验订单状态：只有在进行中的订单才能上传交付物
	if order.Status != models.OrderStatusInProgress && 
	   order.Status != models.OrderStatusConfirmed {
		return nil, fmt.Errorf("当前订单状态不允许上传交付物")
	}

	// 2. 保存原图
	originalPath, err := s.uploadService.SaveOriginalImage(fileHeader)
	if err != nil {
		return nil, fmt.Errorf("保存原图失败: %w", err)
	}

	// 3. 生成水印图（模拟实现）
	watermarkPath, err := s.uploadService.GenerateWatermarkImage(originalPath)
	if err != nil {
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

	if err := s.db.Create(deliverable).Error; err != nil {
		return nil, fmt.Errorf("创建交付物记录失败: %w", err)
	}

	// 6. 更新订单状态为草稿已交付或终稿已交付（根据 stage）
	if req.Stage == models.DeliverableStageFinal {
		s.db.Model(&order).Update("status", models.OrderStatusFinalDelivered)
	} else if req.Stage == models.DeliverableStageDraft {
		s.db.Model(&order).Update("status", models.OrderStatusDraftDelivered)
	}

	// 7. 发送通知给客户（异步埋点）
	go s.sendDeliveryNotification(order.ClientID, order.OrderNo, req.Stage)

	return &dto.UploadDeliverableResponse{
		ID:           deliverable.ID,
		Stage:        deliverable.Stage,
		OriginalURL:  originalURL,
		WatermarkURL: watermarkURL,
		Status:       deliverable.Status,
		CreatedAt:    deliverable.CreatedAt.Format(time.RFC3339),
	}, nil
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
	if order.ArtistID != userID && order.ClientID != userID {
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
	// 条件：当前用户是 CLIENT（老板），且订单未付款（状态不是 PAID 且不是 COMPLETED）
	hideOriginal := false
	if userRole == models.UserRoleClient {
		// 检查订单支付状态
		if order.PaymentStatus != models.PaymentStatusPaid && 
		   order.Status != models.OrderStatusCompleted {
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
			item.OriginalURL = d.OriginalURL
		}

		items = append(items, item)
	}

	return &dto.GetDeliverablesResponse{
		Deliverables: items,
	}, nil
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

	// 4. 更新交付物状态
	if err := s.db.Model(&deliverable).Update("status", req.Status).Error; err != nil {
		return fmt.Errorf("更新交付物状态失败: %w", err)
	}

	// 5. 如果确认通过且是终稿，更新订单状态为已完成
	if req.Status == models.DeliverableStatusAccepted && 
	   deliverable.Stage == models.DeliverableStageFinal {
		s.db.Model(&order).Update("status", models.OrderStatusCompleted)
	}

	return nil
}
