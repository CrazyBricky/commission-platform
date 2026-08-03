package dto

import (
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/crizybrick/commission-platform/internal/models"
)

const maxChatFileSize int64 = 10 * 1024 * 1024

// ==================== 创建/获取聊天线程 ====================

// CreateOrGetThreadRequest 创建或获取聊天线程请求
type CreateOrGetThreadRequest struct {
	// 关联订单ID（与画师ID二选一）
	OrderID uint64 `json:"order_id" binding:"omitempty,gt=0"`
	// 画师ID（用于无订单的私信场景）
	ArtistID int64 `json:"artist_id" binding:"omitempty,gt=0"`
}

// ChatThreadResponse 聊天线程响应
type ChatThreadResponse struct {
	ThreadID uint64 `json:"thread_id"`
	OrderID  uint64 `json:"order_id"`
	OrderNo  string `json:"order_no"`

	// 参与双方（使用int64类型的UID）
	ClientID int64 `json:"client_id"`
	ArtistID int64 `json:"artist_id"`

	// 最后消息预览
	LastMessagePreview string `json:"last_message_preview,omitempty"`
	LastMessageTime    string `json:"last_message_time,omitempty"`

	// 未读数（根据当前用户角色返回对应的未读数）
	UnreadCount int `json:"unread_count"`

	// 对方用户昵称（便于前端展示）
	OtherUserName string `json:"other_user_name,omitempty"`

	CreatedAt string `json:"created_at"`
}

// ==================== 发送消息 ====================

// SendMessageRequest 发送消息请求
type SendMessageRequest struct {
	// 线程ID（必填）
	ThreadID uint64 `json:"thread_id" binding:"required,gt=0"`

	// 消息类型（必填）
	MessageType models.MessageType `json:"message_type" binding:"required,oneof=TEXT FILE"`

	// 消息内容（必填）
	// TEXT类型：文本内容
	// FILE类型：文件URL
	Content string `json:"content" binding:"required,max=10000"`

	// 文件信息（FILE类型时必填）
	FileName *string `json:"file_name,omitempty" binding:"omitempty,max=255"`
	FileSize *int64  `json:"file_size,omitempty" binding:"omitempty,gte=0"`
}

// Validate enforces the contract between uploaded files and chat messages.
func (r *SendMessageRequest) Validate() error {
	switch r.MessageType {
	case models.MessageTypeText:
		if strings.TrimSpace(r.Content) == "" {
			return fmt.Errorf("文本消息不能为空")
		}
		if r.FileName != nil || r.FileSize != nil {
			return fmt.Errorf("文本消息不能包含文件信息")
		}
	case models.MessageTypeFile:
		if !isAllowedChatFileURL(r.Content) {
			return fmt.Errorf("附件地址不合法")
		}
		if r.FileName == nil || strings.TrimSpace(*r.FileName) == "" {
			return fmt.Errorf("附件名称不能为空")
		}
		if r.FileSize == nil || *r.FileSize <= 0 || *r.FileSize > maxChatFileSize {
			return fmt.Errorf("附件大小必须在 1 字节到 10MB 之间")
		}
	default:
		return fmt.Errorf("不支持的消息类型")
	}
	return nil
}

func isAllowedChatFileURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || raw == "" || parsed.IsAbs() || parsed.Scheme != "" || parsed.Host != "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return false
	}
	decodedPath, err := url.PathUnescape(parsed.EscapedPath())
	if err != nil || decodedPath != parsed.Path || path.Clean(decodedPath) != decodedPath {
		return false
	}
	return isAllowedUploadedFilePath(decodedPath)
}

// ChatMessageResponse 消息响应
type ChatMessageResponse struct {
	MessageID    uint64             `json:"message_id"` // 消息表自增ID
	ThreadID     uint64             `json:"thread_id"`
	SenderID     int64              `json:"sender_id"` // 使用UID（int64）
	SenderName   string             `json:"sender_name"`
	SenderAvatar string             `json:"sender_avatar,omitempty"`
	MessageType  models.MessageType `json:"message_type"`
	Content      string             `json:"content"`
	FileName     string             `json:"file_name,omitempty"`
	FileSize     int64              `json:"file_size,omitempty"`
	IsRead       bool               `json:"is_read"`
	CreatedAt    string             `json:"created_at"`
}

// ==================== 获取消息列表 ====================

// GetMessagesRequest 获取消息列表请求（Query参数）
type GetMessagesRequest struct {
	// 线程ID（必填）
	ThreadID uint64 `form:"thread_id" binding:"required,gt=0"`
	// 页码，默认 1
	Page int `form:"page" binding:"omitempty,gte=1"`
	// 每页数量，默认 20，最大 50
	PageSize int `form:"page_size" binding:"omitempty,gte=1,lte=50"`
	// 最后消息ID（用于增量拉取新消息）
	LastMessageID *uint64 `form:"last_message_id,omitempty" binding:"omitempty,gt=0"`
	// 更早消息ID（用于向前翻页）
	BeforeMessageID *uint64 `form:"before_message_id,omitempty" binding:"omitempty,gt=0"`
}

// SetDefaults 设置默认值
func (r *GetMessagesRequest) SetDefaults() {
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 {
		r.PageSize = 20
	}
}

// GetMessagesResponse 消息列表响应
type GetMessagesResponse struct {
	Messages   []ChatMessageResponse `json:"messages"`
	Pagination PaginationInfo        `json:"pagination"`
}

// ==================== WebSocket 消息 ====================

// WSMessageType WebSocket 消息类型
type WSMessageType string

const (
	WSMessageTypeChat   WSMessageType = "CHAT"   // 新聊天消息
	WSMessageTypeRead   WSMessageType = "READ"   // 消息已读
	WSMessageTypeSystem WSMessageType = "SYSTEM" // 系统通知
	WSMessageTypeOrder  WSMessageType = "ORDER"  // 订单状态变更
	WSMessageTypePing   WSMessageType = "PING"   // 心跳
	WSMessageTypePong   WSMessageType = "PONG"   // 心跳响应
)

// WSMessage WebSocket 消息结构
type WSMessage struct {
	Type      WSMessageType `json:"type"`
	Payload   interface{}   `json:"payload"`
	Timestamp int64         `json:"timestamp"`
}

// WSChatPayload 聊天消息 WebSocket 载荷
type WSChatPayload struct {
	ThreadID    uint64 `json:"thread_id"`
	MessageID   uint64 `json:"message_id"`
	SenderID    int64  `json:"sender_id"` // 使用UID（int64）
	SenderName  string `json:"sender_name"`
	Content     string `json:"content"`
	MessageType string `json:"message_type"`
	CreatedAt   string `json:"created_at"`
}

// WSReadPayload 已读状态 WebSocket 载荷
type WSReadPayload struct {
	ThreadID  uint64 `json:"thread_id"`
	MessageID uint64 `json:"message_id"`
	ReaderID  int64  `json:"reader_id"` // 使用UID（int64）
	ReadAt    string `json:"read_at"`
}

// WSOrderPayload 订单状态变更 WebSocket 载荷
type WSOrderPayload struct {
	OrderNo   string `json:"order_no"`
	OldStatus string `json:"old_status"`
	NewStatus string `json:"new_status"`
	UpdatedAt string `json:"updated_at"`
}

// MarkAsReadRequest 标记消息已读请求
type MarkAsReadRequest struct {
	ThreadID uint64 `json:"thread_id" binding:"required,gt=0"`
}

// ==================== 获取会话列表 ====================

// GetThreadsResponse 获取会话列表响应
type GetThreadsResponse struct {
	Threads []ChatThreadResponse `json:"threads"`
}
