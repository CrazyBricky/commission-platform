package dto

import (
	"github.com/crizybrick/commission-platform/internal/models"
)

// ==================== 更新站点 DIY 配置 ====================

// UpdateSiteConfigRequest 更新站点配置请求
type UpdateSiteConfigRequest struct {
	// 站点名称
	SiteName *string `json:"site_name,omitempty" binding:"omitempty,max=100"`
	// 站点描述
	SiteDescription *string `json:"site_description,omitempty" binding:"omitempty,max=500"`
	// Logo URL
	SiteLogoURL *string `json:"site_logo_url,omitempty" binding:"omitempty,max=500,url"`
	// Favicon URL
	SiteFaviconURL *string `json:"site_favicon_url,omitempty" binding:"omitempty,max=500,url"`
	// ICP备案号
	ICPNumber *string `json:"icp_number,omitempty" binding:"omitempty,max=100"`
	// 版权信息
	CopyrightText *string `json:"copyright_text,omitempty" binding:"omitempty,max=255"`
	
	// 主题配置（JSON）
	ThemeConfig *models.ThemeConfigJSON `json:"theme_config,omitempty"`
	
	// 首页配置（JSON）
	HomepageConfig *models.HomepageConfigJSON `json:"homepage_config,omitempty"`
}

// UpdateSiteConfigResponse 更新站点配置响应
type UpdateSiteConfigResponse struct {
	UpdatedAt string `json:"updated_at"`
	Message   string `json:"message"`
}

// ==================== 获取站点主页配置 ====================

// GetSiteHomeResponse 获取站点主页配置响应（公开接口）
type GetSiteHomeResponse struct {
	// 站点基本信息
	SiteName        string `json:"site_name"`
	SiteDescription string `json:"site_description,omitempty"`
	SiteLogoURL     string `json:"site_logo_url,omitempty"`
	
	// 主题配置
	Theme models.ThemeConfigJSON `json:"theme"`
	
	// 首页模块配置
	Homepage models.HomepageConfigJSON `json:"homepage"`
	
	// 推荐画师列表（可选，前6位）
	FeaturedArtists []ArtistCard `json:"featured_artists,omitempty"`
}

// ArtistCard 画师卡片信息
type ArtistCard struct {
	UID           int64    `json:"uid"` // 使用UID而非自增ID
	Nickname      string   `json:"nickname"`
	Slug          string   `json:"slug,omitempty"`
	AvatarURL     string   `json:"avatar_url,omitempty"`
	Bio           string   `json:"bio,omitempty"`
	Tags          []string `json:"tags,omitempty"`
	PriceRangeMin int64    `json:"price_range_min,omitempty"`
	PriceRangeMax int64    `json:"price_range_max,omitempty"`
}

// SiteConfigResponse 完整站点配置响应（管理后台用）
type SiteConfigResponse struct {
	ID                  uint64                     `json:"id"`
	SiteName            string                     `json:"site_name"`
	SiteDescription     string                     `json:"site_description"`
	SiteLogoURL         string                     `json:"site_logo_url"`
	SiteFaviconURL      string                     `json:"site_favicon_url"`
	ICPNumber           string                     `json:"icp_number"`
	CopyrightText       string                     `json:"copyright_text"`
	RegistrationOpen    bool                       `json:"registration_open"`
	GuestOrderEnable    bool                       `json:"guest_order_enable"`
	EmailVerifyRequired bool                       `json:"email_verify_required"`
	ThemeConfig         models.ThemeConfigJSON     `json:"theme_config"`
	HomepageConfig      models.HomepageConfigJSON  `json:"homepage_config"`
	ExtraConfig         map[string]interface{}     `json:"extra_config,omitempty"`
	UpdatedAt           string                     `json:"updated_at"`
}
