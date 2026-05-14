package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"gorm.io/gorm"
)

// SpaceService 画师个人空间服务
type SpaceService struct {
	db *gorm.DB
}

// NewSpaceService 创建空间服务实例
func NewSpaceService(db *gorm.DB) *SpaceService {
	return &SpaceService{db: db}
}

// ==================== 公共接口：获取画师空间信息 ====================

// GetSpaceBySlug 根据 slug 获取画师空间信息（公共接口，无需登录）
// 支持 slug 或 uid 查询（当 slug 为空时用 uid 兜底）
func (s *SpaceService) GetSpaceBySlug(slug string) (*dto.SpaceResponse, error) {
	// 参数校验
	if slug == "" {
		return nil, fmt.Errorf("slug 不能为空")
	}
	
	// 查询用户（同时兼容 slug 和 uid 查询）
	var user models.User
	err := s.db.Where("slug = ? OR uid = ?", slug, slug).First(&user).Error
	
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("画师空间不存在")
		}
		return nil, fmt.Errorf("查询失败: %w", err)
	}
	
	// 检查是否是画师或管理员（普通客户没有个人空间）
	if user.Role != models.UserRoleArtist && user.Role != models.UserRoleAdmin {
		return nil, fmt.Errorf("该用户未开通画师空间")
	}
	
	// 检查用户是否被软删除或禁用
	if !user.IsActive {
		return nil, fmt.Errorf("该空间已被禁用")
	}
	
	// 解析标签
	var tags []string
	if user.ArtistTags != "" {
		tags = strings.Split(user.ArtistTags, ",")
	}
	
	// 构建响应
	resp := &dto.SpaceResponse{
		UID:             user.UID,
		Slug:            user.Slug,
		Nickname:        user.Nickname,
		AvatarURL:       user.AvatarURL,
		Bio:             user.Bio,
		ArtistTags:      tags,
		ArtistVerified:  user.ArtistVerified,
		CommissionOpen:  user.CommissionOpen,
		CommissionRules: user.CommissionRules,
		PriceRangeMin:   user.PriceRangeMin,
		PriceRangeMax:   user.PriceRangeMax,
		PageConfig:      convertPageConfigToDTO(user.PageConfig),
	}
	
	// 解析联系信息（如果允许展示）
	if user.PageConfig.ShowContact && user.ContactInfo != "" {
		var contactInfo dto.ContactInfoDTO
		json.Unmarshal([]byte(user.ContactInfo), &contactInfo)
		resp.ContactInfo = contactInfo
	}
	
	return resp, nil
}

// ==================== 画师装修接口：更新页面配置 ====================

