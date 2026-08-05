package models

import (
	"time"

	"gorm.io/gorm"
)

// ==================== 枚举类型定义 ====================

// UserRole 用户角色枚举
type UserRole string

const (
	UserRoleClient UserRole = "CLIENT" // 委托方（客户）
	UserRoleArtist UserRole = "ARTIST" // 画师/装师
	UserRoleAdmin  UserRole = "ADMIN"  // 管理员
)

// ArtistStatus 画师申请状态枚举
type ArtistStatus string

const (
	ArtistStatusUnapplied ArtistStatus = "UNAPPLIED" // 未申请
	ArtistStatusPending   ArtistStatus = "PENDING"   // 审核中
	ArtistStatusApproved  ArtistStatus = "APPROVED"  // 已通过
	ArtistStatusRejected  ArtistStatus = "REJECTED"  // 已拒绝
)

// OrderStatus 订单状态枚举
type OrderStatus string

const (
	OrderStatusSubmitted      OrderStatus = "SUBMITTED"       // 已提交需求
	OrderStatusQuoted         OrderStatus = "QUOTED"          // 已报价
	OrderStatusConfirmed      OrderStatus = "CONFIRMED"       // 已确认（双方确认合作）
	OrderStatusInProgress     OrderStatus = "IN_PROGRESS"     // 进行中（画师开始创作）
	OrderStatusDraftDelivered OrderStatus = "DRAFT_DELIVERED" // 草稿已交付
	OrderStatusFinalDelivered OrderStatus = "FINAL_DELIVERED" // 终稿已交付
	OrderStatusCompleted      OrderStatus = "COMPLETED"       // 已完成
	OrderStatusCancelled      OrderStatus = "CANCELLED"       // 已取消
)

// PaymentMode 支付模式枚举
type PaymentMode string

const (
	PaymentModePrepaid  PaymentMode = "PREPAID"  // 先付后画（全款预付）
	PaymentModePostpaid PaymentMode = "POSTPAID" // 先画后付
	PaymentModeStaged   PaymentMode = "STAGED"   // 分阶段付款
)

// PaymentStatus 支付状态枚举
type PaymentStatus string

const (
	PaymentStatusUnpaid   PaymentStatus = "UNPAID"   // 未支付
	PaymentStatusPartial  PaymentStatus = "PARTIAL"  // 部分支付
	PaymentStatusPaid     PaymentStatus = "PAID"     // 已支付
	PaymentStatusRefunded PaymentStatus = "REFUNDED" // 已退款
)

// SlotStatus 排期状态枚举
type SlotStatus string

const (
	SlotStatusAvailable   SlotStatus = "AVAILABLE"   // 可预约
	SlotStatusBooked      SlotStatus = "BOOKED"      // 已约满
	SlotStatusUnavailable SlotStatus = "UNAVAILABLE" // 不可约（画师休息/忙碌）
)

// ==================== 模型定义 ====================

