package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// UploadBodyLimit 在 multipart 解析之前对请求体施加硬性大小上限。
// 文件大小校验发生在解析之后，仅靠它无法阻止超大 body 被写入临时磁盘，
// 因此上传路由必须先挂此中间件。
func UploadBodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}

// IsBodyTooLarge 判断错误是否由请求体超过 UploadBodyLimit 上限导致。
func IsBodyTooLarge(err error) bool {
	var maxBytesErr *http.MaxBytesError
	return errors.As(err, &maxBytesErr)
}