// UpdatePageConfig 更新当前画师的页面配置（需要登录）
func (s *SpaceService) UpdatePageConfig(userID int64, req *dto.UpdatePageConfigRequest) (*dto.UpdatePageConfigResponse, error) {
	// 查询用户
	var user models.User
	if err := s.db.Where("uid = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询失败: %w", err)
	}
	
	// 检查是否是画师或管理员
	if user.Role != models.UserRoleArtist && user.Role != models.UserRoleAdmin {
		return nil, fmt.Errorf("只有画师可以自定义个人空间")
	}
	
	// 获取当前的配置
	config := user.PageConfig
	
	// 更新站点信息
	if req.Site.Name != "" {
		config.Site.Name = req.Site.Name
	}
	if req.Site.Logo != "" {
		config.Site.Logo = req.Site.Logo
	}
	if req.Site.Favicon != "" {
		config.Site.Favicon = req.Site.Favicon
	}
	if req.Site.FontFamily != "" {
		config.Site.FontFamily = req.Site.FontFamily
	}
	if req.Site.LogoSize > 0 {
		config.Site.LogoSize = req.Site.LogoSize
	}
	
	// 更新主题配色
	if req.Theme.PrimaryColor != "" {
		config.Theme.PrimaryColor = req.Theme.PrimaryColor
	}
	if req.Theme.PrimaryDark != "" {
		config.Theme.PrimaryDark = req.Theme.PrimaryDark
	}
	if req.Theme.SecondaryColor != "" {
		config.Theme.SecondaryColor = req.Theme.SecondaryColor
	}
	if req.Theme.AccentColor != "" {
		config.Theme.AccentColor = req.Theme.AccentColor
	}
	if req.Theme.BgLight != "" {
		config.Theme.BgLight = req.Theme.BgLight
	}
	
	// 更新背景设置（使用独立类型 PageBackgroundConfig）
	config.Background.Enabled = req.Background.Enabled
	if req.Background.Type != "" {
		config.Background.Type = req.Background.Type
	}
	if req.Background.Value != "" {
		config.Background.Value = req.Background.Value
	}
	if req.Background.Color != "" {
		config.Background.Color = req.Background.Color
	}
	if req.Background.Image != "" {
		config.Background.Image = req.Background.Image
	}
	config.Background.Opacity = req.Background.Opacity
	if req.Background.GradientFrom != "" {
		config.Background.GradientFrom = req.Background.GradientFrom
	}
	if req.Background.GradientTo != "" {
		config.Background.GradientTo = req.Background.GradientTo
	}
	config.Background.GradientAngle = req.Background.GradientAngle
	
	// 更新首页轮播
	config.Hero.Enabled = req.Hero.Enabled
	if len(req.Hero.Slides) > 0 {
		slides := make([]models.HeroSlide, len(req.Hero.Slides))
		for i, slide := range req.Hero.Slides {
			slides[i] = models.HeroSlide{
				Image: slide.Image,
				Title: slide.Title,
				Desc:  slide.Desc,
			}
		}
		config.Hero.Slides = slides
	}
	
	// 更新作品展示
	if req.Gallery.Title != "" {
		config.Gallery.Title = req.Gallery.Title
	}
	if req.Gallery.Subtitle != "" {
		config.Gallery.Subtitle = req.Gallery.Subtitle
	}
	if len(req.Gallery.Works) > 0 {
		works := make([]models.GalleryWork, len(req.Gallery.Works))
		for i, work := range req.Gallery.Works {
			works[i] = models.GalleryWork{
				ID:       work.ID,
				Image:    work.Image,
				Title:    work.Title,
				Category: work.Category,
			}
		}
		config.Gallery.Works = works
	}
	
	// 兼容旧字段更新
	if req.Theme.PrimaryColor != "" {
		config.PrimaryColor = req.Theme.PrimaryColor
	}
	if req.Theme.BgLight != "" {
		config.BackgroundColor = req.Theme.BgLight
	}
	if req.Theme.SecondaryColor != "" {
		config.TextColor = req.Theme.SecondaryColor
	}
	if req.Background.Image != "" {
		config.BackgroundImage = req.Background.Image
	}
	if req.LayoutType != "" {
		config.LayoutType = req.LayoutType
	}
	if req.AvatarStyle != "" {
		config.AvatarStyle = req.AvatarStyle
	}
	
	// 布尔字段需要使用指针判断是否存在
	if req.ShowGallery != nil {
		config.ShowGallery = *req.ShowGallery
	}
	if req.ShowCommission != nil {
		config.ShowCommission = *req.ShowCommission
	}
	if req.ShowPriceTable != nil {
		config.ShowPriceTable = *req.ShowPriceTable
	}
	if req.ShowContact != nil {
		config.ShowContact = *req.ShowContact
	}
	
	// 保存到数据库 - 手动将结构体序列化为JSON字符串
	configJSON, err := json.Marshal(config)
	if err != nil {
		return nil, fmt.Errorf("JSON序列化失败: %w", err)
	}
	
	if err := s.db.Model(&models.User{}).Where("uid = ?", userID).Update("page_config", string(configJSON)).Error; err != nil {
		return nil, fmt.Errorf("更新配置失败: %w", err)
	}
	
	return &dto.UpdatePageConfigResponse{
		Message: "页面配置更新成功",
		Config:  convertPageConfigToFullDTO(config),
	}, nil
}