// User 用户表
// 所有写入操作（下单、发消息等）必须通过邮箱验证码登录后才能进行
// UID 为物理主键，彻底替换自增ID
type User struct {
	// 物理主键：十位数字UID（如：2603125678）
	UID int64 `gorm:"primaryKey;autoIncrement:false;comment:全局唯一数字主键" json:"uid"`

	// 手动维护时间戳（移除了gorm.Model）
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删除时间" json:"deleted_at,omitempty"`

	// 基础身份信息
	Role UserRole `gorm:"type:varchar(20);not null;default:'CLIENT';index:idx_user_role;comment:用户角色 CLIENT/ARTIST/ADMIN" json:"role"`

	// 认证信息（使用指针类型，确保不填时为NULL而非空字符串）
	Username     *string `gorm:"type:varchar(50);uniqueIndex;comment:登录用户名" json:"username,omitempty"`
	PasswordHash string  `gorm:"type:varchar(255);comment:密码哈希（bcrypt）" json:"-"` // 永远不返回密码
	Email        *string `gorm:"type:varchar(100);uniqueIndex;comment:邮箱地址" json:"email,omitempty"`
	Phone        *string `gorm:"type:varchar(20);index;comment:手机号" json:"phone,omitempty"`

	// 第三方登录
	QQOpenID *string `gorm:"type:varchar(100);uniqueIndex;comment:QQ登录OpenID" json:"qq_openid,omitempty"`

	// 个人资料
	Nickname    string `gorm:"type:varchar(50);comment:昵称/显示名称" json:"nickname"`
	AvatarURL   string `gorm:"type:varchar(500);comment:头像图片URL" json:"avatar_url,omitempty"`
	Bio         string `gorm:"type:text;comment:个人简介" json:"bio,omitempty"`
	ContactInfo string `gorm:"type:text;comment:联系方式JSON（QQ/微信/邮箱等）" json:"contact_info,omitempty"`

	// 画师专属字段（仅当 role=ARTIST 时有效）
	ArtistVerified bool `gorm:"not null;default:false;index:idx_artist_verified;comment:画师认证状态" json:"artist_verified,omitempty"`
	// DirectoryVisible 是否在平台画师名录/画廊中展示（管理员可控制）
	DirectoryVisible bool   `gorm:"not null;default:true;comment:是否在画师名录中展示" json:"directory_visible"`
	ArtistTags       string `gorm:"type:varchar(255);comment:画师标签（逗号分隔，如：日系,兽装,头像）" json:"artist_tags,omitempty"`
	CommissionOpen   bool   `gorm:"not null;default:true;comment:是否开放约稿" json:"commission_open,omitempty"`
	CommissionRules  string `gorm:"type:text;comment:约稿须知/条款" json:"commission_rules,omitempty"`
	PriceRangeMin    int64  `gorm:"comment:价格区间下限（分）" json:"price_range_min,omitempty"`
	PriceRangeMax    int64  `gorm:"comment:价格区间上限（分）" json:"price_range_max,omitempty"`

	// 账户状态
	IsActive    bool       `gorm:"not null;default:true;comment:账户是否激活" json:"is_active"`
	LastLoginAt *time.Time `gorm:"comment:最后登录时间" json:"last_login_at,omitempty"`

	// 画师入驻申请相关字段
	ArtistStatus      ArtistStatus `gorm:"type:varchar(20);not null;default:'UNAPPLIED';index:idx_artist_status;comment:画师申请状态 UNAPPLIED/PENDING/APPROVED/REJECTED" json:"artist_status"`
	PortfolioURLs     string       `gorm:"type:text;comment:作品集链接JSON数组" json:"portfolio_urls,omitempty"`
	ApplicationReason string       `gorm:"type:text;comment:申请理由/自我介绍" json:"application_reason,omitempty"`
	RejectReason      string       `gorm:"type:varchar(500);comment:拒绝理由（管理员填写）" json:"reject_reason,omitempty"`

	// ==================== SaaS 化画师个人空间字段 ====================
	// Slug：画师专属 URL 标识（如 alice → /@alice）
	Slug string `gorm:"type:varchar(50);uniqueIndex:idx_user_slug;comment:画师空间专属URL标识" json:"slug,omitempty"`
	// PageConfig：画师个人空间的自定义样式配置（JSON）
	PageConfig PageConfigJSON `gorm:"type:json;serializer:json;comment:画师个人空间页面配置JSON" json:"page_config,omitempty"`
}

// HeroSlide 轮播图条目
type HeroSlide struct {
	Image string `json:"image,omitempty"`
	Title string `json:"title,omitempty"`
	Desc  string `json:"desc,omitempty"`
}

// HeroConfig 首页轮播配置
type HeroConfig struct {
	Enabled bool        `json:"enabled"`
	Slides  []HeroSlide `json:"slides,omitempty"`
}

// GalleryWork 作品条目
type GalleryWork struct {
	ID       int    `json:"id"`
	Image    string `json:"image,omitempty"`
	Title    string `json:"title,omitempty"`
	Category string `json:"category,omitempty"`
}

// GalleryConfig 作品展示配置
type GalleryConfig struct {
	Title    string        `json:"title,omitempty"`
	Subtitle string        `json:"subtitle,omitempty"`
	Works    []GalleryWork `json:"works,omitempty"`
}

// PageSiteConfig 站点信息配置（用于 PageConfigJSON）
type PageSiteConfig struct {
	Name       string `json:"name,omitempty"`
	Logo       string `json:"logo,omitempty"`
	Favicon    string `json:"favicon,omitempty"`
	FontFamily string `json:"font_family,omitempty"`
	LogoSize   int    `json:"logo_size,omitempty"`
}

// PageThemeConfig 主题配色配置（用于 PageConfigJSON）
type PageThemeConfig struct {
	PrimaryColor   string `json:"primary_color,omitempty"`
	PrimaryDark    string `json:"primary_dark,omitempty"`
	SecondaryColor string `json:"secondary_color,omitempty"`
	AccentColor    string `json:"accent_color,omitempty"`
	BgLight        string `json:"bg_light,omitempty"`
}

