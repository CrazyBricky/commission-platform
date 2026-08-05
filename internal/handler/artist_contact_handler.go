package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ArtistContactHandler 画师联系方式处理器
type ArtistContactHandler struct {
	db *gorm.DB
}

// NewArtistContactHandler 创建处理器实例
func NewArtistContactHandler(db *gorm.DB) *ArtistContactHandler {
	return &ArtistContactHandler{db: db}
}

// ==================== 辅助函数 ====================

// parseContactResponse 解析数据库记录为响应格式
func parseContactResponse(contact *models.ArtistContact) models.ArtistContactResponse {
	// 解析 FAQ JSON
	var faq []models.FAQItem
	json.Unmarshal([]byte(contact.FAQ), &faq)

	// 解析社交平台 JSON
	var socials []models.SocialPlatform
	if contact.Socials != "" {
		json.Unmarshal([]byte(contact.Socials), &socials)
	}
	// 如果为空，返回默认平台
	if len(socials) == 0 {
		socials = models.DefaultSocialPlatforms
	}

	return models.ArtistContactResponse{
		QQ:      contact.QQ,
		Wechat:  contact.Wechat,
		Email:   contact.Email,
		Socials: socials,
		FAQ:     faq,
	}
}

// ==================== 公开接口 ====================

// GetPublicContact 获取画师公开联系方式
// GET /api/v1/space/:slug/contact
func (h *ArtistContactHandler) GetPublicContact(c *gin.Context) {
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

	// 查询联系方式
	var contact models.ArtistContact
	if err := h.db.Where("artist_id = ?", artist.UID).First(&contact).Error; err != nil {
		// 未找到配置，返回默认数据
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": models.ArtistContactResponse{
				Socials: models.DefaultSocialPlatforms,
				FAQ:     []models.FAQItem{},
			},
		})
		return
	}

	response := parseContactResponse(&contact)

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": response,
	})
}

// ==================== 需要登录的接口 ====================

// GetMyContact 获取当前画师的联系方式
// GET /api/v1/user/contact
func (h *ArtistContactHandler) GetMyContact(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	var contact models.ArtistContact
	if err := h.db.Where("artist_id = ?", artistID).First(&contact).Error; err != nil {
		// 未找到配置，返回默认数据
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": models.ArtistContactResponse{
				Socials: models.DefaultSocialPlatforms,
				FAQ:     []models.FAQItem{},
			},
		})
		return
	}

	response := parseContactResponse(&contact)

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": response,
	})
}

// UpdateMyContact 更新当前画师的联系方式
// PUT /api/v1/user/contact
func (h *ArtistContactHandler) UpdateMyContact(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	var req models.ArtistContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// 限制社交平台数量
	if len(req.Socials) > models.MaxSocialPlatforms {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": fmt.Sprintf("社交平台最多只能添加 %d 个", models.MaxSocialPlatforms),
		})
		return
	}

	// 序列化 FAQ 为 JSON
	faqJSON, _ := json.Marshal(req.FAQ)

	// 序列化社交平台为 JSON
	socialsJSON, _ := json.Marshal(req.Socials)

	// 使用 Upsert
	contact := models.ArtistContact{
		ArtistID: artistID,
		QQ:       req.QQ,
		Wechat:   req.Wechat,
		Email:    req.Email,
		Socials:  string(socialsJSON),
		FAQ:      string(faqJSON),
	}

	result := h.db.Where("artist_id = ?", artistID).Assign(contact).FirstOrCreate(&contact)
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
