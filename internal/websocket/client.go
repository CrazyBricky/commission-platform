package websocket

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/pkg/jwt"
	"github.com/gorilla/websocket"
	"gorm.io/gorm"
)

const (
	// 写超时
	writeWait = 10 * time.Second
	// 读超时（心跳检测）
	pongWait = 60 * time.Second
	// 心跳发送间隔（必须小于 pongWait）
	pingPeriod = 54 * time.Second
	// 发送通道缓冲区大小
	sendBufferSize = 256
)

// Client WebSocket 客户端连接
type Client struct {
	Hub *Hub

	// WebSocket 连接
	Conn *websocket.Conn

	// 用户UID（从 JWT 解析获得，int64）
	UserID int64

	// 用户角色
	UserRole string

	// 发送消息通道（ buffered channel ）
	Send chan []byte

	// 控制客户端退出的通道
	Done chan struct{}

	// 保证 Close 只执行一次
	closeOnce sync.Once
}

// NewClient 创建新的 WebSocket 客户端
func NewClient(hub *Hub, conn *websocket.Conn, userID int64, userRole string) *Client {
	return &Client{
		Hub:      hub,
		Conn:     conn,
		UserID:   userID,
		UserRole: userRole,
		Send:     make(chan []byte, sendBufferSize),
		Done:     make(chan struct{}),
	}
}

// ReadPump 读消息循环
// 从 WebSocket 连接读取消息，处理心跳和客户端消息
// 必须在独立的 goroutine 中运行
func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister(c)
		c.Conn.Close()
	}()

	// 设置读超时和心跳处理
	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("⚠️ WebSocket 读取错误 (用户 %d): %v", c.UserID, err)
			}
			break
		}

		// 处理收到的消息
		c.handleMessage(message)
	}
}

// WritePump 写消息循环
// 将消息从 Send 通道写入 WebSocket 连接，处理心跳
// 必须在独立的 goroutine 中运行
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			// 设置写超时
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// 通道已关闭
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			// 发送文本消息
			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("⚠️ WebSocket 写入错误 (用户 %d): %v", c.UserID, err)
				return
			}

		case <-ticker.C:
			// 发送心跳 ping
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("⚠️ WebSocket ping 错误 (用户 %d): %v", c.UserID, err)
				return
			}

		case <-c.Done:
			return
		}
	}
}

// Close 关闭客户端连接（线程安全，可多次调用）
func (c *Client) Close() {
	c.closeOnce.Do(func() {
		close(c.Done)
		// 不关闭 Send 通道：Hub 可能仍持有该客户端引用并向其发送消息，
		// 关闭通道会导致 send on closed channel panic。
		_ = c.Conn.Close()
	})
}

// handleMessage 处理从客户端收到的消息
func (c *Client) handleMessage(message []byte) {
	// 解析消息
	var wsMsg dto.WSMessage
	if err := json.Unmarshal(message, &wsMsg); err != nil {
		log.Printf("⚠️ WebSocket 消息解析失败 (用户 %d): %v", c.UserID, err)
		c.sendError("消息格式错误")
		return
	}

	// 根据消息类型处理
	switch wsMsg.Type {
	case dto.WSMessageTypePing:
		// 收到 ping，回复 pong
		c.sendPong()

	case dto.WSMessageTypeChat:
		// 收到聊天消息（应该通过 HTTP API 发送，这里仅作日志）
		log.Printf("ℹ️ 用户 %d 尝试通过 WebSocket 发送聊天消息，建议使用 HTTP API", c.UserID)

	default:
		log.Printf("ℹ️ 用户 %d 发送未知类型消息: %s", c.UserID, wsMsg.Type)
	}
}

// sendPong 发送 pong 响应
func (c *Client) sendPong() {
	pong := dto.WSMessage{
		Type:      dto.WSMessageTypePong,
		Payload:   map[string]string{"status": "ok"},
		Timestamp: time.Now().Unix(),
	}
	data, _ := json.Marshal(pong)
	select {
	case c.Send <- data:
	default:
		c.Close()
	}
}

// sendError 发送错误消息
func (c *Client) sendError(errorMsg string) {
	errMsg := dto.WSMessage{
		Type:    dto.WSMessageTypeSystem,
		Payload: map[string]string{"error": errorMsg},
	}
	data, _ := json.Marshal(errMsg)
	select {
	case c.Send <- data:
	default:
		// 发送通道已满
	}
}

// ==================== WebSocket Handler ====================

// ServeWs WebSocket 连接处理函数
// GET /api/v1/ws?token=xxx
func ServeWs(hub *Hub, db *gorm.DB, tokenString string, w http.ResponseWriter, r *http.Request) {
	// 1. 解析和验证 JWT Token
	claims, err := jwt.ParseAccessToken(tokenString, nil)
	if err != nil {
		log.Printf("❌ WebSocket 连接失败: 无效的 Token: %v", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	var user models.User
	if db == nil || db.Where("uid = ? AND is_active = ?", claims.UserID, true).First(&user).Error != nil {
		log.Printf("WebSocket 连接失败: 用户不存在或已被停用 (UID %d)", claims.UserID)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. 升级 HTTP 连接为 WebSocket
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     isSameOrigin,
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("❌ WebSocket 升级失败: %v", err)
		return
	}

	// 3. 创建客户端实例
	client := NewClient(hub, conn, user.UID, string(user.Role))

	// 4. 注册到 Hub
	hub.Register(client)

	// 5. 启动读写协程
	go client.WritePump()
	go client.ReadPump()
}

func isSameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	originURL, err := url.Parse(origin)
	if err != nil || originURL.Host == "" {
		return false
	}
	requestHost := r.Header.Get("X-Forwarded-Host")
	if requestHost == "" {
		requestHost = r.Host
	}
	// 先按完整 Host 比对（生产环境同端口直接通过）
	if strings.EqualFold(originURL.Host, requestHost) {
		return true
	}
	// 开发环境前端经 dev proxy 跨端口访问（如 :3000 -> :8080），
	// 主机名一致即可放行；连接本身仍要求有效 JWT。
	hostname := requestHost
	if h, _, err := net.SplitHostPort(requestHost); err == nil {
		hostname = h
	}
	return strings.EqualFold(originURL.Hostname(), hostname)
}
