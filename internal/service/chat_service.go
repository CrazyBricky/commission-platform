package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/websocket"
	"gorm.io/gorm"
)

// ChatService 聊天服务
type ChatService struct {
	db  *gorm.DB
	hub *websocket.Hub
}

// NewChatService 创建聊天服务实例
func NewChatService(db *gorm.DB, hub *websocket.Hub) *ChatService {
	return &ChatService{db: db, hub: hub}
}

// CreateOrGetThread 创建或获取聊天线程
// 根据 OrderID 或 ArtistID 查找线程，不存在则创建
func (s *ChatService) CreateOrGetThread(req *dto.CreateOrGetThreadRequest, userID int64) (*dto.ChatThreadResponse, error) {
	var thread models.ChatThread
	var order models.CommissionOrder
	var err error

	if req.OrderID > 0 {
		// 1. 查询订单信息，验证权限
		if err = s.db.First(&order, req.OrderID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("订单不存在")
			}
			return nil, fmt.Errorf("查询订单失败: %w", err)
		}

		// 验证用户是订单的参与方
		if order.ClientID != userID && order.ArtistID != userID {
			return nil, fmt.Errorf("无权访问该订单的聊天线程")
		}

		// 2. 查找或创建线程
		err = s.db.Where("order_id = ?", req.OrderID).First(&thread).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				thread = models.ChatThread{
					OrderID:  order.ID,
					ClientID: order.ClientID,
					ArtistID: order.ArtistID,
				}
				if err := s.db.Create(&thread).Error; err != nil {
					return nil, fmt.Errorf("创建聊天线程失败: %w", err)
				}
			} else {
				return nil, fmt.Errorf("查询聊天线程失败: %w", err)
			}
		}
	} else if req.ArtistID > 0 {
		// 🔥 私信模式：无订单，直接按 client_id + artist_id 查找或创建
		if userID == req.ArtistID {
			return nil, fmt.Errorf("不能与自己创建聊天线程")
		}

		// 验证对方用户存在且是画师
		var artist models.User
		if err = s.db.Where("uid = ?", req.ArtistID).First(&artist).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("画师不存在")
			}
			return nil, fmt.Errorf("查询画师失败: %w", err)
		}
		if artist.Role != models.UserRoleArtist && artist.Role != models.UserRoleAdmin {
			return nil, fmt.Errorf("对方不是画师")
		}

		// 查找或创建线程
		err = s.db.Where("client_id = ? AND artist_id = ? AND order_id = 0", userID, req.ArtistID).First(&thread).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				thread = models.ChatThread{
					OrderID:  0,
					ClientID: userID,
					ArtistID: req.ArtistID,
				}
				if err := s.db.Create(&thread).Error; err != nil {
					return nil, fmt.Errorf("创建聊天线程失败: %w", err)
				}
			} else {
				return nil, fmt.Errorf("查询聊天线程失败: %w", err)
			}
		}
	} else {
		return nil, fmt.Errorf("order_id 和 artist_id 不能同时为空")
	}

	// 3. 组装响应
	resp := &dto.ChatThreadResponse{
		ThreadID:  thread.ID,
		OrderID:   thread.OrderID,
		ClientID:  thread.ClientID,
		ArtistID:  thread.ArtistID,
		CreatedAt: thread.CreatedAt.Format(time.RFC3339),
	}

	if req.OrderID > 0 {
		resp.OrderNo = order.OrderNo
	}

	// 最后消息预览
	if thread.LastMessagePreview != "" {
		resp.LastMessagePreview = thread.LastMessagePreview
	}
	if thread.LastMessageTime != nil {
		resp.LastMessageTime = thread.LastMessageTime.Format(time.RFC3339)
	}

	// 未读数（根据用户角色返回对应的）
	if userID == thread.ClientID {
		resp.UnreadCount = thread.ClientUnreadCount
	} else {
		resp.UnreadCount = thread.ArtistUnreadCount
	}

	// 查询对方昵称
	var otherUserID int64
	if userID == thread.ClientID {
		otherUserID = thread.ArtistID
	} else {
		otherUserID = thread.ClientID
	}
	var otherUser models.User
	if err := s.db.Select("nickname").Where("uid = ?", otherUserID).First(&otherUser).Error; err == nil {
		resp.OtherUserName = otherUser.Nickname
	}

	return resp, nil
}