// PageBackgroundConfig 背景配置（用于 PageConfigJSON）
type PageBackgroundConfig struct {
	Enabled       bool    `json:"enabled"`
	Type          string  `json:"type,omitempty"`
	Value         string  `json:"value,omitempty"`
	Color         string  `json:"color,omitempty"`
	Image         string  `json:"image,omitempty"`
	Opacity       float64 `json:"opacity,omitempty"`
	GradientFrom  string  `json:"gradient_from,omitempty"`
	GradientTo    string  `json:"gradient_to,omitempty"`
	GradientAngle int     `json:"gradient_angle,omitempty"`
}

// PageConfigJSON 画师个人空间页面配置
type PageConfigJSON struct {
	// 站点信息
	Site PageSiteConfig `json:"site,omitempty"`

	// 主题配色
	Theme PageThemeConfig `json:"theme,omitempty"`

	// 背景设置
	Background PageBackgroundConfig `json:"background,omitempty"`

	// 首页轮播
	Hero HeroConfig `json:"hero,omitempty"`

	// 作品展示
	Gallery GalleryConfig `json:"gallery,omitempty"`

	// 主题配色（兼容旧字段）
	PrimaryColor    string `json:"primary_color,omitempty"`    // 主题主色
	BackgroundColor string `json:"background_color,omitempty"` // 背景色
	TextColor       string `json:"text_color,omitempty"`       // 文字颜色

	// 背景设置（兼容旧字段）
	BackgroundImage string `json:"background_image,omitempty"` // 背景图片URL
	BackgroundStyle string `json:"background_style,omitempty"` // 背景样式：cover/tile

	// 模块显隐控制
	ShowGallery    bool `json:"show_gallery,omitempty"`     // 是否展示作品集
	ShowCommission bool `json:"show_commission,omitempty"`  // 是否展示约稿入口
	ShowPriceTable bool `json:"show_price_table,omitempty"` // 是否展示价目表
	ShowContact    bool `json:"show_contact,omitempty"`     // 是否展示联系方式

	// 自定义内容
	CustomCSS    string `json:"custom_css,omitempty"`    // 自定义CSS（高级用户）
	CustomHeader string `json:"custom_header,omitempty"` // 页面顶部自定义HTML
	CustomFooter string `json:"custom_footer,omitempty"` // 页面底部自定义HTML

	// 布局设置
	LayoutType  string `json:"layout_type,omitempty"`  // 布局类型：default/grid/masonry
	AvatarStyle string `json:"avatar_style,omitempty"` // 头像样式：circle/square/rounded
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// SiteConfig 站点DIY配置表
// 设计原则：
// 1. 核心配置（站点名称、Logo等固定结构）直接铺开为字段，便于快速查询
// 2. 灵活配置（主题色、首页模块等）使用JSON字段存储，保持扩展性
// 本表采用单例模式（通常只有一条记录，ID=1）
type SiteConfig struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement;comment:配置ID" json:"id"`
	CreatedAt time.Time `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time `gorm:"comment:更新时间" json:"updated_at"`

	// ==================== 核心基础配置（铺开字段）====================

	// 站点基本信息
	SiteName        string `gorm:"type:varchar(100);not null;default:'约稿平台';comment:站点名称" json:"site_name"`
	SiteDescription string `gorm:"type:varchar(500);comment:站点SEO描述" json:"site_description,omitempty"`
	SiteLogoURL     string `gorm:"type:varchar(500);comment:站点Logo URL" json:"site_logo_url,omitempty"`
	SiteFaviconURL  string `gorm:"type:varchar(500);comment:站点Favicon URL" json:"site_favicon_url,omitempty"`

	// 备案及法律信息
	ICPNumber      string `gorm:"type:varchar(100);comment:ICP备案号" json:"icp_number,omitempty"`
	CopyrightText  string `gorm:"type:varchar(255);comment:版权信息文本" json:"copyright_text,omitempty"`
	TermsOfService string `gorm:"type:text;comment:服务条款全文" json:"terms_of_service,omitempty"`
	PrivacyPolicy  string `gorm:"type:text;comment:隐私政策全文" json:"privacy_policy,omitempty"`

	// 历史功能开关，目前认证和订单流程不读取这些字段；保留以兼容已有数据库。
	RegistrationOpen    bool `gorm:"not null;default:true;comment:是否开放注册" json:"registration_open"`
	GuestOrderEnable    bool `gorm:"not null;default:true;comment:是否允许游客下单" json:"guest_order_enable"`
	EmailVerifyRequired bool `gorm:"not null;default:false;comment:注册是否需要邮箱验证" json:"email_verify_required"`

	// ==================== 灵活DIY配置（JSON存储）====================

	// 主题配置JSON
	ThemeConfig ThemeConfigJSON `gorm:"type:json;serializer:json;comment:主题样式配置JSON" json:"theme_config,omitempty"`

	// 首页模块配置JSON
	HomepageConfig HomepageConfigJSON `gorm:"type:json;serializer:json;comment:首页模块配置JSON" json:"homepage_config,omitempty"`

	// 其他扩展配置（预留）
	ExtraConfig map[string]interface{} `gorm:"type:json;serializer:json;comment:额外配置（预留扩展）" json:"extra_config,omitempty"`
}

// TableName 指定表名
func (SiteConfig) TableName() string {
	return "site_configs"
}

// ThemeConfigJSON 主题配置结构
type ThemeConfigJSON struct {
	PrimaryColor    string `json:"primary_color,omitempty"`    // 主色调（如：#1890ff）
	SecondaryColor  string `json:"secondary_color,omitempty"`  // 次色调
	BackgroundColor string `json:"background_color,omitempty"` // 背景色
	TextColor       string `json:"text_color,omitempty"`       // 文字主色
	FontFamily      string `json:"font_family,omitempty"`      // 字体
	BorderRadius    string `json:"border_radius,omitempty"`    // 圆角大小
	CustomCSS       string `json:"custom_css,omitempty"`       // 自定义CSS代码
}

// HomepageConfigJSON 首页模块配置结构
type HomepageConfigJSON struct {
	HeroSection struct {
		Enabled   bool   `json:"enabled"`  // 是否启用Hero区域
		Title     string `json:"title"`    // Hero标题
		Subtitle  string `json:"subtitle"` // Hero副标题
		BgImage   string `json:"bg_image"` // 背景图
		BgVideo   string `json:"bg_video"` // 背景视频
		CTAButton struct {
			Text string `json:"text"` // 按钮文字
			Link string `json:"link"` // 按钮链接
		} `json:"cta_button"`
	} `json:"hero_section,omitempty"`

	FeaturedArtists struct {
		Enabled bool   `json:"enabled"` // 是否展示推荐画师
		Title   string `json:"title"`   // 板块标题
		Limit   int    `json:"limit"`   // 展示数量
	} `json:"featured_artists,omitempty"`

	ShowcaseSection struct {
		Enabled bool   `json:"enabled"` // 是否展示作品墙
		Title   string `json:"title"`   // 板块标题
	} `json:"showcase_section,omitempty"`

	CustomSections []struct {
		Title   string `json:"title"`   // 自定义板块标题
		Content string `json:"content"` // 自定义板块内容（支持HTML）
	} `json:"custom_sections,omitempty"`
}

// CommissionOrder 订单主表
// 记录从需求提交到完成的完整生命周期
type CommissionOrder struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement;comment:订单ID" json:"id"`
	CreatedAt time.Time      `gorm:"index:idx_order_created_at;comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删除时间" json:"deleted_at,omitempty"`

	// 订单标识
	OrderNo string `gorm:"type:varchar(32);uniqueIndex;not null;comment:订单编号（对外显示，如：CO202403110001）" json:"order_no"`

	// 关联关系（外键改为int64类型，关联User.UID）
	ClientID int64 `gorm:"not null;index:idx_order_client;comment:客户UID（外键）" json:"client_id"`
	Client   User  `gorm:"foreignKey:ClientID;references:UID" json:"client,omitempty"`

	ArtistID int64 `gorm:"not null;index:idx_order_artist;comment:画师UID（外键）" json:"artist_id"`
	Artist   User  `gorm:"foreignKey:ArtistID;references:UID" json:"artist,omitempty"`

	// 订单状态（核心字段）
	Status OrderStatus `gorm:"type:varchar(20);not null;default:'SUBMITTED';index:idx_order_status;comment:订单状态" json:"status"`

	// 状态时间记录（便于统计和查询）
	SubmittedAt      *time.Time `gorm:"comment:需求提交时间" json:"submitted_at,omitempty"`
	QuotedAt         *time.Time `gorm:"comment:报价时间" json:"quoted_at,omitempty"`
	ConfirmedAt      *time.Time `gorm:"comment:确认合作时间" json:"confirmed_at,omitempty"`
	StartedAt        *time.Time `gorm:"comment:开始创作时间" json:"started_at,omitempty"`
	DraftDeliveredAt *time.Time `gorm:"comment:草稿交付时间" json:"draft_delivered_at,omitempty"`
	FinalDeliveredAt *time.Time `gorm:"comment:终稿交付时间" json:"final_delivered_at,omitempty"`
	CompletedAt      *time.Time `gorm:"comment:订单完成时间" json:"completed_at,omitempty"`
	CancelledAt      *time.Time `gorm:"comment:订单取消时间" json:"cancelled_at,omitempty"`

	// 订单内容信息
	OrderType   string `gorm:"type:varchar(50);comment:订单类型（如：头像、立绘、兽装）" json:"order_type"`
	Title       string `gorm:"type:varchar(200);not null;comment:订单标题" json:"title"`
	Description string `gorm:"type:text;not null;comment:需求详细描述" json:"description"`
	References  string `gorm:"type:json;comment:参考图URL列表JSON" json:"references,omitempty"` // 客户提供的参考图

	// 价格信息（单位：分，避免浮点精度问题）
	QuotedPrice   int64 `gorm:"comment:画师报价（分）" json:"quoted_price,omitempty"`
	FinalPrice    int64 `gorm:"comment:最终成交价（分）" json:"final_price,omitempty"`
	DepositAmount int64 `gorm:"comment:定金金额（分）" json:"deposit_amount,omitempty"`

	// 支付配置
	PaymentMode   PaymentMode   `gorm:"type:varchar(20);comment:支付模式 PREPAID/POSTPAID/STAGED" json:"payment_mode,omitempty"`
	PaymentStatus PaymentStatus `gorm:"type:varchar(20);default:'UNPAID';index:idx_order_payment;comment:支付状态" json:"payment_status"`
	PaidAmount    int64         `gorm:"default:0;comment:已支付金额（分）" json:"paid_amount"`
	PaidAt        *time.Time    `gorm:"comment:支付完成时间" json:"paid_at,omitempty"`

	// 排期关联（可选）
	ScheduleSlotID *uint64       `gorm:"index;comment:关联的排期ID" json:"schedule_slot_id,omitempty"`
	ScheduleSlot   *ScheduleSlot `gorm:"foreignKey:ScheduleSlotID;references:ID" json:"schedule_slot,omitempty"`

	// 交付物信息
	Deliverables string `gorm:"type:json;comment:交付物清单JSON（文件名、URL、类型）" json:"deliverables,omitempty"`

	// 评价信息（订单完成后）
	ClientRating  int    `gorm:"comment:客户评分（1-5）" json:"client_rating,omitempty"`
	ClientComment string `gorm:"type:text;comment:客户评价内容" json:"client_comment,omitempty"`
	ArtistRating  int    `gorm:"comment:画师评分（1-5）" json:"artist_rating,omitempty"`
	ArtistComment string `gorm:"type:text;comment:画师评价内容" json:"artist_comment,omitempty"`

	// 取消原因（使用int64类型的UID）
	CancelledBy  *int64 `gorm:"comment:取消者用户UID" json:"cancelled_by,omitempty"`
	CancelReason string `gorm:"type:text;comment:取消原因" json:"cancel_reason,omitempty"`

	// 版本控制（乐观锁，防止并发更新）
	Version int `gorm:"not null;default:0;comment:乐观锁版本号" json:"version"`
}

