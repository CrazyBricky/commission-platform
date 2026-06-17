package service

import (
	"context"
	cRand "crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	mRand "math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/pkg/email"
	"github.com/crizybrick/commission-platform/internal/pkg/jwt"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	// EmailCodeKeyPrefix Redis 中验证码的 Key 前缀
	EmailCodeKeyPrefix = "email_code:"
	// EmailCodeExpiry 验证码有效期（5分钟）
	EmailCodeExpiry = 5 * time.Minute
	// EmailCodeSendCooldown 发送验证码的冷却时间（60秒）
	EmailCodeSendCooldown = 60 * time.Second
)

// AuthService 认证服务
type AuthService struct {
	db  *gorm.DB
	rdb *redis.Client
}

// NewAuthService 创建认证服务实例
func NewAuthService(db *gorm.DB, rdb *redis.Client) *AuthService {
	return &AuthService{db: db, rdb: rdb}
}

// ==================== 邮箱验证码 ====================

// SendEmailCode 发送邮箱验证码
func (s *AuthService) SendEmailCode(req *dto.SendEmailCodeRequest) (*dto.SendEmailCodeResponse, error) {
	// 🔥 检查 Redis 是否可用
	if s.rdb == nil {
		return nil, fmt.Errorf("验证码服务暂不可用（Redis 未连接）")
	}
	
	ctx := context.Background()
	recipientEmail := req.Email

	// 0. 黑名单风控检查
	var blacklist models.Blacklist
	if err := s.db.Where("type = ? AND value = ?", models.BlacklistTypeEmail, recipientEmail).First(&blacklist).Error; err == nil {
		// 在黑名单中
		return nil, fmt.Errorf("抱歉，该账号存在违规行为，已被平台限制注册/登录")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		// 查询出错
		return nil, fmt.Errorf("风控检查失败: %w", err)
	}

	// 1. 检查发送冷却时间
	cooldownKey := fmt.Sprintf("%s:cooldown:%s", EmailCodeKeyPrefix, recipientEmail)
	exists, err := s.rdb.Exists(ctx, cooldownKey).Result()
	if err != nil {
		return nil, fmt.Errorf("Redis 操作失败: %w", err)
	}
	if exists > 0 {
		// 获取剩余过期时间
		ttl, _ := s.rdb.TTL(ctx, cooldownKey).Result()
		return &dto.SendEmailCodeResponse{
			Sent:       false,
			Message:    "发送过于频繁，请稍后再试",
			RetryAfter: int(ttl.Seconds()),
		}, nil
	}

	// 2. 生成 6 位随机验证码
	code, err := generateRandomCode(6)
	if err != nil {
		return nil, fmt.Errorf("生成验证码失败: %w", err)
	}

	// 3. 存入 Redis（5分钟过期）
	codeKey := fmt.Sprintf("%s%s", EmailCodeKeyPrefix, recipientEmail)
	if err := s.rdb.Set(ctx, codeKey, code, EmailCodeExpiry).Err(); err != nil {
		return nil, fmt.Errorf("存储验证码失败: %w", err)
	}

	// 4. 设置冷却时间
	s.rdb.Set(ctx, cooldownKey, "1", EmailCodeSendCooldown)

	// 5. 检查邮件服务是否已配置
	emailCfg := email.GetConfig()
	if emailCfg.APIKey == "" || emailCfg.FromEmail == "" {
		return nil, fmt.Errorf("邮件服务未配置")
	}

	// 6. 发送真实邮件（异步）
	go func(to, verificationCode string) {
		if err := email.SendVerificationCode(to, verificationCode, 5); err != nil {
			// 邮件发送失败不影响业务，记录日志即可
			fmt.Printf("❌ 邮件发送失败: %v\n", err)
		}
	}(recipientEmail, code)

	return &dto.SendEmailCodeResponse{
		Sent:    true,
		Message: "验证码已发送，请查收邮件",
	}, nil
}

