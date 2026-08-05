package admin

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/crizybrick/commission-platform/internal/dto"
	"github.com/crizybrick/commission-platform/internal/middleware"
	"github.com/crizybrick/commission-platform/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// AdminHandler 管理员处理器
type AdminHandler struct {
	adminService *AdminService
}

// NewAdminHandler 创建管理员处理器
func NewAdminHandler(adminService *AdminService) *AdminHandler {
	return &AdminHandler{adminService: adminService}
}

// ==================== 用户管理 ====================

// UpdateUserRole 更新用户角色
// PATCH /api/v1/admin/users/:uid/role
func (h *AdminHandler) UpdateUserRole(c *gin.Context) {
	// 获取当前操作人UID（管理员）
	operatorID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 获取目标用户UID
	uidStr := c.Param("uid")
	uid, err := strconv.ParseInt(uidStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "UID格式错误")
		return
	}

	// 绑定请求体
	var req UpdateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用Service层
	if err := h.adminService.UpdateUserRole(uid, &req, operatorID); err != nil {
		log.Printf("[UpdateUserRole] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		case errMsg == "不能修改自己的角色":
			response.Error(c, 403, 403, errMsg)
		default:
			response.InternalError(c, "更新角色失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "角色更新成功", &UpdateUserRoleResponse{
		Message: "角色更新成功",
	})
}

// UpdateUserDirectoryVisibility 更新用户名录可见性
// PATCH /api/v1/admin/users/:uid/directory
func (h *AdminHandler) UpdateUserDirectoryVisibility(c *gin.Context) {
	// 获取目标用户UID
	uidStr := c.Param("uid")
	uid, err := strconv.ParseInt(uidStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "UID格式错误")
		return
	}

	// 绑定请求体
	var req UpdateUserDirectoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用Service层
	if err := h.adminService.UpdateUserDirectoryVisibility(uid, &req); err != nil {
		log.Printf("[UpdateUserDirectoryVisibility] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		default:
			response.InternalError(c, "更新名录可见性失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "名录可见性更新成功", &UpdateUserDirectoryResponse{
		Message: "名录可见性更新成功",
	})
}

// DeleteUser 软删除用户
// DELETE /api/v1/admin/users/:uid
func (h *AdminHandler) DeleteUser(c *gin.Context) {
	// 获取当前操作人UID（管理员）
	operatorID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 获取目标用户UID
	uidStr := c.Param("uid")
	uid, err := strconv.ParseInt(uidStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "UID格式错误")
		return
	}

	// 调用Service层
	if err := h.adminService.DeleteUser(uid, operatorID); err != nil {
		log.Printf("[DeleteUser] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		case errMsg == "不能删除自己":
			response.Error(c, 403, 403, errMsg)
		default:
			response.InternalError(c, "删除用户失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "用户已删除", &DeleteUserResponse{
		Message: "用户已删除",
	})
}

// GetUsers 获取用户列表（分页 + 搜索 + 角色筛选）
// GET /api/v1/admin/users?page=1&page_size=20&keyword=xxx&role=ARTIST
func (h *AdminHandler) GetUsers(c *gin.Context) {
	// 获取分页与搜索参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	keyword := strings.TrimSpace(c.Query("keyword"))
	role := strings.TrimSpace(c.Query("role"))

	// 调用Service层
	resp, err := h.adminService.GetUsers(page, pageSize, keyword, role)
	if err != nil {
		log.Printf("[GetUsers] 错误: %v", err)
		response.InternalError(c, "获取用户列表失败")
		return
	}

	response.Success(c, resp)
}

