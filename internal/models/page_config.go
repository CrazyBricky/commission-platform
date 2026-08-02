package models

import (
	"time"
)

// PageConfig 页面DIY配置表
// 与用户一对一：UserUID 即主键（天然唯一），Config 以 JSON 字符串存储任意页面配置
type PageConfig struct {
	// 用户UID（一对一主键，关联 users.uid）
	UserUID int64 `gorm:"primaryKey;autoIncrement:false;comment:用户UID（一对一主键）" json:"user_uid"`

	// 页面DIY配置（JSON 字符串，最大 64KB，由 handler 层限制）
	Config string `gorm:"type:text;comment:页面DIY配置JSON字符串" json:"config"`

	// 手动维护时间戳
	CreatedAt time.Time `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time `gorm:"comment:更新时间" json:"updated_at"`
}

// TableName 指定表名
func (PageConfig) TableName() string {
	return "page_configs"
}
