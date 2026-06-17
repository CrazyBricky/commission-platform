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

// ==================== 双模登录：验证码登录/自动注册 ====================

// LoginByCodeRequest 验证码登录请求
type LoginByCodeRequest struct {
	// 邮箱地址（必填）
	Email string `json:"email" binding:"required,email,max=100"`
	// 验证码（必填，6位数字）
	Code string `json:"code" binding:"required,len=6,numeric"`
	// 昵称（可选，首次注册时生效）
	Nickname string `json:"nickname,omitempty" binding:"omitempty,max=50"`
}

// LoginByCodeResponse 验证码登录响应
type LoginByCodeResponse struct {
	// 是否为新注册用户（首次登录自动创建账户）
	IsNewUser bool `json:"is_new_user"`
	// 用户信息
	User UserInfo `json:"user"`
	// JWT Token 对
	Tokens TokenPair `json:"tokens"`
}

// ==================== 校验验证码并登录 ====================

// VerifyCodeRequest 校验验证码请求
// 用于 /auth/verify-code 端点
// 校验成功后一次性消耗验证码并登录
// 如果用户不存在则自动注册
// 如果用户存在则直接登录
// 返回 JWT Token 和用户信息
// 请求参数：
//   - email: 邮箱地址（必填）
//   - code:  6位数字验证码（必填）
type VerifyCodeRequest struct {
	// 邮箱地址（必填）
	Email string `json:"email" binding:"required,email,max=100"`
	// 验证码（必填，6位数字）
	Code string `json:"code" binding:"required,len=6,numeric"`
}

// VerifyCodeResponse 校验验证码响应
type VerifyCodeResponse struct {
	// 是否为新注册用户（首次登录自动创建账户）
	IsNewUser bool `json:"is_new_user"`
	// 用户信息
	User UserInfo `json:"user"`
	// JWT Token 对
	Tokens TokenPair `json:"tokens"`
}

// ==================== 双模登录：密码登录 ====================

// LoginByPasswordRequest 密码登录请求
type LoginByPasswordRequest struct {
	// 邮箱地址（必填）
	Email string `json:"email" binding:"required,email,max=100"`
	// 密码（必填，6-20位）
	Password string `json:"password" binding:"required,min=6,max=20"`
}

// LoginByPasswordResponse 密码登录响应
type LoginByPasswordResponse struct {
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

// ==================== 兼容旧接口（已废弃）====================

// RegisterOrLoginRequest 注册或登录请求（已废弃，保留兼容）
// Deprecated: 使用 LoginByCodeRequest 替代
type RegisterOrLoginRequest = LoginByCodeRequest

// RegisterOrLoginResponse 注册或登录响应（已废弃，保留兼容）
// Deprecated: 使用 LoginByCodeResponse 替代
type RegisterOrLoginResponse = LoginByCodeResponse

// OldPasswordLoginRequest 旧版密码登录请求（兼容多维账号）
// Deprecated: 使用 LoginByPasswordRequest 替代
type OldPasswordLoginRequest struct {
	// 账号（必填，可以是邮箱、10位UID或QQ号）
	Account string `json:"account" binding:"required,min=5,max=50"`
	// 密码（必填）
	Password string `json:"password" binding:"required,min=6,max=20"`
}

// PasswordLoginRequest 密码登录请求（已废弃，保留兼容）
// Deprecated: 使用 LoginByPasswordRequest 替代
type PasswordLoginRequest = OldPasswordLoginRequest

// PasswordLoginResponse 密码登录响应（已废弃，保留兼容）
// Deprecated: 使用 LoginByPasswordResponse 替代
type PasswordLoginResponse = LoginByPasswordResponse