// TableName 指定表名
func (CommissionOrder) TableName() string {
	return "commission_orders"
}

// PaymentRecord 线下到账登记记录。
// 平台不处理真实支付，只记录由画师或管理员确认到账的付款信息。
type PaymentRecord struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement;comment:支付记录ID" json:"id"`
	CreatedAt     time.Time `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt     time.Time `gorm:"comment:更新时间" json:"updated_at"`
	OrderNo       string    `gorm:"type:varchar(32);not null;index:idx_payment_order;uniqueIndex:idx_payment_order_transaction,priority:1;comment:订单编号" json:"order_no"`
	OperatorUID   int64     `gorm:"not null;index:idx_payment_operator;comment:登记人UID" json:"operator_uid"`
	PayAmount     int64     `gorm:"not null;comment:本次支付金额（分）" json:"pay_amount"`
	PaymentMethod string    `gorm:"type:varchar(50);comment:支付方式" json:"payment_method,omitempty"`
	TransactionID string    `gorm:"type:varchar(100);index:idx_payment_transaction;comment:支付流水号" json:"transaction_id,omitempty"`
	// TransactionKey 仅在请求提供流水号时写入。使用可空字段让没有流水号的多笔付款仍可共存，
	// 同一订单的同一流水号则由数据库唯一索引兜底，避免并发请求重复入账。
	TransactionKey *string `gorm:"type:varchar(100);uniqueIndex:idx_payment_order_transaction,priority:2;comment:订单内幂等流水号" json:"-"`
}

// TableName 指定表名
func (PaymentRecord) TableName() string {
	return "payment_records"
}

// ScheduleSlot 排期表
// 用于画师管理可预约时间段，支持高效的区间查询和容量防超卖
//
// 【当前状态】：当前无 handler 消费本模型，保留用于未来容量功能（防超卖）。
// 仅数据库迁移（database.go）、种子数据与过期清理定时任务（cron.go）引用。
//
// 【防超卖设计】：
// 1. 使用 (artist_id, slot_date) 唯一索引，确保同一天不会重复创建排期记录
// 2. 使用 version 乐观锁或数据库行锁更新 booked_count
// 3. 创建订单时检查：booked_count < total_capacity 才允许预约
//
// 【区间查询优化】：
// 1. 复合索引 idx_artist_date (artist_id, slot_date) 支持画师+日期范围查询
// 2. 索引 idx_date_status (slot_date, status) 支持按日期和状态筛选
type ScheduleSlot struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement;comment:排期ID" json:"id"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删除时间" json:"deleted_at,omitempty"`

	// 关联画师（核心索引字段）
	ArtistID int64 `gorm:"not null;index:idx_slot_artist_date,unique,priority:1;index:idx_slot_artist;comment:画师UID（外键）" json:"artist_id"`
	Artist   User  `gorm:"foreignKey:ArtistID;references:UID" json:"artist,omitempty"`

	// 日期信息（核心索引字段）
	// 注意：一个画师一天只有一条记录，支持按天粒度预约
	SlotDate time.Time `gorm:"type:date;not null;index:idx_slot_artist_date,unique,priority:2;index:idx_slot_date;index:idx_slot_date_status,priority:1;comment:排期日期（年月日）" json:"slot_date"`

	// 可选：当天具体时间段（如画师希望细分上午/下午/晚上）
	// 如果为 null 表示全天可用
	StartTime *time.Time `gorm:"type:time;comment:当天开始时间" json:"start_time,omitempty"`
	EndTime   *time.Time `gorm:"type:time;comment:当天结束时间" json:"end_time,omitempty"`

	// 容量控制（防超卖核心字段）
	TotalCapacity int `gorm:"not null;default:1;comment:该时段最大接单数" json:"total_capacity"`
	BookedCount   int `gorm:"not null;default:0;comment:已预约订单数" json:"booked_count"`

	// 状态
	Status SlotStatus `gorm:"type:varchar(20);not null;default:'AVAILABLE';index:idx_slot_date_status,priority:2;index:idx_slot_status;comment:排期状态" json:"status"`

	// 备注（画师可填写不约原因或特殊说明）
	Note string `gorm:"type:varchar(500);comment:备注说明" json:"note,omitempty"`

	// 乐观锁版本号（用于并发更新 booked_count）
	Version int `gorm:"not null;default:0;comment:乐观锁版本号" json:"version"`
}

