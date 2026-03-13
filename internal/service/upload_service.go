package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/crizybrick/commission-platform/internal/dto"
)

const (
	// UploadDir 上传文件保存目录
	UploadDir = "./uploads"
	// MaxFileSize 最大文件大小 10MB
	MaxFileSize = 10 * 1024 * 1024
)

// UploadService 文件上传服务
type UploadService struct {
	uploadDir string
	baseURL   string
}

// NewUploadService 创建文件上传服务实例
// baseURL: 文件访问的基础URL，如 "/uploads"
func NewUploadService(baseURL string) *UploadService {
	return &UploadService{
		uploadDir: UploadDir,
		baseURL:   baseURL,
	}
}

// UploadFile 上传文件
func (s *UploadService) UploadFile(fileHeader *multipart.FileHeader) (*dto.UploadResponse, error) {
	// 1. 检查文件大小
	if fileHeader.Size > MaxFileSize {
		return nil, fmt.Errorf("文件大小超过限制（最大 %d MB）", MaxFileSize/1024/1024)
	}

	// 2. 检查文件类型（只允许图片和常见文档）
	contentType := fileHeader.Header.Get("Content-Type")
	if !isAllowedFileType(contentType) {
		return nil, fmt.Errorf("不支持的文件类型: %s", contentType)
	}

	// 3. 确保上传目录存在
	if err := s.ensureUploadDir(); err != nil {
		return nil, fmt.Errorf("创建上传目录失败: %w", err)
	}

	// 4. 生成文件名：时间戳_UUID.扩展名
	timestamp := time.Now().Format("20060102_150405")
	uuid, err := generateShortUUID(8)
	if err != nil {
		return nil, fmt.Errorf("生成文件名失败: %w", err)
	}

	ext := filepath.Ext(fileHeader.Filename)
	if ext == "" {
		ext = ".bin"
	}
	// 统一小写扩展名
	ext = strings.ToLower(ext)

	filename := fmt.Sprintf("%s_%s%s", timestamp, uuid, ext)
	filepath := filepath.Join(s.uploadDir, filename)

	// 5. 打开上传的文件
	src, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("打开上传文件失败: %w", err)
	}
	defer src.Close()

	// 6. 创建目标文件
	dst, err := os.Create(filepath)
	if err != nil {
		return nil, fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer dst.Close()

	// 7. 复制文件内容
	if _, err := io.Copy(dst, src); err != nil {
		return nil, fmt.Errorf("保存文件失败: %w", err)
	}

	// 8. 组装响应
	resp := &dto.UploadResponse{
		OriginalName: fileHeader.Filename,
		URL:          fmt.Sprintf("%s/%s", s.baseURL, filename),
		Size:         fileHeader.Size,
		ContentType:  contentType,
	}

	return resp, nil
}

// ensureUploadDir 确保上传目录存在
func (s *UploadService) ensureUploadDir() error {
	if _, err := os.Stat(s.uploadDir); os.IsNotExist(err) {
		return os.MkdirAll(s.uploadDir, 0755)
	}
	return nil
}

// isAllowedFileType 检查文件类型是否允许
func isAllowedFileType(contentType string) bool {
	// 允许的图片类型
	allowedTypes := []string{
		"image/jpeg",
		"image/png",
		"image/gif",
		"image/webp",
		"image/bmp",
		"image/svg+xml",
	}

	// 允许的文档类型
	allowedTypes = append(allowedTypes,
		"application/pdf",
		"text/plain",
		"application/msword",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	)

	for _, t := range allowedTypes {
		if contentType == t {
			return true
		}
	}

	return false
}

// generateShortUUID 生成短UUID
func generateShortUUID(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes)[:length], nil
}

// ==================== 水印图生成（交付物专用）====================

const (
	// OriginalDir 原图保存目录
	OriginalDir = "./uploads/originals"
	// WatermarkDir 水印图保存目录
	WatermarkDir = "./uploads/watermarks"
)

// GenerateWatermarkImage 生成带水印的图片
// 当前为模拟实现：将原图复制一份到水印目录
// TODO: 未来接入真实图像处理库（如 go 的 imaging 库或调用 OSS 图像处理服务）
func (s *UploadService) GenerateWatermarkImage(originalPath string) (string, error) {
	// 确保水印目录存在
	if err := os.MkdirAll(WatermarkDir, 0755); err != nil {
		return "", fmt.Errorf("创建水印目录失败: %w", err)
	}

	// 读取原图文件
	originalData, err := os.ReadFile(originalPath)
	if err != nil {
		return "", fmt.Errorf("读取原图失败: %w", err)
	}

	// 生成水印图文件名：watermark_原文件名
	filename := filepath.Base(originalPath)
	watermarkFilename := fmt.Sprintf("watermark_%s", filename)
	watermarkPath := filepath.Join(WatermarkDir, watermarkFilename)

	// 模拟水印处理：当前直接复制原图
	// TODO: 接入真实水印处理，如：
	// 1. 压缩图片质量
	// 2. 添加文字/图片水印
	// 3. 降低分辨率
	if err := os.WriteFile(watermarkPath, originalData, 0644); err != nil {
		return "", fmt.Errorf("保存水印图失败: %w", err)
	}

	return watermarkPath, nil
}

// SaveOriginalImage 保存原图到 originals 目录
func (s *UploadService) SaveOriginalImage(fileHeader *multipart.FileHeader) (string, error) {
	// 确保原图目录存在
	if err := os.MkdirAll(OriginalDir, 0755); err != nil {
		return "", fmt.Errorf("创建原图目录失败: %w", err)
	}

	// 生成文件名
	timestamp := time.Now().Format("20060102_150405")
	uuid, err := generateShortUUID(8)
	if err != nil {
		return "", fmt.Errorf("生成文件名失败: %w", err)
	}

	ext := filepath.Ext(fileHeader.Filename)
	if ext == "" {
		ext = ".jpg"
	}
	ext = strings.ToLower(ext)

	filename := fmt.Sprintf("%s_%s%s", timestamp, uuid, ext)
	filepath := filepath.Join(OriginalDir, filename)

	// 打开上传的文件
	src, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("打开上传文件失败: %w", err)
	}
	defer src.Close()

	// 创建目标文件
	dst, err := os.Create(filepath)
	if err != nil {
		return "", fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer dst.Close()

	// 复制文件内容
	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("保存原图失败: %w", err)
	}

	return filepath, nil
}