// GetPageConfig 获取当前画师的页面配置（需要登录）
func (s *SpaceService) GetPageConfig(userID int64) (*dto.FullPageConfigResponse, error) {
	// 查询用户
	var user models.User
	if err := s.db.Where("uid = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询失败: %w", err)
	}
	
	// 检查是否是画师或管理员
	if user.Role != models.UserRoleArtist && user.Role != models.UserRoleAdmin {
		return nil, fmt.Errorf("只有画师可以获取个人空间配置")
	}
	
	// 返回完整配置
	config := convertPageConfigToFullDTO(user.PageConfig)
	return &config, nil
}

// UpdateSlug 更新用户的专属 URL 标识
func (s *SpaceService) UpdateSlug(userID int64, slug string) (*dto.UpdateSlugResponse, error) {
	// 参数校验
	if slug == "" {
		return nil, fmt.Errorf("slug 不能为空")
	}
	
	// slug 格式校验：只允许字母、数字、连字符、下划线
	if !isValidSlug(slug) {
		return nil, fmt.Errorf("slug 只能包含字母、数字、连字符(-)和下划线(_)")
	}
	
	// 检查 slug 是否已被占用
	var existingUser models.User
	err := s.db.Where("slug = ? AND uid != ?", slug, userID).First(&existingUser).Error
	if err == nil {
		return nil, fmt.Errorf("该链接已被其他用户使用")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("查询失败: %w", err)
	}
	
	// 更新 slug
	if err := s.db.Model(&models.User{}).Where("uid = ?", userID).Update("slug", slug).Error; err != nil {
		return nil, fmt.Errorf("更新失败: %w", err)
	}
	
	return &dto.UpdateSlugResponse{
		Message: "专属链接设置成功",
		Slug:    slug,
	}, nil
}

// ==================== 辅助函数 ====================

// convertPageConfigToDTO 将模型配置转换为 DTO（兼容旧接口）
func convertPageConfigToDTO(config models.PageConfigJSON) dto.PageConfigDTO {
	return dto.PageConfigDTO{
		PrimaryColor:    config.PrimaryColor,
		BackgroundColor: config.BackgroundColor,
		TextColor:       config.TextColor,
		BackgroundImage: config.BackgroundImage,
		BackgroundStyle: config.BackgroundStyle,
		ShowGallery:     config.ShowGallery,
		ShowCommission:  config.ShowCommission,
		ShowPriceTable:  config.ShowPriceTable,
		ShowContact:     config.ShowContact,
		CustomCSS:       config.CustomCSS,
		CustomHeader:    config.CustomHeader,
		CustomFooter:    config.CustomFooter,
		LayoutType:      config.LayoutType,
		AvatarStyle:     config.AvatarStyle,
	}
}

