package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	// UploadDir 上传文件保存目录
	UploadDir = "./uploads/files"
	// MaxFileSize 最大文件大小 10MB
	MaxFileSize = 10 * 1024 * 1024
	// MultipartOverhead 预留给 multipart 边界与表单字段的额外字节数，
	// 用于配合 middleware.UploadBodyLimit 计算请求体硬上限。
	MultipartOverhead = 1 * 1024 * 1024
	// UploadRateLimitPerHour 单用户每小时上传次数上限
	UploadRateLimitPerHour = 20
	// UploadDailyBytesLimit 单用户每天上传字节数上限（100MB）
	UploadDailyBytesLimit = 100 * 1024 * 1024
)

// ErrInvalidUpload identifies upload errors caused by invalid user input.
var ErrInvalidUpload = errors.New("invalid upload")

// ErrUploadQuotaExceeded 标识上传配额超限（次数或字节数）
var ErrUploadQuotaExceeded = errors.New("上传配额已超限")

type uploadValidationError struct {
	message string
}

func (e *uploadValidationError) Error() string {
	return e.message
}

func (e *uploadValidationError) Is(target error) bool {
	return target == ErrInvalidUpload
}

func invalidUpload(message string, args ...interface{}) error {
	return &uploadValidationError{message: fmt.Sprintf(message, args...)}
}

// UploadService 文件上传服务
type UploadService struct {
	uploadDir string
	baseURL   string
	db        *gorm.DB
	rdb       redis.Cmdable // 为 nil 时跳过配额检查（单测友好）
}

// NewUploadService 创建文件上传服务实例
// baseURL: 文件访问的基础URL，如 "/uploads"
// db: 用于写入 UploadedFile 登记记录，可为 nil（跳过登记）
// rdb: 可选，传入时启用上传配额检查
func NewUploadService(baseURL string, db *gorm.DB, rdb ...redis.Cmdable) *UploadService {
	s := &UploadService{
		uploadDir: UploadDir,
		baseURL:   baseURL,
		db:        db,
	}
	if len(rdb) > 0 {
		s.rdb = rdb[0]
	}
	return s
}

// CheckUploadQuota 检查用户本次上传是否触发配额限制
// 计数窗口（1 小时）随检查递增；字节窗口（24 小时）只做预估检查，
// 实际字节数在上传成功后由 RecordUploadBytes 记录。
func (s *UploadService) CheckUploadQuota(userID int64, size int64) error {
	if s.rdb == nil {
		return nil
	}
	ctx := context.Background()

	// 次数窗口：INCR + 首次 EXPIRE 1h
	countKey := fmt.Sprintf("upload:count:%d", userID)
	count, err := s.rdb.Incr(ctx, countKey).Result()
	if err != nil {
		return fmt.Errorf("记录上传次数失败: %w", err)
	}
	if count == 1 {
		s.rdb.Expire(ctx, countKey, time.Hour)
	}
	if count > UploadRateLimitPerHour {
		return fmt.Errorf("%w: 每小时最多上传 %d 次，请稍后再试", ErrUploadQuotaExceeded, UploadRateLimitPerHour)
	}

	// 字节窗口：预估检查，超限即拒
	bytesKey := fmt.Sprintf("upload:bytes:%d", userID)
	usedBytes, err := s.rdb.Get(ctx, bytesKey).Int64()
	if err != nil && !errors.Is(err, redis.Nil) {
		return fmt.Errorf("查询上传字节数失败: %w", err)
	}
	if usedBytes+size > UploadDailyBytesLimit {
		return fmt.Errorf("%w: 每天最多上传 %d MB", ErrUploadQuotaExceeded, UploadDailyBytesLimit/1024/1024)
	}
	return nil
}

// RecordUploadBytes 上传成功后记录字节数（INCRBY + 首次 EXPIRE 24h）
func (s *UploadService) RecordUploadBytes(userID int64, size int64) {
	if s.rdb == nil || size <= 0 {
		return
	}
	ctx := context.Background()
	bytesKey := fmt.Sprintf("upload:bytes:%d", userID)
	total, err := s.rdb.IncrBy(ctx, bytesKey, size).Result()
	if err != nil {
		return
	}
	if total == size {
		s.rdb.Expire(ctx, bytesKey, 24*time.Hour)
	}
}

