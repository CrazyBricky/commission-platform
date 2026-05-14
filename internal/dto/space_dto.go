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

// SiteConfigDTO 站点信息配置
type SiteConfigDTO struct {
	Name       string `json:"name,omitempty" binding:"omitempty,max=100"`
	Logo       string `json:"logo,omitempty" binding:"omitempty,max=2000"`
	Favicon    string `json:"favicon,omitempty" binding:"omitempty,max=500"`
	FontFamily string `json:"font_family,omitempty" binding:"omitempty,max=200"`
	LogoSize   int    `json:"logo_size,omitempty" binding:"omitempty,min=28,max=120"`
}

// ThemeConfigDTO 主题配色配置
type ThemeConfigDTO struct {
	PrimaryColor   string `json:"primary_color,omitempty" binding:"omitempty,max=20"`
	PrimaryDark    string `json:"primary_dark,omitempty" binding:"omitempty,max=20"`
	SecondaryColor string `json:"secondary_color,omitempty" binding:"omitempty,max=20"`
	AccentColor    string `json:"accent_color,omitempty" binding:"omitempty,max=20"`
	BgLight        string `json:"bg_light,omitempty" binding:"omitempty,max=20"`
}

// BackgroundConfigDTO 背景配置
type BackgroundConfigDTO struct {
	Enabled        bool   `json:"enabled"`
	Type           string `json:"type,omitempty" binding:"omitempty,oneof=color image gradient"`
	Value          string `json:"value,omitempty" binding:"omitempty,max=500"`
	Color          string `json:"color,omitempty" binding:"omitempty,max=20"`
	Image          string `json:"image,omitempty" binding:"omitempty,max=500"`
	Opacity        float64 `json:"opacity,omitempty" binding:"omitempty,min=0,max=1"`
	GradientFrom   string `json:"gradient_from,omitempty" binding:"omitempty,max=20"`
	GradientTo     string `json:"gradient_to,omitempty" binding:"omitempty,max=20"`
	GradientAngle  int    `json:"gradient_angle,omitempty" binding:"omitempty,min=0,max=360"`
}

// HeroSlideDTO 轮播图条目
type HeroSlideDTO struct {
	Image string `json:"image,omitempty" binding:"omitempty,max=500"`
	Title string `json:"title,omitempty" binding:"omitempty,max=200"`
	Desc  string `json:"desc,omitempty" binding:"omitempty,max=500"`
}

// HeroConfigDTO 首页轮播配置
type HeroConfigDTO struct {
	Enabled bool           `json:"enabled"`
	Slides  []HeroSlideDTO `json:"slides,omitempty"`
}

// GalleryWorkDTO 作品条目
type GalleryWorkDTO struct {
	ID       int    `json:"id"`
	Image    string `json:"image,omitempty" binding:"omitempty,max=500"`
	Title    string `json:"title,omitempty" binding:"omitempty,max=200"`
	Category string `json:"category,omitempty" binding:"omitempty,max=50"`
}

// GalleryConfigDTO 作品展示配置
type GalleryConfigDTO struct {
	Title    string           `json:"title,omitempty" binding:"omitempty,max=100"`
	Subtitle string           `json:"subtitle,omitempty" binding:"omitempty,max=200"`
	Works    []GalleryWorkDTO `json:"works,omitempty"`
}

// UpdatePageConfigRequest 更新页面配置请求（需要登录）
type UpdatePageConfigRequest struct {
	// 站点信息
	Site SiteConfigDTO `json:"site,omitempty"`
	
	// 主题配色
	Theme ThemeConfigDTO `json:"theme,omitempty"`
	
	// 背景设置
	Background BackgroundConfigDTO `json:"background,omitempty"`
	
	// 首页轮播
	Hero HeroConfigDTO `json:"hero,omitempty"`
	
	// 作品展示
	Gallery GalleryConfigDTO `json:"gallery,omitempty"`
	
	// 模块显隐
	ShowGallery    *bool `json:"show_gallery,omitempty"`
	ShowCommission *bool `json:"show_commission,omitempty"`
	ShowPriceTable *bool `json:"show_price_table,omitempty"`
	ShowContact    *bool `json:"show_contact,omitempty"`
	
	// 布局
	LayoutType  string `json:"layout_type,omitempty" binding:"omitempty,oneof=default grid masonry"`
	AvatarStyle string `json:"avatar_style,omitempty" binding:"omitempty,oneof=circle square rounded"`
}

// FullPageConfigResponse 完整页面配置响应（包含所有新字段）
type FullPageConfigResponse struct {
	// 站点信息
	Site SiteConfigDTO `json:"site"`
	
	// 主题配色
	Theme ThemeConfigDTO `json:"theme"`
	
	// 背景设置
	Background BackgroundConfigDTO `json:"background"`
	
	// 首页轮播
	Hero HeroConfigDTO `json:"hero"`
	
	// 作品展示
	Gallery GalleryConfigDTO `json:"gallery"`
	
	// 模块显隐
	ShowGallery    bool `json:"show_gallery"`
	ShowCommission bool `json:"show_commission"`
	ShowPriceTable bool `json:"show_price_table"`
	ShowContact    bool `json:"show_contact"`
	
	// 布局
	LayoutType  string `json:"layout_type,omitempty"`
	AvatarStyle string `json:"avatar_style,omitempty"`
}

// UpdatePageConfigResponse 更新页面配置响应
type UpdatePageConfigResponse struct {
	Message string               `json:"message"`
	Config  FullPageConfigResponse `json:"config"`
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