// SendMessage 发送消息
func (s *ChatService) SendMessage(req *dto.SendMessageRequest, senderID int64) (*dto.ChatMessageResponse, error) {
	// 1. 查询线程信息
	var thread models.ChatThread
	if err := s.db.First(&thread, req.ThreadID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("聊天线程不存在")
		}
		return nil, fmt.Errorf("查询线程失败: %w", err)
	}

	// 2. 验证发送者是否为线程参与方
	if senderID != thread.ClientID && senderID != thread.ArtistID {
		return nil, fmt.Errorf("无权在该线程发送消息")
	}

	// 3. 查询发送者信息
	var sender models.User
	if err := s.db.Where("uid = ?", senderID).First(&sender).Error; err != nil {
		return nil, fmt.Errorf("查询发送者信息失败: %w", err)
	}

	// 4. 创建消息
	now := time.Now()
	message := &models.ChatMessage{
		ThreadID:    req.ThreadID,
		SenderID:    senderID,
		MessageType: req.MessageType,
		Content:     req.Content,
		IsRead:      false,
	}

	// 文件类型补充信息
	if req.MessageType == models.MessageTypeFile {
		if req.FileName != nil {
			message.FileName = req.FileName
		}
		if req.FileSize != nil {
			message.FileSize = req.FileSize
		}
	}

	// 5. 使用事务：保存消息 + 更新线程最后消息信息 + 更新未读数
	err := s.db.Transaction(func(tx *gorm.DB) error {
		// 保存消息
		if err := tx.Create(message).Error; err != nil {
			return err
		}

		// 更新线程最后消息信息
		updateData := map[string]interface{}{
			"last_message_id":      message.ID,
			"last_message_time":    now,
			"last_message_preview": truncateString(req.Content, 200),
		}

		// 更新对方的未读数
		if senderID == thread.ClientID {
			updateData["artist_unread_count"] = gorm.Expr("artist_unread_count + 1")
		} else {
			updateData["client_unread_count"] = gorm.Expr("client_unread_count + 1")
		}

		if err := tx.Model(&thread).Updates(updateData).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("发送消息失败: %w", err)
	}

	// 6. WebSocket 实时推送给对方
	if s.hub != nil {
		// 确定接收者（对方）
		var receiverID int64
		if senderID == thread.ClientID {
			receiverID = thread.ArtistID
		} else {
			receiverID = thread.ClientID
		}

		// 组装 WebSocket 消息
		wsMessage := dto.WSMessage{
			Type:      dto.WSMessageTypeChat,
			Timestamp: time.Now().Unix(),
			Payload: dto.WSChatPayload{
				ThreadID:    thread.ID,
				MessageID:   message.ID,
				SenderID:    senderID,
				SenderName:  sender.Nickname,
				Content:     req.Content,
				MessageType: string(req.MessageType),
				CreatedAt:   message.CreatedAt.Format(time.RFC3339),
			},
		}

		// 序列化为 JSON
		msgBytes, err := json.Marshal(wsMessage)
		if err != nil {
			log.Printf("[SendMessage] WebSocket 消息序列化失败: %v", err)
		} else {
			// 推送给接收者
			s.hub.SendToUser(receiverID, msgBytes)
			log.Printf("[SendMessage] WebSocket 消息已推送给用户 %d", receiverID)
		}
	}

	// 7. 组装响应
	resp := &dto.ChatMessageResponse{
		MessageID:    message.ID,
		ThreadID:     message.ThreadID,
		SenderID:     message.SenderID,
		SenderName:   sender.Nickname,
		SenderAvatar: sender.AvatarURL,
		MessageType:  message.MessageType,
		Content:      message.Content,
		IsRead:       message.IsRead,
		CreatedAt:    message.CreatedAt.Format(time.RFC3339),
	}

	if message.FileName != nil {
		resp.FileName = *message.FileName
	}
	if message.FileSize != nil {
		resp.FileSize = *message.FileSize
	}

	return resp, nil
}

