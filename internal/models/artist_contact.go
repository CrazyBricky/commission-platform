package models

import (
	"time"

	"gorm.io/gorm"
)

// SocialPlatform 社交平台项
type SocialPlatform struct {
	Name string `json:"name"` // 平台名称：bilibili, xiaohongshu, twitter, weibo, website, custom等
	Icon string `json:"icon"` // 图标emoji或class
	URL  string `json:"url"`  // 链接地址
}

// ArtistContact 画师联系方式表
// 替代 contact_info JSON 存储，支持更灵活的联系方式管理
type ArtistContact struct {
	ID       uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	ArtistID int64  `gorm:"not null;uniqueIndex:idx_artist_contact" json:"artist_id"` // 画师UID（一对一）
	
	// 联系方式字段
	QQ     string `gorm:"size:20" json:"qq"`     // QQ号
	Wechat string `gorm:"size:50" json:"wechat"` // 微信号
	Email  string `gorm:"size:100" json:"email"` // 邮箱
	
	// 社交平台（JSON数组存储，最多10个）
	Socials string `gorm:"type:json" json:"socials"`
	
	// FAQ（JSON数组存储）
	FAQ string `gorm:"type:json" json:"faq"`
	
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ArtistContact) TableName() string {
	return "artist_contacts"
}

// FAQItem FAQ项结构
type FAQItem struct {
	Q string `json:"q"`
	A string `json:"a"`
}

// ArtistContactRequest 更新联系方式请求
type ArtistContactRequest struct {
	QQ      string           `json:"qq"`
	Wechat  string           `json:"wechat"`
	Email   string           `json:"email"`
	Socials []SocialPlatform `json:"socials"` // 社交平台列表，最多10个
	FAQ     []FAQItem        `json:"faq"`
}

// ArtistContactResponse 联系方式响应
type ArtistContactResponse struct {
	QQ      string           `json:"qq"`
	Wechat  string           `json:"wechat"`
	Email   string           `json:"email"`
	Socials []SocialPlatform `json:"socials"`
	FAQ     []FAQItem        `json:"faq"`
}

// MaxSocialPlatforms 最大社交平台数量
const MaxSocialPlatforms = 10

// DefaultSocialPlatforms 默认社交平台
var DefaultSocialPlatforms = []SocialPlatform{
	{Name: "bilibili", Icon: "📺", URL: ""},
	{Name: "xiaohongshu", Icon: "📕", URL: ""},
}
