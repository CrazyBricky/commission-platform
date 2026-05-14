package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/crizybrick/commission-platform/internal/model"
	"github.com/crizybrick/commission-platform/internal/models"
)

// TodoHandler 画师排期管理处理器
type TodoHandler struct {
	db *gorm.DB
}

// NewTodoHandler 创建处理器实例
func NewTodoHandler(db *gorm.DB) *TodoHandler {
	return &TodoHandler{db: db}
}

// ==================== 工作量配置 API ====================

// GetWorkloadConfig 获取工作量配置（包含卡片公告设置）
// GET /api/v1/todo/workload
func (h *TodoHandler) GetWorkloadConfig(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	var config model.ArtistWorkloadConfig
	result := h.db.Where("artist_id = ?", artistID).First(&config)

	if result.Error == gorm.ErrRecordNotFound {
		// 返回默认值
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{
				"max_workload":         3.0,
				"queue_status":         "可接稿",
				"queue_desc":           "目前还有委托位空缺，欢迎预约！",
				"booking_status":       "可预约",
				"booking_desc":         "剩余可预约日期，点击日历查看详情",
				"next_available_date":  nil, // 🔥 新增：无自定义预约日期
			},
		})
		return
	}

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": config,
	})
}

// UpdateWorkloadConfig 更新工作量配置（包含卡片公告设置）
// PUT /api/v1/todo/workload
func (h *TodoHandler) UpdateWorkloadConfig(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	var req struct {
		MaxWorkload       float64    `json:"max_workload" binding:"required,gt=0"`
		QueueStatus       string     `json:"queueStatus"`
		QueueDesc         string     `json:"queueDesc"`
		BookingStatus     string     `json:"bookingStatus"`
		BookingDesc       string     `json:"bookingDesc"`
		NextAvailableDate *time.Time `json:"nextAvailableDate"` // 🔥 新增：下次可预约日期
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// 使用 Upsert - 更新所有字段
	config := model.ArtistWorkloadConfig{
		ArtistID:          artistID,
		MaxWorkload:       req.MaxWorkload,
		QueueStatus:       req.QueueStatus,
		QueueDesc:         req.QueueDesc,
		BookingStatus:     req.BookingStatus,
		BookingDesc:       req.BookingDesc,
		NextAvailableDate: req.NextAvailableDate, // 🔥 新增：保存预约日期
	}

	result := h.db.Where("artist_id = ?", artistID).Assign(config).FirstOrCreate(&config)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "保存失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "保存成功",
		"data":    config,
	})
}

// ==================== 画风类型 API ====================

// GetArtStyles 获取画风列表
// GET /api/v1/todo/styles
func (h *TodoHandler) GetArtStyles(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	var styles []model.ArtStyle
	result := h.db.Where("artist_id = ? AND is_active = ?", artistID, true).
		Order("sort_order ASC, id ASC").
		Find(&styles)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": styles,
	})
}

