package service

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"gorm.io/gorm"
)

// OrderService 订单服务
type OrderService struct {
	db                  *gorm.DB
	userService         *UserService
	notificationService *NotificationService // 通知服务（用于埋点发送通知）
}

// NewOrderService 创建订单服务实例
func NewOrderService(db *gorm.DB, userService *UserService, notificationService *NotificationService) *OrderService {
	return &OrderService{
		db:                  db,
		userService:         userService,
		notificationService: notificationService,
	}
}

// SubmitCommission 提交委托（需登录）
func (s *OrderService) SubmitCommission(req *dto.SubmitCommissionRequest, clientID int64) (*dto.SubmitCommissionResponse, error) {
	// 1. 验证画师ID是否有效
	if err := s.userService.ValidateArtist(req.ArtistID); err != nil {
		return nil, err
	}

	// 2. 防刷单风控：检查该 ClientID 对该 ArtistID 是否有进行中的订单
	// 进行中订单定义：status 既不是 COMPLETED 也不是 CANCELLED
	var existingOrderCount int64
	if err := s.db.Model(&models.CommissionOrder{}).
		Where("client_id = ? AND artist_id = ? AND status NOT IN (?, ?)",
			clientID, req.ArtistID, models.OrderStatusCompleted, models.OrderStatusCancelled).
		Count(&existingOrderCount).Error; err != nil {
		return nil, fmt.Errorf("检查进行中订单失败: %w", err)
	}
	if existingOrderCount > 0 {
		return nil, fmt.Errorf("您对该画师已存在进行中的订单，请勿重复提交")
	}

	// 3. 生成订单号
	orderNo, err := s.generateOrderNo()
	if err != nil {
		return nil, fmt.Errorf("生成订单号失败: %w", err)
	}

	// 4. 处理参考图（JSON序列化）
	// 确保空值时使用合法的 JSON 空数组 "[]"，避免 MySQL JSON 字段插入空字符串报错
	referencesJSON := "[]"
	if len(req.References) > 0 {
		refsBytes, err := json.Marshal(req.References)
		if err != nil {
			return nil, fmt.Errorf("处理参考图失败: %w", err)
		}
		referencesJSON = string(refsBytes)
	}

	// 5. 创建订单（使用事务）
	now := time.Now()
	order := &models.CommissionOrder{
		OrderNo:       orderNo,
		ClientID:      clientID, // 直接使用 JWT 中解析的合法用户ID
		ArtistID:      req.ArtistID,
		Status:        models.OrderStatusSubmitted,
		OrderType:     req.OrderType,
		Title:         req.Title,
		Description:   req.Description,
		References:    referencesJSON, // 始终设置为合法 JSON: "[]" 或有效数组
		Deliverables:  "[]",           // 交付物列表，初始为空数组
		PaymentStatus: models.PaymentStatusUnpaid,
		SubmittedAt:   &now,
	}

	if err := s.db.Create(order).Error; err != nil {
		return nil, fmt.Errorf("创建订单失败: %w", err)
	}

	// 6. 组装响应
	resp := &dto.SubmitCommissionResponse{
		OrderNo:   order.OrderNo,
		OrderID:   order.ID,
		Status:    order.Status,
		CreatedAt: order.CreatedAt.Format(time.RFC3339),
	}

	return resp, nil
}

