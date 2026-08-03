package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/crizybrick/commission-platform/internal/config"
	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/pkg/jwt"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// MeService 个人中心服务
type MeService struct {
	db  *gorm.DB
	rdb *redis.Client
	cfg *config.Config
}

// NewMeService 创建个人中心服务实例
func NewMeService(db *gorm.DB, rdb *redis.Client, cfg *config.Config) *MeService {
	return &MeService{db: db, rdb: rdb, cfg: cfg}
}

// GetMyOrders 获取我的委托列表
func (s *MeService) GetMyOrders(userID int64, role models.UserRole, req *dto.GetMyOrdersRequest) (*dto.GetMyOrdersResponse, error) {
	// 设置默认值
	req.SetDefaults()

	// 构建查询条件
	query := s.db.Model(&models.CommissionOrder{}).Preload("Client").Preload("Artist")

	// 根据角色筛选：CLIENT 查 ClientID，ARTIST 查 ArtistID
	switch role {
	case models.UserRoleClient:
		query = query.Where("client_id = ?", userID)
	case models.UserRoleArtist:
		query = query.Where("artist_id = ?", userID)
	default:
		// ADMIN 可以查所有，但这里限定只能查自己相关的
		query = query.Where("client_id = ? OR artist_id = ?", userID, userID)
	}

	// 状态筛选
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("查询订单总数失败: %w", err)
	}

	// 分页查询
	var orders []models.CommissionOrder
	offset := (req.Page - 1) * req.PageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&orders).Error; err != nil {
		return nil, fmt.Errorf("查询订单列表失败: %w", err)
	}

	// 组装响应
	orderItems := make([]dto.MyOrderItem, 0, len(orders))
	for _, order := range orders {
		item := dto.MyOrderItem{
			OrderID:       order.ID,
			OrderNo:       order.OrderNo,
			Status:        order.Status,
			StatusText:    getOrderStatusText(order.Status),
			OrderType:     order.OrderType,
			Title:         order.Title,
			FinalPrice:    order.FinalPrice,
			PaymentStatus: order.PaymentStatus,
			CreatedAt:     order.CreatedAt.Format(time.RFC3339),
		}

		// 根据角色显示对方信息
		switch role {
		case models.UserRoleClient:
			// 客户看画师信息
			item.Counterparty = dto.CounterpartyInfo{
				UID:       order.Artist.UID,
				Nickname:  order.Artist.Nickname,
				AvatarURL: order.Artist.AvatarURL,
			}
		case models.UserRoleArtist:
			// 画师看客户信息
			item.Counterparty = dto.CounterpartyInfo{
				UID:       order.Client.UID,
				Nickname:  order.Client.Nickname,
				AvatarURL: order.Client.AvatarURL,
			}
		}

		orderItems = append(orderItems, item)
	}

	// 计算总页数
	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	return &dto.GetMyOrdersResponse{
		Orders: orderItems,
		Pagination: dto.PaginationInfo{
			Total:      total,
			Page:       req.Page,
			PageSize:   req.PageSize,
			TotalPages: totalPages,
		},
	}, nil
}

// ==================== 个人资料 ====================

// GetMe 获取当前用户完整信息（models.User 的 PasswordHash 带 json:"-"，序列化不含密码）
func (s *MeService) GetMe(userID int64) (*models.User, error) {
	var user models.User
	if err := s.db.Where("uid = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}
	return &user, nil
}

// UpdateMe 更新个人资料，仅允许白名单字段（slug 在 handler 层明确拒绝）
func (s *MeService) UpdateMe(userID int64, updates map[string]interface{}) (*models.User, error) {
	var user models.User
	if err := s.db.Where("uid = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	if len(updates) > 0 {
		if err := s.db.Model(&user).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("更新资料失败: %w", err)
		}
		// 重新查询获取最新数据
		if err := s.db.Where("uid = ?", userID).First(&user).Error; err != nil {
			return nil, fmt.Errorf("查询用户失败: %w", err)
		}
	}

	return &user, nil
}

