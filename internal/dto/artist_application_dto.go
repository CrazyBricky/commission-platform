package dto

// ==================== 提交画师入驻申请 ====================

// SubmitArtistApplicationRequest 提交画师入驻申请请求
type SubmitArtistApplicationRequest struct {
	// 作品集链接列表（至少提供一个）
	PortfolioURLs []string `json:"portfolio_urls" binding:"required,min=1,max=10,dive,url,max=500"`
	// 申请理由/自我介绍（必填）
	ApplicationReason string `json:"application_reason" binding:"required,min=10,max=2000"`
}

// SubmitArtistApplicationResponse 提交画师入驻申请响应
type SubmitArtistApplicationResponse struct {
	Message string `json:"message"`
}

// ==================== 获取画师入驻申请列表 ====================

// GetArtistApplicationsResponse 画师入驻申请列表响应
type GetArtistApplicationsResponse struct {
	// 申请列表
	Applications []ArtistApplicationItem `json:"applications"`
	// 分页信息
	Pagination PaginationInfo `json:"pagination"`
}

// ArtistApplicationItem 画师申请项
type ArtistApplicationItem struct {
	// 用户UID
	UID int64 `json:"uid"`
	// 用户昵称
	Nickname string `json:"nickname"`
	// 用户邮箱
	Email string `json:"email,omitempty"`
	// 作品集链接
	PortfolioURLs []string `json:"portfolio_urls"`
	// 申请理由
	ApplicationReason string `json:"application_reason"`
	// 申请时间
	AppliedAt string `json:"applied_at"`
}

// ==================== 审批画师入驻申请 ====================

// ReviewArtistApplicationRequest 审批画师入驻申请请求
type ReviewArtistApplicationRequest struct {
	// 操作类型：APPROVE（通过）或 REJECT（拒绝）
	Action string `json:"action" binding:"required,oneof=APPROVE REJECT"`
	// 拒绝理由（仅在拒绝时必填）
	RejectReason string `json:"reject_reason,omitempty" binding:"omitempty,max=500"`
}

// ReviewArtistApplicationResponse 审批画师入驻申请响应
type ReviewArtistApplicationResponse struct {
	Message string `json:"message"`
}
