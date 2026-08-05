package models

import (
	"time"

	"gorm.io/gorm"
)

// Moment 画师动态表
type Moment struct {
	ID       uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	ArtistID int64  `gorm:"not null;index:idx_artist_moment" json:"artist_id"` // 画师UID

	// 动态内容
	Title    string `gorm:"size:200" json:"title"`    // 标题
	Content  string `gorm:"type:text" json:"content"` // 文字内容
	Category string `gorm:"size:50" json:"category"`  // 分类

	// 图片（JSON数组存储）
	Images string `gorm:"type:json" json:"images"` // 图片URL数组

	// 可见性
	Visibility string `gorm:"size:20;default:public" json:"visibility"` // public, private

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Moment) TableName() string {
	return "moments"
}

// MomentImage 动态图片结构
type MomentImage struct {
	URL string `json:"url"`
}

// MomentRequest 创建/更新动态请求
type MomentRequest struct {
	Title      string   `json:"title"`
	Content    string   `json:"content" binding:"required"`
	Category   string   `json:"category"` // 分类
	Images     []string `json:"images"`
	Visibility string   `json:"visibility"` // public, private
}

// MomentResponse 动态响应
type MomentResponse struct {
	ID         uint64   `json:"id"`
	Title      string   `json:"title"`
	Content    string   `json:"content"`
	Category   string   `json:"category"` // 分类
	Images     []string `json:"images"`
	Visibility string   `json:"visibility"`
	CreatedAt  string   `json:"created_at"`
	UpdatedAt  string   `json:"updated_at"`
}

// MomentCategory 动态分类
type MomentCategory struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"` // 分类名称
}

// MaxMomentCategories 最大分类数量
const MaxMomentCategories = 10

// MomentListResponse 动态列表响应
type MomentListResponse struct {
	List  []MomentResponse `json:"list"`
	Total int64            `json:"total"`
}