// UpdateArtistProfile 更新画师资料，仅更新传入的白名单字段
// 价格区间校验：与库中现值合并后，要求 0 <= min <= max
func (s *MeService) UpdateArtistProfile(userID int64, updates map[string]interface{}) (*models.User, error) {
	var user models.User
	if err := s.db.Where("uid = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	// 价格区间校验：未传入的一侧使用库中现值合并比较
	newMin := user.PriceRangeMin
	newMax := user.PriceRangeMax
	if v, ok := updates["price_range_min"].(int64); ok {
		newMin = v
	}
	if v, ok := updates["price_range_max"].(int64); ok {
		newMax = v
	}
	if newMax < newMin {
		return nil, fmt.Errorf("价格区间下限不能大于上限")
	}

	if len(updates) > 0 {
		if err := s.db.Model(&user).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("更新画师资料失败: %w", err)
		}
		// 重新查询获取最新数据
		if err := s.db.Where("uid = ?", userID).First(&user).Error; err != nil {
			return nil, fmt.Errorf("查询用户失败: %w", err)
		}
	}

	return &user, nil
}

// DeleteMe 注销账号：软删除用户（GORM DeletedAt）并将 is_active 置 false
func (s *MeService) DeleteMe(userID int64) error {
	var user models.User
	if err := s.db.Where("uid = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("用户不存在")
		}
		return fmt.Errorf("查询用户失败: %w", err)
	}

	// 先停用账号，再软删除
	if err := s.db.Model(&user).Update("is_active", false).Error; err != nil {
		return fmt.Errorf("停用账号失败: %w", err)
	}
	if err := s.db.Delete(&user).Error; err != nil {
		return fmt.Errorf("注销账号失败: %w", err)
	}

	return nil
}

// ==================== 画师入驻申请 ====================

// SubmitArtistApplication 提交画师入驻申请
func (s *MeService) SubmitArtistApplication(userID int64, req *dto.SubmitArtistApplicationRequest) error {
	// 查询用户当前状态
	var user models.User
	if err := s.db.Where("uid = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("用户不存在")
		}
		return fmt.Errorf("查询用户失败: %w", err)
	}

	// 检查当前申请状态
	switch user.ArtistStatus {
	case models.ArtistStatusPending:
		return fmt.Errorf("您的申请正在审核中，请勿重复提交")
	case models.ArtistStatusApproved:
		return fmt.Errorf("您已经是画师，无需重复申请")
	case models.ArtistStatusRejected:
		// 被拒绝后可以重新申请，继续处理
	}

	// 序列化作品集链接
	portfolioJSON, err := json.Marshal(req.PortfolioURLs)
	if err != nil {
		return fmt.Errorf("序列化作品集链接失败: %w", err)
	}

	// 更新用户申请信息
	updates := map[string]interface{}{
		"artist_status":      models.ArtistStatusPending,
		"portfolio_urls":     string(portfolioJSON),
		"application_reason": req.ApplicationReason,
		"reject_reason":      "", // 清空之前的拒绝理由
	}

	if err := s.db.Model(&user).Updates(updates).Error; err != nil {
		return fmt.Errorf("提交申请失败: %w", err)
	}

	return nil
}

// ==================== 个人中心 - 个人信息管理 ====================