// TableName 指定表名
func (ScheduleSlot) TableName() string {
	return "schedule_slots"
}

// IsFull 检查该时段是否已满
func (s *ScheduleSlot) IsFull() bool {
	return s.BookedCount >= s.TotalCapacity
}

// HasAvailable 检查是否还有可预约容量
func (s *ScheduleSlot) HasAvailable() bool {
	return s.Status == SlotStatusAvailable && s.BookedCount < s.TotalCapacity
}

// AvailableCount 返回剩余可预约数
func (s *ScheduleSlot) AvailableCount() int {
	if s.Status != SlotStatusAvailable {
		return 0
	}
	avail := s.TotalCapacity - s.BookedCount
	if avail < 0 {
		return 0
	}
	return avail
}

// ==================== Chat 聊天相关模型 ====================

// MessageType 消息类型枚举
type MessageType string

const (
	MessageTypeText MessageType = "TEXT" // 文本消息
	MessageTypeFile MessageType = "FILE" // 文件/图片消息
)

// ChatThread 聊天会话线程表
// 一个订单对应一个聊天线程，线程包含双方的所有消息
type ChatThread struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement;comment:线程ID" json:"id"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:最后更新时间（有新消息时更新）" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删除时间" json:"deleted_at,omitempty"`

	// 关联订单（一个订单对应一个聊天线程，私信时可为0）
	OrderID uint64 `gorm:"default:0;index:idx_thread_order;comment:关联订单ID" json:"order_id"`
	// 注意：移除了 GORM 外键约束，因为 order_id=0 的私信线程无法关联订单，避免 AutoMigrate 冲突
	Order CommissionOrder `gorm:"-" json:"order,omitempty"`

	// 参与双方（改为int64类型，对应User.UID）
	ClientID int64 `gorm:"not null;uniqueIndex:idx_thread_participants;comment:客户UID" json:"client_id"`
	ArtistID int64 `gorm:"not null;uniqueIndex:idx_thread_participants;comment:画师UID" json:"artist_id"`

	// 最后一条消息预览（冗余字段，避免频繁关联查询）
	LastMessageID      *uint64    `gorm:"comment:最后一条消息ID" json:"last_message_id,omitempty"`
	LastMessageTime    *time.Time `gorm:"comment:最后一条消息时间" json:"last_message_time,omitempty"`
	LastMessagePreview string     `gorm:"type:varchar(200);comment:最后一条消息预览（截取前200字符）" json:"last_message_preview,omitempty"`

	// 未读消息计数（冗余字段，便于快速查询）
	ClientUnreadCount int `gorm:"not null;default:0;comment:客户未读消息数" json:"client_unread_count"`
	ArtistUnreadCount int `gorm:"not null;default:0;comment:画师未读消息数" json:"artist_unread_count"`

	// 聊天记录清除时间（各自独立，互不影响）
	ClientClearedAt *time.Time `gorm:"comment:客户清除记录时间" json:"client_cleared_at,omitempty"`
	ArtistClearedAt *time.Time `gorm:"comment:画师清除记录时间" json:"artist_cleared_at,omitempty"`
}

