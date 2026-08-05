package database

import (
	"fmt"
	"log"
	"time"

	"github.com/crizybrick/commission-platform/internal/config"
	"github.com/crizybrick/commission-platform/internal/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库连接实例
var DB *gorm.DB

// InitMySQL 初始化MySQL数据库连接
func InitMySQL(cfg *config.DBConfig) (*gorm.DB, error) {
	// 打开数据库连接
	db, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 开发环境打印SQL日志
	})
	if err != nil {
		return nil, fmt.Errorf("连接MySQL失败: %w", err)
	}

	// 获取底层SQL DB对象，配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取底层DB失败: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(10)  // 最大空闲连接数
	sqlDB.SetMaxOpenConns(100) // 最大打开连接数

	DB = db
	log.Println("✅ MySQL 数据库连接成功！")
	return db, nil
}

// Migrate 执行数据库迁移（自动创建/更新表结构）
func Migrate(db *gorm.DB) error {
	log.Println("🔄 开始执行数据库迁移...")

	// 预迁移：若 users 表已存在但缺少 slug 列，先加列并回填，
	// 避免 AutoMigrate 创建 slug 唯一索引时因存量重复空值失败
	if db.Migrator().HasTable(&models.User{}) && !db.Migrator().HasColumn(&models.User{}, "slug") {
		if err := db.Exec("ALTER TABLE users ADD COLUMN slug varchar(50) NULL").Error; err != nil {
			return fmt.Errorf("添加 users.slug 列失败: %w", err)
		}
		if err := backfillUserSlug(db); err != nil {
			return err
		}
	}

	// 自动迁移模型
	// 注意：生产环境建议使用更严格的迁移策略，如使用gormigrate或手动管理
	err := db.AutoMigrate(
		&models.User{},
		&models.SiteConfig{},
		&models.CommissionOrder{},
		&models.PaymentRecord{},
		&models.ScheduleSlot{},
		&models.ChatThread{},
		&models.ChatMessage{},
		&models.Blacklist{},
		&models.Deliverable{},
		&models.Notification{},
		&models.UploadedFile{},
		// TodoList 新表
		&models.ArtistWorkloadConfig{},
		&models.ArtStyle{},
		&models.DailyNote{},
		&models.CalendarEvent{},
		// 可预约日期
		&models.AvailableDate{},
		// 画師空间：作品、关于、联系、动态
		&models.ArtistWork{},
		&models.ArtistAbout{},
		&models.ArtistContact{},
		&models.Moment{},
		// 页面DIY配置
		&models.PageConfig{},
		// 平台主题预设
		&models.ThemePreset{},
		// 平台精选作品
		&models.PlatformWork{},
	)
	if err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	// 幂等回填老数据的 slug（默认 = UID 数字字符串）
	if err := backfillUserSlug(db); err != nil {
		return err
	}

	// 创建默认站点配置（如果不存在）
	if err := initDefaultSiteConfig(db); err != nil {
		return fmt.Errorf("初始化默认站点配置失败: %w", err)
	}

	// 初始化平台主题预设（表为空时）
	if err := SeedThemePresets(db); err != nil {
		return fmt.Errorf("初始化主题预设失败: %w", err)
	}

	log.Println("✅ 数据库迁移完成！")
	return nil
}

// backfillUserSlug 幂等回填 users.slug：slug = UID 数字字符串
// CAST(uid AS CHAR) 在 MySQL 与 SQLite 中均可将整数转为字符串（SQLite 按类型亲和性处理）
func backfillUserSlug(db *gorm.DB) error {
	if err := db.Exec("UPDATE users SET slug = CAST(uid AS CHAR) WHERE slug IS NULL OR slug = ''").Error; err != nil {
		return fmt.Errorf("回填用户 slug 失败: %w", err)
	}
	return nil
}

// initDefaultSiteConfig 初始化默认站点配置
func initDefaultSiteConfig(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.SiteConfig{}).Count(&count).Error; err != nil {
		return err
	}

	// 如果已存在配置，跳过
	if count > 0 {
		return nil
	}

	// 创建默认配置
	defaultConfig := &models.SiteConfig{
		SiteName:            "约稿平台",
		SiteDescription:     "一个连接画师与客户的约稿平台",
		RegistrationOpen:    true,
		GuestOrderEnable:    false,
		EmailVerifyRequired: true,
	}

	// 设置默认主题
	defaultConfig.ThemeConfig = models.ThemeConfigJSON{
		PrimaryColor:   "#1890ff",
		SecondaryColor: "#52c41a",
		TextColor:      "#333333",
		BorderRadius:   "4px",
	}

	// 设置默认首页配置
	defaultConfig.HomepageConfig.HeroSection.Enabled = true
	defaultConfig.HomepageConfig.HeroSection.Title = "找到心仪的画师"
	defaultConfig.HomepageConfig.HeroSection.Subtitle = "专业、高效、安全的约稿体验"
	defaultConfig.HomepageConfig.FeaturedArtists.Enabled = true
	defaultConfig.HomepageConfig.FeaturedArtists.Title = "推荐画师"
	defaultConfig.HomepageConfig.FeaturedArtists.Limit = 6

	if err := db.Create(defaultConfig).Error; err != nil {
		return err
	}

	log.Println("✅ 已创建默认站点配置")
	return nil
}

