package models

import (
	"time"

	"gorm.io/gorm"
)

// ScheduleType 事件类型枚举
type ScheduleType int8

const (
	ScheduleTypeNormal     ScheduleType = 1 // 普通标记
	ScheduleTypeCommission ScheduleType = 2 // 接稿单
	ScheduleTypeLeave      ScheduleType = 3 // 请假休息
)

// Schedule 画师日历排期事件表
type Schedule struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64         `gorm:"not null;index:idx_user_start,priority:1" json:"user_id"`    // 画师用户ID
	Title     string         `gorm:"size:128;not null" json:"title"`                             // 事件标题
	Content   string         `gorm:"type:text" json:"content"`                                   // 详情内容
	StartTime time.Time      `gorm:"not null;index:idx_user_start,priority:2" json:"start_time"` // 开始时间
	EndTime   *time.Time     `json:"end_time"`                                                   // 结束时间(可选，跨天事件)
	Type      ScheduleType   `gorm:"default:1" json:"type"`                                      // 事件类型
	Color     string         `gorm:"size:7;default:#6B8E6B" json:"color"`                        // 显示颜色(HEX)
	IsAllDay  bool           `gorm:"default:true" json:"is_all_day"`                             // 是否全天事件
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // 软删除
}

// TableName 指定表名
func (Schedule) TableName() string {
	return "schedules"
}

// ScheduleResponse 对外响应结构(可脱敏)
type ScheduleResponse struct {
	ID        uint64       `json:"id"`
	Title     string       `json:"title"`
	Content   string       `json:"content"`
	StartTime time.Time    `json:"start_time"`
	EndTime   *time.Time   `json:"end_time"`
	Type      ScheduleType `json:"type"`
	Color     string       `json:"color"`
	IsAllDay  bool         `json:"is_all_day"`
	CreatedAt time.Time    `json:"created_at"`
}

// ToResponse 转换为响应结构
func (s *Schedule) ToResponse() ScheduleResponse {
	return ScheduleResponse{
		ID:        s.ID,
		Title:     s.Title,
		Content:   s.Content,
		StartTime: s.StartTime,
		EndTime:   s.EndTime,
		Type:      s.Type,
		Color:     s.Color,
		IsAllDay:  s.IsAllDay,
		CreatedAt: s.CreatedAt,
	}
}
