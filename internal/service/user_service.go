package service

import (
	"encoding/json"
	"errors"
	"fmt"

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
	if err := s.db.Where("uid = ? AND role = ? AND is_active = ?", artistID, models.UserRoleArtist, true).First(&artist).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("画师不存在或不可用")
		}
		return fmt.Errorf("验证画师失败: %w", err)
	}
	return nil
}

// BindQQ 绑定QQ号到用户联系方式
func (s *UserService) BindQQ(userUID int64, qqNumber string) error {
	// 查询用户
	user, err := s.GetUserByUID(userUID)
	if err != nil {
		return err
	}

	// 解析现有联系方式
	contactInfo := make(map[string]string)
	if user.ContactInfo != "" {
		if err := json.Unmarshal([]byte(user.ContactInfo), &contactInfo); err != nil {
			// 解析失败则重置
			contactInfo = make(map[string]string)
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