// GetProfile 获取用户个人信息
func (s *MeService) GetProfile(userID int64) (*dto.GetProfileResponse, error) {
	var user models.User
	if err := s.db.Where("uid = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	// 判断是否有密码
	hasPassword := user.PasswordHash != ""

	// 获取邮箱（指针类型处理）
	email := ""
	if user.Email != nil {
		email = *user.Email
	}

	return &dto.GetProfileResponse{
		UID:          user.UID,
		Email:        email,
		Nickname:     user.Nickname,
		AvatarURL:    user.AvatarURL,
		Role:         string(user.Role),
		Bio:          user.Bio,
		HasPassword:  hasPassword,
		ArtistStatus: string(user.ArtistStatus),
		CreatedAt:    user.CreatedAt.Format(time.RFC3339),
	}, nil
}

// UpdateProfile 更新用户个人资料
func (s *MeService) UpdateProfile(userID int64, req *dto.UpdateProfileRequest) (*dto.UpdateProfileResponse, error) {
	// 查询用户
	var user models.User
	if err := s.db.Where("uid = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	// 构建更新字段
	updates := make(map[string]interface{})
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.AvatarURL != "" {
		updates["avatar_url"] = req.AvatarURL
	}
	if req.Bio != "" {
		updates["bio"] = req.Bio
	}

	// 执行更新
	if len(updates) > 0 {
		if err := s.db.Model(&user).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("更新资料失败: %w", err)
		}
	}

	// 重新查询获取最新数据
	if err := s.db.Where("uid = ?", userID).First(&user).Error; err != nil {
		return nil, fmt.Errorf("查询更新后用户失败: %w", err)
	}

	// 组装响应
	email := ""
	if user.Email != nil {
		email = *user.Email
	}

	return &dto.UpdateProfileResponse{
		Message: "个人资料更新成功",
		User: dto.UserInfo{
			UID:       user.UID,
			Email:     email,
			Nickname:  user.Nickname,
			AvatarURL: user.AvatarURL,
			Role:      user.Role,
		},
	}, nil
}

// UpdatePassword 修改/设置密码
// 如果用户当前没有密码（验证码注册），则跳过旧密码验证
func (s *MeService) UpdatePassword(userID int64, req *dto.UpdatePasswordRequest) (*dto.UpdatePasswordResponse, error) {
	// 查询用户
	var user models.User
	if err := s.db.Where("uid = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	// 判断是否是首次设置密码
	isFirstSet := user.PasswordHash == ""

	// 如果不是首次设置，需要验证旧密码
	if !isFirstSet {
		if req.OldPassword == "" {
			return nil, fmt.Errorf("请输入旧密码")
		}
		// 验证旧密码
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
			return nil, fmt.Errorf("旧密码错误")
		}
	}

	// 新密码不能和旧密码相同
	if !isFirstSet {
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.NewPassword)); err == nil {
			return nil, fmt.Errorf("新密码不能与旧密码相同")
		}
	}

	// 生成新密码哈希
	newPasswordHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	// 更新密码
	if err := s.db.Model(&user).Update("password_hash", string(newPasswordHash)).Error; err != nil {
		return nil, fmt.Errorf("密码更新失败: %w", err)
	}

	return &dto.UpdatePasswordResponse{
		Message:    "密码更新成功",
		IsFirstSet: isFirstSet,
	}, nil
}

// ==================== QQ 登录/绑定 ====================

// QQAuthURL 获取QQ授权URL
func (s *MeService) QQAuthURL(state string) string {
	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("client_id", s.cfg.QQ.AppID)
	params.Set("redirect_uri", s.cfg.QQ.RedirectURI)
	params.Set("state", state)
	params.Set("scope", "get_user_info")

	return fmt.Sprintf("https://graph.qq.com/oauth2.0/authorize?%s", params.Encode())
}

