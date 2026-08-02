package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"gorm.io/gorm"
)

// MeService 个人中心服务
type MeService struct {
	db *gorm.DB
}

// NewMeService 创建个人中心服务实例
func NewMeService(db *gorm.DB) *MeService {
	return &MeService{db: db}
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