// GetOrderByOrderNo 根据订单号查询订单详情
func (s *OrderService) GetOrderByOrderNo(orderNo string) (*dto.OrderDetailResponse, error) {
	// 查询订单，预加载关联的用户信息
	var order models.CommissionOrder
	if err := s.db.Preload("Client").Preload("Artist").Where("order_no = ?", orderNo).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("订单不存在")
		}
		return nil, fmt.Errorf("查询订单失败: %w", err)
	}

	// 解析参考图
	var references []string
	if order.References != "" {
		json.Unmarshal([]byte(order.References), &references)
	}

	// 组装响应
	resp := &dto.OrderDetailResponse{
		OrderID:       order.ID,
		OrderNo:       order.OrderNo,
		Status:        order.Status,
		StatusText:    getOrderStatusText(order.Status),
		OrderType:     order.OrderType,
		Title:         order.Title,
		Description:   order.Description,
		References:    references,
		QuotedPrice:   order.QuotedPrice,
		FinalPrice:    order.FinalPrice,
		PaymentMode:   order.PaymentMode,
		PaymentStatus: order.PaymentStatus,
		PaidAmount:    order.PaidAmount,
		CreatedAt:     order.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     order.UpdatedAt.Format(time.RFC3339),
	}

	// 客户信息（脱敏）- 使用UID而非自增ID
	if order.Client.UID > 0 {
		resp.Client = dto.ClientInfo{
			UID:       order.Client.UID,
			Nickname:  order.Client.Nickname,
			AvatarURL: order.Client.AvatarURL,
		}
	}

	// 画师信息 - 使用UID而非自增ID
	if order.Artist.UID > 0 {
		resp.Artist = dto.ArtistInfo{
			UID:       order.Artist.UID,
			Nickname:  order.Artist.Nickname,
			AvatarURL: order.Artist.AvatarURL,
			Verified:  order.Artist.ArtistVerified,
		}
	}

	// 时间线
	resp.Timeline = dto.OrderTimeline{
		SubmittedAt:      formatTime(order.SubmittedAt),
		QuotedAt:         formatTime(order.QuotedAt),
		ConfirmedAt:      formatTime(order.ConfirmedAt),
		StartedAt:        formatTime(order.StartedAt),
		DraftDeliveredAt: formatTime(order.DraftDeliveredAt),
		FinalDeliveredAt: formatTime(order.FinalDeliveredAt),
		CompletedAt:      formatTime(order.CompletedAt),
		CancelledAt:      formatTime(order.CancelledAt),
	}

	return resp, nil
}

// GetPublicCommissions 获取公开的委托列表（供游客浏览）
// 只返回非敏感状态的委托，且脱敏客户信息
func (s *OrderService) GetPublicCommissions() (*dto.PublicCommissionsResponse, error) {
	var orders []models.CommissionOrder

	// 查询已确认、进行中、已完成状态的订单（不包含草稿和已取消）
	if err := s.db.Preload("Artist").
		Where("status IN (?)", []models.OrderStatus{
			models.OrderStatusConfirmed,
			models.OrderStatusInProgress,
			models.OrderStatusDraftDelivered,
			models.OrderStatusFinalDelivered,
			models.OrderStatusCompleted,
		}).
		Order("created_at DESC").
		Limit(50).
		Find(&orders).Error; err != nil {
		return nil, fmt.Errorf("查询委托列表失败: %w", err)
	}

	// 组装响应数据（脱敏）
	var commissions []dto.PublicCommissionItem
	for _, order := range orders {
		item := dto.PublicCommissionItem{
			OrderNo:     order.OrderNo,
			Status:      order.Status,
			StatusText:  getOrderStatusText(order.Status),
			OrderType:   order.OrderType,
			Title:       order.Title,
			Description: truncateString(order.Description, 100), // 截断描述
			CreatedAt:   order.CreatedAt.Format(time.RFC3339),
		}

		// 只返回画师信息
		if order.Artist.UID > 0 {
			item.Artist = dto.ArtistInfo{
				UID:       order.Artist.UID,
				Nickname:  order.Artist.Nickname,
				AvatarURL: order.Artist.AvatarURL,
				Verified:  order.Artist.ArtistVerified,
			}
		}

		commissions = append(commissions, item)
	}

	return &dto.PublicCommissionsResponse{
		Commissions: commissions,
		Total:       len(commissions),
	}, nil
}

