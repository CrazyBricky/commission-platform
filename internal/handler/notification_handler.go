package handler

import (
	"log"
	"strconv"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/middleware"
	"github.com/crizybrick/commission-platform/internal/pkg/response"
	"github.com/crizybrick/commission-platform/internal/service"
	"github.com/gin-gonic/gin"
)

// NotificationHandler 通知处理器
type NotificationHandler struct {
	notificationService *service.NotificationService
}

// NewNotificationHandler 创建通知处理器
func NewNotificationHandler(notificationService *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notificationService: notificationService}
}

// ==================== 获取通知列表 ====================

// GetNotifications 获取当前用户的通知列表
// GET /api/v1/me/notifications
func (h *NotificationHandler) GetNotifications(c *gin.Context) {
	// 从 JWT 获取用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 绑定查询参数
	var req dto.GetNotificationsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "查询参数错误: "+err.Error())
		return
	}

	// 设置默认值
	req.SetDefaults()

	// 调用 Service 层
	resp, err := h.notificationService.GetNotifications(userID, &req)
	if err != nil {
		log.Printf("[GetNotifications] 错误: %v", err)
		response.InternalError(c, "获取通知列表失败，请稍后重试")
		return
	}

	response.Success(c, resp)
}

// ==================== 标记已读 ====================

// MarkAllRead 一键标记所有通知为已读
// PATCH /api/v1/me/notifications/read-all
func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	// 从 JWT 获取用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 调用 Service 层
	markedCount, err := h.notificationService.MarkAllRead(userID)
	if err != nil {
		log.Printf("[MarkAllRead] 错误: %v", err)
		response.InternalError(c, "标记已读失败，请稍后重试")
		return
	}

	response.SuccessWithMessage(c, "已全部标记为已读", &dto.MarkAllReadResponse{
		Message:     "已全部标记为已读",
		MarkedCount: markedCount,
	})
}

// MarkAsRead 标记单条通知为已读
// PATCH /api/v1/me/notifications/:id/read
func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	// 从 JWT 获取用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 获取通知ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "通知ID格式错误")
		return
	}

	// 调用 Service 层
	if err := h.notificationService.MarkAsRead(userID, id); err != nil {
		log.Printf("[MarkAsRead] 错误: %v", err)

		errMsg := err.Error()
		if errMsg == "通知不存在或无权限" {
			response.NotFound(c, errMsg)
			return
		}
		response.InternalError(c, "标记已读失败，请稍后重试")
		return
	}

	response.SuccessWithMessage(c, "已标记为已读", gin.H{
		"message": "已标记为已读",
	})
}

// GetUnreadCount 获取未读通知数量（红点提示）
// GET /api/v1/me/notifications/unread-count
func (h *NotificationHandler) GetUnreadCount(c *gin.Context) {
	// 从 JWT 获取用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 调用 Service 层查询（复用 GetNotifications 逻辑，只取未读数）
	resp, err := h.notificationService.GetNotifications(userID, &dto.GetNotificationsRequest{
		UnreadOnly: true,
		Page:       1,
		PageSize:   1, // 只需要数量，不需要列表
	})
	if err != nil {
		log.Printf("[GetUnreadCount] 错误: %v", err)
		response.InternalError(c, "获取未读数量失败")
		return
	}

	response.Success(c, gin.H{
		"unread_count": resp.UnreadCount,
	})
}
