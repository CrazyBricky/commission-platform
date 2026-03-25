package dto

// ==================== 画师个人空间接口 ====================

// SpaceResponse 画师个人空间信息（公共接口响应）
type SpaceResponse struct {
	// 画师基本信息
	UID       int64  `json:"uid"`
	Slug      string `json:"slug"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url,omitempty"`
	Bio       string `json:"bio,omitempty"`
	
	// 画师专业信息
	ArtistTags      []string `json:"artist_tags,omitempty"`
	ArtistVerified  bool     `json:"artist_verified"`
	CommissionOpen  bool     `json:"commission_open"`
	CommissionRules string   `json:"commission_rules,omitempty"`
	PriceRangeMin   int64    `json:"price_range_min,omitempty"`
	PriceRangeMax   int64    `json:"price_range_max,omitempty"`
	
	// 个人空间自定义配置
	PageConfig PageConfigDTO `json:"page_config"`
	
	// 联系方式（仅展示用户选择公开的）
	ContactInfo ContactInfoDTO `json:"contact_info,omitempty"`
}

// PageConfigDTO 页面配置DTO（外部展示用，与模型结构一致）
type PageConfigDTO struct {
	PrimaryColor    string `json:"primary_color,omitempty"`
	BackgroundColor string `json:"background_color,omitempty"`
	TextColor       string `json:"text_color,omitempty"`
	BackgroundImage string `json:"background_image,omitempty"`
	BackgroundStyle string `json:"background_style,omitempty"`
	ShowGallery     bool   `json:"show_gallery"`
	ShowCommission  bool   `json:"show_commission"`
	ShowPriceTable  bool   `json:"show_price_table"`
	ShowContact     bool   `json:"show_contact"`
	CustomCSS       string `json:"custom_css,omitempty"`
	CustomHeader    string `json:"custom_header,omitempty"`
	CustomFooter    string `json:"custom_footer,omitempty"`
	LayoutType      string `json:"layout_type,omitempty"`
	AvatarStyle     string `json:"avatar_style,omitempty"`
}

// ContactInfoDTO 联系信息DTO
type ContactInfoDTO struct {
	Email  string `json:"email,omitempty"`
	QQ     string `json:"qq,omitempty"`
	Wechat string `json:"wechat,omitempty"`
	Twitter string `json:"twitter,omitempty"`
}

// UpdatePageConfigRequest 更新页面配置请求（需要登录）
type UpdatePageConfigRequest struct {
	// 主题配色
	PrimaryColor    string `json:"primary_color,omitempty" binding:"omitempty,max=20"`
	BackgroundColor string `json:"background_color,omitempty" binding:"omitempty,max=20"`
	TextColor       string `json:"text_color,omitempty" binding:"omitempty,max=20"`
	
	// 背景设置
	BackgroundImage string `json:"background_image,omitempty" binding:"omitempty,max=500"`
	BackgroundStyle string `json:"background_style,omitempty" binding:"omitempty,oneof=cover tile"`
	
	// 模块显隐
	ShowGallery    *bool `json:"show_gallery,omitempty"`
	ShowCommission *bool `json:"show_commission,omitempty"`
	ShowPriceTable *bool `json:"show_price_table,omitempty"`
	ShowContact    *bool `json:"show_contact,omitempty"`
	
	// 自定义内容
	CustomCSS    string `json:"custom_css,omitempty" binding:"omitempty,max=5000"`
	CustomHeader string `json:"custom_header,omitempty" binding:"omitempty,max=2000"`
	CustomFooter string `json:"custom_footer,omitempty" binding:"omitempty,max=2000"`
	
	// 布局
	LayoutType  string `json:"layout_type,omitempty" binding:"omitempty,oneof=default grid masonry"`
	AvatarStyle string `json:"avatar_style,omitempty" binding:"omitempty,oneof=circle square rounded"`
}

// UpdatePageConfigResponse 更新页面配置响应
type UpdatePageConfigResponse struct {
	Message string        `json:"message"`
	Config  PageConfigDTO `json:"config"`
}

// UpdateSlugRequest 更新专属URL标识请求
type UpdateSlugRequest struct {
	Slug string `json:"slug" binding:"required,min:3,max:50,alphanum"` // 只允许字母数字
}

// UpdateSlugResponse 更新专属URL标识响应
type UpdateSlugResponse struct {
	Message string `json:"message"`
	Slug    string `json:"slug"`
}
