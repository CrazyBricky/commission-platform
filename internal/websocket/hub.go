package websocket

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/crizybrick/commission-platform/internal/dto"
)

// Hub WebSocket 连接管理中心（单机版）
type Hub struct {
	// 已注册的客户端映射：userID -> 该用户的所有连接集合（支持多端同时在线）
	clients map[int64]map[*Client]struct{}

	// 注册客户端通道
	register chan *Client

	// 注销客户端通道
	unregister chan *Client

	// 广播消息通道（用于向所有在线用户广播）
	broadcast chan *BroadcastMessage

	// 互斥锁，保护 clients 映射的并发访问
	mu sync.RWMutex
}

// BroadcastMessage 广播消息结构
type BroadcastMessage struct {
	// 目标用户ID列表，为空表示广播给所有在线用户
	TargetUserIDs []int64
	// 消息内容
	Message []byte
}

// NewHub 创建 Hub 实例
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[int64]map[*Client]struct{}),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan *BroadcastMessage),
	}
}

// Run 启动 Hub 事件循环
// 需要在独立的 goroutine 中运行
func (h *Hub) Run() {
	log.Println("🚀 WebSocket Hub 已启动")

	for {
		select {
		case client := <-h.register:
			// 注册新客户端：同一用户允许多个连接（多标签页/多设备），不关闭旧连接
			h.mu.Lock()
			set, exists := h.clients[client.UserID]
			if !exists {
				set = make(map[*Client]struct{})
				h.clients[client.UserID] = set
			}
			set[client] = struct{}{}
			h.mu.Unlock()
			log.Printf("✅ 用户 %d 已连接 WebSocket，当前在线: %d", client.UserID, h.GetOnlineCount())

		case client := <-h.unregister:
			// 注销客户端：只移除该连接本身，用户的其他连接保持在线
			h.mu.Lock()
			if set, exists := h.clients[client.UserID]; exists {
				if _, ok := set[client]; ok {
					delete(set, client)
					if len(set) == 0 {
						delete(h.clients, client.UserID)
					}
					client.Close()
				}
			}
			h.mu.Unlock()
			log.Printf("❌ 用户 %d 已断开 WebSocket，当前在线: %d", client.UserID, h.GetOnlineCount())

		case msg := <-h.broadcast:
			// 处理广播消息
			h.handleBroadcast(msg)
		}
	}
}

// Register 注册客户端（供外部调用）
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// Unregister 注销客户端（供外部调用）
func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

// Broadcast 广播消息（供外部调用）
func (h *Hub) Broadcast(msg *BroadcastMessage) {
	h.broadcast <- msg
}

// SendToUser 发送消息给指定用户的所有连接
// 如果用户不在线，消息将不会被发送（可以在这里接入离线消息存储）
func (h *Hub) SendToUser(userID int64, message []byte) {
	h.mu.RLock()
	set, exists := h.clients[userID]
	clients := make([]*Client, 0, len(set))
	for client := range set {
		clients = append(clients, client)
	}
	h.mu.RUnlock()

	if exists {
		for _, client := range clients {
			select {
			case client.Send <- message:
				// 消息已放入发送队列
			default:
				// 发送通道已满，关闭该连接
				log.Printf("⚠️ 用户 %d 的发送通道已满，关闭连接", userID)
				h.Unregister(client)
			}
		}
	} else {
		// 用户不在线，可以在这里存储离线消息
		log.Printf("⚠️ 用户 %d 不在线，消息未发送", userID)
	}
}

// SendToUsers 发送消息给多个指定用户
func (h *Hub) SendToUsers(userIDs []int64, message []byte) {
	for _, userID := range userIDs {
		h.SendToUser(userID, message)
	}
}

// handleBroadcast 处理广播消息
func (h *Hub) handleBroadcast(msg *BroadcastMessage) {
	if len(msg.TargetUserIDs) == 0 {
		// 广播给所有在线用户的所有连接
		h.mu.RLock()
		clients := make([]*Client, 0, len(h.clients))
		for _, set := range h.clients {
			for client := range set {
				clients = append(clients, client)
			}
		}
		h.mu.RUnlock()

		for _, client := range clients {
			select {
			case client.Send <- msg.Message:
			default:
				h.Unregister(client)
			}
		}
	} else {
		// 发送给指定用户
		h.SendToUsers(msg.TargetUserIDs, msg.Message)
	}
}