// generateOrderNo 生成订单号：CO-年月日-随机6位字符
// 示例：CO-20240311-a3f9b2
func (s *OrderService) generateOrderNo() (string, error) {
	dateStr := time.Now().Format("20060102")

	// 生成6位随机字符（小写字母+数字）
	randomStr, err := generateRandomString(6)
	if err != nil {
		return "", err
	}

	orderNo := fmt.Sprintf("CO-%s-%s", dateStr, randomStr)

	// 检查是否重复（极小的概率）
	var count int64
	if err := s.db.Model(&models.CommissionOrder{}).Where("order_no = ?", orderNo).Count(&count).Error; err != nil {
		return "", err
	}
	if count > 0 {
		// 递归重试（几乎不会发生）
		return s.generateOrderNo()
	}

	return orderNo, nil
}

// generateRandomString 生成指定长度的随机字符串（小写字母+数字）
func generateRandomString(length int) (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	for i := range bytes {
		bytes[i] = charset[bytes[i]%byte(len(charset))]
	}
	return string(bytes), nil
}

// getOrderStatusText 获取订单状态中文描述
func getOrderStatusText(status models.OrderStatus) string {
	statusMap := map[models.OrderStatus]string{
		models.OrderStatusSubmitted:      "已提交需求",
		models.OrderStatusQuoted:         "已报价",
		models.OrderStatusConfirmed:      "已确认合作",
		models.OrderStatusInProgress:     "进行中",
		models.OrderStatusDraftDelivered: "草稿已交付",
		models.OrderStatusFinalDelivered: "终稿已交付",
		models.OrderStatusCompleted:      "已完成",
		models.OrderStatusCancelled:      "已取消",
	}
	if text, ok := statusMap[status]; ok {
		return text
	}
	return string(status)
}

// formatTime 格式化时间为字符串
func formatTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}

// ==================== 状态机与状态更新 ====================

// validStatusTransitions 定义合法的状态流转映射
// key: 当前状态, value: 允许转移到的目标状态列表
var validStatusTransitions = map[models.OrderStatus][]models.OrderStatus{
	models.OrderStatusSubmitted: {
		models.OrderStatusQuoted,    // 提交 -> 报价
		models.OrderStatusCancelled, // 提交 -> 取消
	},
	models.OrderStatusQuoted: {
		models.OrderStatusConfirmed, // 报价 -> 确认合作
		models.OrderStatusCancelled, // 报价 -> 取消
	},
	models.OrderStatusConfirmed: {
		models.OrderStatusInProgress, // 确认 -> 进行中
		models.OrderStatusCancelled,  // 确认 -> 取消（特殊情况，可能有违约金）
	},
	models.OrderStatusInProgress: {
		models.OrderStatusDraftDelivered, // 进行中 -> 草稿交付
		models.OrderStatusFinalDelivered, // 进行中 -> 终稿交付（跳过草稿）
	},
	models.OrderStatusDraftDelivered: {
		models.OrderStatusInProgress,     // 草稿交付 -> 回到修改中
		models.OrderStatusFinalDelivered, // 草稿交付 -> 终稿交付
	},
	models.OrderStatusFinalDelivered: {
		models.OrderStatusCompleted,  // 终稿交付 -> 完成
		models.OrderStatusInProgress, // 终稿交付 -> 回到修改（返工）
	},
	models.OrderStatusCompleted: {}, // 终态，不可转移
	models.OrderStatusCancelled: {}, // 终态，不可转移
}

// isValidStatusTransition 检查状态流转是否合法
func isValidStatusTransition(from, to models.OrderStatus) bool {
	allowedStatuses, ok := validStatusTransitions[from]
	if !ok {
		return false
	}
	for _, status := range allowedStatuses {
		if status == to {
			return true
		}
	}
	return false
}

