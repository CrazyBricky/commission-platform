package dto

import "github.com/crizybrick/commission-platform/internal/models"

// ==================== 获取通知列表 ====================

// GetNotificationsRequest 获取通知列表请求（Query 参数）
type GetNotificationsRequest struct {
	// 是否只查询未读通知（可选，默认 false 查询全部）
	UnreadOnly bool `form:"unread_only"`
	// 页码，默认 1
	Page int `form:"page" binding:"omitempty,gte=1"`
	// 每页数量，默认 20，最大 50
	PageSize int `form:"page_size" binding:"omitempty,gte=1,lte=50"`
}

// SetDefaults 设置默认值
func (r *GetNotificationsRequest) SetDefaults() {
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 {
		r.PageSize = 20
	}
}

// GetNotificationsResponse 获取通知列表响应
type GetNotificationsResponse struct {
	// 通知列表
	Notifications []NotificationItem `json:"notifications"`
	// 未读通知数量
	UnreadCount int64 `json:"unread_count"`
	// 分页信息
	Pagination PaginationInfo `json:"pagination"`
}

// NotificationItem 通知列表项
type NotificationItem struct {
	// 通知ID
	ID uint64 `json:"id"`
	// 通知类型
	Type models.NotificationType `json:"type"`
	// 通知标题
	Title string `json:"title"`
	// 通知内容
	Content string `json:"content"`
	// 是否已读
	IsRead bool `json:"is_read"`
	// 关联ID（订单号等）
	RelatedID string `json:"related_id,omitempty"`
	// 创建时间
	CreatedAt string `json:"created_at"`
}

// ==================== 标记已读 ====================

// MarkAllReadResponse 一键已读响应
type MarkAllReadResponse struct {
	Message     string `json:"message"`
	MarkedCount int64  `json:"marked_count"`
}

// ==================== 创建通知（内部使用）====================

// CreateNotificationRequest 创建通知请求（Service 层内部使用）
type CreateNotificationRequest struct {
	UserUID   int64
	Type      models.NotificationType
	Title     string
	Content   string
	RelatedID string
}
