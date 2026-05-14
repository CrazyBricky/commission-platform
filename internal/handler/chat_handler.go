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

// ChatHandler 聊天处理器
type ChatHandler struct {
	chatService *service.ChatService
}

// NewChatHandler 创建聊天处理器
func NewChatHandler(chatService *service.ChatService) *ChatHandler {
	return &ChatHandler{chatService: chatService}
}

// CreateOrGetThread 创建或获取聊天线程
// POST /api/v1/chat/threads
func (h *ChatHandler) CreateOrGetThread(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 绑定请求体
	var req dto.CreateOrGetThreadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层
	resp, err := h.chatService.CreateOrGetThread(&req, userID)
	if err != nil {
		log.Printf("[CreateOrGetThread] 错误: %v", err)
		
		errMsg := err.Error()
		switch {
		case errMsg == "订单不存在":
			response.NotFound(c, errMsg)
		case errMsg == "无权访问该订单的聊天线程":
			response.Error(c, 403, 403, errMsg)
		default:
			response.InternalError(c, "操作失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "获取聊天线程成功", resp)
}

// SendMessage 发送消息
// POST /api/v1/chat/messages
func (h *ChatHandler) SendMessage(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 绑定请求体
	var req dto.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层
	resp, err := h.chatService.SendMessage(&req, userID)
	if err != nil {
		log.Printf("[SendMessage] 错误: %v", err)
		
		errMsg := err.Error()
		switch {
		case errMsg == "聊天线程不存在":
			response.NotFound(c, errMsg)
		case errMsg == "无权在该线程发送消息":
			response.Error(c, 403, 403, errMsg)
		default:
			response.InternalError(c, "发送消息失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "消息发送成功", resp)
}

// GetMessages 获取消息列表
// GET /api/v1/chat/messages
func (h *ChatHandler) GetMessages(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 绑定查询参数
	var req dto.GetMessagesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "查询参数错误: "+err.Error())
		return
	}
	req.SetDefaults()

	// 调用 Service 层
	resp, err := h.chatService.GetMessages(&req, userID)
	if err != nil {
		log.Printf("[GetMessages] 错误: %v", err)
		
		errMsg := err.Error()
		switch {
		case errMsg == "聊天线程不存在":
			response.NotFound(c, errMsg)
		case errMsg == "无权访问该聊天线程":
			response.Error(c, 403, 403, errMsg)
		default:
			response.InternalError(c, "获取消息失败，请稍后重试")
		}
		return
	}

	response.Success(c, resp)
}

// GetThreads 获取用户的所有聊天会话列表
// GET /api/v1/chat/threads
func (h *ChatHandler) GetThreads(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 调用 Service 层
	resp, err := h.chatService.GetThreads(userID)
	if err != nil {
		log.Printf("[GetThreads] 错误: %v", err)
		response.InternalError(c, "获取会话列表失败，请稍后重试")
		return
	}

	response.Success(c, resp)
}

// MarkAsRead 标记消息已读
// POST /api/v1/chat/read
func (h *ChatHandler) MarkAsRead(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 绑定请求体
	var req dto.MarkAsReadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层
	if err := h.chatService.MarkAsRead(req.ThreadID, userID); err != nil {
		log.Printf("[MarkAsRead] 错误: %v", err)
		
		errMsg := err.Error()
		switch {
		case errMsg == "聊天线程不存在":
			response.NotFound(c, errMsg)
		case errMsg == "无权访问该聊天线程":
			response.Error(c, 403, 403, errMsg)
		default:
			response.InternalError(c, "操作失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "标记已读成功", nil)
}

// ClearHistory 清除当前用户的聊天记录
// POST /api/v1/chat/threads/:id/clear
func (h *ChatHandler) ClearHistory(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 解析线程ID
	threadID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的线程ID")
		return
	}

	// 调用 Service 层
	if err := h.chatService.ClearHistory(threadID, userID); err != nil {
		log.Printf("[ClearHistory] 错误: %v", err)
		
		errMsg := err.Error()
		switch {
		case errMsg == "聊天线程不存在":
			response.NotFound(c, errMsg)
		case errMsg == "无权访问该聊天线程":
			response.Error(c, 403, 403, errMsg)
		default:
			response.InternalError(c, "操作失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "清除记录成功", nil)
}
