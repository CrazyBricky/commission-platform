package admin

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"gorm.io/gorm"
)

// AdminService 管理员服务
type AdminService struct {
	db *gorm.DB
}

// NewAdminService 创建管理员服务实例
func NewAdminService(db *gorm.DB) *AdminService {
	return &AdminService{db: db}
}

// ==================== 用户管理 ====================

// UpdateUserRole 更新用户角色
func (s *AdminService) UpdateUserRole(uid int64, req *UpdateUserRoleRequest, operatorID int64) error {
	// 查询用户
	var user models.User
	if err := s.db.Where("uid = ?", uid).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("用户不存在")
		}
		return fmt.Errorf("查询用户失败: %w", err)
	}

	// 不能修改自己的角色
	if user.UID == operatorID {
		return fmt.Errorf("不能修改自己的角色")
	}

	// 更新角色
	if err := s.db.Model(&user).Update("role", req.Role).Error; err != nil {
		return fmt.Errorf("更新角色失败: %w", err)
	}

	return nil
}

// UpdateUserDirectoryVisibility 更新用户名录可见性
func (s *AdminService) UpdateUserDirectoryVisibility(uid int64, req *UpdateUserDirectoryRequest) error {
	// 查询用户
	var user models.User
	if err := s.db.Where("uid = ?", uid).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("用户不存在")
		}
		return fmt.Errorf("查询用户失败: %w", err)
	}

	// 更新名录可见性
	if err := s.db.Model(&user).Update("directory_visible", *req.DirectoryVisible).Error; err != nil {
		return fmt.Errorf("更新名录可见性失败: %w", err)
	}

	return nil
}

// DeleteUser 软删除用户
func (s *AdminService) DeleteUser(uid int64, operatorID int64) error {
	// 查询用户
	var user models.User
	if err := s.db.Where("uid = ?", uid).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("用户不存在")
		}
		return fmt.Errorf("查询用户失败: %w", err)
	}

	// 不能删除自己
	if user.UID == operatorID {
		return fmt.Errorf("不能删除自己")
	}

	// 软删除
	if err := s.db.Delete(&user).Error; err != nil {
		return fmt.Errorf("删除用户失败: %w", err)
	}

	return nil
}

// slugPattern slug 格式：2-50位小写字母、数字、下划线或中划线（允许纯数字以兼容 UID slug）
var slugPattern = regexp.MustCompile(`^[a-z0-9_-]{2,50}$`)

// UpdateUserSlug 管理员修改用户主页路径（slug）
func (s *AdminService) UpdateUserSlug(uid int64, slug string) (*models.User, error) {
	// 格式校验
	if !slugPattern.MatchString(slug) {
		return nil, fmt.Errorf("slug 格式错误：仅允许 2-50 位小写字母、数字、下划线或中划线")
	}

	// 查询目标用户
	var user models.User
	if err := s.db.Where("uid = ?", uid).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	// 唯一性校验（排除自己）；slug 为纯数字时不能与他人的 UID 冲突
	conflictQuery := s.db.Model(&models.User{}).Where("uid <> ?", uid)
	if numericUID, err := strconv.ParseInt(slug, 10, 64); err == nil {
		conflictQuery = conflictQuery.Where("slug = ? OR uid = ?", slug, numericUID)
	} else {
		conflictQuery = conflictQuery.Where("slug = ?", slug)
	}
	var conflictCount int64
	if err := conflictQuery.Count(&conflictCount).Error; err != nil {
		return nil, fmt.Errorf("检查 slug 唯一性失败: %w", err)
	}
	if conflictCount > 0 {
		return nil, fmt.Errorf("该 slug 已被占用")
	}

	// 更新
	if err := s.db.Model(&user).Update("slug", slug).Error; err != nil {
		return nil, fmt.Errorf("更新 slug 失败: %w", err)
	}

	user.Slug = slug
	return &user, nil
}