// QQCallback QQ登录回调处理
// bindUserID: 如果大于0，表示是绑定操作；否则是登录操作
func (s *MeService) QQCallback(code string, bindUserID int64) (*dto.QQLoginResponse, error) {
	// 1. 用 code 换取 access_token
	accessToken, err := s.getQQAccessToken(code)
	if err != nil {
		return nil, fmt.Errorf("获取QQ access_token失败: %w", err)
	}

	// 2. 用 access_token 获取 openid
	openid, err := s.getQQOpenID(accessToken)
	if err != nil {
		return nil, fmt.Errorf("获取QQ openid失败: %w", err)
	}

	// 3. 判断是绑定还是登录
	if bindUserID > 0 {
		// 绑定操作
		return nil, s.bindQQ(bindUserID, openid)
	}

	// 4. 登录操作：查询是否已有该QQ绑定的用户
	var user models.User
	err = s.db.Where("qq_openid = ?", openid).First(&user).Error

	if err == nil {
		// 找到用户，直接登录
		return s.generateQQLoginResponse(&user, false)
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	// 5. 未找到用户，自动注册
	// 获取QQ用户信息
	qqUserInfo, err := s.getQQUserInfo(accessToken, openid)
	if err != nil {
		// 获取QQ用户信息失败，使用默认信息
		qqUserInfo = &dto.QQUserInfo{
			OpenID:   openid,
			Nickname: "QQ用户_" + openid[:8],
			Avatar:   "",
		}
	}

	// 生成新用户
	newUser, err := s.createUserFromQQ(qqUserInfo)
	if err != nil {
		return nil, fmt.Errorf("创建用户失败: %w", err)
	}

	return s.generateQQLoginResponse(newUser, true)
}

// getQQAccessToken 用code换取access_token
func (s *MeService) getQQAccessToken(code string) (string, error) {
	params := url.Values{}
	params.Set("grant_type", "authorization_code")
	params.Set("client_id", s.cfg.QQ.AppID)
	params.Set("client_secret", s.cfg.QQ.AppKey)
	params.Set("code", code)
	params.Set("redirect_uri", s.cfg.QQ.RedirectURI)

	resp, err := http.Get(fmt.Sprintf("https://graph.qq.com/oauth2.0/token?%s", params.Encode()))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// QQ返回的是 callback(...) 格式，需要解析
	bodyStr := string(body)
	// 解析 access_token=xxx&expires_in=xxx
	values, err := url.ParseQuery(bodyStr)
	if err != nil {
		return "", err
	}

	accessToken := values.Get("access_token")
	if accessToken == "" {
		return "", fmt.Errorf("获取access_token失败: %s", bodyStr)
	}

	return accessToken, nil
}

// getQQOpenID 用access_token获取openid
func (s *MeService) getQQOpenID(accessToken string) (string, error) {
	resp, err := http.Get(fmt.Sprintf("https://graph.qq.com/oauth2.0/me?access_token=%s", accessToken))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	bodyStr := string(body)

	// 解析 callback({"client_id":"xxx","openid":"xxx"})
	// 去掉 callback() 包裹
	if len(bodyStr) > 9 && bodyStr[:9] == "callback(" {
		bodyStr = bodyStr[9 : len(bodyStr)-3]
	}

	var result struct {
		ClientID string `json:"client_id"`
		OpenID   string `json:"openid"`
	}
	if err := json.Unmarshal([]byte(bodyStr), &result); err != nil {
		return "", err
	}

	return result.OpenID, nil
}

// getQQUserInfo 获取QQ用户信息
func (s *MeService) getQQUserInfo(accessToken, openid string) (*dto.QQUserInfo, error) {
	url := fmt.Sprintf("https://graph.qq.com/user/get_user_info?access_token=%s&oauth_consumer_key=%s&openid=%s",
		accessToken, s.cfg.QQ.AppID, openid)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result dto.QQUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	result.OpenID = openid
	return &result, nil
}

// bindQQ 绑定QQ到现有用户
func (s *MeService) bindQQ(userID int64, openid string) error {
	// 检查该QQ是否已被其他用户绑定
	var existingUser models.User
	err := s.db.Where("qq_openid = ?", openid).First(&existingUser).Error
	if err == nil {
		return fmt.Errorf("该QQ账号已被其他用户绑定")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("查询失败: %w", err)
	}

	// 绑定到当前用户
	if err := s.db.Model(&models.User{}).Where("uid = ?", userID).Update("qq_openid", openid).Error; err != nil {
		return fmt.Errorf("绑定失败: %w", err)
	}

	return nil
}

// createUserFromQQ 根据QQ信息创建新用户
func (s *MeService) createUserFromQQ(qqInfo *dto.QQUserInfo) (*models.User, error) {
	// 生成UID
	uid := s.generateUserUID()

	// 生成默认昵称（如果QQ昵称为空）
	nickname := qqInfo.Nickname
	if nickname == "" {
		nickname = fmt.Sprintf("用户_%d", uid%10000)
	}

	user := models.User{
		UID:       uid,
		Role:      models.UserRoleClient,
		Nickname:  nickname,
		Slug:      fmt.Sprintf("user_%d", uid),
		AvatarURL: qqInfo.Avatar,
		QQOpenID:  &qqInfo.OpenID,
		IsActive:  true,
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// generateUserUID 生成用户UID
func (s *MeService) generateUserUID() int64 {
	// 格式：YYMMDD + 4位随机数
	datePrefix := time.Now().Format("060102")
	randomSuffix := rand.Intn(9000) + 1000

	uid, _ := strconv.ParseInt(fmt.Sprintf("%s%d", datePrefix, randomSuffix), 10, 64)

	// 检查是否重复
	var count int64
	s.db.Model(&models.User{}).Where("uid = ?", uid).Count(&count)
	if count > 0 {
		// 递归重新生成
		return s.generateUserUID()
	}

	return uid
}

// generateQQLoginResponse 生成QQ登录响应
func (s *MeService) generateQQLoginResponse(user *models.User, isNew bool) (*dto.QQLoginResponse, error) {
	// 更新最后登录时间
	now := time.Now()
	s.db.Model(user).Update("last_login_at", &now)

	// 生成JWT Token
	tokenPair, err := jwt.GenerateTokenPair(user.UID, user.Role, nil)
	if err != nil {
		return nil, fmt.Errorf("生成Token失败: %w", err)
	}

	email := ""
	if user.Email != nil {
		email = *user.Email
	}

	return &dto.QQLoginResponse{
		IsNewUser: isNew,
		User: dto.UserInfo{
			UID:       user.UID,
			Email:     email,
			Nickname:  user.Nickname,
			AvatarURL: user.AvatarURL,
			Role:      user.Role,
		},
		Tokens: dto.TokenPair{
			AccessToken:  tokenPair.AccessToken,
			RefreshToken: tokenPair.RefreshToken,
			ExpiresIn:    tokenPair.ExpiresIn,
		},
		LoginType: "qq",
	}, nil
}

// ==================== 账号注销 ====================

// DeleteAccount 注销账号（软删除）- 使用邮箱验证码验证
func (s *MeService) DeleteAccount(userID int64, req *dto.DeleteAccountRequest) error {
	// 查询用户
	var user models.User
	if err := s.db.Where("uid = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("用户不存在")
		}
		return fmt.Errorf("查询用户失败: %w", err)
	}

	// 获取用户邮箱
	if user.Email == nil || *user.Email == "" {
		return fmt.Errorf("用户邮箱不存在，无法验证身份")
	}
	userEmail := *user.Email

	// 验证邮箱验证码
	ctx := context.Background()
	codeKey := fmt.Sprintf("%s%s", EmailCodeKeyPrefix, userEmail)
	storedCode, err := s.rdb.Get(ctx, codeKey).Result()
	if err == redis.Nil {
		return fmt.Errorf("验证码已过期或不存在，请重新获取")
	}
	if err != nil {
		return fmt.Errorf("验证验证码失败: %w", err)
	}
	if storedCode != req.Code {
		return fmt.Errorf("验证码错误")
	}

	// 验证成功，删除验证码（一次性使用）
	s.rdb.Del(ctx, codeKey)

	// 软删除用户（GORM的Delete会自动设置DeletedAt）
	if err := s.db.Delete(&user).Error; err != nil {
		return fmt.Errorf("注销失败: %w", err)
	}

	// 将用户的其他数据匿名化
	updates := map[string]interface{}{
		"nickname":   "已注销用户",
		"avatar_url": "",
		"bio":        "",
		"email":      nil,
		"phone":      nil,
		"qq_openid":  nil,
		"is_active":  false,
	}

	s.db.Model(&user).Updates(updates)

	return nil
}