// TableName 指定表名
func (ChatThread) TableName() string {
	return "chat_threads"
}

// ChatMessage 聊天消息表
type ChatMessage struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement;comment:消息ID" json:"id"`
	CreatedAt time.Time      `gorm:"index:idx_msg_time;comment:发送时间" json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删除时间" json:"deleted_at,omitempty"`

	// 关联线程
	ThreadID uint64     `gorm:"not null;index:idx_msg_thread;comment:所属线程ID" json:"thread_id"`
	Thread   ChatThread `gorm:"foreignKey:ThreadID;references:ID" json:"thread,omitempty"`

	// 发送者（改为int64类型，关联User.UID）
	SenderID int64 `gorm:"not null;index:idx_msg_sender;comment:发送者UID" json:"sender_id"`
	Sender   User  `gorm:"foreignKey:SenderID;references:UID" json:"sender,omitempty"`

	// 消息内容
	MessageType MessageType `gorm:"type:varchar(20);not null;default:'TEXT';comment:消息类型 TEXT/FILE" json:"message_type"`
	Content     string      `gorm:"type:text;not null;comment:消息内容（文本或文件URL）" json:"content"`

	// 文件消息专用字段
	FileName *string `gorm:"type:varchar(255);comment:文件名（FILE类型时有效）" json:"file_name,omitempty"`
	FileSize *int64  `gorm:"comment:文件大小字节（FILE类型时有效）" json:"file_size,omitempty"`

	// 阅读状态
	IsRead bool       `gorm:"not null;default:false;comment:是否已读" json:"is_read"`
	ReadAt *time.Time `gorm:"comment:阅读时间" json:"read_at,omitempty"`
}

