package handler

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ThemePresetHandler 平台主题预设处理器
type ThemePresetHandler struct {
	db *gorm.DB
}

// NewThemePresetHandler 创建处理器实例
func NewThemePresetHandler(db *gorm.DB) *ThemePresetHandler {
	return &ThemePresetHandler{db: db}
}

// hexColorPattern 十六进制颜色格式：#RRGGBB
var hexColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// ThemePresetRequest 创建/更新主题预设请求
type ThemePresetRequest struct {
	Name           string `json:"name" binding:"required"`
	PrimaryColor   string `json:"primary_color"`
	PrimaryDark    string `json:"primary_dark"`
	SecondaryColor string `json:"secondary_color"`
	AccentColor    string `json:"accent_color"`
	BgLight        string `json:"bg_light"`
	IsActive       *bool  `json:"is_active"`
	SortOrder      int    `json:"sort_order"`
}

// validateThemePresetRequest 校验预设名称与颜色格式（颜色留空表示不设置）
func validateThemePresetRequest(req *ThemePresetRequest) string {
	if strings.TrimSpace(req.Name) == "" {
		return "预设名称不能为空"
	}
	colors := map[string]string{
		"primary_color":   req.PrimaryColor,
		"primary_dark":    req.PrimaryDark,
		"secondary_color": req.SecondaryColor,
		"accent_color":    req.AccentColor,
		"bg_light":        req.BgLight,
	}
	for field, color := range colors {
		if color != "" && !hexColorPattern.MatchString(color) {
			return field + " 颜色格式错误，应为 #RRGGBB"
		}
	}
	return ""
}

// ==================== 公开接口 ====================

// GetThemePresets 获取启用的主题预设列表（公开）
// GET /api/v1/theme-presets
func (h *ThemePresetHandler) GetThemePresets(c *gin.Context) {
	var presets []models.ThemePreset
	if err := h.db.Where("is_active = ?", true).
		Order("sort_order ASC, id ASC").
		Find(&presets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"list": presets,
		},
	})
}

// ==================== 管理员接口 ====================

// GetAllThemePresets 获取全部主题预设（含停用，管理员）
// GET /api/v1/admin/theme-presets
func (h *ThemePresetHandler) GetAllThemePresets(c *gin.Context) {
	var presets []models.ThemePreset
	if err := h.db.Order("sort_order ASC, id ASC").Find(&presets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"list": presets,
		},
	})
}

// CreateThemePreset 创建主题预设（管理员）
// POST /api/v1/admin/theme-presets
func (h *ThemePresetHandler) CreateThemePreset(c *gin.Context) {
	var req ThemePresetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误: " + err.Error()})
		return
	}

	if errMsg := validateThemePresetRequest(&req); errMsg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": errMsg})
		return
	}

	preset := models.ThemePreset{
		Name:           strings.TrimSpace(req.Name),
		PrimaryColor:   req.PrimaryColor,
		PrimaryDark:    req.PrimaryDark,
		SecondaryColor: req.SecondaryColor,
		AccentColor:    req.AccentColor,
		BgLight:        req.BgLight,
		IsActive:       true,
		SortOrder:      req.SortOrder,
	}
	if req.IsActive != nil {
		preset.IsActive = *req.IsActive
	}

	if err := h.db.Create(&preset).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code":    0,
		"message": "创建成功",
		"data":    preset,
	})
}

// UpdateThemePreset 更新主题预设（管理员）
// PUT /api/v1/admin/theme-presets/:id
func (h *ThemePresetHandler) UpdateThemePreset(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "ID格式错误"})
		return
	}

	var req ThemePresetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误: " + err.Error()})
		return
	}

	if errMsg := validateThemePresetRequest(&req); errMsg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": errMsg})
		return
	}

	var preset models.ThemePreset
	if err := h.db.First(&preset, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "主题预设不存在"})
		return
	}

	updates := map[string]interface{}{
		"name":            strings.TrimSpace(req.Name),
		"primary_color":   req.PrimaryColor,
		"primary_dark":    req.PrimaryDark,
		"secondary_color": req.SecondaryColor,
		"accent_color":    req.AccentColor,
		"bg_light":        req.BgLight,
		"sort_order":      req.SortOrder,
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}

	if err := h.db.Model(&preset).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "更新成功",
	})
}

// DeleteThemePreset 删除主题预设（管理员）
// DELETE /api/v1/admin/theme-presets/:id
func (h *ThemePresetHandler) DeleteThemePreset(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "ID格式错误"})
		return
	}

	result := h.db.Delete(&models.ThemePreset{}, id)
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "主题预设不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "删除成功",
	})
}
