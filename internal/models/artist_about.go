package models

import (
	"time"

	"gorm.io/gorm"
)

// AboutSection 关于页面板块
type AboutSection struct {
	ID    string       `json:"id"`    // 板块唯一标识
	Title string       `json:"title"` // 板块标题
	Items []AboutItem  `json:"items"` // 板块内容条目
}

// AboutItem 关于页面单项数据结构
type AboutItem struct {
	Date  string `json:"date,omitempty"`  // 用于时间线类型
	Title string `json:"title"`           // 标题
	Desc  string `json:"desc"`            // 描述
	Icon  string `json:"icon,omitempty"`  // 图标
	Name  string `json:"name,omitempty"`  // 名称
	Role  string `json:"role,omitempty"`  // 职位
}

// ArtistAbout 画师关于页面配置表
type ArtistAbout struct {
	ID       uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	ArtistID int64  `gorm:"not null;uniqueIndex:idx_artist_about" json:"artist_id"` // 画师UID（一对一）
	
	// 板块数据（JSON数组存储）
	Sections string `gorm:"type:json" json:"sections"`
	
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ArtistAbout) TableName() string {
	return "artist_abouts"
}

// MaxAboutSections 最大板块数量
const MaxAboutSections = 6

// ArtistAboutRequest 更新关于页面请求
type ArtistAboutRequest struct {
	Sections []AboutSection `json:"sections"`
}

// ArtistAboutResponse 关于页面响应
type ArtistAboutResponse struct {
	Sections []AboutSection `json:"sections"`
}
