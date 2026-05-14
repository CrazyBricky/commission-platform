package database

import (
	"fmt"
	"log"

	"github.com/crizybrick/commission-platform/internal/config"
	"github.com/crizybrick/commission-platform/internal/model"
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

	// 自动迁移模型
	// 注意：生产环境建议使用更严格的迁移策略，如使用gormigrate或手动管理
	err := db.AutoMigrate(
		&models.User{},
		&models.SiteConfig{},
		&models.CommissionOrder{},
		&models.ScheduleSlot{},
		&models.ChatThread{},
		&models.ChatMessage{},
		&models.Blacklist{},
		// TodoList 新表
		&model.ArtistWorkloadConfig{},
		&model.ArtStyle{},
		&model.DailyNote{},
		&model.CalendarEvent{},
		// 可预约日期
		&model.AvailableDate{},
		// 画師空间：作品、关于、联系、动态
		&model.ArtistWork{},
		&model.ArtistAbout{},
		&model.ArtistContact{},
		&model.Moment{},
	)
	if err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	// 创建默认站点配置（如果不存在）
	if err := initDefaultSiteConfig(db); err != nil {
		return fmt.Errorf("初始化默认站点配置失败: %w", err)
	}

	log.Println("✅ 数据库迁移完成！")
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
		GuestOrderEnable:    true,
		EmailVerifyRequired: false,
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
