package dto

// ==================== 获取个人信息 ====================

// GetProfileResponse 获取个人信息响应
type GetProfileResponse struct {
	UID          int64  `json:"uid"`
	Email        string `json:"email"`
	Nickname     string `json:"nickname"`
	AvatarURL    string `json:"avatar_url"`
	Role         string `json:"role"`
	Bio          string `json:"bio"`
	HasPassword  bool   `json:"has_password"` // 是否已设置密码
	ArtistStatus string `json:"artist_status,omitempty"`
	CreatedAt    string `json:"created_at"`
}

// ==================== 更新个人资料 ====================

// UpdateProfileRequest 更新个人资料请求
type UpdateProfileRequest struct {
	// 昵称（可选，最多50字符）
	Nickname string `json:"nickname,omitempty" binding:"omitempty,max=50"`
	// 头像URL（可选，最多500字符，支持完整URL或相对路径如 /uploads/xxx.jpg）
	AvatarURL string `json:"avatar_url,omitempty" binding:"omitempty,max=500"`
	// 个人简介（可选，最多500字符）
	Bio string `json:"bio,omitempty" binding:"omitempty,max=500"`
}

// UpdateProfileResponse 更新个人资料响应
type UpdateProfileResponse struct {
	Message string   `json:"message"`
	User    UserInfo `json:"user"`
}

// ==================== 修改/设置密码 ====================

// UpdatePasswordRequest 修改密码请求
type UpdatePasswordRequest struct {
	// 旧密码（未设置密码时可为空）
	OldPassword string `json:"old_password" binding:"max=20"`
	// 新密码（必填，6-20位）
	NewPassword string `json:"new_password" binding:"required,min=6,max=20"`
}

// UpdatePasswordResponse 修改密码响应
type UpdatePasswordResponse struct {
	Message string `json:"message"`
	// 是否是首次设置密码
	IsFirstSet bool `json:"is_first_set"`
}
