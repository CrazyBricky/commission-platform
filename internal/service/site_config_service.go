package service

import (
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
		logoURL, err := normalizePublicAssetURL(*req.SiteLogoURL)
		if err != nil {
			return nil, fmt.Errorf("%w: Logo 地址仅支持 HTTP 或 HTTPS", ErrInvalidSiteConfig)
		}
		updates["site_logo_url"] = logoURL
	}
	if req.SiteFaviconURL != nil {
		faviconURL, err := normalizePublicAssetURL(*req.SiteFaviconURL)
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

func normalizePublicAssetURL(value string) (string, error) {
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

	// 查询推荐画师（仅展示已认证且开放接单的画师，按注册时间倒序取6位）
	var artists []models.User
	s.db.Where("role = ? AND artist_verified = ? AND commission_open = ?",
		models.UserRoleArtist, true, true).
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
