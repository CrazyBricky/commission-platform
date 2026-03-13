package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"gorm.io/gorm"
)

// ChatService 聊天服务
type ChatService struct {
	db *gorm.DB
}

// NewChatService 创建聊天服务实例
func NewChatService(db *gorm.DB) *ChatService {
	return &ChatService{db: db}
}

// CreateOrGetThread 创建或获取聊天线程
// 根据 OrderID 查找线程，不存在则创建
func (s *ChatService) CreateOrGetThread(req *dto.CreateOrGetThreadRequest, userID int64) (*dto.ChatThreadResponse, error) {
	// 1. 查询订单信息，验证权限
	var order models.CommissionOrder
	if err := s.db.First(&order, req.OrderID).Error; err != nil {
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
	var thread models.ChatThread
	err := s.db.Where("order_id = ?", req.OrderID).First(&thread).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 创建新线程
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

	// 3. 组装响应
	resp := &dto.ChatThreadResponse{
		ThreadID:  thread.ID,
		OrderID:   thread.OrderID,
		OrderNo:   order.OrderNo,
		ClientID:  thread.ClientID,
		ArtistID:  thread.ArtistID,
		CreatedAt: thread.CreatedAt.Format(time.RFC3339),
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

	// 6. 组装响应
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
