package models

import (
	"time"
)

// ThemePreset 平台主题预设表
// 供画师在个人空间 DIY 时直接选用平台预置配色方案
type ThemePreset struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name           string    `gorm:"size:50;not null" json:"name"`           // 预设名称（如：森林绿）
	PrimaryColor   string    `gorm:"size:9" json:"primary_color"`            // 主题主色
	PrimaryDark    string    `gorm:"size:9" json:"primary_dark"`             // 主色深色变体
	SecondaryColor string    `gorm:"size:9" json:"secondary_color"`          // 次色调
	AccentColor    string    `gorm:"size:9" json:"accent_color"`             // 强调色
	BgLight        string    `gorm:"size:9" json:"bg_light"`                 // 浅色背景色
	IsActive       bool      `gorm:"not null;default:true" json:"is_active"` // 是否启用
	SortOrder      int       `gorm:"not null;default:0" json:"sort_order"`   // 排序（越小越靠前）
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (ThemePreset) TableName() string {
	return "theme_presets"
}