// UploadFile 上传文件
func (s *UploadService) UploadFile(userID int64, fileHeader *multipart.FileHeader) (*dto.UploadResponse, error) {
	if fileHeader == nil {
		return nil, invalidUpload("请选择要上传的文件")
	}
	// 1. 检查文件大小
	if fileHeader.Size > MaxFileSize {
		return nil, invalidUpload("文件大小超过限制（最大 %d MB）", MaxFileSize/1024/1024)
	}

	// 2. 配额检查：次数与字节任一触限即拒
	if err := s.CheckUploadQuota(userID, fileHeader.Size); err != nil {
		return nil, err
	}

	// 3. 根据文件内容识别类型，不信任客户端提交的 Content-Type 和扩展名。
	contentType, ext, err := detectUploadedFileType(fileHeader, false)
	if err != nil {
		return nil, err
	}

	// 4. 确保上传目录存在
	if err := s.ensureUploadDir(); err != nil {
		return nil, fmt.Errorf("创建上传目录失败: %w", err)
	}

	// 5. 生成文件名：时间戳_UUID.扩展名
	timestamp := time.Now().Format("20060102_150405")
	uuid, err := generateShortUUID(32)
	if err != nil {
		return nil, fmt.Errorf("生成文件名失败: %w", err)
	}

	filename := fmt.Sprintf("%s_%s%s", timestamp, uuid, ext)
	destinationPath := filepath.Join(s.uploadDir, filename)

	// 6. 打开上传的文件
	src, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("打开上传文件失败: %w", err)
	}
	defer src.Close()

	// 7. 创建目标文件
	dst, err := os.Create(destinationPath)
	if err != nil {
		return nil, fmt.Errorf("创建目标文件失败: %w", err)
	}

	// 8. 复制文件内容
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		_ = os.Remove(destinationPath)
		return nil, fmt.Errorf("保存文件失败: %w", err)
	}
	if err := dst.Close(); err != nil {
		_ = os.Remove(destinationPath)
		return nil, fmt.Errorf("保存文件失败: %w", err)
	}

	// 9. 组装响应
	resp := &dto.UploadResponse{
		OriginalName: fileHeader.Filename,
		URL:          fmt.Sprintf("%s/%s", s.baseURL, filename),
		Size:         fileHeader.Size,
		ContentType:  contentType,
	}

	// 10. 登记 UploadedFile 记录（通用用途，供配额追溯与聊天附件绑定）
	if s.db != nil {
		record := &models.UploadedFile{
			StorageName: filename,
			URL:         resp.URL,
			OwnerUID:    userID,
			Purpose:     models.UploadPurposeGeneric,
			Size:        fileHeader.Size,
			ContentType: contentType,
		}
		if err := s.db.Create(record).Error; err != nil {
			_ = os.Remove(destinationPath)
			return nil, fmt.Errorf("登记上传文件失败: %w", err)
		}
	}

	// 11. 记录本次上传字节数
	s.RecordUploadBytes(userID, fileHeader.Size)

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
	_, ok := allowedFileTypes[contentType]
	return ok
}

var allowedFileTypes = map[string]string{
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/gif":       ".gif",
	"application/pdf": ".pdf",
	"application/zip": ".zip",
	"text/plain":      ".txt",
}

var allowedDeliverableTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
}

func detectUploadedFileType(fileHeader *multipart.FileHeader, imageOnly bool) (string, string, error) {
	if fileHeader == nil {
		return "", "", invalidUpload("请选择要上传的文件")
	}
	file, err := fileHeader.Open()
	if err != nil {
		return "", "", fmt.Errorf("打开上传文件失败: %w", err)
	}
	defer file.Close()

	header := make([]byte, 512)
	n, readErr := io.ReadFull(file, header)
	if readErr != nil && readErr != io.ErrUnexpectedEOF && readErr != io.EOF {
		return "", "", fmt.Errorf("读取上传文件失败: %w", readErr)
	}
	if n == 0 {
		return "", "", invalidUpload("不能上传空文件")
	}

	contentType := http.DetectContentType(header[:n])
	// DetectContentType 对文本类型会带 charset 参数（如 "text/plain; charset=utf-8"），
	// 查白名单前需要归一化为纯媒体类型。
	if mediaType, _, err := mime.ParseMediaType(contentType); err == nil {
		contentType = mediaType
	}
	allowedTypes := allowedFileTypes
	if imageOnly {
		allowedTypes = allowedDeliverableTypes
	}
	ext, ok := allowedTypes[contentType]
	if !ok {
		return "", "", invalidUpload("不支持的文件类型: %s", contentType)
	}
	return contentType, ext, nil
}

