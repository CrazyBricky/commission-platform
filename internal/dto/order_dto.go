package dto

import (
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/crizybrick/commission-platform/internal/models"
)

// ==================== 提交委托请求 ====================

// SubmitCommissionRequest 提交委托请求参数（需登录）
type SubmitCommissionRequest struct {
	// 画师UID（必填）
	ArtistID int64 `json:"artist_id" binding:"required,gt=0"`

	// 订单类型（必填，如：头像、立绘、兽装）
	OrderType string `json:"order_type" binding:"required,max=50"`

	// 订单标题（必填）
	Title string `json:"title" binding:"required,min=2,max=200"`

	// 需求详细描述（必填）
	Description string `json:"description" binding:"required,min=10,max=5000"`

	// 参考图URL列表（可选）
	References []string `json:"references,omitempty" binding:"omitempty,max=9"`
}

// ValidateReferences accepts public HTTP(S) references and files returned by
// the local upload endpoint. Other schemes and crafted upload paths are denied.
func (r *SubmitCommissionRequest) ValidateReferences() error {
	for _, reference := range r.References {
		if !isAllowedReferenceURL(reference) {
			return fmt.Errorf("参考图地址不合法: %s", reference)
		}
	}
	return nil
}

func isAllowedReferenceURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || raw == "" || parsed.User != nil {
		return false
	}

	if parsed.IsAbs() {
		return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
	}

	if parsed.Scheme != "" || parsed.Host != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return false
	}

	decodedPath, err := url.PathUnescape(parsed.EscapedPath())
	if err != nil || decodedPath != parsed.Path || path.Clean(decodedPath) != decodedPath {
		return false
	}

	return isAllowedUploadedFilePath(decodedPath)
}

func isAllowedUploadedFilePath(raw string) bool {
	const uploadPrefix = "/uploads/files/"
	fileName := strings.TrimPrefix(raw, uploadPrefix)
	return fileName != raw && fileName != "" && !strings.Contains(fileName, "/")
}

// SubmitCommissionResponse 提交委托响应
type SubmitCommissionResponse struct {
	// 订单号
	OrderNo string `json:"order_no"`

	// 订单ID
	OrderID uint64 `json:"order_id"`

	// 订单状态
	Status models.OrderStatus `json:"status"`

	// 创建时间
	CreatedAt string `json:"created_at"`
}

// ==================== 订单查询请求/响应 ====================

// GetOrderRequest 查询订单请求参数（从URL路径获取）
type GetOrderRequest struct {
	OrderNo string `uri:"order_no" binding:"required,len=18,startswith=CO-"`
}

