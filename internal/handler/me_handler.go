package handler

import (
	"log"
	"net/http"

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