// getStatusTimeField 获取状态对应的时间字段指针
func getStatusTimeField(order *models.CommissionOrder, status models.OrderStatus) **time.Time {
	now := time.Now()
	switch status {
	case models.OrderStatusSubmitted:
		order.SubmittedAt = &now
		return &order.SubmittedAt
	case models.OrderStatusQuoted:
		order.QuotedAt = &now
		return &order.QuotedAt
	case models.OrderStatusConfirmed:
		order.ConfirmedAt = &now
		return &order.ConfirmedAt
	case models.OrderStatusInProgress:
		order.StartedAt = &now
		return &order.StartedAt
	case models.OrderStatusDraftDelivered:
		order.DraftDeliveredAt = &now
		return &order.DraftDeliveredAt
	case models.OrderStatusFinalDelivered:
		order.FinalDeliveredAt = &now
		return &order.FinalDeliveredAt
	case models.OrderStatusCompleted:
		order.CompletedAt = &now
		return &order.CompletedAt
	case models.OrderStatusCancelled:
		order.CancelledAt = &now
		return &order.CancelledAt
	}
	return nil
}

// UpdateOrderStatus 更新订单状态（带状态机校验和乐观锁）
func (s *OrderService) UpdateOrderStatus(req *dto.UpdateOrderStatusRequest, operatorID int64) (*dto.UpdateOrderStatusResponse, error) {
	// 1. 查询订单（使用乐观锁，通过 version 条件查询）
	var order models.CommissionOrder
	if err := s.db.Where("order_no = ? AND version = ?", req.OrderNo, req.Version).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 可能是订单不存在，或者 version 已过期
			return nil, fmt.Errorf("订单不存在或版本已过期，请刷新后重试")
		}
		return nil, fmt.Errorf("查询订单失败: %w", err)
	}

	oldStatus := order.Status

	// 2. 状态机强校验
	if !isValidStatusTransition(oldStatus, req.TargetStatus) {
		return nil, fmt.Errorf("非法的状态流转: %s -> %s", oldStatus, req.TargetStatus)
	}

	// 3. 根据目标状态校验必填参数
	switch req.TargetStatus {
	case models.OrderStatusQuoted:
		if req.QuotedPrice <= 0 {
			return nil, fmt.Errorf("报价金额必须大于0")
		}
		order.QuotedPrice = req.QuotedPrice
	case models.OrderStatusConfirmed:
		if req.FinalPrice <= 0 {
			return nil, fmt.Errorf("最终成交价必须大于0")
		}
		order.FinalPrice = req.FinalPrice
	case models.OrderStatusCancelled:
		if req.CancelReason == "" {
			return nil, fmt.Errorf("取消订单必须填写原因")
		}
		order.CancelReason = req.CancelReason
		order.CancelledBy = &operatorID
	}

	// 4. 更新状态和时间戳
	order.Status = req.TargetStatus
	getStatusTimeField(&order, req.TargetStatus) // 自动设置对应时间戳

	// 5. 乐观锁更新（version + 1）
	// GORM 的 Save 会更新所有字段，包括 version
	// 我们需要确保 version 字段在更新时 +1
	order.Version = req.Version + 1

	// 使用 Select 指定更新字段，避免意外覆盖
	updateResult := s.db.Model(&order).Select(
		"status", "quoted_price", "final_price", "cancel_reason", "cancelled_by",
		"submitted_at", "quoted_at", "confirmed_at", "started_at",
		"draft_delivered_at", "final_delivered_at", "completed_at", "cancelled_at",
		"version",
	).Updates(&order)

	if updateResult.Error != nil {
		return nil, fmt.Errorf("更新订单状态失败: %w", updateResult.Error)
	}

	if updateResult.RowsAffected == 0 {
		// 版本冲突，可能是并发更新
		return nil, fmt.Errorf("订单已被其他人修改，请刷新后重试")
	}

	// 6. 发送通知（异步埋点，不影响主流程）
	go s.sendStatusChangeNotification(&order, oldStatus, req.TargetStatus)

	// 7. 组装响应
	resp := &dto.UpdateOrderStatusResponse{
		OrderNo:   order.OrderNo,
		OldStatus: oldStatus,
		NewStatus: order.Status,
		UpdatedAt: order.UpdatedAt.Format(time.RFC3339),
		Version:   order.Version,
	}

	return resp, nil
}

