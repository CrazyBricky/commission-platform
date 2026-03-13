package handler

import (
	"log"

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
		response.InternalError(c, "发送验证码失败，请稍后重试")
		return
	}

	if resp.Sent {
		response.SuccessWithMessage(c, resp.Message, resp)
	} else {
		// 发送过于频繁
		response.Error(c, 429, 429, resp.Message)
	}
}

// RegisterOrLogin 注册或登录（验证码方式）
// POST /api/v1/auth/register-or-login
func (h *AuthHandler) RegisterOrLogin(c *gin.Context) {
	var req dto.RegisterOrLoginRequest

	// 绑定并验证请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层处理注册/登录
	resp, err := h.authService.RegisterOrLogin(&req)
	if err != nil {
		log.Printf("[RegisterOrLogin] 错误: %v", err)

		errMsg := err.Error()
		switch errMsg {
		case "验证码已过期或不存在", "验证码错误":
			response.BadRequest(c, errMsg)
		default:
			response.InternalError(c, "登录失败，请稍后重试")
		}
		return
	}

	// 根据是否新用户返回不同消息
	if resp.IsNewUser {
		response.SuccessWithMessage(c, "注册成功", resp)
	} else {
		response.SuccessWithMessage(c, "登录成功", resp)
	}
}

// PasswordLogin 密码登录（多维账号）
// POST /api/v1/auth/login/password
func (h *AuthHandler) PasswordLogin(c *gin.Context) {
	var req dto.PasswordLoginRequest

	// 绑定并验证请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层处理密码登录
	resp, err := h.authService.PasswordLogin(&req)
	if err != nil {
		log.Printf("[PasswordLogin] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, "账号不存在")
		case errMsg == "密码错误":
			response.Error(c, 401, 401, "密码错误")
		case errMsg == "用户未设置密码，请使用验证码登录":
			response.BadRequest(c, errMsg)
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
