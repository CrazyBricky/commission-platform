package admin

import (
	"github.com/crizybrick/commission-platform/internal/dto"
)

// ==================== 更新用户角色 ====================

// UpdateUserRoleRequest 更新用户角色请求
type UpdateUserRoleRequest struct {
	// 目标角色（必填）
	Role string `json:"role" binding:"required,oneof=CLIENT ARTIST ADMIN"`
}

// UpdateUserRoleResponse 更新用户角色响应
type UpdateUserRoleResponse struct {
	Message string `json:"message"`
}

// ==================== 黑名单管理 ====================

// AddBlacklistRequest 添加黑名单请求
type AddBlacklistRequest struct {
	// 黑名单类型（必填）
	Type string `json:"type" binding:"required,oneof=EMAIL QQ"`
	// 具体的值（必填）
	Value string `json:"value" binding:"required,min=3,max=100"`
	// 拉黑原因（可选）
	Reason string `json:"reason,omitempty" binding:"omitempty,max=500"`
}

// AddBlacklistResponse 添加黑名单响应
type AddBlacklistResponse struct {
	Message string `json:"message"`
}

// BlacklistItem 黑名单项
type BlacklistItem struct {
	ID         uint64 `json:"id"`
	Type       string `json:"type"`
	Value      string `json:"value"`
	Reason     string `json:"reason,omitempty"`
	OperatorID int64  `json:"operator_id,omitempty"`
	CreatedAt  string `json:"created_at"`
}

// BlacklistListResponse 黑名单列表响应
type BlacklistListResponse struct {
	List       []BlacklistItem    `json:"list"`
	Pagination dto.PaginationInfo `json:"pagination"`
}

// RemoveBlacklistResponse 移除黑名单响应
type RemoveBlacklistResponse struct {
	Message string `json:"message"`
}

// ==================== 删除用户 ====================

// DeleteUserResponse 删除用户响应
type DeleteUserResponse struct {
	Message string `json:"message"`
}
