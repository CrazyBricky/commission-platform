package handler

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"unicode/utf8"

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

// meUpdatableFields PUT /me 允许修改的字段白名单
var meUpdatableFields = map[string]bool{
	"nickname":     true,
	"avatar_url":   true,
	"bio":          true,
	"contact_info": true,
}

// GetMe 获取当前登录用户完整信息（含 slug，不含密码）
// GET /api/v1/me
func (h *MeHandler) GetMe(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	user, err := h.meService.GetMe(userID)
	if err != nil {
		log.Printf("[GetMe] 错误: %v", err)
		if err.Error() == "用户不存在" {
			response.NotFound(c, err.Error())
		} else {
			response.InternalError(c, "获取个人信息失败，请稍后重试")
		}
		return
	}

	response.Success(c, user)
}

// UpdateMe 更新当前登录用户个人资料
// PUT /api/v1/me
// 仅允许 nickname/avatar_url/bio/contact_info；显式拒绝 slug（主页路径仅管理员可修改）
func (h *MeHandler) UpdateMe(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 明确拒绝 slug 字段
	if _, ok := body["slug"]; ok {
		response.BadRequest(c, "主页路径仅管理员可修改")
		return
	}

	// 仅保留白名单内的字符串字段
	updates := make(map[string]interface{})
	for key, value := range body {
		if !meUpdatableFields[key] {
			continue
		}
		strValue, ok := value.(string)
		if !ok {
			response.BadRequest(c, "字段 "+key+" 必须是字符串")
			return
		}
		updates[key] = strValue
	}

	user, err := h.meService.UpdateMe(userID, updates)
	if err != nil {
		log.Printf("[UpdateMe] 错误: %v", err)
		if err.Error() == "用户不存在" {
			response.NotFound(c, err.Error())
		} else {
			response.InternalError(c, "更新个人信息失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "资料更新成功", user)
}

// artistProfileUpdatableFields PUT /me/artist-profile 允许修改的字段白名单
var artistProfileUpdatableFields = map[string]bool{
	"artist_tags":      true,
	"price_range_min":  true,
	"price_range_max":  true,
	"commission_rules": true,
	"commission_open":  true,
}

// UpdateArtistProfile 更新画师资料（画师/管理员）
// PUT /api/v1/me/artist-profile
// 仅更新传入的白名单字段；commission_open=false 是合法值，故用 map 接收 body 判空
func (h *MeHandler) UpdateArtistProfile(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 仅保留白名单内的字段，并按字段类型校验
	updates := make(map[string]interface{})
	for key, value := range body {
		if !artistProfileUpdatableFields[key] {
			continue
		}
		switch key {
		case "artist_tags", "commission_rules":
			strValue, ok := value.(string)
			if !ok {
				response.BadRequest(c, "字段 "+key+" 必须是字符串")
				return
			}
			if key == "artist_tags" && utf8.RuneCountInString(strValue) > 255 {
				response.BadRequest(c, "画师标签长度不能超过 255 字符")
				return
			}
			updates[key] = strValue
		case "commission_open":
			boolValue, ok := value.(bool)
			if !ok {
				response.BadRequest(c, "字段 "+key+" 必须是布尔值")
				return
			}
			updates[key] = boolValue
		case "price_range_min", "price_range_max":
			// JSON 数字解码为 float64
			numValue, ok := value.(float64)
			if !ok {
				response.BadRequest(c, "字段 "+key+" 必须是数字")
				return
			}
			intValue := int64(numValue)
			if float64(intValue) != numValue {
				response.BadRequest(c, "字段 "+key+" 必须是整数")
				return
			}
			if intValue < 0 {
				response.BadRequest(c, "价格区间不能为负数")
				return
			}
			updates[key] = intValue
		}
	}

	user, err := h.meService.UpdateArtistProfile(userID, updates)
	if err != nil {
		log.Printf("[UpdateArtistProfile] 错误: %v", err)
		switch err.Error() {
		case "用户不存在":
			response.NotFound(c, err.Error())
		case "价格区间下限不能大于上限":
			response.BadRequest(c, err.Error())
		default:
			response.InternalError(c, "更新画师资料失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "画师资料更新成功", user)
}

// DeleteMe 注销当前账号（软删除 + 停用）
// DELETE /api/v1/me
func (h *MeHandler) DeleteMe(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	if err := h.meService.DeleteMe(userID); err != nil {
		log.Printf("[DeleteMe] 错误: %v", err)
		if err.Error() == "用户不存在" {
			response.NotFound(c, err.Error())
		} else {
			response.InternalError(c, "注销账号失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "账号已注销", nil)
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
