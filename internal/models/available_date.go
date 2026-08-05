package models

import (
	"time"
)

// AvailableDate 用户指定的可预约日期
type AvailableDate struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	ArtistID  int64     `gorm:"not null;index:idx_available_artist_date,unique,priority:1" json:"artist_id"` // 画师UID
	Date      time.Time `gorm:"type:date;not null;index:idx_available_artist_date,unique,priority:2;comment:可预约日期" json:"date"`
	IsFull    bool      `gorm:"default:false;comment:该日期是否已满" json:"is_full"`
	Note      string    `gorm:"size:256;comment:备注说明" json:"note"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (AvailableDate) TableName() string {
	return "available_dates"
}

// AvailableDateResponse 返回给前端的日期格式
type AvailableDateResponse struct {
	Date   string `json:"date"` // 格式: 2025-04-01
	IsFull bool   `json:"is_full"`
	Note   string `json:"note"`
}
