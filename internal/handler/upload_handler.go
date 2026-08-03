package handler

import (
	"errors"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/crizybrick/commission-platform/internal/middleware"
	"github.com/crizybrick/commission-platform/internal/pkg/response"
	"github.com/crizybrick/commission-platform/internal/service"
	"github.com/gin-gonic/gin"
)

// UploadHandler 文件上传处理器
type UploadHandler struct {
	uploadService *service.UploadService
}

// NewUploadHandler 创建上传处理器
func NewUploadHandler(uploadService *service.UploadService) *UploadHandler {
	return &UploadHandler{
		uploadService: uploadService,
	}
}

// UploadFile 通用文件上传
// POST /api/v1/upload
func (h *UploadHandler) UploadFile(c *gin.Context) {
	// 获取当前用户ID（确保已登录）
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 获取上传的文件
	fileHeader, err := c.FormFile("file")
	if err != nil {
		if middleware.IsBodyTooLarge(err) {
			response.Error(c, http.StatusRequestEntityTooLarge, 413, "文件大小超过限制")
			return
		}
		response.BadRequest(c, "请选择要上传的文件: "+err.Error())
		return
	}

	// 调用 Service 层处理上传
	resp, err := h.uploadService.UploadFile(userID, fileHeader)
	if err != nil {
		log.Printf("[UploadFile] 错误: %v", err)
		if errors.Is(err, service.ErrUploadQuotaExceeded) {
			response.Error(c, http.StatusTooManyRequests, 429, err.Error())
			return
		}
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, resp)
}

// UploadAvatar 上传头像（专门处理头像上传）
// POST /api/v1/upload/avatar
func (h *UploadHandler) UploadAvatar(c *gin.Context) {
	// 获取当前用户ID（确保已登录）
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 获取上传的文件
	file, err := c.FormFile("avatar")
	if err != nil {
		response.BadRequest(c, "请选择要上传的图片")
		return
	}

	// 校验文件大小（最大 2MB）
	const maxSize = 2 * 1024 * 1024 // 2MB
	if file.Size > maxSize {
		response.BadRequest(c, "图片大小不能超过2MB")
		return
	}

	// 校验文件类型 - 只允许图片
	contentType := file.Header.Get("Content-Type")
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/gif":  true,
	}
	if !allowedTypes[contentType] {
		response.BadRequest(c, "仅支持 JPG、PNG、GIF 格式的图片")
		return
	}

	// 验证文件扩展名
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExts := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
	}
	if !allowedExts[ext] {
		response.BadRequest(c, "不支持的文件格式")
		return
	}

	// 使用 service 保存文件
	result, err := h.uploadService.UploadFile(userID, file)
	if err != nil {
		response.InternalError(c, "保存文件失败")
		return
	}

	// 返回统一的响应格式
	response.Success(c, gin.H{
		"url":          result.URL,
		"filename":     result.OriginalName,
		"size":         result.Size,
		"content_type": result.ContentType,
	})
}

// ServeUploads 提供上传文件的 HTTP 服务
// 这个用于开发环境测试，生产环境建议使用 Nginx 直接服务静态文件
func (h *UploadHandler) ServeUploads(c *gin.Context) {
	filename := c.Param("filename")
	// 安全检查：防止目录遍历
	if strings.Contains(filename, "..") || strings.Contains(filename, "/") || strings.Contains(filename, "\\") {
		c.Status(http.StatusNotFound)
		return
	}

	filepath := filepath.Join("./uploads", filename)
	c.File(filepath)
}