// sendStatusChangeNotification 发送状态变更通知
func (s *OrderService) sendStatusChangeNotification(order *models.CommissionOrder, oldStatus, newStatus models.OrderStatus) {
	// 如果通知服务未初始化，跳过
	if s.notificationService == nil {
		return
	}

	switch newStatus {
	case models.OrderStatusQuoted:
		// 画师报价后通知客户
		s.notificationService.CreateOrderNotification(order.ClientID, order.OrderNo, newStatus)

	case models.OrderStatusConfirmed:
		// 客户确认后通知画师
		s.notificationService.CreateOrderNotification(order.ArtistID, order.OrderNo, newStatus)

	case models.OrderStatusInProgress:
		// 开始创作通知客户
		s.notificationService.CreateOrderNotification(order.ClientID, order.OrderNo, newStatus)

	case models.OrderStatusDraftDelivered:
		// 草稿交付通知客户
		s.notificationService.CreateOrderNotification(order.ClientID, order.OrderNo, newStatus)

	case models.OrderStatusFinalDelivered:
		// 终稿交付通知客户
		s.notificationService.CreateOrderNotification(order.ClientID, order.OrderNo, newStatus)

	case models.OrderStatusCompleted:
		// 订单完成，通知双方
		s.notificationService.CreateOrderNotification(order.ClientID, order.OrderNo, newStatus)
		s.notificationService.CreateOrderNotification(order.ArtistID, order.OrderNo, newStatus)

	case models.OrderStatusCancelled:
		// 订单取消，通知双方
		s.notificationService.CreateOrderNotification(order.ClientID, order.OrderNo, newStatus)
		s.notificationService.CreateOrderNotification(order.ArtistID, order.OrderNo, newStatus)
	}
}

// ==================== 支付记录更新 ====================

// UpdatePayment 更新支付记录
func (s *OrderService) UpdatePayment(req *dto.UpdatePaymentRequest) (*dto.UpdatePaymentResponse, error) {
	// 1. 查询订单
	var order models.CommissionOrder
	if err := s.db.Where("order_no = ?", req.OrderNo).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("订单不存在")
		}
		return nil, fmt.Errorf("查询订单失败: %w", err)
	}

	// 2. 校验订单状态（已取消的订单不能支付）
	if order.Status == models.OrderStatusCancelled {
		return nil, fmt.Errorf("订单已取消，无法更新支付记录")
	}

	// 3. 计算新的已付金额
	newPaidAmount := order.PaidAmount + req.PayAmount

	// 4. 确定支付状态
	var newPaymentStatus models.PaymentStatus
	var paidAt *time.Time
	now := time.Now()

	if newPaidAmount >= order.FinalPrice && order.FinalPrice > 0 {
		newPaymentStatus = models.PaymentStatusPaid
		paidAt = &now
	} else if newPaidAmount > 0 {
		newPaymentStatus = models.PaymentStatusPartial
	} else {
		newPaymentStatus = models.PaymentStatusUnpaid
	}

	// 5. 更新订单支付信息
	updateData := map[string]interface{}{
		"paid_amount":    newPaidAmount,
		"payment_status": newPaymentStatus,
	}

	// 只有当首次付清时才更新 paid_at
	if order.PaidAt == nil && paidAt != nil {
		updateData["paid_at"] = paidAt
	}

	if err := s.db.Model(&order).Updates(updateData).Error; err != nil {
		return nil, fmt.Errorf("更新支付记录失败: %w", err)
	}

	// 6. 组装响应
	resp := &dto.UpdatePaymentResponse{
		OrderNo:       order.OrderNo,
		PaidAmount:    newPaidAmount,
		FinalPrice:    order.FinalPrice,
		PaymentStatus: newPaymentStatus,
		IsFullyPaid:   newPaidAmount >= order.FinalPrice && order.FinalPrice > 0,
	}

	if paidAt != nil {
		resp.PaidAt = paidAt.Format(time.RFC3339)
	} else if order.PaidAt != nil {
		resp.PaidAt = order.PaidAt.Format(time.RFC3339)
	}

	return resp, nil
}
