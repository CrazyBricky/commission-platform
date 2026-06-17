package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/crizybrick/commission-platform/internal/config"
	"github.com/crizybrick/commission-platform/internal/database"
	"github.com/crizybrick/commission-platform/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func main() {
	// 1. 加载配置
	config.Init()
	cfg := config.LoadConfig()

	// 2. 连接数据库
	db, err := database.InitMySQL(&cfg.DB)
	if err != nil {
		fmt.Printf("❌ 数据库连接失败: %v\n", err)
		return
	}
	defer database.Close()

	// 3. 定义账号信息
	now := time.Now()
	datePrefix := now.Format("060102")

	accounts := []struct {
		email    string
		nickname string
		password string
		role     models.UserRole
		status   models.ArtistStatus
	}{
		{
			email:    "admin@openblog.test",
			nickname: "管理员",
			password: "admin123",
			role:     models.UserRoleAdmin,
			status:   models.ArtistStatusUnapplied,
		},
		{
			email:    "client@openblog.test",
			nickname: "测试用户",
			password: "client123",
			role:     models.UserRoleClient,
			status:   models.ArtistStatusUnapplied,
		},
	}

	for _, acc := range accounts {
		// 检查是否已存在
		var existing models.User
		if err := db.Where("email = ?", acc.email).First(&existing).Error; err == nil {
			fmt.Printf("⚠️ 账号 %s 已存在 (UID: %d)，跳过\n", acc.email, existing.UID)
			continue
		}

		// 生成 UID
		uid := generateUID(db, datePrefix)

		// 生成密码哈希
		hash, err := bcrypt.GenerateFromPassword([]byte(acc.password), bcrypt.DefaultCost)
		if err != nil {
			fmt.Printf("❌ %s 密码加密失败: %v\n", acc.email, err)
			continue
		}

		// 插入用户
		slug := fmt.Sprintf("user_%d", uid)
		user := models.User{
			UID:          uid,
			Role:         acc.role,
			Email:        &acc.email,
			PasswordHash: string(hash),
			Nickname:     acc.nickname,
			ArtistStatus: acc.status,
			IsActive:     true,
			Slug:         slug,
		}

		if err := db.Create(&user).Error; err != nil {
			fmt.Printf("❌ %s 插入失败: %v\n", acc.email, err)
			continue
		}

		fmt.Printf("✅ 已创建 %s | UID: %d | 角色: %s | 密码: %s\n", acc.email, uid, acc.role, acc.password)
	}

	fmt.Println("\n🎉 Seed 完成！")
}

// generateUID 生成唯一的 10 位数字 UID (YYMMDD + 4位随机数)
func generateUID(db *gorm.DB, datePrefix string) int64 {
	for {
		randomSuffix := rand.Intn(9000) + 1000
		uidStr := fmt.Sprintf("%s%d", datePrefix, randomSuffix)
		var uid int64
		fmt.Sscanf(uidStr, "%d", &uid)

		var count int64
		db.Model(&models.User{}).Where("uid = ?", uid).Count(&count)
		if count == 0 {
			return uid
		}
	}
}
