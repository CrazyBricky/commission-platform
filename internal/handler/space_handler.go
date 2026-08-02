package handler

import (
	"net/http"
	"strconv"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SpaceHandler 用户公开空间处理器
type SpaceHandler struct {
	db *gorm.DB
}

// NewSpaceHandler 创建处理器实例
func NewSpaceHandler(db *gorm.DB) *SpaceHandler {
	return &SpaceHandler{db: db}
}

// resolveSpaceUser 按 slug 或 UID 查找用户（GORM 自动排除软删，这里排除停用账号）
// 仅当 slug 参数能解析为数字时才追加 OR uid = ? 条件，避免字符串与 BIGINT 比较的隐式转换问题
func resolveSpaceUser(db *gorm.DB, slug string) (*models.User, error) {
	query := db.Where("is_active = ?", true)
	if uid, err := strconv.ParseInt(slug, 10, 64); err == nil {
		query = query.Where("slug = ? OR uid = ?", slug, uid)
	} else {
		query = query.Where("slug = ?", slug)
	}

	var user models.User
	if err := query.First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// ==================== 公开接口 ====================

// GetSpaceInfo 获取用户空间（主页）公开信息
// GET /api/v1/space/:slug
// 不返回 email/phone/username 等隐私字段
func (h *SpaceHandler) GetSpaceInfo(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "slug 不能为空"})
		return
	}

	user, err := resolveSpaceUser(h.db, slug)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"uid":              user.UID,
			"slug":             user.Slug,
			"role":             user.Role,
			"nickname":         user.Nickname,
			"avatar_url":       user.AvatarURL,
			"bio":              user.Bio,
			"artist_verified":  user.ArtistVerified,
			"artist_tags":      user.ArtistTags,
			"commission_open":  user.CommissionOpen,
			"price_range_min":  user.PriceRangeMin,
			"price_range_max":  user.PriceRangeMax,
			"created_at":       user.CreatedAt,
		},
	})
}
