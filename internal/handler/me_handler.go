package handler

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/middleware"
	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/pkg/response"
	"github.com/crizybrick/commission-platform/internal/service"
	"github.com/gin-gonic/gin"
)

// MeHandler 个人中心处理器
type MeHandler struct {
	meService *service.MeService
}

// NewMeHandler 创建个人中心处理器
func NewMeHandler(meService *service.MeService) *MeHandler {
	return &MeHandler{meService: meService}
}

// GetMyOrders 获取我的委托列表
// GET /api/v1/me/orders
func (h *MeHandler) GetMyOrders(c *gin.Context) {
	// 从 JWT Context 获取用户ID和角色
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	userRoleStr, exists := middleware.GetUserRole(c)
	if !exists {
		response.Unauthorized(c, "登录信息不完整")
		return
	}

	// 绑定查询参数
	var req dto.GetMyOrdersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "查询参数错误: "+err.Error())
		return
	}

	// 设置默认值
	req.SetDefaults()

	// 转换角色字符串为枚举
	userRole := models.UserRole(userRoleStr)

	// 调用 Service 层查询
	resp, err := h.meService.GetMyOrders(userID, userRole, &req)
	if err != nil {
		log.Printf("[GetMyOrders] 错误: %v", err)
		response.InternalError(c, "获取委托列表失败，请稍后重试")
		return
	}

	response.Success(c, resp)
}

// SubmitArtistApplication 提交画师入驻申请
// POST /api/v1/me/artist-application
func (h *MeHandler) SubmitArtistApplication(c *gin.Context) {
	// 从 JWT Context 获取用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 绑定请求体
	var req dto.SubmitArtistApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层
	if err := h.meService.SubmitArtistApplication(userID, &req); err != nil {
		log.Printf("[SubmitArtistApplication] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		case errMsg == "您的申请正在审核中，请勿重复提交":
			response.Error(c, http.StatusConflict, 409, errMsg)
		case errMsg == "您已经是画师，无需重复申请":
			response.Error(c, http.StatusConflict, 409, errMsg)
		default:
			response.InternalError(c, "提交申请失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "申请提交成功", &dto.SubmitArtistApplicationResponse{
		Message: "您的画师入驻申请已提交，请耐心等待审核",
	})
}

// ==================== 个人中心 - 个人信息管理 ====================

// GetProfile 获取用户个人信息
// GET /api/v1/user/profile
func (h *MeHandler) GetProfile(c *gin.Context) {
	// 从 JWT Context 获取用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 调用 Service 层
	resp, err := h.meService.GetProfile(userID)
	if err != nil {
		log.Printf("[GetProfile] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		default:
			response.InternalError(c, "获取个人信息失败，请稍后重试")
		}
		return
	}

	response.Success(c, resp)
}

// UpdateProfile 更新用户个人资料
// PUT /api/v1/user/profile
func (h *MeHandler) UpdateProfile(c *gin.Context) {
	// 从 JWT Context 获取用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 绑定请求体
	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层
	resp, err := h.meService.UpdateProfile(userID, &req)
	if err != nil {
		log.Printf("[UpdateProfile] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		default:
			response.InternalError(c, "更新资料失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "个人资料更新成功", resp)
}

// UpdatePassword 修改/设置密码
// PUT /api/v1/user/password
func (h *MeHandler) UpdatePassword(c *gin.Context) {
	// 从 JWT Context 获取用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 绑定请求体
	var req dto.UpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层
	resp, err := h.meService.UpdatePassword(userID, &req)
	if err != nil {
		log.Printf("[UpdatePassword] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		case errMsg == "请输入旧密码":
			response.BadRequest(c, errMsg)
		case errMsg == "旧密码错误":
			response.Error(c, 401, 401, errMsg)
		case errMsg == "新密码不能与旧密码相同":
			response.BadRequest(c, errMsg)
		default:
			response.InternalError(c, "密码更新失败，请稍后重试")
		}
		return
	}

	// 根据是否是首次设置密码返回不同消息
	message := "密码修改成功"
	if resp.IsFirstSet {
		message = "密码设置成功，请使用新密码登录"
	}

	response.SuccessWithMessage(c, message, resp)
}

// ==================== QQ 登录/绑定 ====================

// QQAuthURL 获取QQ授权URL
// GET /api/v1/auth/qq/auth-url
func (h *MeHandler) QQAuthURL(c *gin.Context) {
	// 检查是否是绑定操作（已登录用户）
	bindUserID := int64(0)
	if userID, exists := middleware.GetUserID(c); exists {
		bindUserID = userID
	}

	// 生成state（包含绑定标记）
	state := "login"
	if bindUserID > 0 {
		state = "bind_" + strconv.FormatInt(bindUserID, 10)
	}

	authURL := h.meService.QQAuthURL(state)

	response.Success(c, &dto.QQAuthURLResponse{
		AuthURL: authURL,
	})
}

// QQCallback QQ登录回调
// GET /api/v1/auth/qq/callback
func (h *MeHandler) QQCallback(c *gin.Context) {
	var req dto.QQCallbackRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "缺少授权码")
		return
	}

	// 解析state判断是登录还是绑定
	bindUserID := int64(0)
	if len(req.State) > 5 && req.State[:5] == "bind_" {
		// 绑定操作
		id, err := strconv.ParseInt(req.State[5:], 10, 64)
		if err == nil {
			bindUserID = id
		}
	}

	// 调用Service处理回调
	resp, err := h.meService.QQCallback(req.Code, bindUserID)
	if err != nil {
		log.Printf("[QQCallback] 错误: %v", err)
		
		errMsg := err.Error()
		switch {
		case errMsg == "该QQ账号已被其他用户绑定":
			response.Error(c, http.StatusConflict, 409, errMsg)
		default:
			response.InternalError(c, "QQ登录失败: "+errMsg)
		}
		return
	}

	// 如果是绑定操作，返回绑定成功
	if bindUserID > 0 {
		response.SuccessWithMessage(c, "QQ绑定成功", &dto.QQBindResponse{
			Message:  "QQ账号绑定成功",
			QQOpenID: fmt.Sprintf("%d", resp.User.UID),
		})
		return
	}

	// 登录操作，返回用户信息
	message := "登录成功"
	if resp.IsNewUser {
		message = "注册并登录成功"
	}
	response.SuccessWithMessage(c, message, resp)
}

// ==================== 账号注销 ====================

// DeleteAccount 注销账号
// DELETE /api/v1/user/account
func (h *MeHandler) DeleteAccount(c *gin.Context) {
	// 从 JWT Context 获取用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 绑定请求体
	var req dto.DeleteAccountRequest
	// 密码是可选的（无密码用户可以直接注销）
	c.ShouldBindJSON(&req)

	// 调用 Service 层
	if err := h.meService.DeleteAccount(userID, &req); err != nil {
		log.Printf("[DeleteAccount] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		case errMsg == "用户邮箱不存在，无法验证身份":
			response.BadRequest(c, errMsg)
		case errMsg == "验证码已过期或不存在，请重新获取":
			response.Error(c, 410, 410, errMsg) // Gone - 资源已过期
		case errMsg == "验证码错误":
			response.Error(c, 401, 401, errMsg)
		default:
			response.InternalError(c, "注销失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "账号已注销", &dto.DeleteAccountResponse{
		Message: "您的账号已成功注销，相关数据将在30天后彻底删除",
	})
}
