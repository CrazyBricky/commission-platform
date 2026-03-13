package dto

import "github.com/crizybrick/commission-platform/internal/models"

// ==================== 上传交付物 ====================

// UploadDeliverableRequest 上传交付物请求（multipart/form-data）
type UploadDeliverableRequest struct {
	// 交付阶段（必填）：DRAFT草稿, COLOR线稿/上色, FINAL成图
	Stage models.DeliverableStage `form:"stage" binding:"required,oneof=DRAFT COLOR FINAL"`
}

// UploadDeliverableResponse 上传交付物响应
type UploadDeliverableResponse struct {
	// 交付物ID
	ID uint64 `json:"id"`
	// 交付阶段
	Stage models.DeliverableStage `json:"stage"`
	// 原图URL（画师可见）
	OriginalURL string `json:"original_url,omitempty"`
	// 水印图URL（客户可见）
	WatermarkURL string `json:"watermark_url"`
	// 状态
	Status models.DeliverableStatus `json:"status"`
	// 创建时间
	CreatedAt string `json:"created_at"`
}

// ==================== 获取交付物列表 ====================

// GetDeliverablesResponse 获取交付物列表响应
type GetDeliverablesResponse struct {
	// 交付物列表
	Deliverables []DeliverableItem `json:"deliverables"`
}

// DeliverableItem 交付物列表项
type DeliverableItem struct {
	// 交付物ID
	ID uint64 `json:"id"`
	// 订单号
	OrderID string `json:"order_id"`
	// 交付阶段
	Stage models.DeliverableStage `json:"stage"`
	// 原图URL（根据权限可能为空）
	OriginalURL string `json:"original_url,omitempty"`
	// 水印图URL
	WatermarkURL string `json:"watermark_url"`
	// 状态
	Status models.DeliverableStatus `json:"status"`
	// 创建时间
	CreatedAt string `json:"created_at"`
	// 更新时间
	UpdatedAt string `json:"updated_at"`
}

// ==================== 更新交付物状态 ====================

// UpdateDeliverableStatusRequest 更新交付物状态请求
type UpdateDeliverableStatusRequest struct {
	// 新状态：ACCEPTED 或 REJECTED
	Status models.DeliverableStatus `json:"status" binding:"required,oneof=ACCEPTED REJECTED"`
}

// UpdateDeliverableStatusResponse 更新交付物状态响应
type UpdateDeliverableStatusResponse struct {
	Message string `json:"message"`
}
