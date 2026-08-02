package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/crizybrick/commission-platform/internal/models"
)

// CalendarHandler 日历排期处理器
type CalendarHandler struct {
	db *gorm.DB
}

// NewCalendarHandler 创建处理器实例
func NewCalendarHandler(db *gorm.DB) *CalendarHandler {
	return &CalendarHandler{db: db}
}

// CalendarEventResponse 日历事件响应结构
type CalendarEventResponse struct {
	ID        uint64  `json:"id"`
	Title     string  `json:"title"`
	Content   string  `json:"content,omitempty"`
	StartTime string  `json:"start_time"`
	Type      int     `json:"type"`
	Color     string  `json:"color"`
	IsAllDay  bool    `json:"is_all_day"`
}

// GetCalendarEvents 获取某月的日历事件
// GET /api/v1/calendar?year=2024&month=3
func (h *CalendarHandler) GetCalendarEvents(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	// 解析查询参数
	yearStr := c.Query("year")
	monthStr := c.Query("month")

	year, err := strconv.Atoi(yearStr)
	if err != nil || year < 2000 || year > 2100 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 40001, "message": "参数错误：year"})
		return
	}

	month, err := strconv.Atoi(monthStr)
	if err != nil || month < 1 || month > 12 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 40001, "message": "参数错误：month"})
		return
	}

	// 计算查询的时间范围
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	endDate := startDate.AddDate(0, 1, 0)

	// 查询数据库 - 使用新的 CalendarEvent 表
	var events []models.CalendarEvent
	result := h.db.Where(
		"artist_id = ? AND event_date >= ? AND event_date < ?",
		artistID, startDate, endDate,
	).Order("event_date ASC, created_at ASC").Find(&events)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	// 转换为响应格式
	responses := make([]CalendarEventResponse, len(events))
	for i, e := range events {
		responses[i] = CalendarEventResponse{
			ID:        e.ID,
			Title:     e.Title,
			Content:   e.Content,
			StartTime: e.EventDate.Format("2006-01-02"),
			Type:      e.Type,
			Color:     e.Color,
			IsAllDay:  e.IsAllDay,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"list":  responses,
			"total": len(responses),
		},
	})
}

// CreateCalendarEvent 创建日历事件
// POST /api/v1/calendar
func (h *CalendarHandler) CreateCalendarEvent(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	// 解析请求体
	var req struct {
		Title     string `json:"title" binding:"required"`
		Content   string `json:"content"`
		StartTime string `json:"start_time" binding:"required"`
		Type      int    `json:"type"`
		Color     string `json:"color"`
		IsAllDay  bool   `json:"is_all_day"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// 解析日期
	eventDate, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		eventDate, err = time.Parse("2006-01-02T15:04:05.000Z", req.StartTime)
		if err != nil {
			eventDate, err = time.Parse("2006-01-02", req.StartTime)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "日期格式错误"})
				return
			}
		}
	}

	// 设置默认值
	if req.Color == "" {
		req.Color = "#6B8E6B"
	}

	// 创建事件
	event := models.CalendarEvent{
		ArtistID:  artistID,
		Title:     req.Title,
		Content:   req.Content,
		EventDate: eventDate,
		Type:      req.Type,
		Color:     req.Color,
		IsAllDay:  req.IsAllDay,
	}

	if result := h.db.Create(&event); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败: " + result.Error.Error()})
		return
	}

	// 返回创建的数据
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "创建成功",
		"data": CalendarEventResponse{
			ID:        event.ID,
			Title:     event.Title,
			Content:   event.Content,
			StartTime: event.EventDate.Format("2006-01-02"),
			Type:      event.Type,
			Color:     event.Color,
			IsAllDay:  event.IsAllDay,
		},
	})
}

// UpdateCalendarEvent 更新日历事件
// PUT /api/v1/calendar/:id
func (h *CalendarHandler) UpdateCalendarEvent(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	// 解析ID
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}

	// 解析请求体
	var req struct {
		Title     string `json:"title" binding:"required"`
		Content   string `json:"content"`
		StartTime string `json:"start_time" binding:"required"`
		Type      int    `json:"type"`
		Color     string `json:"color"`
		IsAllDay  bool   `json:"is_all_day"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// 解析日期
	eventDate, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		eventDate, err = time.Parse("2006-01-02T15:04:05.000Z", req.StartTime)
		if err != nil {
			eventDate, err = time.Parse("2006-01-02", req.StartTime)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "日期格式错误"})
				return
			}
		}
	}

	// 设置默认值
	if req.Color == "" {
		req.Color = "#6B8E6B"
	}

	// 更新（验证所有权）
	result := h.db.Model(&models.CalendarEvent{}).
		Where("id = ? AND artist_id = ?", id, artistID).
		Updates(map[string]interface{}{
			"title":      req.Title,
			"content":    req.Content,
			"event_date": eventDate,
			"type":       req.Type,
			"color":      req.Color,
			"is_all_day": req.IsAllDay,
		})

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "更新失败"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在或无权限"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "更新成功",
	})
}

// GetPublicSchedules 获取画师公开的日历排期
// GET /api/v1/space/:slug/schedules
func (h *CalendarHandler) GetPublicSchedules(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "slug 不能为空"})
		return
	}

	var artistID int64
	if err := h.db.Model(&models.User{}).Select("uid").Where("slug = ? OR uid = ?", slug, slug).Take(&artistID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "画师不存在"})
		return
	}

	yearStr := c.Query("year")
	monthStr := c.Query("month")

	year, err := strconv.Atoi(yearStr)
	if err != nil || year < 2000 || year > 2100 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 40001, "message": "参数错误：year"})
		return
	}

	month, err := strconv.Atoi(monthStr)
	if err != nil || month < 1 || month > 12 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 40001, "message": "参数错误：month"})
		return
	}

	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	endDate := startDate.AddDate(0, 1, 0)

	var events []models.CalendarEvent
	result := h.db.Where(
		"artist_id = ? AND event_date >= ? AND event_date < ?",
		artistID, startDate, endDate,
	).Order("event_date ASC, created_at ASC").Find(&events)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	responses := make([]CalendarEventResponse, len(events))
	for i, e := range events {
		responses[i] = CalendarEventResponse{
			ID:        e.ID,
			Title:     e.Title,
			Content:   e.Content,
			StartTime: e.EventDate.Format("2006-01-02"),
			Type:      e.Type,
			Color:     e.Color,
			IsAllDay:  e.IsAllDay,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"list":  responses,
			"total": len(responses),
		},
	})
}

// DeleteCalendarEvent 删除日历事件
// DELETE /api/v1/calendar/:id
func (h *CalendarHandler) DeleteCalendarEvent(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	// 解析ID
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的ID"})
		return
	}

	// 删除（验证所有权）
	result := h.db.Where("id = ? AND artist_id = ?", id, artistID).Delete(&models.CalendarEvent{})
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在或无权限"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "删除成功",
	})
}
