package dto

import (
	"github.com/crizybrick/commission-platform/internal/models"
)

// ==================== 发送邮箱验证码 ====================

// SendEmailCodeRequest 发送邮箱验证码请求
type SendEmailCodeRequest struct {
	// 邮箱地址（必填）
	Email string `json:"email" binding:"required,email,max=100"`
}

// SendEmailCodeResponse 发送邮箱验证码响应
type SendEmailCodeResponse struct {
	// 发送状态
	Sent bool `json:"sent"`
	// 提示信息
	Message string `json:"message"`
	// 下次可发送时间（秒）
	RetryAfter int `json:"retry_after,omitempty"`
}

// ==================== 注册或登录 ====================

// RegisterOrLoginRequest 注册或登录请求
type RegisterOrLoginRequest struct {
	// 邮箱地址（必填）
	Email string `json:"email" binding:"required,email,max=100"`
	// 验证码（必填，6位数字）
	Code string `json:"code" binding:"required,len=6,numeric"`
	// 昵称（可选，注册时生效，登录时忽略）
	Nickname string `json:"nickname,omitempty" binding:"omitempty,max=50"`
}

// RegisterOrLoginResponse 注册或登录响应
type RegisterOrLoginResponse struct {
	// 是否为新注册用户
	IsNewUser bool `json:"is_new_user"`
	// 用户信息
	User UserInfo `json:"user"`
	// JWT Token 对
	Tokens TokenPair `json:"tokens"`
}

// UserInfo 用户信息（脱敏）
// 注意：对外只暴露 UID，绝不暴露底层自增 ID
type UserInfo struct {
	UID       int64           `json:"uid"` // 对外唯一标识（如：2603125678）
	Email     string          `json:"email"`
	Nickname  string          `json:"nickname"`
	AvatarURL string          `json:"avatar_url,omitempty"`
	Role      models.UserRole `json:"role"`
}

// TokenPair JWT Token 对
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"` // AccessToken 过期时间（秒）
}

// ==================== Token 刷新 ====================

// RefreshTokenRequest 刷新 Token 请求
type RefreshTokenRequest struct {
	// RefreshToken（必填）
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RefreshTokenResponse 刷新 Token 响应
type RefreshTokenResponse struct {
	// 新的 Token 对
	Tokens TokenPair `json:"tokens"`
}

// ==================== 绑定QQ号 ====================

// BindQQRequest 绑定QQ号请求
type BindQQRequest struct {
	// QQ号（必填）
	QQNumber string `json:"qq_number" binding:"required,numeric,min=5,max=15"`
}

// BindQQResponse 绑定QQ号响应
type BindQQResponse struct {
	QQNumber string `json:"qq_number"`
	Message  string `json:"message"`
}

// ==================== 设置密码 ====================

// SetPasswordRequest 设置密码请求
type SetPasswordRequest struct {
	// 新密码（必填，6-20位）
	Password string `json:"password" binding:"required,min=6,max=20"`
}

// SetPasswordResponse 设置密码响应
type SetPasswordResponse struct {
	Message string `json:"message"`
}

// ==================== 密码登录 ====================

// PasswordLoginRequest 密码登录请求
// 支持多维账号：邮箱/UID/QQ号
type PasswordLoginRequest struct {
	// 账号（必填，可以是邮箱、10位UID或QQ号）
	Account string `json:"account" binding:"required,min=5,max=50"`
	// 密码（必填）
	Password string `json:"password" binding:"required,min=6,max=20"`
}

// PasswordLoginResponse 密码登录响应
// 与验证码登录返回格式一致
type PasswordLoginResponse struct {
	User   UserInfo  `json:"user"`
	Tokens TokenPair `json:"tokens"`
}
