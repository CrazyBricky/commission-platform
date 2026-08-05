package models

import (
	"time"
)

// PlatformWork 平台精选作品表
// 管理员维护的平台级展示作品（图片 + 介绍文案），用于公开画廊展示
type PlatformWork struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	ImageURL  string    `gorm:"size:500;not null" json:"image_url"`   // 作品图片URL
	Intro     string    `gorm:"size:500;not null" json:"intro"`       // 作品介绍
	SortOrder int       `gorm:"not null;default:0" json:"sort_order"` // 排序（越小越靠前）
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PlatformWork) TableName() string {
	return "platform_works"
}
