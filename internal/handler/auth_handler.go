package handler

import (
	"log"
	"net/http"
	"strings"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/middleware"
	"github.com/crizybrick/commission-platform/internal/pkg/response"
	"github.com/crizybrick/commission-platform/internal/service"
	"github.com/gin-gonic/gin"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	authService *service.AuthService
	userService *service.UserService
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(authService *service.AuthService, userService *service.UserService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userService: userService,
	}
}

// SendEmailCode 发送邮箱验证码
// POST /api/v1/auth/email/send-code
func (h *AuthHandler) SendEmailCode(c *gin.Context) {
	var req dto.SendEmailCodeRequest

	// 绑定并验证请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层发送验证码
	resp, err := h.authService.SendEmailCode(&req)
	if err != nil {
		log.Printf("[SendEmailCode] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case strings.Contains(errMsg, "已被平台限制") || strings.Contains(errMsg, "黑名单"):
			response.Error(c, http.StatusForbidden, 403, errMsg)
		case strings.Contains(errMsg, "Redis"):
			response.InternalError(c, "服务暂时不可用，请稍后重试")
		case strings.Contains(errMsg, "生成验证码"):
			response.InternalError(c, "验证码生成失败，请稍后重试")
		case strings.Contains(errMsg, "存储验证码"):
			response.InternalError(c, "验证码保存失败，请稍后重试")
		case strings.Contains(errMsg, "邮件服务未配置"):
			response.InternalError(c, "邮件服务未配置，无法发送验证码")
		default:
			response.InternalError(c, "发送验证码失败，请稍后重试")
		}
		return
	}

	if resp.Sent {
		response.SuccessWithMessage(c, resp.Message, resp)
	} else {
		// 发送过于频繁
		response.Error(c, 429, 429, resp.Message)
	}
}

// VerifyCode 校验验证码并登录
// POST /api/v1/auth/verify-code
// 逻辑：
// 1. 校验验证码（一次性使用，校验成功后删除）
// 2. 查询用户是否存在
//   - 已存在：直接登录
//   - 不存在：自动创建用户（密码为空），然后登录
//
// 3. 返回 JWT Token
func (h *AuthHandler) VerifyCode(c *gin.Context) {
	var req dto.VerifyCodeRequest

	// 绑定并验证请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层处理验证码校验+登录
	resp, err := h.authService.VerifyCode(&req)
	if err != nil {
		log.Printf("[VerifyCode] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "验证码已过期或不存在":
			response.BadRequest(c, "验证码已过期，请重新获取")
		case errMsg == "验证码错误":
			response.BadRequest(c, "验证码错误，请重新输入")
		case errMsg == "验证码错误次数过多，请重新获取":
			response.BadRequest(c, errMsg)
		case errMsg == "邮箱格式不正确":
			response.BadRequest(c, errMsg)
		case errMsg == "该 QQ 号已绑定其他账号":
			response.Error(c, http.StatusConflict, 409, errMsg)
		case errMsg == "用户已被停用" || strings.Contains(errMsg, "已被平台限制") || strings.Contains(errMsg, "黑名单"):
			response.Error(c, 403, 403, errMsg)
		case strings.Contains(errMsg, "风控检查"):
			response.InternalError(c, "安全验证失败，请稍后重试")
		case strings.Contains(errMsg, "查询用户"):
			response.InternalError(c, "用户查询失败，请稍后重试")
		case strings.Contains(errMsg, "创建用户"):
			response.InternalError(c, "账户创建失败，请稍后重试")
		case strings.Contains(errMsg, "生成 Token"):
			response.InternalError(c, "登录凭证生成失败，请稍后重试")
		default:
			response.InternalError(c, "登录失败: "+errMsg)
		}
		return
	}

	// 根据是否新用户返回不同消息
	if resp.IsNewUser {
		response.SuccessWithMessage(c, "注册并登录成功", resp)
	} else {
		response.SuccessWithMessage(c, "登录成功", resp)
	}
}

