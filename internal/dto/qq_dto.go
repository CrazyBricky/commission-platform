package dto

// ==================== QQ 登录/绑定 ====================

// QQCallbackRequest QQ登录回调请求（Query参数）
type QQCallbackRequest struct {
	// 授权码
	Code string `form:"code" binding:"required"`
	// 状态码（可选，用于防止CSRF）
	State string `form:"state,omitempty"`
}

// QQLoginResponse QQ登录响应
type QQLoginResponse struct {
	// 是否为新用户
	IsNewUser bool `json:"is_new_user"`
	// 用户信息
	User UserInfo `json:"user"`
	// JWT Token对
	Tokens TokenPair `json:"tokens"`
	// 登录方式
	LoginType string `json:"login_type"`
}

// QQBindResponse QQ绑定响应
type QQBindResponse struct {
	Message string `json:"message"`
	// 绑定的QQ OpenID（脱敏显示）
	QQOpenID string `json:"qq_openid,omitempty"`
}

// QQAuthURLResponse QQ授权URL响应
type QQAuthURLResponse struct {
	// QQ授权页面URL
	AuthURL string `json:"auth_url"`
}

// QQUserInfo QQ用户信息（从QQ获取）
type QQUserInfo struct {
	OpenID   string `json:"openid"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"figureurl_qq_2"` // 100x100头像
	Gender   string `json:"gender"`
}

// ==================== 账号注销 ====================

// DeleteAccountRequest 注销账号请求（改为邮箱验证码验证）
type DeleteAccountRequest struct {
	// 邮箱验证码（必填）
	Code string `json:"code" binding:"required,len=6"`
	// 注销原因（可选）
	Reason string `json:"reason,omitempty"`
}

// DeleteAccountResponse 注销账号响应
type DeleteAccountResponse struct {
	Message string `json:"message"`
}
