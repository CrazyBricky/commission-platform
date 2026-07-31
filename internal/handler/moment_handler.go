package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// MomentHandler 动态处理器
type MomentHandler struct {
	db *gorm.DB
}

// NewMomentHandler 创建处理器实例
func NewMomentHandler(db *gorm.DB) *MomentHandler {
	return &MomentHandler{db: db}
}

// ==================== 公开接口 ====================

// GetPublicMoments 获取画师公开动态列表
// GET /api/v1/space/:slug/moments
func (h *MomentHandler) GetPublicMoments(c *gin.Context) {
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

	// 查询动态列表
	var moments []models.Moment
	if err := h.db.Where("artist_id = ? AND visibility = ?", artist.UID, "public").
		Order("created_at DESC").
		Find(&moments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	// 统计总数
	var total int64
	h.db.Model(&models.Moment{}).Where("artist_id = ? AND visibility = ?", artist.UID, "public").Count(&total)

	// 转换为响应格式
	list := make([]models.MomentResponse, 0, len(moments))
	for _, m := range moments {
		list = append(list, momentToResponse(&m))
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": models.MomentListResponse{
			List:  list,
			Total: total,
		},
	})
}

// GetPublicMoment 获取单条公开动态
// GET /api/v1/space/:slug/moments/:id
func (h *MomentHandler) GetPublicMoment(c *gin.Context) {
	slug := c.Param("slug")
	momentID := c.Param("id")

	// 查询画师
	var artist struct {
		UID int64
	}
	if err := h.db.Table("users").Select("uid").Where("slug = ? OR uid = ?", slug, slug).First(&artist).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "画师不存在"})
		return
	}

	// 查询动态
	var moment models.Moment
	if err := h.db.Where("id = ? AND artist_id = ? AND visibility = ?", momentID, artist.UID, "public").First(&moment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "动态不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": momentToResponse(&moment),
	})
}

// ==================== 需要登录的接口 ====================

// GetMyMoments 获取当前画师的动态列表
// GET /api/v1/user/moments
func (h *MomentHandler) GetMyMoments(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	// 查询动态列表
	var moments []models.Moment
	if err := h.db.Where("artist_id = ?", artistID).Order("created_at DESC").Find(&moments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	// 统计总数
	var total int64
	h.db.Model(&models.Moment{}).Where("artist_id = ?", artistID).Count(&total)

	// 转换为响应格式
	list := make([]models.MomentResponse, 0, len(moments))
	for _, m := range moments {
		list = append(list, momentToResponse(&m))
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": models.MomentListResponse{
			List:  list,
			Total: total,
		},
	})
}

// GetMyMoment 获取单条动态（自己的）
// GET /api/v1/user/moments/:id
func (h *MomentHandler) GetMyMoment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	momentID := c.Param("id")

	var moment models.Moment
	if err := h.db.Where("id = ? AND artist_id = ?", momentID, artistID).First(&moment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "动态不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": momentToResponse(&moment),
	})
}

// CreateMoment 创建动态
// POST /api/v1/user/moments
func (h *MomentHandler) CreateMoment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	var req models.MomentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// 序列化图片为 JSON
	imagesJSON, _ := json.Marshal(req.Images)

	// 默认公开
	visibility := req.Visibility
	if visibility == "" {
		visibility = "public"
	}

	moment := models.Moment{
		ArtistID:   artistID,
		Title:      req.Title,
		Content:    req.Content,
		Category:   req.Category,
		Images:     string(imagesJSON),
		Visibility: visibility,
	}

	if err := h.db.Create(&moment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "创建成功",
		"data":    momentToResponse(&moment),
	})
}

// UpdateMoment 更新动态
// PUT /api/v1/user/moments/:id
func (h *MomentHandler) UpdateMoment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	momentID := c.Param("id")

	var req models.MomentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// 查询原动态
	var moment models.Moment
	if err := h.db.Where("id = ? AND artist_id = ?", momentID, artistID).First(&moment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "动态不存在"})
		return
	}

	// 序列化图片为 JSON
	imagesJSON, _ := json.Marshal(req.Images)

	// 更新字段
	updates := map[string]interface{}{
		"title":      req.Title,
		"content":    req.Content,
		"category":   req.Category,
		"images":     string(imagesJSON),
		"visibility": req.Visibility,
	}

	if err := h.db.Model(&moment).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "更新失败"})
		return
	}

	// 重新查询获取最新数据
	h.db.First(&moment, moment.ID)

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "更新成功",
		"data":    momentToResponse(&moment),
	})
}

// DeleteMoment 删除动态
// DELETE /api/v1/user/moments/:id
func (h *MomentHandler) DeleteMoment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	momentID := c.Param("id")

	// 查询原动态
	var moment models.Moment
	if err := h.db.Where("id = ? AND artist_id = ?", momentID, artistID).First(&moment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "动态不存在"})
		return
	}

	if err := h.db.Delete(&moment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "删除失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "删除成功",
	})
}

// ==================== 辅助函数 ====================

// momentToResponse 将 Moment 模型转换为响应格式
func momentToResponse(m *models.Moment) models.MomentResponse {
	// 解析图片 JSON
	var images []string
	json.Unmarshal([]byte(m.Images), &images)

	return models.MomentResponse{
		ID:         m.ID,
		Title:      m.Title,
		Content:    m.Content,
		Category:   m.Category,
		Images:     images,
		Visibility: m.Visibility,
		CreatedAt:  m.CreatedAt.Format(time.RFC3339),
		UpdatedAt:  m.UpdatedAt.Format(time.RFC3339),
	}
}
