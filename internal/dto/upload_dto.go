package dto

// UploadResponse 文件上传响应
type UploadResponse struct {
	// 原始文件名
	OriginalName string `json:"original_name"`
	// 文件访问URL
	URL string `json:"url"`
	// 文件大小（字节）
	Size int64 `json:"size"`
	// 文件类型
	ContentType string `json:"content_type"`
}
