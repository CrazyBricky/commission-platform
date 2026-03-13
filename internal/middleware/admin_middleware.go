package middleware

import (
	"net/http"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// AdminRequired 管理员权限检查中间件
// 必须在 AuthMiddleware 之后使用
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从 Context 获取用户角色
		userRole, exists := GetUserRole(c)
		if !exists {
			response.Error(c, http.StatusUnauthorized, 401, "未登录或登录已过期")
			c.Abort()
			return
		}

		// 检查是否为管理员
		if models.UserRole(userRole) != models.UserRoleAdmin {
			response.Error(c, http.StatusForbidden, 403, "权限不足，仅管理员可访问")
			c.Abort()
			return
		}

		c.Next()
	}
}
