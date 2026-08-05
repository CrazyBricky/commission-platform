package models

import (
	"time"

	"gorm.io/gorm"
)

// Message 用户私信消息表
type Message struct {
	ID         uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	SenderID   uint64         `gorm:"not null;index:idx_sender" json:"sender_id"`     // 发送者ID
	ReceiverID uint64         `gorm:"not null;index:idx_receiver" json:"receiver_id"` // 接收者ID
	Content    string         `gorm:"type:text;not null" json:"content"`              // 消息内容
	IsRead     bool           `gorm:"default:false;index" json:"is_read"`             // 是否已读
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"` // 软删除
}

// TableName 指定表名
func (Message) TableName() string {
	return "messages"
}

// MessageResponse 对外响应结构
type MessageResponse struct {
	ID         uint64    `json:"id"`
	SenderID   uint64    `json:"sender_id"`
	ReceiverID uint64    `json:"receiver_id"`
	Content    string    `json:"content"`
	IsRead     bool      `json:"is_read"`
	CreatedAt  time.Time `json:"created_at"`
}

// ToResponse 转换为响应结构
func (m *Message) ToResponse() MessageResponse {
	return MessageResponse{
		ID:         m.ID,
		SenderID:   m.SenderID,
		ReceiverID: m.ReceiverID,
		Content:    m.Content,
		IsRead:     m.IsRead,
		CreatedAt:  m.CreatedAt,
	}
}
