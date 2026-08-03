package handler

import (
	"errors"
	"log"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/middleware"
	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/pkg/response"
	"github.com/crizybrick/commission-platform/internal/service"
	"github.com/gin-gonic/gin"
)

// SiteConfigHandler 站点配置处理器
type SiteConfigHandler struct {
	siteConfigService *service.SiteConfigService
}

// NewSiteConfigHandler 创建站点配置处理器
func NewSiteConfigHandler(siteConfigService *service.SiteConfigService) *SiteConfigHandler {
	return &SiteConfigHandler{siteConfigService: siteConfigService}
}

// UpdateSiteConfig 更新站点 DIY 配置（仅管理员）
// PATCH /api/v1/artist/site-config
// 注：路由路径保持不变（前端已使用该路径），仅收紧 handler 内角色判断

func (h *SiteConfigHandler) UpdateSiteConfig(c *gin.Context) {
	// 从 JWT Context 获取用户角色
	userRoleStr, exists := middleware.GetUserRole(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 校验角色必须是 ADMIN（站点配置为全站主题，画师不可修改）

	userRole := models.UserRole(userRoleStr)
	if userRole != models.UserRoleAdmin {
		response.Error(c, 403, 403, "权限不足，仅管理员可更新站点配置")
		return
	}

	// 绑定请求体
	var req dto.UpdateSiteConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层更新
	resp, err := h.siteConfigService.UpdateSiteConfig(&req)
	if err != nil {
		log.Printf("[UpdateSiteConfig] 错误: %v", err)
		if errors.Is(err, service.ErrInvalidSiteConfig) {
			response.BadRequest(c, err.Error())
			return
		}

		if err.Error() == "站点配置不存在" {
			response.NotFound(c, "站点配置不存在")
			return
		}

		response.InternalError(c, "更新站点配置失败，请稍后重试")
		return
	}

	response.SuccessWithMessage(c, resp.Message, resp)
}

// GetSiteHome 获取站点主页配置（公开接口）
// GET /api/v1/site/home
func (h *SiteConfigHandler) GetSiteHome(c *gin.Context) {
	// 调用 Service 层查询
	resp, err := h.siteConfigService.GetSiteHome()
	if err != nil {
		log.Printf("[GetSiteHome] 错误: %v", err)

		if err.Error() == "站点配置不存在" {
			response.NotFound(c, "站点配置不存在")
			return
		}

		response.InternalError(c, "获取站点配置失败，请稍后重试")
		return
	}

	response.Success(c, resp)
}

// GetFullSiteConfig 获取完整站点配置（管理后台用，需认证）
// GET /api/v1/admin/site-config
func (h *SiteConfigHandler) GetFullSiteConfig(c *gin.Context) {
	// 从 JWT Context 获取用户角色
	userRoleStr, exists := middleware.GetUserRole(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 校验角色必须是 ADMIN
	userRole := models.UserRole(userRoleStr)
	if userRole != models.UserRoleAdmin {
		response.Error(c, 403, 403, "权限不足，仅管理员可查看完整配置")
		return
	}

	// 调用 Service 层查询
	resp, err := h.siteConfigService.GetFullSiteConfig()
	if err != nil {
		log.Printf("[GetFullSiteConfig] 错误: %v", err)

		if err.Error() == "站点配置不存在" {
			response.NotFound(c, "站点配置不存在")
			return
		}

		response.InternalError(c, "获取站点配置失败，请稍后重试")
		return
	}

	response.Success(c, resp)
}