// GetMessages 获取消息列表
func (s *ChatService) GetMessages(req *dto.GetMessagesRequest, userID int64) (*dto.GetMessagesResponse, error) {
	req.SetDefaults()

	// 1. 查询线程信息，验证权限
	var thread models.ChatThread
	if err := s.db.First(&thread, req.ThreadID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("聊天线程不存在")
		}
		return nil, fmt.Errorf("查询线程失败: %w", err)
	}

	if userID != thread.ClientID && userID != thread.ArtistID {
		return nil, fmt.Errorf("无权访问该聊天线程")
	}

	// 2. 构建查询
	query := s.db.Model(&models.ChatMessage{}).Preload("Sender").Where("thread_id = ?", req.ThreadID)

	// 🔥 清除记录过滤：只查询用户清除时间之后的消息
	if userID == thread.ClientID && thread.ClientClearedAt != nil {
		query = query.Where("created_at > ?", *thread.ClientClearedAt)
	} else if userID == thread.ArtistID && thread.ArtistClearedAt != nil {
		query = query.Where("created_at > ?", *thread.ArtistClearedAt)
	}

	// 增量拉取：如果提供了 last_message_id，只查询更新的消息
	if req.LastMessageID != nil {
		query = query.Where("id > ?", *req.LastMessageID)
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("查询消息总数失败: %w", err)
	}

	// 3. 分页查询（按时间倒序，最新的在前面）
	var messages []models.ChatMessage
	offset := (req.Page - 1) * req.PageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&messages).Error; err != nil {
		return nil, fmt.Errorf("查询消息列表失败: %w", err)
	}

	// 4. 组装响应
	messageItems := make([]dto.ChatMessageResponse, 0, len(messages))
	for _, msg := range messages {
		item := dto.ChatMessageResponse{
			MessageID:    msg.ID,
			ThreadID:     msg.ThreadID,
			SenderID:     msg.SenderID,
			SenderName:   msg.Sender.Nickname,
			SenderAvatar: msg.Sender.AvatarURL,
			MessageType:  msg.MessageType,
			Content:      msg.Content,
			IsRead:       msg.IsRead,
			CreatedAt:    msg.CreatedAt.Format(time.RFC3339),
		}
		if msg.FileName != nil {
			item.FileName = *msg.FileName
		}
		if msg.FileSize != nil {
			item.FileSize = *msg.FileSize
		}
		messageItems = append(messageItems, item)
	}

	// 计算总页数
	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	return &dto.GetMessagesResponse{
		Messages: messageItems,
		Pagination: dto.PaginationInfo{
			Total:      total,
			Page:       req.Page,
			PageSize:   req.PageSize,
			TotalPages: totalPages,
		},
	}, nil
}

// MarkAsRead 标记消息已读
func (s *ChatService) MarkAsRead(threadID uint64, userID int64) error {
	// 1. 查询线程信息
	var thread models.ChatThread
	if err := s.db.First(&thread, threadID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("聊天线程不存在")
		}
		return fmt.Errorf("查询线程失败: %w", err)
	}

	if userID != thread.ClientID && userID != thread.ArtistID {
		return fmt.Errorf("无权访问该聊天线程")
	}

	// 2. 更新未读数（将自己的未读数清零）
	updateData := map[string]interface{}{}
	if userID == thread.ClientID {
		updateData["client_unread_count"] = 0
	} else {
		updateData["artist_unread_count"] = 0
	}

	if err := s.db.Model(&thread).Updates(updateData).Error; err != nil {
		return fmt.Errorf("更新未读数失败: %w", err)
	}

	// 3. 将该用户收到的消息标记为已读
	now := time.Now()
	if err := s.db.Model(&models.ChatMessage{}).
		Where("thread_id = ? AND sender_id != ? AND is_read = ?", threadID, userID, false).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": now,
		}).Error; err != nil {
		return fmt.Errorf("标记消息已读失败: %w", err)
	}

	return nil
}

