package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/crizybrick/commission-platform/internal/model"
	"github.com/crizybrick/commission-platform/internal/models"
)

// AvailableDateHandler 可预约日期处理器
type AvailableDateHandler struct {
	db *gorm.DB
}

// NewAvailableDateHandler 创建处理器实例
func NewAvailableDateHandler(db *gorm.DB) *AvailableDateHandler {
	return &AvailableDateHandler{db: db}
}

// ==================== 管理 API（需要认证）====================

// GetMyAvailableDates 获取我的可预约日期列表
// GET /api/v1/user/available-dates?year=2025&month=4
func (h *AvailableDateHandler) GetMyAvailableDates(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	year := c.Query("year")
	month := c.Query("month")

	// 🔥 自动清理过期日期（日期 < 今天）
	today := time.Now().Format("2006-01-02")
	h.db.Where("artist_id = ? AND date < ?", artistID, today).Delete(&model.AvailableDate{})

	var dates []model.AvailableDate
	query := h.db.Where("artist_id = ?", artistID)

	// 如果指定了年月，筛选该月的日期
	if year != "" && month != "" {
		y, m := parseYearMonth(year, month)
		// 确保月份格式为两位数
		startDate := fmt.Sprintf("%d-%02d-01", y, m)
		nextMonth := time.Date(y, time.Month(m+1), 1, 0, 0, 0, 0, time.Local)
		endDate := nextMonth.Format("2006-01-02")
		query = query.Where("date >= ? AND date < ?", startDate, endDate)
	}

	result := query.Order("date ASC").Find(&dates)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	// 转换为响应格式
	response := make([]model.AvailableDateResponse, 0, len(dates))
	for _, d := range dates {
		response = append(response, model.AvailableDateResponse{
			Date:   d.Date.Format("2006-01-02"),
			IsFull: d.IsFull,
			Note:   d.Note,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": response,
	})
}

// AddAvailableDate 添加可预约日期
// POST /api/v1/user/available-dates
func (h *AvailableDateHandler) AddAvailableDate(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	var req struct {
		Date string `json:"date" binding:"required"` // 格式: 2025-04-01
		Note string `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// 解析日期
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "日期格式错误"})
		return
	}

	// 检查是否已存在
	var existing model.AvailableDate
	result := h.db.Where("artist_id = ? AND date = ?", artistID, date).First(&existing)
	if result.Error == nil {
		c.JSON(http.StatusConflict, gin.H{"code": 409, "message": "该日期已存在"})
		return
	}

	// 创建记录
	availableDate := model.AvailableDate{
		ArtistID: artistID,
		Date:     date,
		Note:     req.Note,
	}

	if result := h.db.Create(&availableDate); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code":    0,
		"message": "添加成功",
		"data": model.AvailableDateResponse{
			Date:   availableDate.Date.Format("2006-01-02"),
			IsFull: availableDate.IsFull,
			Note:   availableDate.Note,
		},
	})
}

// UpdateAvailableDate 更新可预约日期（标记为已满/未满）
// PUT /api/v1/user/available-dates/:date
func (h *AvailableDateHandler) UpdateAvailableDate(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	dateStr := c.Param("date") // 格式: 2025-04-01

	var req struct {
		IsFull *bool  `json:"is_full"` // 可选，不传则不更新
		Note   string `json:"note"`    // 可选
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// 构建更新字段
	updates := make(map[string]interface{})
	if req.IsFull != nil {
		updates["is_full"] = *req.IsFull
	}
	updates["note"] = req.Note

	result := h.db.Model(&model.AvailableDate{}).
		Where("artist_id = ? AND date = ?", artistID, dateStr).
		Updates(updates)

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "日期不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

// DeleteAvailableDate 删除可预约日期
// DELETE /api/v1/user/available-dates/:date
func (h *AvailableDateHandler) DeleteAvailableDate(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	dateStr := c.Param("date") // 格式: 2025-04-01

	result := h.db.Where("artist_id = ? AND date = ?", artistID, dateStr).
		Delete(&model.AvailableDate{})

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "日期不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

// BatchAddAvailableDates 批量添加可预约日期
// POST /api/v1/user/available-dates/batch
func (h *AvailableDateHandler) BatchAddAvailableDates(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	var req struct {
		Dates []string `json:"dates" binding:"required"` // 格式: ["2025-04-01", "2025-04-05"]
		Note  string   `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// 解析所有日期
	var dates []model.AvailableDate
	for _, dateStr := range req.Dates {
		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "日期格式错误: " + dateStr})
			return
		}
		dates = append(dates, model.AvailableDate{
			ArtistID: artistID,
			Date:     date,
			Note:     req.Note,
		})
	}

	// 批量插入（忽略重复）
	for _, d := range dates {
		h.db.Where("artist_id = ? AND date = ?", artistID, d.Date).
			FirstOrCreate(&d)
	}

	c.JSON(http.StatusCreated, gin.H{
		"code":    0,
		"message": "批量添加成功",
		"count":   len(dates),
	})
}

// ==================== 公开 API（访客可见）====================

// GetPublicAvailableDates 获取画师的可预约日期（公开）
// GET /api/v1/space/:slug/available-dates?year=2025&month=4
// 支持 slug 或 uid 查询
func (h *AvailableDateHandler) GetPublicAvailableDates(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "slug 不能为空"})
		return
	}

	// 先根据 slug 或 uid 查询画师 UID
	var artistUID int64
	if err := h.db.Model(&models.User{}).Select("uid").Where("slug = ? OR uid = ?", slug, slug).Take(&artistUID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "画师不存在"})
		return
	}

	year := c.Query("year")
	month := c.Query("month")

	// 🔥 自动清理过期日期（日期 < 今天）
	today := time.Now().Format("2006-01-02")
	h.db.Where("artist_id = ? AND date < ?", artistUID, today).Delete(&model.AvailableDate{})

	var dates []model.AvailableDate
	// 返回所有日期（包括已满和未满），让前端自己判断显示
	query := h.db.Where("artist_id = ?", artistUID)

	// 如果指定了年月，筛选该月的日期
	if year != "" && month != "" {
		y, m := parseYearMonth(year, month)
		// 确保月份格式为两位数
		startDate := fmt.Sprintf("%d-%02d-01", y, m)
		nextMonth := time.Date(y, time.Month(m+1), 1, 0, 0, 0, 0, time.Local)
		endDate := nextMonth.Format("2006-01-02")
		query = query.Where("date >= ? AND date < ?", startDate, endDate)
	}

	result := query.Order("date ASC").Find(&dates)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	// 转换为响应格式
	response := make([]model.AvailableDateResponse, 0, len(dates))
	for _, d := range dates {
		response = append(response, model.AvailableDateResponse{
			Date:   d.Date.Format("2006-01-02"),
			IsFull: d.IsFull,
			Note:   d.Note,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": response,
	})
}

// parseYearMonth 解析年月
func parseYearMonth(year, month string) (int, int) {
	y := 2025
	m := 1
	if yVal, err := time.Parse("2006", year); err == nil {
		y = yVal.Year()
	}
	if mVal, err := time.Parse("1", month); err == nil {
		m = int(mVal.Month())
	}
	return y, m
}