// UpdateUserSlug 管理员修改用户主页路径（slug）
// PATCH /api/v1/admin/users/:uid/slug
func (h *AdminHandler) UpdateUserSlug(c *gin.Context) {
	// 获取目标用户UID
	uidStr := c.Param("uid")
	uid, err := strconv.ParseInt(uidStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "UID格式错误")
		return
	}

	// 绑定请求体
	var req UpdateUserSlugRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用Service层
	user, err := h.adminService.UpdateUserSlug(uid, strings.TrimSpace(req.Slug))
	if err != nil {
		log.Printf("[UpdateUserSlug] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		case errMsg == "该 slug 已被占用":
			response.Error(c, http.StatusConflict, 409, errMsg)
		case strings.HasPrefix(errMsg, "slug 格式错误"):
			response.BadRequest(c, errMsg)
		default:
			response.InternalError(c, "更新 slug 失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "slug 更新成功", user)
}

// ==================== 黑名单管理 ====================

// AddToBlacklist 添加黑名单
// POST /api/v1/admin/blacklist
func (h *AdminHandler) AddToBlacklist(c *gin.Context) {
	// 获取当前操作人UID（管理员）
	operatorID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "未登录或登录已过期")
		return
	}

	// 绑定请求体
	var req AddBlacklistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用Service层
	if err := h.adminService.AddToBlacklist(&req, operatorID); err != nil {
		log.Printf("[AddToBlacklist] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "该值已在黑名单中":
			response.Error(c, 409, 409, errMsg)
		default:
			response.InternalError(c, "添加黑名单失败，请稍后重试")
		}
		return
	}

	response.SuccessWithMessage(c, "已加入黑名单", &AddBlacklistResponse{
		Message: "已成功加入黑名单",
	})
}

// GetBlacklist 获取黑名单列表
// GET /api/v1/admin/blacklist
func (h *AdminHandler) GetBlacklist(c *gin.Context) {
	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	// 调用Service层
	resp, err := h.adminService.GetBlacklist(page, pageSize)
	if err != nil {
		log.Printf("[GetBlacklist] 错误: %v", err)
		response.InternalError(c, "获取黑名单列表失败")
		return
	}

	response.Success(c, resp)
}

// RemoveFromBlacklist 从黑名单移除
// DELETE /api/v1/admin/blacklist/:id
func (h *AdminHandler) RemoveFromBlacklist(c *gin.Context) {
	// 获取黑名单记录ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "ID格式错误")
		return
	}

	// 调用Service层
	if err := h.adminService.RemoveFromBlacklist(id); err != nil {
		log.Printf("[RemoveFromBlacklist] 错误: %v", err)
		response.InternalError(c, "移除黑名单失败")
		return
	}

	response.SuccessWithMessage(c, "已移除黑名单", &RemoveBlacklistResponse{
		Message: "已成功移除黑名单",
	})
}

// ==================== 画师入驻申请管理 ====================

// GetArtistApplications 获取画师入驻申请列表
// GET /api/v1/admin/artist-applications
func (h *AdminHandler) GetArtistApplications(c *gin.Context) {
	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	// 调用 Service 层
	resp, err := h.adminService.GetArtistApplications(page, pageSize)
	if err != nil {
		log.Printf("[GetArtistApplications] 错误: %v", err)
		response.InternalError(c, "获取申请列表失败")
		return
	}

	response.Success(c, resp)
}

// ReviewArtistApplication 审批画师入驻申请
// PATCH /api/v1/admin/artist-applications/:uid
func (h *AdminHandler) ReviewArtistApplication(c *gin.Context) {
	// 获取目标用户 UID
	uidStr := c.Param("uid")
	uid, err := strconv.ParseInt(uidStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "UID格式错误")
		return
	}

	// 绑定请求体
	var req dto.ReviewArtistApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用 Service 层
	if err := h.adminService.ReviewArtistApplication(uid, &req); err != nil {
		log.Printf("[ReviewArtistApplication] 错误: %v", err)

		errMsg := err.Error()
		switch {
		case errMsg == "用户不存在":
			response.NotFound(c, errMsg)
		case errMsg == "该用户的申请状态不是审核中，无法进行操作":
			response.Error(c, http.StatusConflict, 409, errMsg)
		case errMsg == "拒绝申请时必须提供拒绝理由":
			response.BadRequest(c, errMsg)
		default:
			response.InternalError(c, "审批操作失败，请稍后重试")
		}
		return
	}

	actionText := "已通过"
	if req.Action == "REJECT" {
		actionText = "已拒绝"
	}

	response.SuccessWithMessage(c, actionText, &dto.ReviewArtistApplicationResponse{
		Message: "画师入驻申请" + actionText,
	})
}

// GetStats 获取管理后台统计数据
// GET /api/v1/admin/stats
func (h *AdminHandler) GetStats(c *gin.Context) {
	resp, err := h.adminService.GetStats()
	if err != nil {
		log.Printf("[GetStats] 错误: %v", err)
		response.InternalError(c, "获取统计数据失败")
		return
	}

	response.Success(c, resp)
}
