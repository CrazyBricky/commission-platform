package middleware

import (
	"net/http"
	"strings"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/pkg/jwt"
	"github.com/crizybrick/commission-platform/internal/pkg/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ContextKey 定义 Gin Context 中存储用户信息的键
type ContextKey string

const (
	// ContextKeyUserID 用户ID在Context中的键
	ContextKeyUserID ContextKey = "user_id"
	// ContextKeyUserRole 用户角色在Context中的键
	ContextKeyUserRole ContextKey = "user_role"
	// ContextKeyClaims 完整Claims在Context中的键
	ContextKeyClaims ContextKey = "claims"
)

// AuthMiddleware JWT 认证中间件
// 解析前端 Header 中的 Authorization: Bearer <token>
func AuthMiddleware(databases ...*gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 获取 Authorization Header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, http.StatusUnauthorized, 401, "缺少 Authorization Header")
			c.Abort()
			return
		}

		// 2. 解析 Bearer Token
		// 格式: "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			response.Error(c, http.StatusUnauthorized, 401, "Authorization 格式错误，应为 'Bearer <token>'")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 3. 解析并验证 Token
		claims, err := jwt.ParseAccessToken(tokenString, nil)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, 401, "无效的 Token: "+err.Error())
			c.Abort()
			return
		}

		// 4. 有数据库连接时，以数据库中的实时账户状态和角色为准。
		// 这样停用、删除或降权会立即生效，而不是继续信任旧 Token 中的角色。
		if len(databases) > 0 && databases[0] != nil {
			var user models.User
			if err := databases[0].Where("uid = ? AND is_active = ?", claims.UserID, true).First(&user).Error; err != nil {
				response.Error(c, http.StatusUnauthorized, 401, "用户不存在或已被停用")
				c.Abort()
				return
			}
			claims.Role = user.Role
		}

		// 5. 将用户信息存入 Context，供后续使用
		c.Set(string(ContextKeyUserID), claims.UserID)
		c.Set(string(ContextKeyUserRole), string(claims.Role))
		c.Set(string(ContextKeyClaims), claims)

		c.Next()
	}
}

// GetUserID 从 Gin Context 中获取当前用户UID（int64）
func GetUserID(c *gin.Context) (int64, bool) {
	userID, exists := c.Get(string(ContextKeyUserID))
	if !exists {
		return 0, false
	}
	if id, ok := userID.(int64); ok {
		return id, true
	}
	return 0, false
}

// GetUserRole 从 Gin Context 中获取当前用户角色
func GetUserRole(c *gin.Context) (string, bool) {
	role, exists := c.Get(string(ContextKeyUserRole))
	if !exists {
		return "", false
	}
	if r, ok := role.(string); ok {
		return r, true
	}
	return "", false
}

// GetClaims 从 Gin Context 中获取完整的 JWT Claims
func GetClaims(c *gin.Context) (*jwt.CustomClaims, bool) {
	claims, exists := c.Get(string(ContextKeyClaims))
	if !exists {
		return nil, false
	}
	if c, ok := claims.(*jwt.CustomClaims); ok {
		return c, true
	}
	return nil, false
}

// OptionalAuthMiddleware 可选认证中间件
// 如果有 Token 则解析并存入 Context，没有也不拦截
// 适用于部分公开、部分需要权限的接口
func OptionalAuthMiddleware(databases ...*gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			response.Error(c, http.StatusUnauthorized, 401, "Authorization 格式错误，应为 'Bearer <token>'")
			c.Abort()
			return
		}

		claims, err := jwt.ParseAccessToken(parts[1], nil)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, 401, "无效的 Token: "+err.Error())
			c.Abort()
			return
		}
		if len(databases) > 0 && databases[0] != nil {
			var user models.User
			if err := databases[0].Where("uid = ? AND is_active = ?", claims.UserID, true).First(&user).Error; err != nil {
				response.Error(c, http.StatusUnauthorized, 401, "用户不存在或已被停用")
				c.Abort()
				return
			}
			claims.Role = user.Role
		}

		// 与 AuthMiddleware 保持一致：Role 统一存 string，避免 GetUserRole 的 .(string) 断言 panic
		c.Set(string(ContextKeyUserID), claims.UserID)
		c.Set(string(ContextKeyUserRole), string(claims.Role))
		c.Set(string(ContextKeyClaims), claims)

		c.Next()
	}
}

// RoleRequired 角色权限检查中间件
// 只允许指定角色的用户通过
func RoleRequired(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := GetUserRole(c)
		if !exists {
			response.Error(c, http.StatusForbidden, 403, "未登录，无法访问")
			c.Abort()
			return
		}

		// 检查用户角色是否在允许列表中
		for _, role := range roles {
			if userRole == role {
				c.Next()
				return
			}
		}

		response.Error(c, http.StatusForbidden, 403, "权限不足")
		c.Abort()
	}
}