// LoginByCode 验证码快捷登录/自动注册
// POST /api/v1/auth/login-by-code
// 逻辑：
// 1. 校验验证码
// 2. 查询用户是否存在
//   - 已存在：直接登录
//   - 不存在：自动创建用户（密码为空），然后登录
//
// 3. 返回 JWT Token
// Deprecated: 请使用 /auth/verify-code 替代
func (h *AuthHandler) LoginByCode(c *gin.Context) {
	var req dto.LoginByCodeRequest

	// 绑定并验证请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层处理验证码登录/注册
	resp, err := h.authService.LoginByCode(&req)
	if err != nil {
		log.Printf("[LoginByCode] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "验证码已过期或不存在":
			response.BadRequest(c, "验证码已过期，请重新获取")
		case errMsg == "验证码错误":
			response.BadRequest(c, "验证码错误，请重新输入")
		case errMsg == "邮箱格式不正确":
			response.BadRequest(c, errMsg)
		case strings.Contains(errMsg, "黑名单"):
			response.Error(c, 403, 403, errMsg)
		case strings.Contains(errMsg, "风控检查"):
			response.InternalError(c, "安全验证失败，请稍后重试")
		case strings.Contains(errMsg, "查询用户"):
			response.InternalError(c, "用户查询失败，请稍后重试")
		case strings.Contains(errMsg, "创建用户"):
			response.InternalError(c, "账户创建失败，请稍后重试")
		case strings.Contains(errMsg, "生成 Token"):
			response.InternalError(c, "登录凭证生成失败，请稍后重试")
		default:
			response.InternalError(c, "登录失败: "+errMsg)
		}
		return
	}

	// 根据是否新用户返回不同消息
	if resp.IsNewUser {
		response.SuccessWithMessage(c, "注册并登录成功", resp)
	} else {
		response.SuccessWithMessage(c, "登录成功", resp)
	}
}

// LoginByPassword 密码登录
// POST /api/v1/auth/login-by-password
// 逻辑：
// 1. 接收 email 和 password
// 2. 查询用户并比对密码哈希
// 3. 成功则返回 JWT Token
func (h *AuthHandler) LoginByPassword(c *gin.Context) {
	var req dto.LoginByPasswordRequest

	// 绑定并验证请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层处理密码登录
	resp, err := h.authService.LoginByPassword(&req)
	if err != nil {
		log.Printf("[LoginByPassword] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "邮箱格式不正确":
			response.BadRequest(c, errMsg)
		case errMsg == "用户已被停用" || strings.Contains(errMsg, "已被平台限制"):
			response.Error(c, 403, 403, errMsg)
		case errMsg == "用户不存在":
			response.NotFound(c, "该邮箱未注册，请先使用验证码登录")
		case errMsg == "密码为空":
			response.BadRequest(c, "您尚未设置密码，请使用验证码方式登录")
		case errMsg == "密码错误":
			response.Error(c, 401, 401, "密码错误，请重新输入")
		case strings.Contains(errMsg, "bcrypt"):
			response.InternalError(c, "密码验证失败，请稍后重试")
		case strings.Contains(errMsg, "生成 Token"):
			response.InternalError(c, "登录凭证生成失败，请稍后重试")
		default:
			response.InternalError(c, "登录失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "登录成功", resp)
}

// RefreshToken 刷新 Token
// POST /api/v1/auth/refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest

	// 绑定并验证请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层刷新 Token
	resp, err := h.authService.RefreshToken(&req)
	if err != nil {
		log.Printf("[RefreshToken] 错误: %v", err)
		response.Error(c, 401, 401, "Token 刷新失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "Token 刷新成功", resp)
}

// BindQQ 绑定QQ号
// POST /api/v1/auth/bind-qq
func (h *AuthHandler) BindQQ(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 绑定请求体
	var req dto.BindQQRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层绑定QQ
	if err := h.userService.BindQQ(userID, req.QQNumber); err != nil {
		log.Printf("[BindQQ] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		case errMsg == "该 QQ 号已被平台限制":
			response.Error(c, http.StatusForbidden, 403, errMsg)
		case errMsg == "该 QQ 号已绑定其他账号":
			response.Error(c, http.StatusConflict, 409, errMsg)
		default:
			response.InternalError(c, "绑定QQ号失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "QQ号绑定成功", &dto.BindQQResponse{
		QQNumber: req.QQNumber,
		Message:  "绑定成功",
	})
}

// SetPassword 设置密码
// POST /api/v1/me/password
func (h *AuthHandler) SetPassword(c *gin.Context) {
	// 获取当前用户UID
	userUID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 绑定请求体
	var req dto.SetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层设置密码
	if err := h.authService.SetPassword(userUID, &req); err != nil {
		log.Printf("[SetPassword] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		default:
			response.InternalError(c, "设置密码失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "密码设置成功", &dto.SetPasswordResponse{
		Message: "密码设置成功",
	})
}
