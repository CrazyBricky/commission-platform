package jwt

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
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

// DefaultConfig 保留给单元测试使用；实际服务启动时必须调用 Configure。
var DefaultConfig = &TokenConfig{
	AccessTokenSecret:  "commission-platform-access-secret-key-2024",
	RefreshTokenSecret: "commission-platform-refresh-secret-key-2024",
	AccessTokenExpiry:  2 * time.Hour,      // AccessToken 2小时有效期
	RefreshTokenExpiry: 7 * 24 * time.Hour, // RefreshToken 7天有效期
}

// Configure 在配置文件加载后注入服务实际使用的 JWT 密钥。
func Configure(accessSecret, refreshSecret string) error {
	if len(accessSecret) < 32 || len(refreshSecret) < 32 {
		return errors.New("JWT_ACCESS_SECRET 和 JWT_REFRESH_SECRET 必须至少为 32 个字符")
	}
	if accessSecret == refreshSecret {
		return errors.New("Access Token 与 Refresh Token 必须使用不同密钥")
	}
	DefaultConfig = &TokenConfig{
		AccessTokenSecret:  accessSecret,
		RefreshTokenSecret: refreshSecret,
		AccessTokenExpiry:  2 * time.Hour,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
	}
	return nil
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
	refreshJTI, err := generateJTI()
	if err != nil {
		return nil, fmt.Errorf("生成 RefreshToken 标识失败: %w", err)
	}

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
			ID:        refreshJTI,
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
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("意外的签名方法: %v", token.Header["alg"])
		}
		return []byte(config.AccessTokenSecret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithIssuer("commission-platform"), jwt.WithExpirationRequired())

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
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("意外的签名方法: %v", token.Header["alg"])
		}
		return []byte(config.RefreshTokenSecret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithIssuer("commission-platform"), jwt.WithExpirationRequired())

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

// ==================== 辅助函数 ====================

// generateJTI 使用密码学安全随机数生成 Refresh Token 的唯一标识。
func generateJTI() (string, error) {
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return hex.EncodeToString(value), nil
}

// GetTokenExpiry 获取 Token 剩余有效时间（秒）
func GetTokenExpiry(claims *CustomClaims) int64 {
	if claims.ExpiresAt == nil {
		return 0
	}
	return int64(claims.ExpiresAt.Time.Sub(time.Now()).Seconds())
}
