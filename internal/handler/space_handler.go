package handler

import (
	"log"
	"net/http"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/middleware"
	"github.com/crizybrick/commission-platform/internal/pkg/response"
	"github.com/crizybrick/commission-platform/internal/service"
	"github.com/gin-gonic/gin"
)

// SpaceHandler 画师空间处理器
type SpaceHandler struct {
	spaceService *service.SpaceService
}

// NewSpaceHandler 创建空间处理器
func NewSpaceHandler(spaceService *service.SpaceService) *SpaceHandler {
	return &SpaceHandler{spaceService: spaceService}
}

// ==================== 公共接口：获取画师空间 ====================

// GetSpaceBySlug 根据 slug 获取画师空间信息
// GET /api/v1/space/:slug
// 公共接口，无需登录
func (h *SpaceHandler) GetSpaceBySlug(c *gin.Context) {
	slug := c.Param("slug")
	
	if slug == "" {
		response.BadRequest(c, "slug 不能为空")
		return
	}
	
	// 调用 Service 获取空间信息
	spaceInfo, err := h.spaceService.GetSpaceBySlug(slug)
	if err != nil {
		log.Printf("[GetSpaceBySlug] 错误: %v", err)
		
		errMsg := err.Error()
		switch errMsg {
		case "slug 不能为空":
			response.BadRequest(c, errMsg)
		case "画师空间不存在", "该用户未开通画师空间", "该空间已被禁用":
			response.NotFound(c, "画师空间不存在或已被禁用")
		default:
			response.InternalError(c, "获取空间信息失败")
		}
		return
	}
	
	response.Success(c, spaceInfo)
}

// ==================== 画师装修接口：需要登录 ====================

// UpdatePageConfig 更新当前画师的页面配置
// PUT /api/v1/user/page-config
// 需要 JWT Token
func (h *SpaceHandler) UpdatePageConfig(c *gin.Context) {
	// 从 JWT Context 获取用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}
	
	// 绑定请求体
	var req dto.UpdatePageConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}
	
	// 调用 Service 更新配置
	resp, err := h.spaceService.UpdatePageConfig(userID, &req)
	if err != nil {
		log.Printf("[UpdatePageConfig] 错误: %v", err)
		
		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		case errMsg == "只有画师可以自定义个人空间":
			response.Error(c, http.StatusForbidden, 403, errMsg)
		default:
			response.InternalError(c, "更新配置失败")
		}
		return
	}
	
	response.Success(c, resp)
}

// GetPageConfig 获取当前画师的页面配置
// GET /api/v1/user/page-config
// 需要 JWT Token
func (h *SpaceHandler) GetPageConfig(c *gin.Context) {
	// 从 JWT Context 获取用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}
	
	// 调用 Service 获取配置
	resp, err := h.spaceService.GetPageConfig(userID)
	if err != nil {
		log.Printf("[GetPageConfig] 错误: %v", err)
		
		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		case errMsg == "只有画师可以获取个人空间配置":
			response.Error(c, http.StatusForbidden, 403, errMsg)
		default:
			response.InternalError(c, "获取配置失败")
		}
		return
	}
	
	response.Success(c, resp)
}

// UpdateSlug 更新用户的专属 URL 标识
// PUT /api/v1/user/slug
// 需要 JWT Token
func (h *SpaceHandler) UpdateSlug(c *gin.Context) {
	// 从 JWT Context 获取用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}
	
	// 绑定请求体
	var req dto.UpdateSlugRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}
	
	// 调用 Service 更新 slug
	resp, err := h.spaceService.UpdateSlug(userID, req.Slug)
	if err != nil {
		log.Printf("[UpdateSlug] 错误: %v", err)
		
		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		case errMsg == "slug 不能为空":
			response.BadRequest(c, errMsg)
		case errMsg == "slug 只能包含字母、数字、连字符(-)和下划线(_)":
			response.BadRequest(c, errMsg)
		case errMsg == "该链接已被其他用户使用":
			response.Error(c, http.StatusConflict, 409, errMsg)
		default:
			response.InternalError(c, "更新失败")
		}
		return
	}
	
	response.Success(c, resp)
}

// GetMySpace 获取当前登录用户的个人空间信息
// GET /api/v1/user/space
// 需要 JWT Token
func (h *SpaceHandler) GetMySpace(c *gin.Context) {
	// 从 JWT Context 获取用户ID
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}
	
	// 返回提示信息
	response.Success(c, gin.H{
		"message": "请使用 /api/v1/space/:slug 接口访问个人空间",
		"user_id": userID,
	})
}