// VerifyCode 校验验证码并登录/自动注册（一次性使用）
// - 验证邮箱验证码
// - 如果用户不存在，自动创建新用户（密码为空，需后续设置）
// - 如果用户存在，直接登录
// - 下发 JWT Token
// 该方法是 /verify-code 端点的实际实现。
func (s *AuthService) VerifyCode(req *dto.VerifyCodeRequest) (*dto.VerifyCodeResponse, error) {
	loginReq := &dto.LoginByCodeRequest{
		Email: req.Email,
		Code:  req.Code,
	}
	resp, err := s.LoginByCode(loginReq)
	if err != nil {
		return nil, err
	}

	return &dto.VerifyCodeResponse{
		IsNewUser: resp.IsNewUser,
		User:      resp.User,
		Tokens:    resp.Tokens,
	}, nil
}

// ==================== 双模登录：验证码登录/自动注册 ====================

// LoginByCode 验证码快捷登录/自动注册
// - 验证邮箱验证码
// - 如果用户不存在，自动创建新用户（密码为空，需后续设置）
// - 如果用户存在，直接登录
// - 下发 JWT Token
func (s *AuthService) LoginByCode(req *dto.LoginByCodeRequest) (*dto.LoginByCodeResponse, error) {
	// 🔥 检查 Redis 是否可用
	if s.rdb == nil {
		return nil, fmt.Errorf("验证码服务暂不可用（Redis 未连接）")
	}
	
	ctx := context.Background()
	email := req.Email
	code := req.Code

	// 0. 黑名单风控检查
	var blacklist models.Blacklist
	if err := s.db.Where("type = ? AND value = ?", models.BlacklistTypeEmail, email).First(&blacklist).Error; err == nil {
		// 在黑名单中
		return nil, fmt.Errorf("抱歉，该账号存在违规行为，已被平台限制注册/登录")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		// 查询出错
		return nil, fmt.Errorf("风控检查失败: %w", err)
	}

	// 1. 验证验证码
	codeKey := fmt.Sprintf("%s%s", EmailCodeKeyPrefix, email)
	storedCode, err := s.rdb.Get(ctx, codeKey).Result()
	if err == redis.Nil {
		return nil, fmt.Errorf("验证码已过期或不存在")
	}
	if err != nil {
		return nil, fmt.Errorf("验证验证码失败: %w", err)
	}
	if storedCode != code {
		return nil, fmt.Errorf("验证码错误")
	}

	// 验证成功，删除验证码（一次性使用）
	s.rdb.Del(ctx, codeKey)

	// 2. 查询用户是否存在
	var user models.User
	err = s.db.Where("email = ?", &email).First(&user).Error

	isNewUser := false

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 用户不存在，创建新用户
			isNewUser = true

			// 生成唯一的UID（日期+随机数格式：YYMMDDxxxx）
			uid := generateUserUID(s.db)

			// 如果没有提供昵称，生成默认昵称（用户_ + UID后四位）
			nickname := req.Nickname
			if nickname == "" {
				nickname = generateUserNickname(uid)
			}

			// Email转为指针类型
			emailPtr := &email

			user = models.User{
				Role:     models.UserRoleClient, // 默认角色为普通用户（CLIENT）
				UID:      uid,
				Email:    emailPtr,
				Nickname: nickname,
				Slug:     fmt.Sprintf("user_%d", uid), // 生成唯一 slug，避免唯一索引冲突
				IsActive: true,
				// CommissionOpen 默认 false，申请成为画师后才开放
			}

			if err := s.db.Create(&user).Error; err != nil {
				return nil, fmt.Errorf("创建用户失败: %w", err)
			}
		} else {
			return nil, fmt.Errorf("查询用户失败: %w", err)
		}
	}

	// 3. 更新最后登录时间
	now := time.Now()
	s.db.Model(&user).Update("last_login_at", &now)

	// 4. 生成 JWT Token 对（使用UID作为用户标识）
	tokenPair, err := jwt.GenerateTokenPair(user.UID, user.Role, nil)
	if err != nil {
		return nil, fmt.Errorf("生成 Token 失败: %w", err)
	}

	// 5. 组装响应
	// 处理Email指针类型
	emailStr := ""
	if user.Email != nil {
		emailStr = *user.Email
	}

	resp := &dto.LoginByCodeResponse{
		IsNewUser: isNewUser,
		User: dto.UserInfo{
			// 注意：对外绝不暴露底层自增ID，只返回UID
			UID:       user.UID,
			Email:     emailStr,
			Nickname:  user.Nickname,
			AvatarURL: user.AvatarURL,
			Role:      user.Role,
		},
		Tokens: dto.TokenPair{
			AccessToken:  tokenPair.AccessToken,
			RefreshToken: tokenPair.RefreshToken,
			ExpiresIn:    tokenPair.ExpiresIn,
		},
	}

	return resp, nil
}

