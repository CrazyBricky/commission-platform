package models

import (
	"time"

	"gorm.io/gorm"
)

// ==================== 1. 画师工作量配置表 ====================

// ArtistWorkloadConfig 画师工作量配置
type ArtistWorkloadConfig struct {
	ID                uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ArtistID          int64          `gorm:"not null;uniqueIndex:idx_artist_config" json:"artist_id"` // 画师UID
	MaxWorkload       float64        `gorm:"default:3;comment:每日最大工作量（天）" json:"max_workload"`
	QueueStatus       string         `gorm:"size:32;default:'可接稿';comment:排单状态标签" json:"queue_status"`
	QueueDesc         string         `gorm:"size:256;default:'目前还有委托位空缺，欢迎预约！';comment:排单卡片说明" json:"queue_desc"`
	BookingStatus     string         `gorm:"size:32;default:'可预约';comment:预约状态标签" json:"booking_status"`
	BookingDesc       string         `gorm:"size:256;default:'剩余可预约日期，点击日历查看详情';comment:预约卡片说明" json:"booking_desc"`
	NextAvailableDate *time.Time     `gorm:"type:date;comment:下次可预约日期" json:"next_available_date"` // 🔥 新增：用户自定义预约日期
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ArtistWorkloadConfig) TableName() string {
	return "artist_workload_configs"
}

// ==================== 2. 画风类型表 ====================

// ArtStyle 画风类型
type ArtStyle struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ArtistID  int64          `gorm:"not null;index:idx_artist_styles" json:"artist_id"` // 画师UID
	Name      string         `gorm:"size:64;not null;comment:画风名称" json:"name"`
	Days      float64        `gorm:"default:1;comment:预计耗时（天）" json:"days"`
	Price     string         `gorm:"size:64;comment:价格说明" json:"price"` // 🔥 新增：价格说明
	Note      string         `gorm:"size:256;comment:备注说明" json:"note"` // 🔥 新增：备注
	Color     string         `gorm:"size:7;default:#6B8E6B;comment:显示颜色" json:"color"`
	SortOrder int            `gorm:"default:0;comment:排序" json:"sort_order"`
	IsActive  bool           `gorm:"default:true;comment:是否启用" json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ArtStyle) TableName() string {
	return "art_styles"
}

// ==================== 3. 每日留言表 ====================

// DailyNote 每日留言（访客可见）
type DailyNote struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ArtistID  int64          `gorm:"not null;index:idx_daily_note_artist_date,unique,priority:1" json:"artist_id"` // 画师UID
	NoteDate  time.Time      `gorm:"type:date;not null;index:idx_daily_note_artist_date,unique,priority:2;comment:日期" json:"note_date"`
	Content   string         `gorm:"type:text;comment:留言内容" json:"content"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (DailyNote) TableName() string {
	return "daily_notes"
}

// ==================== 4. 排单/委托表 ====================

// Commission 排单记录（替代 localStorage 的 commissions）
type Commission struct {
	ID         uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ArtistID   int64          `gorm:"not null;index:idx_commission_artist_date" json:"artist_id"` // 画师UID
	ClientName string         `gorm:"size:128;comment:客户名称" json:"client_name"`
	StyleID    uint64         `gorm:"not null;comment:画风ID" json:"style_id"`
	Quantity   int            `gorm:"default:1;comment:数量" json:"quantity"`
	WorkDate   time.Time      `gorm:"type:date;not null;index:idx_commission_artist_date;comment:工作日期" json:"work_date"`
	Status     string         `gorm:"size:20;default:pending;comment:状态 pending/completed" json:"status"`
	Note       string         `gorm:"type:text;comment:备注" json:"note"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Commission) TableName() string {
	return "commissions"
}

// CommissionDetail 排单详情（含画风信息）
type CommissionDetail struct {
	Commission
	StyleName  string  `json:"style_name"`
	StyleDays  float64 `json:"style_days"`
	StyleColor string  `json:"style_color"`
}