// convertPageConfigToFullDTO 将模型配置转换为完整的 DTO
func convertPageConfigToFullDTO(config models.PageConfigJSON) dto.FullPageConfigResponse {
	// 转换站点信息
	site := dto.SiteConfigDTO{
		Name:       config.Site.Name,
		Logo:       config.Site.Logo,
		Favicon:    config.Site.Favicon,
		FontFamily: config.Site.FontFamily,
		LogoSize:   config.Site.LogoSize,
	}
	if site.Name == "" {
		site.Name = "FUREST"
	}
	if site.LogoSize == 0 {
		site.LogoSize = 56
	}
	
	// 转换主题配置（兼容旧字段）
	theme := dto.ThemeConfigDTO{
		PrimaryColor:   config.Theme.PrimaryColor,
		PrimaryDark:    config.Theme.PrimaryDark,
		SecondaryColor: config.Theme.SecondaryColor,
		AccentColor:    config.Theme.AccentColor,
		BgLight:        config.Theme.BgLight,
	}
	// 如果没有新字段但有旧字段，使用旧字段
	if theme.PrimaryColor == "" && config.PrimaryColor != "" {
		theme.PrimaryColor = config.PrimaryColor
	}
	if theme.BgLight == "" && config.BackgroundColor != "" {
		theme.BgLight = config.BackgroundColor
	}
	if theme.SecondaryColor == "" && config.TextColor != "" {
		theme.SecondaryColor = config.TextColor
	}
	
	// 转换背景配置（使用 PageBackgroundConfig 类型）
	background := dto.BackgroundConfigDTO{
		Enabled:       config.Background.Enabled,
		Type:          config.Background.Type,
		Value:         config.Background.Value,
		Color:         config.Background.Color,
		Image:         config.Background.Image,
		Opacity:       config.Background.Opacity,
		GradientFrom:  config.Background.GradientFrom,
		GradientTo:    config.Background.GradientTo,
		GradientAngle: config.Background.GradientAngle,
	}
	// 如果没有新字段但有旧字段，使用旧字段
	if background.Image == "" && config.BackgroundImage != "" {
		background.Image = config.BackgroundImage
		background.Enabled = true
		background.Type = "image"
	}
	
	// 转换首页轮播
	heroSlides := make([]dto.HeroSlideDTO, len(config.Hero.Slides))
	for i, slide := range config.Hero.Slides {
		heroSlides[i] = dto.HeroSlideDTO{
			Image: slide.Image,
			Title: slide.Title,
			Desc:  slide.Desc,
		}
	}
	hero := dto.HeroConfigDTO{
		Enabled: config.Hero.Enabled,
		Slides:  heroSlides,
	}
	
	// 转换作品展示
	works := make([]dto.GalleryWorkDTO, len(config.Gallery.Works))
	for i, work := range config.Gallery.Works {
		works[i] = dto.GalleryWorkDTO{
			ID:       work.ID,
			Image:    work.Image,
			Title:    work.Title,
			Category: work.Category,
		}
	}
	gallery := dto.GalleryConfigDTO{
		Title:    config.Gallery.Title,
		Subtitle: config.Gallery.Subtitle,
		Works:    works,
	}
	if gallery.Title == "" {
		gallery.Title = "作品集"
	}
	if gallery.Subtitle == "" {
		gallery.Subtitle = "精选作品展示"
	}
	
	return dto.FullPageConfigResponse{
		Site:           site,
		Theme:          theme,
		Background:     background,
		Hero:           hero,
		Gallery:        gallery,
		ShowGallery:    config.ShowGallery,
		ShowCommission: config.ShowCommission,
		ShowPriceTable: config.ShowPriceTable,
		ShowContact:    config.ShowContact,
		LayoutType:     config.LayoutType,
		AvatarStyle:    config.AvatarStyle,
	}
}

// isValidSlug 校验 slug 格式
func isValidSlug(slug string) bool {
	for _, ch := range slug {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || 
			 (ch >= '0' && ch <= '9') || ch == '-' || ch == '_') {
			return false
		}
	}
	return true
}

// GenerateSlugFromNickname 根据昵称生成默认 slug
func (s *SpaceService) GenerateSlugFromNickname(nickname string) string {
	// 移除特殊字符，转换为小写
	slug := strings.ToLower(nickname)
	var result strings.Builder
	for _, ch := range slug {
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') {
			result.WriteRune(ch)
		} else if ch == ' ' || ch == '-' || ch == '_' {
			result.WriteRune('-')
		}
	}
	
	generated := result.String()
	if generated == "" {
		return ""
	}
	
	// 如果生成的 slug 已存在，添加随机后缀
	finalSlug := generated
	counter := 1
	for {
		var count int64
		s.db.Model(&models.User{}).Where("slug = ?", finalSlug).Count(&count)
		if count == 0 {
			break
		}
		finalSlug = fmt.Sprintf("%s-%d", generated, counter)
		counter++
		if counter > 100 {
			// 避免无限循环
			return ""
		}
	}
	
	return finalSlug
}
