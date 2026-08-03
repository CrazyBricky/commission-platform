package dto

import (
	"github.com/crizybrick/commission-platform/internal/models"
)

// ==================== 我的委托列表 ====================

// GetMyOrdersRequest 获取我的委托列表请求（Query 参数）
type GetMyOrdersRequest struct {
	// 页码，默认 1
	Page int `form:"page" binding:"omitempty,gte=1"`
	// 每页数量，默认 10，最大 50
	PageSize int `form:"page_size" binding:"omitempty,gte=1,lte=50"`
	// 订单状态筛选（可选）
	Status models.OrderStatus `form:"status" binding:"omitempty,oneof=SUBMITTED QUOTED CONFIRMED IN_PROGRESS DRAFT_DELIVERED FINAL_DELIVERED COMPLETED CANCELLED"`
}

// SetDefaults 设置默认值
func (r *GetMyOrdersRequest) SetDefaults() {
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 {
		r.PageSize = 10
	}
}

// GetMyOrdersResponse 我的委托列表响应
type GetMyOrdersResponse struct {
	// 订单列表
	Orders []MyOrderItem `json:"orders"`
	// 分页信息
	Pagination PaginationInfo `json:"pagination"`
}

// MyOrderItem 订单列表项（简化版）
type MyOrderItem struct {
	OrderID       uint64               `json:"order_id"`
	OrderNo       string               `json:"order_no"`
	Status        models.OrderStatus   `json:"status"`
	StatusText    string               `json:"status_text"`
	OrderType     string               `json:"order_type"`
	Title         string               `json:"title"`
	FinalPrice    int64                `json:"final_price"`
	PaymentStatus models.PaymentStatus `json:"payment_status"`
	CreatedAt     string               `json:"created_at"`

	// 根据角色不同，显示对方信息
	// 如果是 CLIENT，显示 Artist 信息
	// 如果是 ARTIST，显示 Client 信息
	Counterparty CounterpartyInfo `json:"counterparty"`
}

// CounterpartyInfo 对方信息
type CounterpartyInfo struct {
	UID       int64  `json:"uid"` // 对外使用UID
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

// PaginationInfo 分页信息
type PaginationInfo struct {
	Total      int64 `json:"total"`       // 总记录数
	Page       int   `json:"page"`        // 当前页码
	PageSize   int   `json:"page_size"`   // 每页数量
	TotalPages int   `json:"total_pages"` // 总页数
}
