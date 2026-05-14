package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Init 初始化配置，加载 .env 文件
// 在 main.go 中首先调用此函数
func Init() {
	// 尝试从多个位置加载 .env 文件
	// 1. 首先尝试当前工作目录（保持向后兼容）
	// 2. 然后尝试程序所在目录的 .env 文件
	// 3. 最后尝试 apps/backend/.env（主仓结构）
	loaded := false
	
	// 尝试加载当前目录的 .env
	if err := godotenv.Load(); err == nil {
		fmt.Println("[INFO] Loaded configuration from .env file")
		loaded = true
	}
	
	// 如果没加载成功，尝试从主仓根目录的 apps/backend/.env 加载
	if !loaded {
		if err := godotenv.Load("apps/backend/.env"); err == nil {
			fmt.Println("[INFO] Loaded configuration from apps/backend/.env")
			loaded = true
		}
	}
	
	if !loaded {
		// 生产环境通常使用真实环境变量，.env 文件不存在不是错误
		fmt.Println("[INFO] .env file not found, using system environment variables")
	}
}

// DBConfig 数据库配置
type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	Charset  string
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

// EmailConfig 邮件服务器配置
type EmailConfig struct {
	SMTPHost     string // SMTP 服务器地址，如：smtp.qq.com
	SMTPPort     int    // SMTP 端口，如：587
	SMTPUser     string // 发件人邮箱
	SMTPPassword string // 邮箱授权码
	FromName     string // 发件人显示名称
	FromEmail    string // 发件人邮箱地址
	EnableTLS    bool   // 是否启用 TLS
}

// JWTConfig JWT 配置
type JWTConfig struct {
	AccessSecret  string // Access Token 密钥
	RefreshSecret string // Refresh Token 密钥
}

// QQConfig QQ互联配置
type QQConfig struct {
	AppID       string // QQ应用ID
	AppKey      string // QQ应用密钥
	RedirectURI string // QQ登录回调地址
}

// Config 全局配置
type Config struct {
	DB    DBConfig
	Redis RedisConfig
	Email EmailConfig
	JWT   JWTConfig
	QQ    QQConfig
	Port  string
}

// LoadConfig 加载配置（从环境变量）
// 生产环境必须设置所有必需的环境变量
func LoadConfig() *Config {
	return &Config{
		DB: DBConfig{
			Host:     getEnv("DB_HOST", "127.0.0.1"),
			Port:     getEnv("DB_PORT", "3306"),
			User:     getEnv("DB_USER", "root"),
			Password: getEnvRequired("DB_PASSWORD"),
			DBName:   getEnv("DB_NAME", "commission_platform"),
			Charset:  getEnv("DB_CHARSET", "utf8mb4"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "127.0.0.1"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvAsInt("REDIS_DB", 0),
		},
		Email: EmailConfig{
			SMTPHost:     getEnv("SMTP_HOST", "smtp.qq.com"),
			SMTPPort:     getEnvAsInt("SMTP_PORT", 587),
			SMTPUser:     getEnv("SMTP_USER", ""),
			SMTPPassword: getEnv("SMTP_PASSWORD", ""),
			FromName:     getEnv("EMAIL_FROM_NAME", "约稿平台"),
			FromEmail:    getEnv("EMAIL_FROM_ADDRESS", ""),
			EnableTLS:    getEnvAsBool("EMAIL_ENABLE_TLS", true),
		},
		JWT: JWTConfig{
			AccessSecret:  getEnv("JWT_ACCESS_SECRET", ""),
			RefreshSecret: getEnv("JWT_REFRESH_SECRET", ""),
		},
		QQ: QQConfig{
			AppID:       getEnv("QQ_APP_ID", ""),
			AppKey:      getEnv("QQ_APP_KEY", ""),
			RedirectURI: getEnv("QQ_REDIRECT_URI", "http://localhost:8080/api/v1/auth/qq/callback"),
		},
		Port: getEnv("SERVER_PORT", "8080"),
	}
}

// DSN 返回MySQL连接字符串
func (c *DBConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		c.User, c.Password, c.Host, c.Port, c.DBName, c.Charset)
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvRequired 获取必需的环境变量，如果不存在则触发 panic
// 用于敏感配置如数据库密码
func getEnvRequired(key string) string {
	value := os.Getenv(key)
	if value == "" {
		panic(fmt.Sprintf("[FATAL] Required environment variable %s is not set", key))
	}
	return value
}

// getEnvAsInt 获取整数类型的环境变量
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var intValue int
		if _, err := fmt.Sscanf(value, "%d", &intValue); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvAsBool 获取布尔类型的环境变量
func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if value == "true" || value == "1" || value == "yes" {
			return true
		}
		if value == "false" || value == "0" || value == "no" {
			return false
		}
	}
	return defaultValue
}