// OrderDetailResponse 订单详情响应
type OrderDetailResponse struct {
	// FULL 表示参与方/管理员可见的完整详情；PUBLIC 表示公开脱敏结果。
	DetailLevel string `json:"detail_level"`

	// 基础信息
	OrderID     uint64             `json:"order_id,omitempty"`
	OrderNo     string             `json:"order_no"`
	Status      models.OrderStatus `json:"status"`
	StatusText  string             `json:"status_text"`
	Version     int                `json:"version,omitempty"`
	OrderType   string             `json:"order_type,omitempty"`
	Title       string             `json:"title,omitempty"`
	Description string             `json:"description,omitempty"`
	References  []string           `json:"references,omitempty"`

	// 客户信息（脱敏处理）
	Client *ClientInfo `json:"client,omitempty"`

	// 画师信息
	Artist *ArtistInfo `json:"artist,omitempty"`

	// 价格信息
	QuotedPrice   int64                `json:"quoted_price,omitempty"`
	FinalPrice    int64                `json:"final_price,omitempty"`
	PaymentMode   models.PaymentMode   `json:"payment_mode,omitempty"`
	PaymentStatus models.PaymentStatus `json:"payment_status,omitempty"`
	PaidAmount    int64                `json:"paid_amount,omitempty"`

	// 时间线
	Timeline OrderTimeline `json:"timeline"`

	// 创建时间
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ClientInfo 客户信息（脱敏）
type ClientInfo struct {
	UID       int64  `json:"uid"` // 对外使用UID
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

// ArtistInfo 画师信息
type ArtistInfo struct {
	UID       int64  `json:"uid"` // 对外使用UID
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url,omitempty"`
	Verified  bool   `json:"verified"`
}

// OrderTimeline 订单时间线
type OrderTimeline struct {
	SubmittedAt      string `json:"submitted_at,omitempty"`
	QuotedAt         string `json:"quoted_at,omitempty"`
	ConfirmedAt      string `json:"confirmed_at,omitempty"`
	StartedAt        string `json:"started_at,omitempty"`
	DraftDeliveredAt string `json:"draft_delivered_at,omitempty"`
	FinalDeliveredAt string `json:"final_delivered_at,omitempty"`
	CompletedAt      string `json:"completed_at,omitempty"`
	CancelledAt      string `json:"cancelled_at,omitempty"`
}

// ==================== 其他辅助DTO ====================

// GenerateOrderNoRequest 生成订单号请求（内部使用）
type GenerateOrderNoRequest struct {
	Date string // 日期字符串，格式：20060102
}

// ==================== 更新订单状态 ====================

// UpdateOrderStatusRequest 更新订单状态请求
type UpdateOrderStatusRequest struct {
	// 订单号（从URL路径获取）
	OrderNo string `uri:"order_no" binding:"required,len=18,startswith=CO-"`

	// 目标状态（必填）
	TargetStatus models.OrderStatus `json:"target_status" binding:"required,oneof=SUBMITTED QUOTED CONFIRMED IN_PROGRESS DRAFT_DELIVERED FINAL_DELIVERED COMPLETED CANCELLED"`

	// 报价金额（当目标状态为 QUOTED 时必填，单位：分）
	QuotedPrice int64 `json:"quoted_price,omitempty" binding:"omitempty,gte=0"`

	// 最终成交价（当目标状态为 CONFIRMED 时必填，单位：分）
	// 服务端会使用画师报价作为最终成交价；该字段仅为兼容旧客户端保留。
	FinalPrice int64 `json:"final_price,omitempty" binding:"omitempty,gte=0"`

	// 取消原因（当目标状态为 CANCELLED 时必填）
	CancelReason string `json:"cancel_reason,omitempty" binding:"omitempty,max=500"`

	// 乐观锁版本号（必填）
	Version *int `json:"version" binding:"required,gte=0"`
}

// UpdateOrderStatusResponse 更新订单状态响应
type UpdateOrderStatusResponse struct {
	OrderNo   string             `json:"order_no"`
	OldStatus models.OrderStatus `json:"old_status"`
	NewStatus models.OrderStatus `json:"new_status"`
	UpdatedAt string             `json:"updated_at"`
	Version   int                `json:"version"`
}

// ==================== 更新支付记录 ====================

// UpdatePaymentRequest 更新支付记录请求
type UpdatePaymentRequest struct {
	// 订单号（从URL路径获取）
	OrderNo string `uri:"order_no" binding:"required,len=18,startswith=CO-"`

	// 本次支付金额（单位：分，必填）
	PayAmount int64 `json:"pay_amount" binding:"required,gt=0"`

	// 支付方式（可选，如：alipay, wechat, bank_transfer）
	PaymentMethod string `json:"payment_method,omitempty" binding:"omitempty,max=50"`

	// 支付流水号（可选）
	TransactionID string `json:"transaction_id,omitempty" binding:"omitempty,max=100"`
}

// UpdatePaymentResponse 更新支付记录响应
type UpdatePaymentResponse struct {
	OrderNo       string               `json:"order_no"`
	PaidAmount    int64                `json:"paid_amount"` // 累计已付金额
	FinalPrice    int64                `json:"final_price"` // 订单总价
	PaymentStatus models.PaymentStatus `json:"payment_status"`
	PaidAt        string               `json:"paid_at,omitempty"`
	IsFullyPaid   bool                 `json:"is_fully_paid"`
}

// ==================== 公开委托列表（游客浏览）====================

// PublicCommissionItem 公开的委托项（脱敏）
type PublicCommissionItem struct {
	// 订单号
	OrderNo string `json:"order_no"`

	// 订单状态
	Status models.OrderStatus `json:"status"`

	// 状态文本
	StatusText string `json:"status_text"`

	// 订单类型
	OrderType string `json:"order_type"`

	// 订单标题
	Title string `json:"title"`

	// 需求描述（已截断）
	Description string `json:"description"`

	// 创建时间
	CreatedAt string `json:"created_at"`

	// 画师信息
	Artist ArtistInfo `json:"artist,omitempty"`
}

// PublicCommissionsResponse 公开委托列表响应
type PublicCommissionsResponse struct {
	// 委托列表
	Commissions []PublicCommissionItem `json:"commissions"`

	// 总数
	Total int `json:"total"`
}
