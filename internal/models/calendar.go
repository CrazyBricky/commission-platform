package models

import (
	"time"

	"gorm.io/gorm"
)

// CalendarEvent 日历排期事件表（支持同一天多个事件）
type CalendarEvent struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ArtistID  int64          `gorm:"not null;index:idx_calendar_artist_date" json:"artist_id"`            // 画师UID
	Title     string         `gorm:"size:128;not null" json:"title"`                                      // 事件标题
	Content   string         `gorm:"type:text" json:"content"`                                            // 详情内容
	EventDate time.Time      `gorm:"type:date;not null;index:idx_calendar_artist_date" json:"event_date"` // 事件日期
	Type      int            `gorm:"default:1;comment:1=普通,2=接稿单,3=休息" json:"type"`
	Color     string         `gorm:"size:7;default:#6B8E6B" json:"color"`
	IsAllDay  bool           `gorm:"default:true" json:"is_all_day"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (CalendarEvent) TableName() string {
	return "calendar_events"
}