// RegisterOrLogin 注册或登录（已废弃，保留兼容）
// Deprecated: 使用 LoginByCode 替代
func (s *AuthService) RegisterOrLogin(req *dto.RegisterOrLoginRequest) (*dto.RegisterOrLoginResponse, error) {
	resp, err := s.LoginByCode((*dto.LoginByCodeRequest)(req))
	if err != nil {
		return nil, err
	}
	return (*dto.RegisterOrLoginResponse)(resp), nil
}

// RefreshToken 刷新 Token
func (s *AuthService) RefreshToken(req *dto.RefreshTokenRequest) (*dto.RefreshTokenResponse, error) {
	// 调用 JWT 工具刷新 Token
	tokenPair, err := jwt.RefreshToken(req.RefreshToken, nil)
	if err != nil {
		return nil, err
	}

	return &dto.RefreshTokenResponse{
		Tokens: dto.TokenPair{
			AccessToken:  tokenPair.AccessToken,
			RefreshToken: tokenPair.RefreshToken,
			ExpiresIn:    tokenPair.ExpiresIn,
		},
	}, nil
}

// ==================== 辅助函数 ====================

// generateRandomCode 生成指定长度的随机数字验证码
func generateRandomCode(length int) (string, error) {
	const digits = "0123456789"
	result := make([]byte, length)
	for i := range result {
		num, err := cRand.Int(cRand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		result[i] = digits[num.Int64()]
	}
	return string(result), nil
}

// generateUserNickname 根据UID生成默认昵称
// 格式：用户_ + UID后四位（例如：用户_9187）
func generateUserNickname(uid int64) string {
	// 获取UID后四位
	uidStr := fmt.Sprintf("%d", uid)
	if len(uidStr) >= 4 {
		uidStr = uidStr[len(uidStr)-4:]
	}
	return fmt.Sprintf("用户_%s", uidStr)
}

// generateUserUID 生成带有日期规律的高级UID
// 格式：YYMMDD (6位日期) + 4位随机数 = 10位数字
// 例如：2026年3月12日注册，生成的UID可能是 2603125678
func generateUserUID(db *gorm.DB) int64 {
	for {
		// 1. 获取当前时间的 YYMMDD 格式（6位）
		datePrefix := time.Now().Format("060102") // 例如：260312

		// 2. 生成 1000~9999 之间的随机数（4位）
		randomSuffix := mRand.Intn(9000) + 1000 // 1000~9999

		// 3. 拼接成完整UID字符串并转换为int64
		uidStr := fmt.Sprintf("%s%d", datePrefix, randomSuffix)
		uid := int64(0)
		fmt.Sscanf(uidStr, "%d", &uid)

		// 4. 防撞查询：检查数据库是否已存在该UID
		var existingUser models.User
		err := db.Where("uid = ?", uid).First(&existingUser).Error

		if err != nil {
			// 查询出错或记录不存在（gorm.ErrRecordNotFound）
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// UID可用，直接返回
				return uid
			}
			// 其他数据库错误，记录日志但继续尝试生成
			fmt.Printf("查询UID是否存在时出错: %v，重新生成...\n", err)
			continue
		}

		// UID已存在，继续循环重新生成
		fmt.Printf("UID %d 已存在，重新生成...\n", uid)
	}
}

