package middleware

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// newUploadTestRouter 模拟上传路由：硬限制 + FormFile 解析 + 413 判定
func newUploadTestRouter(limit int64) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/upload", UploadBodyLimit(limit), func(c *gin.Context) {
		if _, err := c.FormFile("file"); err != nil {
			if IsBodyTooLarge(err) {
				c.Status(http.StatusRequestEntityTooLarge)
				return
			}
			c.Status(http.StatusBadRequest)
			return
		}
		c.Status(http.StatusOK)
	})
	return r
}

func multipartBody(t *testing.T, size int) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "test.txt")
	if err != nil {
		t.Fatalf("创建表单文件失败: %v", err)
	}
	if _, err := part.Write(bytes.Repeat([]byte("a"), size)); err != nil {
		t.Fatalf("写入文件内容失败: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("关闭 multipart writer 失败: %v", err)
	}
	return body, writer.FormDataContentType()
}

func TestUploadBodyLimit_RejectsOversizedBody(t *testing.T) {
	const limit = 1024
	r := newUploadTestRouter(limit)

	body, contentType := multipartBody(t, 10*1024)
	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", contentType)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("超限请求应返回 413，实际: %d", recorder.Code)
	}
}

func TestUploadBodyLimit_AllowsBodyWithinLimit(t *testing.T) {
	const limit = 10 * 1024
	r := newUploadTestRouter(limit)

	body, contentType := multipartBody(t, 1024)
	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", contentType)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("未超限请求应返回 200，实际: %d", recorder.Code)
	}
}

func TestIsBodyTooLarge(t *testing.T) {
	if IsBodyTooLarge(nil) {
		t.Fatal("nil 错误不应判定为超限")
	}
	if IsBodyTooLarge(http.ErrHijacked) {
		t.Fatal("无关错误不应判定为超限")
	}
	// MaxBytesError 的正向判定已由 TestUploadBodyLimit_RejectsOversizedBody 覆盖
}
