package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// maxPageConfigSize 页面配置最大体积（64KB）
const maxPageConfigSize = 64 * 1024

// PageConfigHandler 页面DIY配置处理器
type PageConfigHandler struct {
	db *gorm.DB
}

// NewPageConfigHandler 创建处理器实例
func NewPageConfigHandler(db *gorm.DB) *PageConfigHandler {
	return &PageConfigHandler{db: db}
}

// parsePageConfig 将存储的 JSON 字符串解析为对象，非法或为空时返回空对象
func parsePageConfig(raw string) map[string]interface{} {
	data := make(map[string]interface{})
	if raw == "" {
		return data
	}
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return make(map[string]interface{})
	}
	return data
}

// ==================== 需要登录的接口 ====================

// GetMyPageConfig 获取当前用户的页面配置（不存在时返回空对象）
// GET /api/v1/user/page-config
func (h *PageConfigHandler) GetMyPageConfig(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	uid := userID.(int64)

	var config models.PageConfig
	if err := h.db.Where("user_uid = ?", uid).First(&config).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": parsePageConfig(config.Config),
	})
}

// UpsertMyPageConfig 保存当前用户的页面配置（body 为任意 JSON 对象，≤64KB）
// PUT /api/v1/user/page-config
func (h *PageConfigHandler) UpsertMyPageConfig(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	uid := userID.(int64)

	// 限制请求体大小（多读 1 字节用于判断超限）
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, maxPageConfigSize+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "读取请求体失败"})
		return
	}
	if len(body) > maxPageConfigSize {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "配置过大，不能超过 64KB"})
		return
	}
	if len(body) == 0 {
		body = []byte("{}")
	}

	// 必须是合法的 JSON 对象
	var configMap map[string]interface{}
	if err := json.Unmarshal(body, &configMap); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "配置必须是合法的 JSON 对象"})
		return
	}

	// 归一化后再存储，去除多余空白
	normalized, err := json.Marshal(configMap)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "配置序列化失败"})
		return
	}

	// Upsert：存在则更新，不存在则创建
	var config models.PageConfig
	findErr := h.db.Where("user_uid = ?", uid).First(&config).Error
	switch {
	case findErr == nil:
		if err := h.db.Model(&config).Update("config", string(normalized)).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "保存失败"})
			return
		}
	case findErr == gorm.ErrRecordNotFound:
		config = models.PageConfig{
			UserUID: uid,
			Config:  string(normalized),
		}
		if err := h.db.Create(&config).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "保存失败"})
			return
		}
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "保存成功",
		"data":    configMap,
	})
}

// ==================== 公开接口 ====================

// GetPublicPageConfig 获取用户公开的页面配置（不存在时返回空对象）
// GET /api/v1/space/:slug/page-config
func (h *PageConfigHandler) GetPublicPageConfig(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "slug 不能为空"})
		return
	}

	// 按 slug 或 UID 查找用户（排除停用账号）
	query := h.db.Model(&models.User{}).Select("uid").Where("is_active = ?", true)
	if uid, err := strconv.ParseInt(slug, 10, 64); err == nil {
		query = query.Where("slug = ? OR uid = ?", slug, uid)
	} else {
		query = query.Where("slug = ?", slug)
	}

	var userUID int64
	if err := query.Take(&userUID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "用户不存在"})
		return
	}

	var config models.PageConfig
	if err := h.db.Where("user_uid = ?", userUID).First(&config).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": parsePageConfig(config.Config),
	})
}