// SeedThemePresets 初始化平台主题预设（仅在表为空时写入，幂等）
func SeedThemePresets(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.ThemePreset{}).Count(&count).Error; err != nil {
		return err
	}

	// 如果已存在预设，跳过
	if count > 0 {
		return nil
	}

	// 字段顺序：主色 / 主色深色 / 次色调 / 强调色 / 浅色背景
	presets := []models.ThemePreset{
		{Name: "森林绿", PrimaryColor: "#4A6B4A", PrimaryDark: "#3A563A", SecondaryColor: "#6B8E6B", AccentColor: "#8FAE8F", BgLight: "#F4F7F4", IsActive: true, SortOrder: 1},
		{Name: "海洋蓝", PrimaryColor: "#2563EB", PrimaryDark: "#1D4ED8", SecondaryColor: "#3B82F6", AccentColor: "#60A5FA", BgLight: "#EFF6FF", IsActive: true, SortOrder: 2},
		{Name: "樱花粉", PrimaryColor: "#DB2777", PrimaryDark: "#BE185D", SecondaryColor: "#EC4899", AccentColor: "#F472B6", BgLight: "#FDF2F8", IsActive: true, SortOrder: 3},
		{Name: "紫罗兰", PrimaryColor: "#7C3AED", PrimaryDark: "#6D28D9", SecondaryColor: "#8B5CF6", AccentColor: "#A78BFA", BgLight: "#F5F3FF", IsActive: true, SortOrder: 4},
		{Name: "薄荷青", PrimaryColor: "#0D9488", PrimaryDark: "#0F766E", SecondaryColor: "#14B8A6", AccentColor: "#2DD4BF", BgLight: "#F0FDFA", IsActive: true, SortOrder: 5},
		{Name: "日落橙", PrimaryColor: "#EA580C", PrimaryDark: "#C2410C", SecondaryColor: "#F97316", AccentColor: "#FB923C", BgLight: "#FFF7ED", IsActive: true, SortOrder: 6},
	}

	if err := db.Create(&presets).Error; err != nil {
		return err
	}

	log.Println("✅ 已初始化平台主题预设")
	return nil
}

// SeedDevelopmentData 为全新本地环境准备一个可接单画师，生产环境不会调用。
func SeedDevelopmentData(db *gorm.DB) error {
	const artistUID int64 = 2601010001
	artistEmail := "artist@openblog.local"
	artist := &models.User{
		UID:             artistUID,
		Slug:            fmt.Sprintf("%d", artistUID),
		Role:            models.UserRoleArtist,
		Email:           &artistEmail,
		Nickname:        "OpenBlog 示范画师",
		Bio:             "角色设计、头像与插画委托",
		ArtistVerified:  true,
		ArtistTags:      "头像,角色设计,插画",
		CommissionOpen:  true,
		PriceRangeMin:   20000,
		PriceRangeMax:   120000,
		IsActive:        true,
		ArtistStatus:    models.ArtistStatusApproved,
		CommissionRules: "请在需求中说明用途、尺寸和期望交付时间。",
	}
	result := db.Where("uid = ?", artistUID).FirstOrCreate(artist)
	if result.Error != nil {
		return fmt.Errorf("创建开发画师失败: %w", result.Error)
	}
	if result.RowsAffected > 0 {
		log.Printf("已创建开发画师: %s (UID %d)", artist.Nickname, artist.UID)
	}

	// 补充演示用作品墙与当月排期（幂等，不覆盖画师自己的修改）
	if err := seedArtistDemoData(db, artistUID); err != nil {
		return err
	}
	return nil
}

// seedArtistDemoData 为示范画师补充作品墙与当月排期，便于联调演示
func seedArtistDemoData(db *gorm.DB, artistUID int64) error {
	// 仅在作品墙为空时写入，避免覆盖画师自己上传的内容
	if err := db.Model(&models.User{}).
		Where("uid = ? AND (portfolio_urls IS NULL OR portfolio_urls = '')", artistUID).
		Update("portfolio_urls", `["/uploads/files/demo_work_1.png","/uploads/files/demo_work_2.png","/uploads/files/demo_work_3.png"]`).Error; err != nil {
		return fmt.Errorf("初始化示范画师作品墙失败: %w", err)
	}

	// FirstOrCreate 保证幂等：已存在的日期不覆盖画师自己的调整
	firstOfMonth := time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.Local)
	demoSlots := []struct {
		offset int
		status models.SlotStatus
		note   string
	}{
		{2, models.SlotStatusAvailable, "可约头像/半身"},
		{5, models.SlotStatusAvailable, ""},
		{9, models.SlotStatusBooked, "当天已约满"},
		{14, models.SlotStatusUnavailable, "外出取材，暂停接单"},
		{20, models.SlotStatusAvailable, "仅接加急单"},
	}
	for _, demo := range demoSlots {
		slot := &models.ScheduleSlot{
			ArtistID:      artistUID,
			SlotDate:      firstOfMonth.AddDate(0, 0, demo.offset),
			Status:        demo.status,
			Note:          demo.note,
			TotalCapacity: 1,
		}
		if err := db.Where("artist_id = ? AND slot_date = ?", slot.ArtistID, slot.SlotDate).
			FirstOrCreate(slot).Error; err != nil {
			return fmt.Errorf("初始化示范排期失败: %w", err)
		}
	}
	return nil
}

// Close 关闭数据库连接
func Close() error {
	if DB == nil {
		return nil
	}
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