// TableName 指定表名
func (ChatMessage) TableName() string {
	return "chat_messages"
}

// ==================== 黑名单模型 ====================

// BlacklistType 黑名单类型枚举
type BlacklistType string

const (
	BlacklistTypeEmail BlacklistType = "EMAIL" // 邮箱黑名单
	BlacklistTypeQQ    BlacklistType = "QQ"    // QQ号黑名单
)

// Blacklist 黑名单表
// 用于风控拦截恶意用户
type Blacklist struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement;comment:黑名单ID" json:"id"`
	CreatedAt time.Time `gorm:"comment:创建时间" json:"created_at"`

	// 黑名单类型和值
	Type  BlacklistType `gorm:"type:varchar(20);not null;index:idx_blacklist_type;comment:黑名单类型 EMAIL/QQ" json:"type"`
	Value string        `gorm:"type:varchar(100);not null;uniqueIndex:idx_blacklist_value;comment:具体的值（邮箱或QQ号）" json:"value"`

	// 拉黑原因
	Reason string `gorm:"type:varchar(500);comment:拉黑原因" json:"reason,omitempty"`

	// 操作人（管理员UID）
	OperatorID int64 `gorm:"comment:操作人UID" json:"operator_id,omitempty"`
}

// TableName 指定表名
func (Blacklist) TableName() string {
	return "blacklists"
}

// ==================== 上传文件登记模型 ====================

// 上传文件用途
const (
	// UploadPurposeGeneric 通用上传（作品墙、参考图等），公开 URL 可直接访问
	UploadPurposeGeneric = "generic"
	// UploadPurposeChat 聊天附件，绑定线程后需经 /api/v1/chat/files/:id 鉴权下载
	UploadPurposeChat = "chat"
)

