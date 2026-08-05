// Package testutil 提供测试基础设施
package testutil

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	jwtLib "github.com/golang-jwt/jwt/v5"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/crizybrick/commission-platform/internal/models"
)

// SetupTestDB 创建内存 SQLite 数据库用于测试
// 每个测试使用独立的数据库实例，避免并发冲突
func SetupTestDB(t *testing.T) *gorm.DB {
	// 使用随机数创建唯一的数据库文件名
	dbName := fmt.Sprintf("file:test_%d_%d?mode=memory&cache=private", time.Now().UnixNano(), time.Now().Unix())

	db, err := gorm.Open(sqlite.Open(dbName), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	// 使用 AutoMigrate 自动创建表
	// 注意：需要禁用外键约束以避免复杂的外键关系问题
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to access test database connection: %v", err)
	}
	// SQLite 的内存数据库按连接隔离。测试中存在异步通知写入，固定为单连接，
	// 避免连接池切换后访问到未迁移的空数据库。
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	if _, err := sqlDB.Exec("PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatalf("failed to configure test database: %v", err)
	}

	// 自动迁移模型
	if err := db.AutoMigrate(
		&models.User{},
		&models.SiteConfig{},
		&models.CommissionOrder{},
		&models.PaymentRecord{},
		&models.ScheduleSlot{},
		&models.Blacklist{},
		&models.Deliverable{},
		&models.Notification{},
		&models.ChatThread{},
		&models.ChatMessage{},
		&models.UploadedFile{},
		// 与 database.Migrate 保持一致：TodoList / 日历 / 可预约日期 / 画师空间
		&models.ArtistWorkloadConfig{},
		&models.ArtStyle{},
		&models.DailyNote{},
		&models.CalendarEvent{},
		&models.AvailableDate{},
		&models.ArtistWork{},
		&models.ArtistAbout{},
		&models.ArtistContact{},
		&models.Moment{},
		&models.PageConfig{},
		// 平台主题预设
		&models.ThemePreset{},
		// 平台精选作品
		&models.PlatformWork{},
	); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	return db
}

// testJWTSecret 测试用的 JWT 密钥（必须与中间件使用的密钥一致）
var testJWTSecret = []byte("commission-platform-access-secret-key-2024")

// GenerateTestToken 生成测试用的 JWT Token
// 使用 internal/pkg/jwt 包中的函数确保一致性
func GenerateTestToken(uid int64, role models.UserRole) string {
	// 需要导入 internal/pkg/jwt 包
	// 由于循环导入问题，这里直接复制实现
	return generateTestTokenInternal(uid, role)
}

// 为了避免循环导入，直接在这里实现
func generateTestTokenInternal(uid int64, role models.UserRole) string {
	now := time.Now()

	claims := jwtLib.MapClaims{
		"user_id": uid,
		"role":    string(role),
		"type":    "access",
		"exp":     now.Add(2 * time.Hour).Unix(),
		"iat":     now.Unix(),
		"iss":     "commission-platform",
	}

	token := jwtLib.NewWithClaims(jwtLib.SigningMethodHS256, claims)
	// 使用与 DefaultConfig 相同的 secret
	secret := []byte("commission-platform-access-secret-key-2024")
	tokenString, _ := token.SignedString(secret)
	return tokenString
}

// CreateTestUser 在数据库中创建测试用户
func CreateTestUser(db *gorm.DB, uid int64, role models.UserRole, email string) (*models.User, error) {
	user := &models.User{
		UID:          uid,
		Role:         role,
		Email:        &email,
		Nickname:     "TestUser",
		Slug:         fmt.Sprintf("%d", uid), // 默认 slug = UID 数字字符串，唯一避免索引冲突
		IsActive:     true,
		ArtistStatus: models.ArtistStatusUnapplied,
	}
	if role == models.UserRoleArtist {
		user.ArtistVerified = true
		user.CommissionOpen = true
		user.ArtistStatus = models.ArtistStatusApproved
	}

	if err := db.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

// CreateTestBlacklist 在数据库中创建黑名单记录
func CreateTestBlacklist(db *gorm.DB, blacklistType models.BlacklistType, value string) error {
	blacklist := &models.Blacklist{
		Type:   blacklistType,
		Value:  value,
		Reason: "Test blacklist",
	}
	return db.Create(blacklist).Error
}

// MakeRequest 发送 HTTP 测试请求
func MakeRequest(router http.Handler, method, path string, body string, token string) *httptest.ResponseRecorder {
	var reqBody *strings.Reader
	if body != "" {
		reqBody = strings.NewReader(body)
	} else {
		reqBody = strings.NewReader("")
	}

	req, _ := http.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}