// generateShortUUID 生成短UUID
func generateShortUUID(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("随机标识长度必须大于 0")
	}
	bytes := make([]byte, (length+1)/2)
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

// GenerateWatermarkImage 生成带重复半透明网纹的 PNG 预览图。
func (s *UploadService) GenerateWatermarkImage(originalPath string) (string, error) {
	// 确保水印目录存在
	if err := os.MkdirAll(WatermarkDir, 0755); err != nil {
		return "", fmt.Errorf("创建水印目录失败: %w", err)
	}

	source, err := os.Open(originalPath)
	if err != nil {
		return "", fmt.Errorf("打开原图失败: %w", err)
	}
	defer source.Close()

	original, _, err := image.Decode(source)
	if err != nil {
		return "", invalidUpload("图片内容无法解析")
	}

	bounds := original.Bounds()
	watermarked := image.NewRGBA(bounds)
	draw.Draw(watermarked, bounds, original, bounds.Min, draw.Src)
	overlay := color.RGBA{R: 255, G: 255, B: 255, A: 72}
	bandWidth := maxInt(8, bounds.Dx()/80)
	spacing := maxInt(80, bounds.Dx()/5)
	for offset := -bounds.Dy(); offset < bounds.Dx(); offset += spacing {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			x := bounds.Min.X + offset + (y - bounds.Min.Y)
			draw.Draw(watermarked, image.Rect(x, y, x+bandWidth, y+1), &image.Uniform{C: overlay}, image.Point{}, draw.Over)
		}
	}

	// 生成水印图文件名：watermark_原文件名
	filename := filepath.Base(originalPath)
	watermarkFilename := fmt.Sprintf("watermark_%s.png", filename)
	watermarkPath := filepath.Join(WatermarkDir, watermarkFilename)

	destination, err := os.Create(watermarkPath)
	if err != nil {
		return "", fmt.Errorf("创建水印图失败: %w", err)
	}
	defer destination.Close()
	if err := png.Encode(destination, watermarked); err != nil {
		return "", fmt.Errorf("保存水印图失败: %w", err)
	}

	return watermarkPath, nil
}

// SaveOriginalImage 保存原图到 originals 目录
func (s *UploadService) SaveOriginalImage(fileHeader *multipart.FileHeader) (string, error) {
	if fileHeader == nil {
		return "", invalidUpload("请选择要上传的图片")
	}
	if fileHeader.Size > MaxFileSize {
		return "", invalidUpload("文件大小超过限制（最大 %d MB）", MaxFileSize/1024/1024)
	}
	_, ext, err := detectUploadedFileType(fileHeader, true)
	if err != nil {
		return "", err
	}

	// 确保原图目录存在
	if err := os.MkdirAll(OriginalDir, 0755); err != nil {
		return "", fmt.Errorf("创建原图目录失败: %w", err)
	}

	// 生成文件名
	timestamp := time.Now().Format("20060102_150405")
	uuid, err := generateShortUUID(32)
	if err != nil {
		return "", fmt.Errorf("生成文件名失败: %w", err)
	}

	filename := fmt.Sprintf("%s_%s%s", timestamp, uuid, ext)
	destinationPath := filepath.Join(OriginalDir, filename)

	// 打开上传的文件
	src, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("打开上传文件失败: %w", err)
	}
	defer src.Close()

	// 创建目标文件
	dst, err := os.Create(destinationPath)
	if err != nil {
		return "", fmt.Errorf("创建目标文件失败: %w", err)
	}

	// 复制文件内容
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		_ = os.Remove(destinationPath)
		return "", fmt.Errorf("保存原图失败: %w", err)
	}
	if err := dst.Close(); err != nil {
		_ = os.Remove(destinationPath)
		return "", fmt.Errorf("保存原图失败: %w", err)
	}

	return destinationPath, nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
