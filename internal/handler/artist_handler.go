package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ArtistHandler 画师公开信息处理器
type ArtistHandler struct {
	db *gorm.DB
}

// NewArtistHandler 创建处理器实例
func NewArtistHandler(db *gorm.DB) *ArtistHandler {
	return &ArtistHandler{db: db}
}

// toArtistCard 将用户模型转换为公开的画师卡片（不含任何隐私字段）
func toArtistCard(user *models.User) gin.H {
	return gin.H{
		"uid":             user.UID,
		"slug":            user.Slug,
		"nickname":        user.Nickname,
		"avatar_url":      user.AvatarURL,
		"bio":             user.Bio,
		"artist_tags":     user.ArtistTags,
		"price_range_min": user.PriceRangeMin,
		"price_range_max": user.PriceRangeMax,
		"commission_open": user.CommissionOpen,
		"artist_verified": user.ArtistVerified,
	}
}

// ==================== 公开接口 ====================

// GetArtists 获取画师公开列表（分页）
// GET /api/v1/artists?page=1&page_size=20
func (h *ArtistHandler) GetArtists(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	// 认证画师或角色为 ARTIST 的启用用户，且未被管理员移出名录
	query := h.db.Model(&models.User{}).
		Where("is_active = ? AND directory_visible = ? AND (artist_verified = ? OR role = ?)", true, true, true, models.UserRoleArtist)

	// 关键词搜索：匹配昵称或画师标签
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("nickname LIKE ? OR artist_tags LIKE ?", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	var users []models.User
	offset := (page - 1) * pageSize
	if err := query.Order("artist_verified DESC, created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	list := make([]gin.H, 0, len(users))
	for i := range users {
		list = append(list, toArtistCard(&users[i]))
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"list":      list,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// GetArtistDetail 获取单个画师公开详情（含其作品列表）
// GET /api/v1/artists/:uid
func (h *ArtistHandler) GetArtistDetail(c *gin.Context) {
	uid, err := strconv.ParseInt(c.Param("uid"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "UID格式错误"})
		return
	}

	var user models.User
	if err := h.db.Where("uid = ? AND is_active = ?", uid, true).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "画师不存在"})
		return
	}

	data := toArtistCard(&user)
	data["created_at"] = user.CreatedAt

	// 附带公开作品列表
	works := make([]models.ArtistWork, 0)
	if err := h.db.Where("artist_id = ? AND is_active = ?", user.UID, true).
		Order("sort_order ASC, id DESC").
		Find(&works).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}
	data["works"] = works

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": data,
	})
}
