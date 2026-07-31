package models

import (
	"time"

	"gorm.io/gorm"
)

// ArtistWork 画师作品表
// 替代 page_config.gallery.works JSON 存储，便于独立管理和查询
type ArtistWork struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ArtistID  int64          `gorm:"not null;index:idx_artist_works" json:"artist_id"` // 画师UID
	Title     string         `gorm:"size:128;not null" json:"title"`                   // 作品标题
	ImageURL  string         `gorm:"size:500;not null" json:"image_url"`               // 作品图片URL
	Category  string         `gorm:"size:32;default:'all'" json:"category"`            // 分类：avatar/character/illustration/concept
	SortOrder int            `gorm:"default:0" json:"sort_order"`                      // 排序
	IsActive  bool           `gorm:"default:true" json:"is_active"`                    // 是否显示
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ArtistWork) TableName() string {
	return "artist_works"
}

// ArtistWorkRequest 创建/更新作品请求
type ArtistWorkRequest struct {
	Title     string `json:"title" binding:"required"`
	ImageURL  string `json:"image_url" binding:"required,url"`
	Category  string `json:"category"`
	SortOrder int    `json:"sort_order"`
}

// ArtistWorkListResponse 作品列表响应
type ArtistWorkListResponse struct {
	List  []ArtistWork `json:"list"`
	Total int64        `json:"total"`
}
