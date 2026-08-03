package handler

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/middleware"
	"github.com/crizybrick/commission-platform/internal/pkg/jwt"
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
	if err := req.Validate(); err != nil {
		response.BadRequest(c, err.Error())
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
		case strings.Contains(errMsg, "无效的文件消息"):
			response.BadRequest(c, "无效的文件消息")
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

// ==================== 聊天附件下载（受保护） ====================

// DownloadChatFile 下载聊天附件
// GET /api/v1/chat/files/:id
// 不挂 AuthMiddleware：前端 <img :src> 无法携带请求头，需支持 ?token= 查询参数
// （与 /ws 端点同一模式），handler 内手工鉴权
func (h *ChatHandler) DownloadChatFile(c *gin.Context) {
	// 1. 提取 token：优先 Authorization: Bearer，其次 ?token=
	tokenString := ""
	if authHeader := c.GetHeader("Authorization"); authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			response.Unauthorized(c, "Authorization 格式错误，应为 'Bearer <token>'")
			return
		}
		tokenString = parts[1]
	} else {
		tokenString = c.Query("token")
	}
	if tokenString == "" {
		response.Unauthorized(c, "缺少访问凭证")
		return
	}

	// 2. 解析并验证 Token
	claims, err := jwt.ParseAccessToken(tokenString, nil)
	if err != nil {
		response.Unauthorized(c, "无效的 Token: "+err.Error())
		return
	}

	// 3. 解析文件ID
	fileID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "文件ID格式错误")
		return
	}

	// 4. 调用 Service 层校验（含查库确认 is_active、实时角色与线程参与方）
	file, err := h.chatService.GetChatFile(fileID, claims.UserID)
	if err != nil {
		errMsg := err.Error()
		switch errMsg {
		case "用户不存在或已被停用":
			response.Unauthorized(c, errMsg)
		case "文件不存在":
			response.NotFound(c, errMsg)
		case "无权下载该聊天附件":
			response.Error(c, http.StatusForbidden, 403, errMsg)
		default:
			log.Printf("[DownloadChatFile] 错误: %v", err)
			response.InternalError(c, "下载文件失败，请稍后重试")
		}
		return
	}

	// 5. 从磁盘读取文件（storage_name 由服务端生成，仍防御一次路径穿越）
	if filepath.Base(file.StorageName) != file.StorageName {
		log.Printf("[DownloadChatFile] 非法存储文件名: %q", file.StorageName)
		response.InternalError(c, "下载文件失败，请稍后重试")
		return
	}
	storagePath := filepath.Join(service.UploadDir, file.StorageName)
	fileReader, err := os.Open(storagePath)
	if err != nil {
		log.Printf("[DownloadChatFile] 打开文件失败: %v", err)
		response.NotFound(c, "文件不存在或已被删除")
		return
	}
	defer fileReader.Close()

	stat, err := fileReader.Stat()
	if err != nil {
		log.Printf("[DownloadChatFile] 读取文件信息失败: %v", err)
		response.InternalError(c, "下载文件失败，请稍后重试")
		return
	}

	contentType := file.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	c.DataFromReader(http.StatusOK, stat.Size(), contentType, fileReader, nil)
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
