package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GalleryHandler 平台公开画廊处理器
type GalleryHandler struct {
	db *gorm.DB
}

// NewGalleryHandler 创建处理器实例
func NewGalleryHandler(db *gorm.DB) *GalleryHandler {
	return &GalleryHandler{db: db}
}

// galleryWorkItem 公开画廊作品项
type galleryWorkItem struct {
	ID        uint64    `json:"id"`
	ImageURL  string    `json:"image_url"`
	Intro     string    `json:"intro"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
}

// GetGallery 获取平台公开画廊（分页）
// GET /api/v1/gallery?page=1&page_size=12
// 展示管理员维护的平台精选作品，按 sort_order 升序、创建时间倒序排列
func (h *GalleryHandler) GetGallery(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "12"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 12
	}

	var total int64
	if err := h.db.Model(&models.PlatformWork{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	var works []models.PlatformWork
	offset := (page - 1) * pageSize
	if err := h.db.
		Order("sort_order ASC, created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&works).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	list := make([]galleryWorkItem, 0, len(works))
	for _, work := range works {
		list = append(list, galleryWorkItem{
			ID:        work.ID,
			ImageURL:  work.ImageURL,
			Intro:     work.Intro,
			SortOrder: work.SortOrder,
			CreatedAt: work.CreatedAt,
		})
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
