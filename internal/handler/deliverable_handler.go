package handler

import (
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

// DeliverableHandler 交付物处理器
type DeliverableHandler struct {
	deliverableService *service.DeliverableService
}

// NewDeliverableHandler 创建交付物处理器
func NewDeliverableHandler(deliverableService *service.DeliverableService) *DeliverableHandler {
	return &DeliverableHandler{deliverableService: deliverableService}
}

// ==================== 上传交付物（画师）====================

// UploadDeliverable 上传交付物
// POST /api/v1/orders/:order_no/deliverables
func (h *DeliverableHandler) UploadDeliverable(c *gin.Context) {
	// 从 JWT 获取用户ID和角色
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 校验必须是画师
	userRoleStr, _ := middleware.GetUserRole(c)
	if models.UserRole(userRoleStr) != models.UserRoleArtist {
		response.Error(c, http.StatusForbidden, 403, "只有画师可以上传交付物")
		return
	}

	// 获取订单号
	orderNo := c.Param("order_no")
	if orderNo == "" {
		response.BadRequest(c, "订单号不能为空")
		return
	}

	// 绑定表单参数
	var req dto.UploadDeliverableRequest
	if err := c.ShouldBind(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 获取上传的文件
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请上传图片文件: "+err.Error())
		return
	}

	// 校验文件类型（只允许图片）
	contentType := fileHeader.Header.Get("Content-Type")
	if !isImageContentType(contentType) {
		response.BadRequest(c, "只允许上传图片文件（JPEG/PNG/GIF/WebP）")
		return
	}

	// 调用 Service 层
	resp, err := h.deliverableService.UploadDeliverable(userID, orderNo, &req, fileHeader)
	if err != nil {
		log.Printf("[UploadDeliverable] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "订单不存在":
			response.NotFound(c, errMsg)
		case errMsg == "无权操作：您不是该订单的画师":
			response.Error(c, http.StatusForbidden, 403, errMsg)
		case errMsg == "当前订单状态不允许上传交付物":
			response.Error(c, http.StatusConflict, 409, errMsg)
		default:
			response.InternalError(c, "上传交付物失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "交付物上传成功", resp)
}

// ==================== 获取交付物列表 ====================

// GetDeliverables 获取订单的交付物列表
// GET /api/v1/orders/:order_no/deliverables
func (h *DeliverableHandler) GetDeliverables(c *gin.Context) {
	// 从 JWT 获取用户ID和角色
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
	userRole := models.UserRole(userRoleStr)

	// 获取订单号
	orderNo := c.Param("order_no")
	if orderNo == "" {
		response.BadRequest(c, "订单号不能为空")
		return
	}

	// 调用 Service 层（包含核心风控逻辑）
	resp, err := h.deliverableService.GetDeliverables(userID, userRole, orderNo)
	if err != nil {
		log.Printf("[GetDeliverables] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "订单不存在":
			response.NotFound(c, errMsg)
		case errMsg == "无权查看：您不是该订单的参与方":
			response.Error(c, http.StatusForbidden, 403, errMsg)
		default:
			response.InternalError(c, "获取交付物列表失败，请稍后重试")
		}
		return
	}

	response.Success(c, resp)
}

// ==================== 更新交付物状态（客户确认）====================

// UpdateDeliverableStatus 更新交付物状态（客户确认/驳回）
// PATCH /api/v1/deliverables/:id/status
func (h *DeliverableHandler) UpdateDeliverableStatus(c *gin.Context) {
	// 从 JWT 获取用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 获取交付物ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "交付物ID格式错误")
		return
	}

	// 绑定请求体
	var req dto.UpdateDeliverableStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层
	if err := h.deliverableService.UpdateDeliverableStatus(userID, id, &req); err != nil {
		log.Printf("[UpdateDeliverableStatus] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "交付物不存在":
			response.NotFound(c, errMsg)
		case errMsg == "无权操作：只有订单客户可以确认交付物":
			response.Error(c, http.StatusForbidden, 403, errMsg)
		default:
			response.InternalError(c, "更新交付物状态失败，请稍后重试")
		}
		return
	}

	actionText := "已确认"
	if req.Status == models.DeliverableStatusRejected {
		actionText = "已驳回，请修改"
	}

	response.SuccessWithMessage(c, actionText, &dto.UpdateDeliverableStatusResponse{
		Message: actionText,
	})
}

// isImageContentType 检查是否是图片类型
func isImageContentType(contentType string) bool {
	allowedTypes := []string{
		"image/jpeg",
		"image/png",
		"image/gif",
		"image/webp",
		"image/bmp",
	}
	for _, t := range allowedTypes {
		if contentType == t {
			return true
		}
	}
	return false
}
