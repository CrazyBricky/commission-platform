package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ArtistAboutHandler 画师关于页面处理器
type ArtistAboutHandler struct {
	db *gorm.DB
}

// NewArtistAboutHandler 创建处理器实例
func NewArtistAboutHandler(db *gorm.DB) *ArtistAboutHandler {
	return &ArtistAboutHandler{db: db}
}

// parseAboutResponse 解析数据库记录为响应格式
func parseAboutResponse(about *models.ArtistAbout) models.ArtistAboutResponse {
	var sections []models.AboutSection
	if about.Sections != "" {
		json.Unmarshal([]byte(about.Sections), &sections)
	}

	return models.ArtistAboutResponse{
		Sections: sections,
	}
}

// ==================== 公开接口 ====================

// GetPublicAbout 获取画师公开关于页面
// GET /api/v1/space/:slug/about
func (h *ArtistAboutHandler) GetPublicAbout(c *gin.Context) {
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

	// 查询关于页面
	var about models.ArtistAbout
	if err := h.db.Where("artist_id = ?", artist.UID).First(&about).Error; err != nil {
		// 未找到配置，返回空数据
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": models.ArtistAboutResponse{
				Sections: []models.AboutSection{},
			},
		})
		return
	}

	response := parseAboutResponse(&about)

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": response,
	})
}

// ==================== 需要登录的接口 ====================

// GetMyAbout 获取当前画师的关于页面
// GET /api/v1/user/about
func (h *ArtistAboutHandler) GetMyAbout(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	var about models.ArtistAbout
	if err := h.db.Where("artist_id = ?", artistID).First(&about).Error; err != nil {
		// 未找到配置，返回空数据
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": models.ArtistAboutResponse{
				Sections: []models.AboutSection{},
			},
		})
		return
	}

	response := parseAboutResponse(&about)

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": response,
	})
}

// UpdateMyAbout 更新当前画师的关于页面
// PUT /api/v1/user/about
func (h *ArtistAboutHandler) UpdateMyAbout(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	var req models.ArtistAboutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// 限制板块数量
	if len(req.Sections) > models.MaxAboutSections {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": fmt.Sprintf("关于页面最多只能添加 %d 个板块", models.MaxAboutSections),
		})
		return
	}

	// 序列化板块为 JSON
	sectionsJSON, _ := json.Marshal(req.Sections)

	// 使用 Upsert
	about := models.ArtistAbout{
		ArtistID: artistID,
		Sections: string(sectionsJSON),
	}

	result := h.db.Where("artist_id = ?", artistID).Assign(about).FirstOrCreate(&about)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "保存失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "保存成功",
		"data":    req,
	})
}
