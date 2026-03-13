package handler

import (
	"log"

	"github.com/crizybrick/commission-platform/internal/middleware"
	"github.com/crizybrick/commission-platform/internal/pkg/response"
	"github.com/crizybrick/commission-platform/internal/service"
	"github.com/gin-gonic/gin"
)

// UploadHandler 文件上传处理器
type UploadHandler struct {
	uploadService *service.UploadService
}

// NewUploadHandler 创建文件上传处理器
func NewUploadHandler(uploadService *service.UploadService) *UploadHandler {
	return &UploadHandler{uploadService: uploadService}
}

// UploadFile 上传文件
// POST /api/v1/upload
func (h *UploadHandler) UploadFile(c *gin.Context) {
	// 获取当前用户ID（确保已登录）
	_, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 获取上传的文件
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请选择要上传的文件: "+err.Error())
		return
	}

	// 调用 Service 层处理上传
	resp, err := h.uploadService.UploadFile(fileHeader)
	if err != nil {
		log.Printf("[UploadFile] 错误: %v", err)
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMessage(c, "文件上传成功", resp)
}
