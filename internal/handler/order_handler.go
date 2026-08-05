package handler

import (
	"log"
	"net/http"
	"strings"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/middleware"
	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/pkg/response"
	"github.com/crizybrick/commission-platform/internal/service"
	"github.com/gin-gonic/gin"
)

// OrderHandler 订单处理器
type OrderHandler struct {
	orderService *service.OrderService
}

// NewOrderHandler 创建订单处理器
func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

// SubmitCommission 提交委托（需登录）
// POST /api/v1/commissions
func (h *OrderHandler) SubmitCommission(c *gin.Context) {
	// 从 JWT Context 获取当前登录用户ID
	clientID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}
	role, exists := middleware.GetUserRole(c)
	if !exists || (models.UserRole(role) != models.UserRoleClient && models.UserRole(role) != models.UserRoleArtist) {
		response.Error(c, http.StatusForbidden, 403, "只有委托方或画师账号可以提交委托")
		return
	}

	var req dto.SubmitCommissionRequest

	// 绑定并验证请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}
	if err := req.ValidateReferences(); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 调用Service层处理业务逻辑
	resp, err := h.orderService.SubmitCommission(&req, clientID)
	if err != nil {
		// 记录详细错误日志
		log.Printf("[SubmitCommission] 错误: %v", err)

		// 根据错误类型返回不同的响应
		errMsg := err.Error()
		switch {
		case errMsg == "画师不存在或不可用":
			response.BadRequest(c, errMsg)
		case errMsg == "您对该画师已存在进行中的订单，请勿重复提交":
			response.Error(c, 429, 429, errMsg) // 429 Too Many Requests
		default:
			// 对外隐藏内部错误细节
			response.InternalError(c, "提交委托失败，请稍后重试")
		}
		return
	}

	// 返回成功响应
	response.SuccessWithMessage(c, "委托提交成功", resp)
}

// GetOrderByOrderNo 根据订单号查询订单详情
// GET /api/v1/orders/:order_no（公开路由，挂 OptionalAuthMiddleware）
// 订单当事人（客户/画师）或 ADMIN 返回完整数据；游客及其他登录用户返回脱敏数据
func (h *OrderHandler) GetOrderByOrderNo(c *gin.Context) {
	var req dto.GetOrderRequest

	// 绑定URL参数
	if err := c.ShouldBindUri(&req); err != nil {
		response.BadRequest(c, "订单号格式错误: "+err.Error())
		return
	}

	viewerID, _ := middleware.GetUserID(c)
	viewerRole, _ := middleware.GetUserRole(c)

	// 调用Service层查询。游客只能获得脱敏后的公开进度。
	resp, err := h.orderService.GetOrderByOrderNo(req.OrderNo, viewerID, models.UserRole(viewerRole))
	if err != nil {
		log.Printf("[GetOrderByOrderNo] 错误: %v", err)

		if err.Error() == "订单不存在" {
			response.NotFound(c, "订单不存在")
			return
		}

		response.InternalError(c, "查询订单失败，请稍后重试")
		return
	}

	// 非当事人且非管理员（含游客）：返回脱敏版本
	if !isOrderParticipant(c, resp) {
		maskOrderDetail(resp)
	}

	// 返回成功响应
	response.Success(c, resp)
}

// GetPublicCommissions 获取公开的委托列表（游客可浏览）
// GET /api/v1/commissions
func (h *OrderHandler) GetPublicCommissions(c *gin.Context) {
	// 调用Service层获取公开的委托列表
	resp, err := h.orderService.GetPublicCommissions()
	if err != nil {
		log.Printf("[GetPublicCommissions] 错误: %v", err)
		response.InternalError(c, "获取委托列表失败，请稍后重试")
		return
	}

	// 返回成功响应
	response.Success(c, resp)
}

// isOrderParticipant 判断当前请求者是否为订单当事人（客户/画师）或管理员
// 未携带有效 Token 的游客由 OptionalAuthMiddleware 放行，Context 中无 user_id，视为非当事人
func isOrderParticipant(c *gin.Context, resp *dto.OrderDetailResponse) bool {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		return false
	}
	if role, ok := middleware.GetUserRole(c); ok && role == string(models.UserRoleAdmin) {
		return true
	}
	return userID == resp.Client.UID || userID == resp.Artist.UID
}