// GetUsers 获取用户列表（分页 + 搜索 + 角色筛选，供 AdminDashboard 使用）
func (s *AdminService) GetUsers(page, pageSize int, keyword, role string) (*AdminUserListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	query := s.db.Model(&models.User{})

	// 角色筛选（如 ?role=ARTIST）
	if role != "" {
		query = query.Where("role = ?", role)
	}

	// 关键字搜索：昵称 / slug / 邮箱 模糊匹配，纯数字时额外匹配 UID
	if keyword != "" {
		like := "%" + keyword + "%"
		if uid, err := strconv.ParseInt(keyword, 10, 64); err == nil {
			query = query.Where("nickname LIKE ? OR slug LIKE ? OR email LIKE ? OR uid = ?", like, like, like, uid)
		} else {
			query = query.Where("nickname LIKE ? OR slug LIKE ? OR email LIKE ?", like, like, like)
		}
	}

	// 查询总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("查询用户总数失败: %w", err)
	}

	// 分页查询
	var users []models.User
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("查询用户列表失败: %w", err)
	}

	// 组装响应
	items := make([]AdminUserItem, 0, len(users))
	for _, user := range users {
		email := ""
		if user.Email != nil {
			email = *user.Email
		}
		items = append(items, AdminUserItem{
			UID:              user.UID,
			Slug:             user.Slug,
			Role:             string(user.Role),
			Nickname:         user.Nickname,
			AvatarURL:        user.AvatarURL,
			Email:            email,
			ArtistVerified:   user.ArtistVerified,
			ArtistStatus:     string(user.ArtistStatus),
			DirectoryVisible: user.DirectoryVisible,
			IsActive:         user.IsActive,
			CreatedAt:        user.CreatedAt.Format(time.RFC3339),
		})
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &AdminUserListResponse{
		List: items,
		Pagination: dto.PaginationInfo{
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	}, nil
}

// ==================== 黑名单管理 ====================

// AddToBlacklist 添加黑名单
func (s *AdminService) AddToBlacklist(req *AddBlacklistRequest, operatorID int64) error {
	// 检查是否已存在
	var existing models.Blacklist
	if err := s.db.Where("type = ? AND value = ?", req.Type, req.Value).First(&existing).Error; err == nil {
		return fmt.Errorf("该值已在黑名单中")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("查询黑名单失败: %w", err)
	}

	// 创建黑名单记录
	blacklist := &models.Blacklist{
		Type:       models.BlacklistType(req.Type),
		Value:      req.Value,
		Reason:     req.Reason,
		OperatorID: operatorID,
	}

	if err := s.db.Create(blacklist).Error; err != nil {
		return fmt.Errorf("添加黑名单失败: %w", err)
	}

	return nil
}

// GetBlacklist 获取黑名单列表
func (s *AdminService) GetBlacklist(page, pageSize int) (*BlacklistListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	// 查询总数
	var total int64
	if err := s.db.Model(&models.Blacklist{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("查询总数失败: %w", err)
	}

	// 分页查询
	var list []models.Blacklist
	offset := (page - 1) * pageSize
	if err := s.db.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, fmt.Errorf("查询黑名单列表失败: %w", err)
	}

	// 组装响应
	items := make([]BlacklistItem, 0, len(list))
	for _, item := range list {
		items = append(items, BlacklistItem{
			ID:         item.ID,
			Type:       string(item.Type),
			Value:      item.Value,
			Reason:     item.Reason,
			OperatorID: item.OperatorID,
			CreatedAt:  item.CreatedAt.Format(time.RFC3339),
		})
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &BlacklistListResponse{
		List: items,
		Pagination: dto.PaginationInfo{
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	}, nil
}

// RemoveFromBlacklist 从黑名单移除
func (s *AdminService) RemoveFromBlacklist(id uint64) error {
	if err := s.db.Delete(&models.Blacklist{}, id).Error; err != nil {
		return fmt.Errorf("移除黑名单失败: %w", err)
	}
	return nil
}

// ==================== 风控检查 ====================

// CheckBlacklist 检查是否在黑名单中
// 用于 SendCode 和 RegisterOrLogin 的风控拦截
func (s *AdminService) CheckBlacklist(blacklistType models.BlacklistType, value string) (*models.Blacklist, error) {
	var blacklist models.Blacklist
	err := s.db.Where("type = ? AND value = ?", blacklistType, value).First(&blacklist).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // 不在黑名单中
		}
		return nil, err // 查询出错
	}
	return &blacklist, nil // 在黑名单中
}

// ==================== 画师入驻申请管理 ====================

// GetArtistApplications 获取画师入驻申请列表
func (s *AdminService) GetArtistApplications(page, pageSize int) (*dto.GetArtistApplicationsResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	// 查询待审核的用户总数
	var total int64
	if err := s.db.Model(&models.User{}).
		Where("artist_status = ?", models.ArtistStatusPending).
		Count(&total).Error; err != nil {
		return nil, fmt.Errorf("查询申请总数失败: %w", err)
	}

	// 分页查询待审核用户
	var users []models.User
	offset := (page - 1) * pageSize
	if err := s.db.Where("artist_status = ?", models.ArtistStatusPending).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&users).Error; err != nil {
		return nil, fmt.Errorf("查询申请列表失败: %w", err)
	}

	// 组装响应
	applications := make([]dto.ArtistApplicationItem, 0, len(users))
	for _, user := range users {
		// 解析作品集链接
		var portfolioURLs []string
		if user.PortfolioURLs != "" {
			json.Unmarshal([]byte(user.PortfolioURLs), &portfolioURLs)
		}

		// 处理邮箱（可能为 null）
		email := ""
		if user.Email != nil {
			email = *user.Email
		}

		applications = append(applications, dto.ArtistApplicationItem{
			UID:               user.UID,
			Nickname:          user.Nickname,
			Email:             email,
			PortfolioURLs:     portfolioURLs,
			ApplicationReason: user.ApplicationReason,
			AppliedAt:         user.UpdatedAt.Format(time.RFC3339),
		})
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &dto.GetArtistApplicationsResponse{
		Applications: applications,
		Pagination: dto.PaginationInfo{
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	}, nil
}

// ReviewArtistApplication 审批画师入驻申请
func (s *AdminService) ReviewArtistApplication(uid int64, req *dto.ReviewArtistApplicationRequest) error {
	// 查询用户
	var user models.User
	if err := s.db.Where("uid = ?", uid).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("用户不存在")
		}
		return fmt.Errorf("查询用户失败: %w", err)
	}

	// 检查用户当前状态
	if user.ArtistStatus != models.ArtistStatusPending {
		return fmt.Errorf("该用户的申请状态不是审核中，无法进行操作")
	}

	// 根据操作类型处理
	switch req.Action {
	case "APPROVE":
		// 通过申请：更新状态为 APPROVED，角色改为 ARTIST
		updates := map[string]interface{}{
			"artist_status": models.ArtistStatusApproved,
			"role":          models.UserRoleArtist,
			"reject_reason": "",
		}
		if err := s.db.Model(&user).Updates(updates).Error; err != nil {
			return fmt.Errorf("审批通过失败: %w", err)
		}

	case "REJECT":
		// 拒绝申请：更新状态为 REJECTED，保存拒绝理由
		if req.RejectReason == "" {
			return fmt.Errorf("拒绝申请时必须提供拒绝理由")
		}
		updates := map[string]interface{}{
			"artist_status": models.ArtistStatusRejected,
			"reject_reason": req.RejectReason,
		}
		if err := s.db.Model(&user).Updates(updates).Error; err != nil {
			return fmt.Errorf("审批拒绝失败: %w", err)
		}
	}

	return nil
}

