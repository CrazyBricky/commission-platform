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
func (s *SpaceService) GetSpaceBySlug(slug string) (*dto.SpaceResponse, error) {
	// 参数校验
	if slug == "" {
		return nil, fmt.Errorf("slug 不能为空")
	}
	
	// 查询用户
	var user models.User
	if err := s.db.Where("slug = ?", slug).First(&user).Error; err != nil {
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
	
	// 更新配置字段（只更新传来的非空字段）
	if req.PrimaryColor != "" {
		config.PrimaryColor = req.PrimaryColor
	}
	if req.BackgroundColor != "" {
		config.BackgroundColor = req.BackgroundColor
	}
	if req.TextColor != "" {
		config.TextColor = req.TextColor
	}
	if req.BackgroundImage != "" {
		config.BackgroundImage = req.BackgroundImage
	}
	if req.BackgroundStyle != "" {
		config.BackgroundStyle = req.BackgroundStyle
	}
	if req.CustomCSS != "" {
		config.CustomCSS = req.CustomCSS
	}
	if req.CustomHeader != "" {
		config.CustomHeader = req.CustomHeader
	}
	if req.CustomFooter != "" {
		config.CustomFooter = req.CustomFooter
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
	
	// 保存到数据库
	if err := s.db.Model(&user).Update("page_config", config).Error; err != nil {
		return nil, fmt.Errorf("更新配置失败: %w", err)
	}
	
	return &dto.UpdatePageConfigResponse{
		Message: "页面配置更新成功",
		Config:  convertPageConfigToDTO(config),
	}, nil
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

// convertPageConfigToDTO 将模型配置转换为 DTO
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
