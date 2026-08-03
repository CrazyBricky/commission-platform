package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"gorm.io/gorm"
)

// NotificationService 通知服务
type NotificationService struct {
	db *gorm.DB
}

// NewNotificationService 创建通知服务实例
func NewNotificationService(db *gorm.DB) *NotificationService {
	return &NotificationService{db: db}
}

// ==================== 创建通知 ====================

// CreateNotification 创建通知（内部方法，供其他 Service 调用）
func (s *NotificationService) CreateNotification(req *dto.CreateNotificationRequest) error {
	notification := &models.Notification{
		UserUID:   req.UserUID,
		Type:      req.Type,
		Title:     req.Title,
		Content:   req.Content,
		IsRead:    false,
		RelatedID: req.RelatedID,
	}

	if err := s.db.Create(notification).Error; err != nil {
		return fmt.Errorf("创建通知失败: %w", err)
	}

	return nil
}

// CreateOrderNotification 创建订单状态变更通知（便捷方法）
func (s *NotificationService) CreateOrderNotification(userUID int64, orderNo string, status models.OrderStatus) error {
	var title, content string

	switch status {
	case models.OrderStatusQuoted:
		title = "订单已报价"
		content = fmt.Sprintf("您的订单 %s 已收到画师报价，请前往查看并确认", orderNo)
	case models.OrderStatusConfirmed:
		title = "订单已确认"
		content = fmt.Sprintf("您的订单 %s 双方已确认，画师将开始创作", orderNo)
	case models.OrderStatusInProgress:
		title = "订单进行中"
		content = fmt.Sprintf("画师已开始处理您的订单 %s", orderNo)
	case models.OrderStatusDraftDelivered:
		title = "草稿已交付"
		content = fmt.Sprintf("订单 %s 的画师已上传草稿，请查看并确认", orderNo)
	case models.OrderStatusFinalDelivered:
		title = "终稿已交付"
		content = fmt.Sprintf("订单 %s 的画师已上传终稿，请查看并确认交付内容", orderNo)
	case models.OrderStatusCompleted:
		title = "订单已完成"
		content = fmt.Sprintf("订单 %s 已完成，感谢使用平台", orderNo)
	case models.OrderStatusCancelled:
		title = "订单已取消"
		content = fmt.Sprintf("订单 %s 已取消", orderNo)
	default:
		title = "订单状态变更"
		content = fmt.Sprintf("您的订单 %s 状态已更新为 %s", orderNo, status)
	}

	return s.CreateNotification(&dto.CreateNotificationRequest{
		UserUID:   userUID,
		Type:      models.NotificationTypeOrder,
		Title:     title,
		Content:   content,
		RelatedID: orderNo,
	})
}

// CreateDeliveryNotification 创建交付物通知（便捷方法）
func (s *NotificationService) CreateDeliveryNotification(clientUID int64, orderNo string, stage models.DeliverableStage) error {
	var stageText string
	switch stage {
	case models.DeliverableStageDraft:
		stageText = "草稿"
	case models.DeliverableStageColor:
		stageText = "线稿/上色"
	case models.DeliverableStageFinal:
		stageText = "成图"
	}

	return s.CreateNotification(&dto.CreateNotificationRequest{
		UserUID:   clientUID,
		Type:      models.NotificationTypeDelivery,
		Title:     "您的委托有新的交付物",
		Content:   fmt.Sprintf("订单 %s 的画师已上传%s，请前往查看", orderNo, stageText),
		RelatedID: orderNo,
	})
}

// ==================== 查询通知 ====================

// GetNotifications 获取用户的通知列表
func (s *NotificationService) GetNotifications(userUID int64, req *dto.GetNotificationsRequest) (*dto.GetNotificationsResponse, error) {
	req.SetDefaults()

	// 构建查询条件
	query := s.db.Model(&models.Notification{}).Where("user_uid = ?", userUID)
	if req.UnreadOnly {
		query = query.Where("is_read = ?", false)
	}

	// 查询总数（用于分页）
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("查询通知总数失败: %w", err)
	}

	// 查询未读数量（红点提示）
	var unreadCount int64
	if err := s.db.Model(&models.Notification{}).
		Where("user_uid = ? AND is_read = ?", userUID, false).
		Count(&unreadCount).Error; err != nil {
		return nil, fmt.Errorf("查询未读通知数量失败: %w", err)
	}

	// 分页查询通知列表（按时间倒序）
	var notifications []models.Notification
	offset := (req.Page - 1) * req.PageSize
	if err := query.Order("created_at DESC").
		Offset(offset).Limit(req.PageSize).
		Find(&notifications).Error; err != nil {
		return nil, fmt.Errorf("查询通知列表失败: %w", err)
	}

	// 组装响应
	items := make([]dto.NotificationItem, 0, len(notifications))
	for _, n := range notifications {
		items = append(items, dto.NotificationItem{
			ID:        n.ID,
			Type:      n.Type,
			Title:     n.Title,
			Content:   n.Content,
			IsRead:    n.IsRead,
			RelatedID: n.RelatedID,
			CreatedAt: n.CreatedAt.Format(time.RFC3339),
		})
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	return &dto.GetNotificationsResponse{
		Notifications: items,
		UnreadCount:   unreadCount,
		Pagination: dto.PaginationInfo{
			Total:      total,
			Page:       req.Page,
			PageSize:   req.PageSize,
			TotalPages: totalPages,
		},
	}, nil
}

// ==================== 标记已读 ====================

// MarkAllRead 将用户所有未读通知标记为已读
func (s *NotificationService) MarkAllRead(userUID int64) (int64, error) {
	result := s.db.Model(&models.Notification{}).
		Where("user_uid = ? AND is_read = ?", userUID, false).
		Update("is_read", true)

	if result.Error != nil {
		return 0, fmt.Errorf("标记已读失败: %w", result.Error)
	}

	return result.RowsAffected, nil
}

// MarkAsRead 将单条通知标记为已读
func (s *NotificationService) MarkAsRead(userUID int64, notificationID uint64) error {
	var notification models.Notification
	if err := s.db.Where("id = ? AND user_uid = ?", notificationID, userUID).First(&notification).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("通知不存在或无权限")
		}
		return fmt.Errorf("查询通知失败: %w", err)
	}
	if notification.IsRead {
		return nil
	}
	if err := s.db.Model(&notification).Update("is_read", true).Error; err != nil {
		return fmt.Errorf("标记已读失败: %w", err)
	}
	return nil
}

// CreateOverdueOrderNotification 提醒画师处理长时间未响应的新订单。
func (s *NotificationService) CreateOverdueOrderNotification(artistUID int64, orderNo string) error {
	return s.CreateNotification(&dto.CreateNotificationRequest{
		UserUID:   artistUID,
		Type:      models.NotificationTypeSystem,
		Title:     "订单等待处理",
		Content:   fmt.Sprintf("订单 %s 已提交超过 48 小时，请尽快查看并处理", orderNo),
		RelatedID: orderNo,
	})
}