// UploadedFile 上传文件登记表
// 记录每次通用上传的归属与用途，用于配额追溯与聊天附件访问控制
type UploadedFile struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement;comment:文件记录ID" json:"id"`
	CreatedAt time.Time `gorm:"comment:上传时间" json:"created_at"`

	// 存储信息
	StorageName string `gorm:"type:varchar(255);not null;uniqueIndex;comment:磁盘存储文件名（uploads/files 下）" json:"storage_name"`
	URL         string `gorm:"type:varchar(500);not null;comment:公开访问 URL" json:"url"`

	// 归属与用途
	OwnerUID int64   `gorm:"not null;index:idx_uploaded_file_owner;comment:上传者UID" json:"owner_uid"`
	Purpose  string  `gorm:"type:varchar(20);not null;default:'generic';index:idx_uploaded_file_purpose;comment:用途 generic/chat" json:"purpose"`
	ThreadID *uint64 `gorm:"index;comment:绑定的聊天线程ID（purpose=chat 时有效）" json:"thread_id,omitempty"`

	// 文件属性
	Size        int64  `gorm:"not null;comment:文件大小（字节）" json:"size"`
	ContentType string `gorm:"type:varchar(100);comment:文件MIME类型" json:"content_type,omitempty"`
}

// TableName 指定表名
func (UploadedFile) TableName() string {
	return "uploaded_files"
}

// ==================== 交付物模型 ====================

// DeliverableStage 交付物阶段枚举
type DeliverableStage string

const (
	DeliverableStageDraft DeliverableStage = "DRAFT" // 草稿/草图
	DeliverableStageColor DeliverableStage = "COLOR" // 线稿/上色
	DeliverableStageFinal DeliverableStage = "FINAL" // 成图/终稿
)

// DeliverableStatus 交付物状态枚举
type DeliverableStatus string

const (
	DeliverableStatusPending  DeliverableStatus = "PENDING_CONFIRM" // 待确认
	DeliverableStatusAccepted DeliverableStatus = "ACCEPTED"        // 已通过/确认接收
	DeliverableStatusRejected DeliverableStatus = "REJECTED"        // 需修改/已驳回
)

// Deliverable 交付物表
// 画师上传的作品，支持水印保护机制
type Deliverable struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement;comment:交付物ID" json:"id"`
	CreatedAt time.Time `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time `gorm:"comment:更新时间" json:"updated_at"`

	// 关联信息
	OrderID   string `gorm:"type:varchar(50);not null;index:idx_deliverable_order;comment:关联订单号" json:"order_id"`
	ArtistUID int64  `gorm:"not null;index:idx_deliverable_artist;comment:上传的画师UID" json:"artist_uid"`

	// 交付物信息
	Stage DeliverableStage `gorm:"type:varchar(20);not null;comment:阶段 DRAFT/COLOR/FINAL" json:"stage"`

	// 图片存储路径
	OriginalURL  string `gorm:"type:varchar(500);not null;comment:原图/高清图存储路径" json:"original_url,omitempty"`
	WatermarkURL string `gorm:"type:varchar(500);not null;comment:带水印/压缩图存储路径" json:"watermark_url"`

	// 状态
	Status DeliverableStatus `gorm:"type:varchar(20);not null;default:'PENDING_CONFIRM';comment:状态 PENDING_CONFIRM/ACCEPTED/REJECTED" json:"status"`
}

// TableName 指定表名
func (Deliverable) TableName() string {
	return "deliverables"
}

// ==================== 通知模型 ====================

// NotificationType 通知类型枚举
type NotificationType string

const (
	NotificationTypeOrder    NotificationType = "ORDER_UPDATE" // 订单变更
	NotificationTypeSystem   NotificationType = "SYSTEM"       // 系统通知
	NotificationTypeDelivery NotificationType = "DELIVERY"     // 交付提醒
)

// Notification 通知表
// 站内信与红点通知系统
type Notification struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement;comment:通知ID" json:"id"`
	CreatedAt time.Time `gorm:"comment:创建时间" json:"created_at"`

	// 接收者
	UserUID int64 `gorm:"not null;index:idx_notification_user;comment:接收者UID" json:"user_uid"`

	// 通知内容
	Type    NotificationType `gorm:"type:varchar(20);not null;index:idx_notification_type;comment:通知类型 ORDER_UPDATE/SYSTEM/DELIVERY" json:"type"`
	Title   string           `gorm:"type:varchar(200);not null;comment:通知标题" json:"title"`
	Content string           `gorm:"type:text;comment:通知内容" json:"content"`

	// 状态
	IsRead bool `gorm:"not null;default:false;index:idx_notification_read;comment:是否已读" json:"is_read"`

	// 关联信息（用于跳转）
	RelatedID string `gorm:"type:varchar(100);comment:关联ID（订单号/交付物ID等）" json:"related_id,omitempty"`
}

// TableName 指定表名
func (Notification) TableName() string {
	return "notifications"
}