// GetThreads 获取用户的所有聊天会话列表
func (s *ChatService) GetThreads(userID int64) (*dto.GetThreadsResponse, error) {
	// 1. 查询所有相关线程
	var threads []models.ChatThread
	if err := s.db.Where("client_id = ? OR artist_id = ?", userID, userID).
		Order("last_message_time DESC").
		Find(&threads).Error; err != nil {
		return nil, fmt.Errorf("查询会话列表失败: %w", err)
	}

	// 2. 收集所有需要查询的用户ID
	userIDs := make(map[int64]bool)
	for _, t := range threads {
		userIDs[t.ClientID] = true
		userIDs[t.ArtistID] = true
	}

	// 3. 批量查询用户信息
	var users []models.User
	var userIDList []int64
	for id := range userIDs {
		userIDList = append(userIDList, id)
	}
	
	userMap := make(map[int64]*models.User)
	if len(userIDList) > 0 {
		if err := s.db.Where("uid IN ?", userIDList).Find(&users).Error; err != nil {
			return nil, fmt.Errorf("查询用户信息失败: %w", err)
		}
		for i := range users {
			userMap[users[i].UID] = &users[i]
		}
	}

	// 4. 组装响应
	threadItems := make([]dto.ChatThreadResponse, 0, len(threads))
	for _, thread := range threads {
		// 确定对方用户ID
		var otherUserID int64
		if userID == thread.ClientID {
			otherUserID = thread.ArtistID
		} else {
			otherUserID = thread.ClientID
		}

		// 获取对方用户信息
		otherUser := userMap[otherUserID]
		
		item := dto.ChatThreadResponse{
			ThreadID:  thread.ID,
			OrderID:   thread.OrderID,
			ClientID:  thread.ClientID,
			ArtistID:  thread.ArtistID,
			CreatedAt: thread.CreatedAt.Format(time.RFC3339),
		}

		// 填充对方用户信息
		if otherUser != nil {
			item.OtherUserName = otherUser.Nickname
		}

		// 最后消息预览
		if thread.LastMessagePreview != "" {
			item.LastMessagePreview = thread.LastMessagePreview
		}
		if thread.LastMessageTime != nil {
			item.LastMessageTime = thread.LastMessageTime.Format(time.RFC3339)
		}

		// 未读数（根据用户角色返回对应的）
		if userID == thread.ClientID {
			item.UnreadCount = thread.ClientUnreadCount
		} else {
			item.UnreadCount = thread.ArtistUnreadCount
		}

		// 查询关联的订单号
		if thread.OrderID > 0 {
			var order models.CommissionOrder
			if err := s.db.Select("order_no").First(&order, thread.OrderID).Error; err == nil {
				item.OrderNo = order.OrderNo
			}
		}

		threadItems = append(threadItems, item)
	}

	return &dto.GetThreadsResponse{
		Threads: threadItems,
	}, nil
}

// ClearHistory 清除当前用户的聊天记录
func (s *ChatService) ClearHistory(threadID uint64, userID int64) error {
	// 1. 查询线程信息
	var thread models.ChatThread
	if err := s.db.First(&thread, threadID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("聊天线程不存在")
		}
		return fmt.Errorf("查询线程失败: %w", err)
	}

	if userID != thread.ClientID && userID != thread.ArtistID {
		return fmt.Errorf("无权访问该聊天线程")
	}

	// 2. 更新该用户的 cleared_at
	now := time.Now()
	updateData := map[string]interface{}{}
	if userID == thread.ClientID {
		updateData["client_cleared_at"] = now
	} else {
		updateData["artist_cleared_at"] = now
	}

	if err := s.db.Model(&thread).Updates(updateData).Error; err != nil {
		return fmt.Errorf("更新清除时间失败: %w", err)
	}

	return nil
}

// truncateString 截断字符串（用于消息预览）
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	// 处理中文字符，使用 rune 切片
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