// ParseUserContactInfo 解析用户联系方式（从JSON字符串）
func ParseUserContactInfo(contactInfo string) (map[string]string, error) {
	if contactInfo == "" {
		return make(map[string]string), nil
	}

	var result map[string]string
	if err := json.Unmarshal([]byte(contactInfo), &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ==================== 设置密码 ====================

// SetPassword 设置用户密码
// 使用 bcrypt 对密码进行 Hash 加密
func (s *AuthService) SetPassword(userUID int64, req *dto.SetPasswordRequest) error {
	// 1. 查询用户
	var user models.User
	if err := s.db.Where("uid = ?", userUID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("用户不存在")
		}
		return fmt.Errorf("查询用户失败: %w", err)
	}

	// 2. 使用 bcrypt 生成密码 Hash
	// bcrypt.DefaultCost 为 10，生成结果约 60 字符
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	// 3. 更新用户密码
	if err := s.db.Model(&user).Update("password_hash", string(passwordHash)).Error; err != nil {
		return fmt.Errorf("更新密码失败: %w", err)
	}

	return nil
}

// ==================== 双模登录：密码登录 ====================

// LoginByPassword 邮箱密码登录
// - 验证邮箱格式
// - 查询用户并比对密码哈希
// - 成功则返回 JWT Token
func (s *AuthService) LoginByPassword(req *dto.LoginByPasswordRequest) (*dto.LoginByPasswordResponse, error) {
	email := req.Email
	password := req.Password

	// 0. 黑名单风控检查
	var blacklist models.Blacklist
	if err := s.db.Where("type = ? AND value = ?", models.BlacklistTypeEmail, email).First(&blacklist).Error; err == nil {
		return nil, fmt.Errorf("抱歉，该账号存在违规行为，已被平台限制登录")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("风控检查失败: %w", err)
	}

	// 1. 查询用户
	var user models.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	// 2. 检查密码是否为空
	if user.PasswordHash == "" {
		return nil, fmt.Errorf("密码为空")
	}

	// 3. 校验密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, fmt.Errorf("密码错误")
	}

	// 4. 更新最后登录时间
	now := time.Now()
	s.db.Model(&user).Update("last_login_at", &now)

	// 5. 生成 JWT Token 对
	tokenPair, err := jwt.GenerateTokenPair(user.UID, user.Role, nil)
	if err != nil {
		return nil, fmt.Errorf("生成 Token 失败: %w", err)
	}

	// 6. 组装响应
	emailStr := ""
	if user.Email != nil {
		emailStr = *user.Email
	}

	return &dto.LoginByPasswordResponse{
		User: dto.UserInfo{
			UID:       user.UID,
			Email:     emailStr,
			Nickname:  user.Nickname,
			AvatarURL: user.AvatarURL,
			Role:      user.Role,
		},
		Tokens: dto.TokenPair{
			AccessToken:  tokenPair.AccessToken,
			RefreshToken: tokenPair.RefreshToken,
			ExpiresIn:    tokenPair.ExpiresIn,
		},
	}, nil
}

// PasswordLogin 多维账号密码登录（已废弃，保留兼容）
// Deprecated: 使用 LoginByPassword 替代
func (s *AuthService) PasswordLogin(req *dto.OldPasswordLoginRequest) (*dto.PasswordLoginResponse, error) {
	// 转换为新接口（旧接口的 Account 对应 Email）
	newReq := &dto.LoginByPasswordRequest{
		Email:    req.Account,
		Password: req.Password,
	}
	resp, err := s.LoginByPassword(newReq)
	if err != nil {
		return nil, err
	}
	return (*dto.PasswordLoginResponse)(resp), nil
}

// findUserByAccount 根据账号查找用户
// 支持：邮箱、10位UID、QQ号
func (s *AuthService) findUserByAccount(account string) (*models.User, error) {
	var user models.User

	// 情况1：包含 @，按邮箱查找
	if strings.Contains(account, "@") {
		if err := s.db.Where("email = ?", &account).First(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("用户不存在")
			}
			return nil, fmt.Errorf("查询用户失败: %w", err)
		}
		return &user, nil
	}

	// 情况2：10位纯数字，尝试按UID查找
	if len(account) == 10 {
		if uid, err := strconv.ParseInt(account, 10, 64); err == nil {
			if err := s.db.Where("uid = ?", uid).First(&user).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					// UID 不存在，继续尝试作为 QQ 号查找
					return s.findUserByQQ(account)
				}
				return nil, fmt.Errorf("查询用户失败: %w", err)
			}
			return &user, nil
		}
	}

	// 情况3：假设是 QQ 号，在 contact_info JSON 中查找
	return s.findUserByQQ(account)
}

// findUserByQQ 通过 QQ 号查找用户
// 使用 MySQL JSON 查询语法
func (s *AuthService) findUserByQQ(qq string) (*models.User, error) {
	var user models.User

	// 使用 MySQL 的 JSON_EXTRACT 函数查询
	// GORM 支持原生 SQL 查询 JSON 字段
	if err := s.db.Where("JSON_EXTRACT(contact_info, '$.qq') = ?", qq).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	return &user, nil
}