// maskOrderDetail 对订单详情做脱敏处理（复用同一返回结构，显式置空敏感字段）
// 保留 order_no/status/type/title/报价金额/支付状态/时间线等公开信息
func maskOrderDetail(resp *dto.OrderDetailResponse) {
	resp.Client.UID = 0
	resp.Client.Nickname = maskNickname(resp.Client.Nickname)
	resp.Client.AvatarURL = ""
	resp.Artist.UID = 0
	resp.Artist.Nickname = maskNickname(resp.Artist.Nickname)
	resp.Artist.AvatarURL = ""
	resp.Description = ""
	resp.References = nil
}

// maskNickname 昵称打码：首字符 + "**"（空串安全处理）
func maskNickname(nickname string) string {
	runes := []rune(nickname)
	if len(runes) == 0 {
		return ""
	}
	return string(runes[0]) + "**"
}

// UpdateOrderStatus 更新订单状态
// PATCH /api/v1/orders/:order_no/status
func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	var req dto.UpdateOrderStatusRequest
	var pathReq dto.GetOrderRequest

	// 绑定URL参数（order_no）
	if err := c.ShouldBindUri(&pathReq); err != nil {
		response.BadRequest(c, "订单号格式错误: "+err.Error())
		return
	}
	req.OrderNo = pathReq.OrderNo

	// 绑定JSON请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 从 JWT Context 中获取当前操作用户ID
	operatorID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 调用Service层更新状态
	resp, err := h.orderService.UpdateOrderStatus(&req, operatorID)
	if err != nil {
		log.Printf("[UpdateOrderStatus] 错误: %v", err)

		// 根据错误类型返回不同响应
		errMsg := err.Error()
		switch {
		case errMsg == "订单不存在或版本已过期，请刷新后重试" || errMsg == "订单已被其他人修改，请刷新后重试":
			response.Error(c, 409, 409, errMsg) // 409 Conflict 乐观锁冲突
		case strings.HasPrefix(errMsg, "非法的状态流转"):
			response.BadRequest(c, errMsg)
		case errMsg == "报价金额必须大于0" || errMsg == "订单尚未报价" || errMsg == "最终成交价必须与画师报价一致" || errMsg == "取消订单必须填写原因":
			response.BadRequest(c, errMsg)
		case strings.HasPrefix(errMsg, "无权操作"):
			response.Error(c, http.StatusForbidden, 403, errMsg)
		default:
			response.InternalError(c, "更新订单状态失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "订单状态更新成功", resp)
}

// UpdatePayment 更新支付记录
// PATCH /api/v1/orders/:order_no/payment
func (h *OrderHandler) UpdatePayment(c *gin.Context) {
	var req dto.UpdatePaymentRequest
	var pathReq dto.GetOrderRequest

	// 绑定URL参数（order_no）
	if err := c.ShouldBindUri(&pathReq); err != nil {
		response.BadRequest(c, "订单号格式错误: "+err.Error())
		return
	}
	req.OrderNo = pathReq.OrderNo

	// 绑定JSON请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	operatorID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 调用Service层更新支付记录
	resp, err := h.orderService.UpdatePayment(&req, operatorID)
	if err != nil {
		log.Printf("[UpdatePayment] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "订单不存在":
			response.NotFound(c, errMsg)
		case errMsg == "订单已取消，无法更新支付记录":
			response.BadRequest(c, errMsg)
		case errMsg == "订单尚未确认最终价格" || errMsg == "支付金额超过订单待付金额" || errMsg == "支付流水号已存在且金额不一致":
			response.BadRequest(c, errMsg)
		case strings.HasPrefix(errMsg, "无权操作"):
			response.Error(c, http.StatusForbidden, 403, errMsg)
		case errMsg == "支付记录已被其他请求更新，请重试":
			response.Error(c, http.StatusConflict, 409, errMsg)
		default:
			response.InternalError(c, "更新支付记录失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "支付记录更新成功", resp)
}
