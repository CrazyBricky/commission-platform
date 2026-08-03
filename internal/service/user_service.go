package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/crizybrick/commission-platform/internal/models"
	"gorm.io/gorm"
)

// UserService 用户服务
type UserService struct {
	db *gorm.DB
}

// NewUserService 创建用户服务实例
func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// GetUserByUID 根据UID获取用户信息
func (s *UserService) GetUserByUID(userUID int64) (*models.User, error) {
	var user models.User
	if err := s.db.Where("uid = ?", userUID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}
	return &user, nil
}

// ValidateArtist 验证画师UID是否有效
func (s *UserService) ValidateArtist(artistID int64) error {
	var artist models.User
	if err := s.db.Where(
		"uid = ? AND role = ? AND is_active = ? AND artist_verified = ? AND commission_open = ?",
		artistID, models.UserRoleArtist, true, true, true,
	).First(&artist).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("画师不存在或不可用")
		}
		return fmt.Errorf("验证画师失败: %w", err)
	}
	return nil
}

// BindQQ 绑定QQ号到用户联系方式
func (s *UserService) BindQQ(userUID int64, qqNumber string) error {
	qqNumber = strings.TrimSpace(qqNumber)

	// 查询用户
	user, err := s.GetUserByUID(userUID)
	if err != nil {
		return err
	}

	var blacklist models.Blacklist
	if err := s.db.Where("type = ? AND value = ?", models.BlacklistTypeQQ, qqNumber).First(&blacklist).Error; err == nil {
		return fmt.Errorf("该 QQ 号已被平台限制")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("检查 QQ 黑名单失败: %w", err)
	}

	var existingUser models.User
	if err := queryUsersByQQ(s.db, qqNumber).Where("uid <> ?", userUID).First(&existingUser).Error; err == nil {
		return fmt.Errorf("该 QQ 号已绑定其他账号")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("检查 QQ 绑定状态失败: %w", err)
	}

	// 解析现有联系方式
	contactInfo := make(map[string]string)
	if user.ContactInfo != "" {
		if err := json.Unmarshal([]byte(user.ContactInfo), &contactInfo); err != nil {
			return fmt.Errorf("现有联系方式数据无法解析: %w", err)
		}
	}

	// 更新QQ号
	contactInfo["qq"] = qqNumber

	// 序列化为JSON
	contactJSON, err := json.Marshal(contactInfo)
	if err != nil {
		return fmt.Errorf("序列化联系方式失败: %w", err)
	}

	// 更新到数据库
	if err := s.db.Model(user).Update("contact_info", string(contactJSON)).Error; err != nil {
		return fmt.Errorf("更新联系方式失败: %w", err)
	}

	return nil
}

func queryUsersByQQ(db *gorm.DB, qqNumber string) *gorm.DB {
	if db.Dialector.Name() == "sqlite" {
		return db.Where("CASE WHEN json_valid(contact_info) THEN json_extract(contact_info, '$.qq') END = ?", qqNumber)
	}
	return db.Where("CASE WHEN JSON_VALID(contact_info) THEN JSON_UNQUOTE(JSON_EXTRACT(contact_info, '$.qq')) END = ?", qqNumber)
}
