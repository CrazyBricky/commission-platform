package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"gorm.io/gorm"
)

const SiteConfigID = 1 // 单租户模式，固定使用 ID=1

var ErrInvalidSiteConfig = errors.New("站点配置参数无效")

// SiteConfigService 站点配置服务
type SiteConfigService struct {
	db *gorm.DB
}

// NewSiteConfigService 创建站点配置服务实例
func NewSiteConfigService(db *gorm.DB) *SiteConfigService {
	return &SiteConfigService{db: db}
}

// GetSiteConfig 获取站点配置（内部使用）
func (s *SiteConfigService) GetSiteConfig() (*models.SiteConfig, error) {
	var config models.SiteConfig
	if err := s.db.First(&config, SiteConfigID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("站点配置不存在")
		}
		return nil, fmt.Errorf("查询站点配置失败: %w", err)
	}
	return &config, nil
}

// UpdateSiteConfig 更新站点 DIY 配置
func (s *SiteConfigService) UpdateSiteConfig(req *dto.UpdateSiteConfigRequest) (*dto.UpdateSiteConfigResponse, error) {
	// 查询现有配置
	var config models.SiteConfig
	if err := s.db.First(&config, SiteConfigID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("站点配置不存在")
		}
		return nil, fmt.Errorf("查询站点配置失败: %w", err)
	}

	// 更新字段（使用指针判断是否为 nil，区分"不更新"和"更新为空"）
	updates := make(map[string]interface{})

	if req.SiteName != nil {
		siteName := strings.TrimSpace(*req.SiteName)
		if siteName == "" {
			return nil, fmt.Errorf("%w: 站点名称不能为空", ErrInvalidSiteConfig)
		}
		updates["site_name"] = siteName
	}
	if req.SiteDescription != nil {
		updates["site_description"] = strings.TrimSpace(*req.SiteDescription)
	}
	if req.SiteLogoURL != nil {
		logoURL, err := NormalizePublicAssetURL(*req.SiteLogoURL)
		if err != nil {
			return nil, fmt.Errorf("%w: Logo 地址仅支持 HTTP 或 HTTPS", ErrInvalidSiteConfig)
		}
		updates["site_logo_url"] = logoURL
	}
	if req.SiteFaviconURL != nil {
		faviconURL, err := NormalizePublicAssetURL(*req.SiteFaviconURL)
		if err != nil {
			return nil, fmt.Errorf("%w: Favicon 地址仅支持 HTTP 或 HTTPS", ErrInvalidSiteConfig)
		}
		updates["site_favicon_url"] = faviconURL
	}
	if req.ICPNumber != nil {
		updates["icp_number"] = strings.TrimSpace(*req.ICPNumber)
	}
	if req.CopyrightText != nil {
		updates["copyright_text"] = strings.TrimSpace(*req.CopyrightText)
	}
	if req.ThemeConfig != nil {
		updates["theme_config"] = *req.ThemeConfig
	}
	if req.HomepageConfig != nil {
		updates["homepage_config"] = *req.HomepageConfig
	}
	if req.ExtraConfig != nil {
		// 序列化为 JSON 字符串写入，避免 map 类型的 Updates 绕过 serializer:json
		raw, err := json.Marshal(req.ExtraConfig)
		if err != nil {
			return nil, fmt.Errorf("%w: extra_config 序列化失败", ErrInvalidSiteConfig)
		}
		updates["extra_config"] = string(raw)
	}

	// 如果没有要更新的字段
	if len(updates) == 0 {
		return &dto.UpdateSiteConfigResponse{
			UpdatedAt: config.UpdatedAt.Format(time.RFC3339),
			Message:   "没有需要更新的字段",
		}, nil
	}

	// 执行更新
	if err := s.db.Model(&config).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("更新站点配置失败: %w", err)
	}
	if err := s.db.First(&config, SiteConfigID).Error; err != nil {
		return nil, fmt.Errorf("读取更新后的站点配置失败: %w", err)
	}

	return &dto.UpdateSiteConfigResponse{
		UpdatedAt: config.UpdatedAt.Format(time.RFC3339),
		Message:   "站点配置更新成功",
	}, nil
}

