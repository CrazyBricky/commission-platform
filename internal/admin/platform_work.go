package admin

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/pkg/response"
	"github.com/crizybrick/commission-platform/internal/service"
	"github.com/gin-gonic/gin"
)

// ==================== 平台精选作品管理 ====================

// PlatformWorkRequest 新增平台精选作品请求
type PlatformWorkRequest struct {
	// 作品图片地址（必填，支持本站 /uploads 相对路径或 HTTP/HTTPS 地址）
	ImageURL string `json:"image_url" binding:"required"`
	// 作品介绍（必填）
	Intro string `json:"intro" binding:"required"`
	// 排序（可选，越小越靠前）
	SortOrder int `json:"sort_order"`
}

// PlatformWorkItem 平台精选作品列表项
type PlatformWorkItem struct {
	ID        uint64 `json:"id"`
	ImageURL  string `json:"image_url"`
	Intro     string `json:"intro"`
	SortOrder int    `json:"sort_order"`
	CreatedAt string `json:"created_at"`
}

// PlatformWorkListResponse 平台精选作品列表响应（与公开画廊同构）
type PlatformWorkListResponse struct {
	List     []PlatformWorkItem `json:"list"`
	Total    int64              `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
}

// ErrPlatformWorkNotFound 平台作品不存在
var ErrPlatformWorkNotFound = errors.New("作品不存在")

// normalizePlatformWorkImageURL 校验作品图片地址：
// 本站上传文件使用 /uploads 相对路径直接放行，外部地址复用公共资源地址校验（仅 HTTP/HTTPS）
func normalizePlatformWorkImageURL(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", errors.New("图片地址不能为空")
	}
	if strings.HasPrefix(value, "/uploads/") {
		return value, nil
	}
	normalized, err := service.NormalizePublicAssetURL(value)
	if err != nil {
		return "", errors.New("图片地址仅支持 HTTP/HTTPS 或本站 /uploads 路径")
	}
	return normalized, nil
}

// GetPlatformWorks 获取平台精选作品列表（按 sort_order 升序、创建时间倒序）
func (s *AdminService) GetPlatformWorks(page, pageSize int) (*PlatformWorkListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 12
	}

	var total int64
	if err := s.db.Model(&models.PlatformWork{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("查询作品总数失败: %w", err)
	}

	var works []models.PlatformWork
	offset := (page - 1) * pageSize
	if err := s.db.
		Order("sort_order ASC, created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&works).Error; err != nil {
		return nil, fmt.Errorf("查询作品列表失败: %w", err)
	}

	items := make([]PlatformWorkItem, 0, len(works))
	for _, work := range works {
		items = append(items, PlatformWorkItem{
			ID:        work.ID,
			ImageURL:  work.ImageURL,
			Intro:     work.Intro,
			SortOrder: work.SortOrder,
			CreatedAt: work.CreatedAt.Format(time.RFC3339),
		})
	}

	return &PlatformWorkListResponse{
		List:     items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// CreatePlatformWork 新增平台精选作品
func (s *AdminService) CreatePlatformWork(req *PlatformWorkRequest) (*models.PlatformWork, error) {
	imageURL, err := normalizePlatformWorkImageURL(req.ImageURL)
	if err != nil {
		return nil, err
	}
	intro := strings.TrimSpace(req.Intro)
	if intro == "" {
		return nil, errors.New("作品介绍不能为空")
	}

	work := &models.PlatformWork{
		ImageURL:  imageURL,
		Intro:     intro,
		SortOrder: req.SortOrder,
	}
	if err := s.db.Create(work).Error; err != nil {
		return nil, fmt.Errorf("创建平台作品失败: %w", err)
	}
	return work, nil
}

// DeletePlatformWork 删除平台精选作品（硬删除）
func (s *AdminService) DeletePlatformWork(id uint64) error {
	result := s.db.Delete(&models.PlatformWork{}, id)
	if result.Error != nil {
		return fmt.Errorf("删除平台作品失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrPlatformWorkNotFound
	}
	return nil
}

// GetPlatformWorks 获取平台精选作品列表（管理员）
// GET /api/v1/admin/works?page=1&page_size=12
func (h *AdminHandler) GetPlatformWorks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "12"))

	resp, err := h.adminService.GetPlatformWorks(page, pageSize)
	if err != nil {
		log.Printf("[GetPlatformWorks] 错误: %v", err)
		response.InternalError(c, "获取作品列表失败")
		return
	}

	response.Success(c, resp)
}

// CreatePlatformWork 新增平台精选作品（管理员）
// POST /api/v1/admin/works
func (h *AdminHandler) CreatePlatformWork(c *gin.Context) {
	var req PlatformWorkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	work, err := h.adminService.CreatePlatformWork(&req)
	if err != nil {
		log.Printf("[CreatePlatformWork] 错误: %v", err)
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMessage(c, "创建成功", work)
}

// DeletePlatformWork 删除平台精选作品（管理员，硬删除）
// DELETE /api/v1/admin/works/:id
func (h *AdminHandler) DeletePlatformWork(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "ID格式错误")
		return
	}

	if err := h.adminService.DeletePlatformWork(id); err != nil {
		if errors.Is(err, ErrPlatformWorkNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		log.Printf("[DeletePlatformWork] 错误: %v", err)
		response.InternalError(c, "删除作品失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", gin.H{"message": "删除成功"})
}
