package jwt

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/golang-jwt/jwt/v5"
)

// TokenConfig JWT 配置
type TokenConfig struct {
	AccessTokenSecret  string        // AccessToken 密钥
	RefreshTokenSecret string        // RefreshToken 密钥
	AccessTokenExpiry  time.Duration // AccessToken 有效期（短）
	RefreshTokenExpiry time.Duration // RefreshToken 有效期（长）
}

// getSecretFromEnv 从环境变量获取密钥，如果不存在则使用默认值
// 生产环境必须设置 JWT_ACCESS_SECRET 和 JWT_REFRESH_SECRET
func getSecretFromEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// DefaultConfig 默认配置
// 密钥优先从环境变量读取，如果未设置则使用默认值（仅用于开发环境）
var DefaultConfig = &TokenConfig{
	AccessTokenSecret: getSecretFromEnv("JWT_ACCESS_SECRET", 
		"commission-platform-access-secret-key-2024"),
	RefreshTokenSecret: getSecretFromEnv("JWT_REFRESH_SECRET", 
		"commission-platform-refresh-secret-key-2024"),
	AccessTokenExpiry:  2 * time.Hour,      // AccessToken 2小时有效期
	RefreshTokenExpiry: 7 * 24 * time.Hour, // RefreshToken 7天有效期
}

// CustomClaims 自定义 JWT Claims
type CustomClaims struct {
	UserID int64           `json:"user_id"` // 使用UID（int64）而非自增ID
	Role   models.UserRole `json:"role"`
	Type   string          `json:"type"` // "access" 或 "refresh"
	jwt.RegisteredClaims
}

// TokenPair Token 对
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"` // AccessToken 过期时间（秒）
}

// ==================== Token 生成 ====================

// GenerateTokenPair 生成 AccessToken 和 RefreshToken
func GenerateTokenPair(userID int64, role models.UserRole, config *TokenConfig) (*TokenPair, error) {
	if config == nil {
		config = DefaultConfig
	}

	now := time.Now()

	// 生成 AccessToken
	accessClaims := CustomClaims{
		UserID: userID,
		Role:   role,
		Type:   "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(config.AccessTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "commission-platform",
			Subject:   fmt.Sprintf("%d", userID),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString([]byte(config.AccessTokenSecret))
	if err != nil {
		return nil, fmt.Errorf("生成 AccessToken 失败: %w", err)
	}

	// 生成 RefreshToken
	refreshClaims := CustomClaims{
		UserID: userID,
		Role:   role,
		Type:   "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(config.RefreshTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "commission-platform",
			Subject:   fmt.Sprintf("%d", userID),
			ID:        generateJTI(), // RefreshToken 唯一标识，用于轮换时使旧 Token 失效
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(config.RefreshTokenSecret))
	if err != nil {
		return nil, fmt.Errorf("生成 RefreshToken 失败: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		ExpiresIn:    int64(config.AccessTokenExpiry.Seconds()),
	}, nil
}

// GenerateTestToken 生成测试用的 AccessToken（仅用于测试）
func GenerateTestToken(userID int64, role models.UserRole) string {
	config := DefaultConfig
	now := time.Now()

	accessClaims := CustomClaims{
		UserID: userID,
		Role:   role,
		Type:   "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(config.AccessTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "commission-platform",
			Subject:   fmt.Sprintf("%d", userID),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	tokenString, _ := token.SignedString([]byte(config.AccessTokenSecret))
	return tokenString
}

// ==================== Token 解析 ====================

// ParseAccessToken 解析 AccessToken
func ParseAccessToken(tokenString string, config *TokenConfig) (*CustomClaims, error) {
	if config == nil {
		config = DefaultConfig
	}

	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名方法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("意外的签名方法: %v", token.Header["alg"])
		}
		return []byte(config.AccessTokenSecret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, errors.New("token 已过期")
		}
		return nil, fmt.Errorf("解析 token 失败: %w", err)
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		// 验证 Token 类型
		if claims.Type != "access" {
			return nil, errors.New("token 类型错误")
		}
		return claims, nil
	}

	return nil, errors.New("无效的 token")
}

// ParseRefreshToken 解析 RefreshToken
func ParseRefreshToken(tokenString string, config *TokenConfig) (*CustomClaims, error) {
	if config == nil {
		config = DefaultConfig
	}

	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("意外的签名方法: %v", token.Header["alg"])
		}
		return []byte(config.RefreshTokenSecret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, errors.New("refresh token 已过期")
		}
		return nil, fmt.Errorf("解析 refresh token 失败: %w", err)
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		if claims.Type != "refresh" {
			return nil, errors.New("token 类型错误")
		}
		return claims, nil
	}

	return nil, errors.New("无效的 refresh token")
}

// ==================== Token 刷新 ====================

// RefreshToken 使用 RefreshToken 换取新的 Token 对
func RefreshToken(refreshTokenString string, config *TokenConfig) (*TokenPair, error) {
	// 1. 解析 RefreshToken
	claims, err := ParseRefreshToken(refreshTokenString, config)
	if err != nil {
		return nil, err
	}

	// 2. TODO: 这里可以加入 RefreshToken 黑名单检查（从 Redis 查询该 Token 是否已被撤销）
	// 如果需要实现 Token 轮换（Rotation），可以将旧的 RefreshToken 加入黑名单

	// 3. 生成新的 Token 对
	return GenerateTokenPair(claims.UserID, claims.Role, config)
}

// ==================== 辅助函数 ====================

// generateJTI 生成 JWT ID（简化版，使用纳秒时间戳）
func generateJTI() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// GetTokenExpiry 获取 Token 剩余有效时间（秒）
func GetTokenExpiry(claims *CustomClaims) int64 {
	if claims.ExpiresAt == nil {
		return 0
	}
	return int64(claims.ExpiresAt.Time.Sub(time.Now()).Seconds())
}