// CreateArtStyle 创建画风
// POST /api/v1/todo/styles
func (h *TodoHandler) CreateArtStyle(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	var req struct {
		Name  string  `json:"name" binding:"required"`
		Days  float64 `json:"days" binding:"required,gt=0"`
		Price string  `json:"price"`
		Note  string  `json:"note"`
		Color string  `json:"color"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	style := model.ArtStyle{
		ArtistID: artistID,
		Name:     req.Name,
		Days:     req.Days,
		Price:    req.Price,
		Note:     req.Note,
		Color:    req.Color,
	}
	if style.Color == "" {
		style.Color = "#6B8E6B"
	}

	if result := h.db.Create(&style); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code":    0,
		"message": "创建成功",
		"data":    style,
	})
}

// UpdateArtStyle 更新画风
// PUT /api/v1/todo/styles/:id
func (h *TodoHandler) UpdateArtStyle(c *gin.Context) {
	userID, _ := c.Get("user_id")
	artistID := userID.(int64)

	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	result := h.db.Model(&model.ArtStyle{}).
		Where("id = ? AND artist_id = ?", id, artistID).
		Updates(updates)

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

// DeleteArtStyle 删除画风（软删除）
// DELETE /api/v1/todo/styles/:id
func (h *TodoHandler) DeleteArtStyle(c *gin.Context) {
	userID, _ := c.Get("user_id")
	artistID := userID.(int64)

	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	result := h.db.Where("id = ? AND artist_id = ?", id, artistID).Delete(&model.ArtStyle{})
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

// ==================== 每日留言 API ====================

// GetDailyNote 获取某日的留言
// GET /api/v1/todo/notes?date=2024-03-15
func (h *TodoHandler) GetDailyNote(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	dateStr := c.Query("date")
	// 🔥 使用字符串直接比较，避免时区问题
	// noteDate, err := time.Parse("2006-01-02", dateStr)
	// if err != nil {
	// 	c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "日期格式错误"})
	// 	return
	// }

	var note model.DailyNote
	// 🔥 使用 DATE 函数确保只比较日期部分
	result := h.db.Where("artist_id = ? AND DATE(note_date) = ?", artistID, dateStr).First(&note)

	if result.Error == gorm.ErrRecordNotFound {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{
				"content": "",
			},
		})
		return
	}

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": note,
	})
}

// SaveDailyNote 保存每日留言
// PUT /api/v1/todo/notes
func (h *TodoHandler) SaveDailyNote(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	artistID := userID.(int64)

	var req struct {
		Date    string `json:"date" binding:"required"`
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// 🔥 解析日期，但只使用日期部分
	noteDate, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "日期格式错误"})
		return
	}

	// 🔥 使用 GORM Clauses 实现 UPSERT，避免并发冲突
	note := model.DailyNote{
		ArtistID:  artistID,
		NoteDate:  noteDate,
		Content:   req.Content,
	}

	result := h.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "artist_id"}, {Name: "note_date"}},
		DoUpdates: clause.AssignmentColumns([]string{"content", "updated_at"}),
	}).Create(&note)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "保存失败: " + result.Error.Error()})
		return
	}

	// 🔥 使用 DATE 函数查询保存后的记录
	var savedNote model.DailyNote
	h.db.Where("artist_id = ? AND DATE(note_date) = ?", artistID, req.Date).First(&savedNote)

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "保存成功",
		"data":    savedNote,
	})
}

// ==================== 公开API（访客可见）====================

// GetPublicWorkload 获取画师公开的工作量配置
// GET /api/v1/space/:slug/workload
func (h *TodoHandler) GetPublicWorkload(c *gin.Context) {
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

	var config model.ArtistWorkloadConfig
	result := h.db.Where("artist_id = ?", artistID).First(&config)

	if result.Error == gorm.ErrRecordNotFound {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{
				"max_workload":        3.0,
				"queue_status":        "可接稿",
				"queue_desc":          "目前还有委托位空缺，欢迎预约！",
				"booking_status":      "可预约",
				"booking_desc":        "剩余可预约日期，点击日历查看详情",
				"next_available_date": nil,
			},
		})
		return
	}

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": config,
	})
}

// GetPublicArtStyles 获取画师公开的画风列表
// GET /api/v1/space/:slug/styles
func (h *TodoHandler) GetPublicArtStyles(c *gin.Context) {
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

	var styles []model.ArtStyle
	result := h.db.Where("artist_id = ? AND is_active = ?", artistID, true).
		Order("sort_order ASC, id ASC").
		Find(&styles)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": styles,
	})
}

// GetPublicMonthNotes 获取画师当月所有有留言的日期
// GET /api/v1/space/:slug/notes?year=2024&month=3
func (h *TodoHandler) GetPublicMonthNotes(c *gin.Context) {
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

	var notes []model.DailyNote
	result := h.db.Where(
		"artist_id = ? AND note_date >= ? AND note_date < ?",
		artistID, startDate, endDate,
	).Order("note_date ASC").Find(&notes)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	type NoteItem struct {
		Date    string `json:"date"`
		Content string `json:"content"`
	}

	responses := make([]NoteItem, 0, len(notes))
	for _, n := range notes {
		if n.Content != "" {
			responses = append(responses, NoteItem{
				Date:    n.NoteDate.Format("2006-01-02"),
				Content: n.Content,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    responses,
	})
}

// GetPublicDailyNote 获取画师某日的公开留言（供 Home.vue 使用）
// GET /api/v1/public/notes?artist_id=123&date=2024-03-15
func (h *TodoHandler) GetPublicDailyNote(c *gin.Context) {
	artistID, _ := strconv.ParseInt(c.Query("artist_id"), 10, 64)
	dateStr := c.Query("date")

	// 🔥 使用 DATE 函数比较
	var note model.DailyNote
	result := h.db.Where("artist_id = ? AND DATE(note_date) = ?", artistID, dateStr).First(&note)

	if result.Error == gorm.ErrRecordNotFound {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{
				"content": "",
			},
		})
		return
	}

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"content": note.Content,
		},
	})
}
