package handler

import (
	"net/http"
	"strconv"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ArtistWorkHandler 画师作品处理器
type ArtistWorkHandler struct {
	db *gorm.DB
}

// NewArtistWorkHandler 创建处理器实例
func NewArtistWorkHandler(db *gorm.DB) *ArtistWorkHandler {
	return &ArtistWorkHandler{db: db}
}

// ==================== 公开接口 ====================

// GetPublicWorks 获取画师公开作品列表
// GET /api/v1/space/:slug/works
func (h *ArtistWorkHandler) GetPublicWorks(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "slug 不能为空"})
		return
	}

	// 先根据 slug 查询画师 UID
	var artist struct {
		UID int64
	}
	if err := h.db.Table("users").Select("uid").Where("slug = ? OR uid = ?", slug, slug).First(&artist).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "画师不存在"})
		return
	}

	// 查询作品列表
	var works []models.ArtistWork
	result := h.db.Where("artist_id = ? AND is_active = ?", artist.UID, true).
		Order("sort_order ASC, id DESC").
		Find(&works)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"list":  works,
			"total": result.RowsAffected,
		},
	})
}

// ==================== 需要登录的接口 ====================

// GetMyWorks 获取当前画师的作品列表
// GET /api/v1/user/works
func (h *ArtistWorkHandler) GetMyWorks(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	var works []models.ArtistWork
	result := h.db.Where("artist_id = ?", artistID).
		Order("sort_order ASC, id DESC").
		Find(&works)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"list":  works,
			"total": result.RowsAffected,
		},
	})
}

// CreateWork 创建作品
// POST /api/v1/user/works
func (h *ArtistWorkHandler) CreateWork(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	var req models.ArtistWorkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	work := models.ArtistWork{
		ArtistID:  artistID,
		Title:     req.Title,
		ImageURL:  req.ImageURL,
		Category:  req.Category,
		SortOrder: req.SortOrder,
		IsActive:  true,
	}

	if result := h.db.Create(&work); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code":    0,
		"message": "创建成功",
		"data":    work,
	})
}

// UpdateWork 更新作品
// PUT /api/v1/user/works/:id
func (h *ArtistWorkHandler) UpdateWork(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var req models.ArtistWorkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	result := h.db.Model(&models.ArtistWork{}).
		Where("id = ? AND artist_id = ?", id, artistID).
		Updates(map[string]interface{}{
			"title":      req.Title,
			"image_url":  req.ImageURL,
			"category":   req.Category,
			"sort_order": req.SortOrder,
		})

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "作品不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "更新成功",
	})
}

// DeleteWork 删除作品（软删除）
// DELETE /api/v1/user/works/:id
func (h *ArtistWorkHandler) DeleteWork(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	result := h.db.Where("id = ? AND artist_id = ?", id, artistID).Delete(&models.ArtistWork{})
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "作品不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "删除成功",
	})
}

// ToggleWorkStatus 切换作品显示状态
// PATCH /api/v1/user/works/:id/status
func (h *ArtistWorkHandler) ToggleWorkStatus(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var work models.ArtistWork
	if err := h.db.Where("id = ? AND artist_id = ?", id, artistID).First(&work).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "作品不存在"})
		return
	}

	work.IsActive = !work.IsActive
	h.db.Save(&work)

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "状态更新成功",
		"data":    gin.H{"is_active": work.IsActive},
	})
}
