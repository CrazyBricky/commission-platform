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

// ==================== 更新用户名录可见性 ====================

// UpdateUserDirectoryRequest 更新用户名录可见性请求
type UpdateUserDirectoryRequest struct {
	// 是否在画师名录中展示（必填）
	DirectoryVisible *bool `json:"directory_visible" binding:"required"`
}

// UpdateUserDirectoryResponse 更新用户名录可见性响应
type UpdateUserDirectoryResponse struct {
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

// ==================== 修改用户 Slug ====================

// UpdateUserSlugRequest 修改用户主页路径请求
type UpdateUserSlugRequest struct {
	// 主页路径标识（必填，2-50位小写字母/数字/下划线/中划线，允许纯数字以兼容 UID slug）
	Slug string `json:"slug" binding:"required,min=2,max=50"`
}

// ==================== 用户列表 ====================

// AdminUserItem 用户列表项
type AdminUserItem struct {
	UID              int64  `json:"uid"`
	Slug             string `json:"slug"`
	Role             string `json:"role"`
	Nickname         string `json:"nickname"`
	AvatarURL        string `json:"avatar_url,omitempty"`
	Email            string `json:"email,omitempty"`
	ArtistVerified   bool   `json:"artist_verified"`
	ArtistStatus     string `json:"artist_status"`
	DirectoryVisible bool   `json:"directory_visible"`
	IsActive         bool   `json:"is_active"`
	CreatedAt        string `json:"created_at"`
}

// AdminUserListResponse 用户列表响应
type AdminUserListResponse struct {
	List       []AdminUserItem    `json:"list"`
	Pagination dto.PaginationInfo `json:"pagination"`
}

// ==================== 删除用户 ====================

// DeleteUserResponse 删除用户响应
type DeleteUserResponse struct {
	Message string `json:"message"`
}

// ==================== 管理后台统计 ====================
// AdminStatsResponse 管理后台统计数据
type AdminStatsResponse struct {
	TotalUsers          int64 `json:"total_users"`
	ClientUsers         int64 `json:"client_users"`
	ArtistUsers         int64 `json:"artist_users"`
	AdminUsers          int64 `json:"admin_users"`
	PendingApplications int64 `json:"pending_applications"`
}