// NormalizePublicAssetURL 校验并规范化公共资源地址（仅支持 HTTP/HTTPS，空值原样返回）
func NormalizePublicAssetURL(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}

	parsed, err := url.ParseRequestURI(value)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", ErrInvalidSiteConfig
	}
	return parsed.String(), nil
}

// GetSiteHome 获取站点主页配置（公开接口）
func (s *SiteConfigService) GetSiteHome() (*dto.GetSiteHomeResponse, error) {
	config, err := s.GetSiteConfig()
	if err != nil {
		return nil, err
	}

	// 查询推荐画师（仅展示已认证且开放接单且未被移出名录的画师，按注册时间倒序取6位）
	var artists []models.User
	s.db.Where("role = ? AND artist_verified = ? AND commission_open = ? AND directory_visible = ?",
		models.UserRoleArtist, true, true, true).
		Order("created_at DESC").
		Limit(6).
		Find(&artists)

	// 组装画师卡片
	artistCards := make([]dto.ArtistCard, 0, len(artists))
	for _, artist := range artists {
		card := dto.ArtistCard{
			UID:           artist.UID,
			Nickname:      artist.Nickname,
			Slug:          artist.Slug,
			AvatarURL:     artist.AvatarURL,
			Bio:           artist.Bio,
			PriceRangeMin: artist.PriceRangeMin,
			PriceRangeMax: artist.PriceRangeMax,
		}
		// 解析标签
		if artist.ArtistTags != "" {
			card.Tags = strings.Split(artist.ArtistTags, ",")
		}
		artistCards = append(artistCards, card)
	}

	publicTheme := config.ThemeConfig
	publicTheme.CustomCSS = ""
	publicHomepage := config.HomepageConfig
	publicHomepage.CustomSections = nil

	// 平台页面内容（动态/关于/联系）：从 extra_config 提取，缺省的键不出现在响应中
	platformPages := make(map[string]interface{})
	for _, key := range []string{"platform_blog", "platform_about", "platform_contact"} {
		if value, ok := config.ExtraConfig[key]; ok {
			platformPages[key] = value
		}
	}
	if len(platformPages) == 0 {
		platformPages = nil
	}

	// 平台主题：从 extra_config.platform_theme 提取，缺省时省略
	var platformTheme map[string]interface{}
	if value, ok := config.ExtraConfig["platform_theme"]; ok {
		if themeMap, ok := value.(map[string]interface{}); ok {
			platformTheme = themeMap
		}
	}

	return &dto.GetSiteHomeResponse{
		SiteName:        config.SiteName,
		SiteDescription: config.SiteDescription,
		SiteLogoURL:     config.SiteLogoURL,
		SiteFaviconURL:  config.SiteFaviconURL,
		ICPNumber:       config.ICPNumber,
		CopyrightText:   config.CopyrightText,
		Theme:           publicTheme,
		Homepage:        publicHomepage,
		FeaturedArtists: artistCards,
		PlatformPages:   platformPages,
		PlatformTheme:   platformTheme,
	}, nil
}

// GetFullSiteConfig 获取完整站点配置（管理后台用）
func (s *SiteConfigService) GetFullSiteConfig() (*dto.SiteConfigResponse, error) {
	config, err := s.GetSiteConfig()
	if err != nil {
		return nil, err
	}

	return &dto.SiteConfigResponse{
		ID:              config.ID,
		SiteName:        config.SiteName,
		SiteDescription: config.SiteDescription,
		SiteLogoURL:     config.SiteLogoURL,
		SiteFaviconURL:  config.SiteFaviconURL,
		ICPNumber:       config.ICPNumber,
		CopyrightText:   config.CopyrightText,
		ThemeConfig:     config.ThemeConfig,
		HomepageConfig:  config.HomepageConfig,
		ExtraConfig:     config.ExtraConfig,
		UpdatedAt:       config.UpdatedAt.Format(time.RFC3339),
	}, nil
}