// GetStats 获取管理后台统计数据
func (s *AdminService) GetStats() (*AdminStatsResponse, error) {
	var totalUsers, clientUsers, artistUsers, adminUsers, pendingApplications int64

	if err := s.db.Model(&models.User{}).Count(&totalUsers).Error; err != nil {
		return nil, fmt.Errorf("统计总用户失败: %w", err)
	}
	if err := s.db.Model(&models.User{}).Where("role = ?", models.UserRoleClient).Count(&clientUsers).Error; err != nil {
		return nil, fmt.Errorf("统计普通用户失败: %w", err)
	}
	if err := s.db.Model(&models.User{}).Where("role = ?", models.UserRoleArtist).Count(&artistUsers).Error; err != nil {
		return nil, fmt.Errorf("统计画师失败: %w", err)
	}
	if err := s.db.Model(&models.User{}).Where("role = ?", models.UserRoleAdmin).Count(&adminUsers).Error; err != nil {
		return nil, fmt.Errorf("统计管理员失败: %w", err)
	}
	if err := s.db.Model(&models.User{}).Where("artist_status = ?", models.ArtistStatusPending).Count(&pendingApplications).Error; err != nil {
		return nil, fmt.Errorf("统计待审核申请失败: %w", err)
	}

	return &AdminStatsResponse{
		TotalUsers:          totalUsers,
		ClientUsers:         clientUsers,
		ArtistUsers:         artistUsers,
		AdminUsers:          adminUsers,
		PendingApplications: pendingApplications,
	}, nil
}