// IsOnline 检查用户是否在线（至少有一个活跃连接）
func (h *Hub) IsOnline(userID int64) bool {
	h.mu.RLock()
	set, exists := h.clients[userID]
	h.mu.RUnlock()
	return exists && len(set) > 0
}

// GetOnlineCount 获取当前在线用户数量
func (h *Hub) GetOnlineCount() int {
	h.mu.RLock()
	count := len(h.clients)
	h.mu.RUnlock()
	return count
}

// GetOnlineUsers 获取所有在线用户ID列表
func (h *Hub) GetOnlineUsers() []int64 {
	h.mu.RLock()
	users := make([]int64, 0, len(h.clients))
	for userID := range h.clients {
		users = append(users, userID)
	}
	h.mu.RUnlock()
	return users
}

// ==================== 便捷方法 ====================

// SendChatMessage 发送聊天消息给目标用户
func (h *Hub) SendChatMessage(threadID uint64, targetUserID int64, msg *dto.ChatMessageResponse) {
	// 构建 WebSocket 消息
	wsMsg := dto.WSMessage{
		Type: dto.WSMessageTypeChat,
		Payload: dto.WSChatPayload{
			ThreadID:    threadID,
			MessageID:   uint64(msg.MessageID),
			SenderID:    msg.SenderID,
			SenderName:  msg.SenderName,
			Content:     msg.Content,
			MessageType: string(msg.MessageType),
			CreatedAt:   msg.CreatedAt,
		},
		Timestamp: time.Now().Unix(),
	}

	data, err := json.Marshal(wsMsg)
	if err != nil {
		log.Printf("❌ WebSocket 消息序列化失败: %v", err)
		return
	}

	h.SendToUser(targetUserID, data)
}

// SendReadReceipt 发送已读回执
func (h *Hub) SendReadReceipt(threadID, messageID uint64, readerID int64, readAt string, targetUserID int64) {
	wsMsg := dto.WSMessage{
		Type: dto.WSMessageTypeRead,
		Payload: dto.WSReadPayload{
			ThreadID:  threadID,
			MessageID: messageID,
			ReaderID:  readerID,
			ReadAt:    readAt,
		},
		Timestamp: time.Now().Unix(),
	}

	data, err := json.Marshal(wsMsg)
	if err != nil {
		log.Printf("❌ WebSocket 已读回执序列化失败: %v", err)
		return
	}

	h.SendToUser(targetUserID, data)
}

// SendOrderStatusChange 发送订单状态变更通知
func (h *Hub) SendOrderStatusChange(orderNo string, oldStatus, newStatus string, targetUserIDs []int64) {
	wsMsg := dto.WSMessage{
		Type: dto.WSMessageTypeOrder,
		Payload: dto.WSOrderPayload{
			OrderNo:   orderNo,
			OldStatus: oldStatus,
			NewStatus: newStatus,
			UpdatedAt: time.Now().Format(time.RFC3339),
		},
		Timestamp: time.Now().Unix(),
	}

	data, err := json.Marshal(wsMsg)
	if err != nil {
		log.Printf("❌ WebSocket 订单通知序列化失败: %v", err)
		return
	}

	h.SendToUsers(targetUserIDs, data)
}

// SendSystemNotification 发送系统通知
func (h *Hub) SendSystemNotification(title, content string, targetUserIDs []int64) {
	wsMsg := dto.WSMessage{
		Type: dto.WSMessageTypeSystem,
		Payload: map[string]string{
			"title":   title,
			"content": content,
		},
		Timestamp: time.Now().Unix(),
	}

	data, err := json.Marshal(wsMsg)
	if err != nil {
		log.Printf("❌ WebSocket 系统通知序列化失败: %v", err)
		return
	}

	if len(targetUserIDs) == 0 {
		h.Broadcast(&BroadcastMessage{Message: data})
	} else {
		h.SendToUsers(targetUserIDs, data)
	}
}
