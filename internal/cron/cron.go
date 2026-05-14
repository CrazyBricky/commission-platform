package cron

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/crizybrick/commission-platform/internal/model"
	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/robfig/cron/v3"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// CronManager 定时任务管理器
type CronManager struct {
	cron *cron.Cron
	db   *gorm.DB
	rdb  *redis.Client
}

// NewCronManager 创建定时任务管理器
func NewCronManager(db *gorm.DB, rdb *redis.Client) *CronManager {
	return &CronManager{
		db:  db,
		rdb: rdb,
	}
}

// InitCronJobs 初始化并启动所有定时任务
func (cm *CronManager) InitCronJobs() error {
	// 使用标准 cron 表达式解析器（秒级精度）
	cm.cron = cron.New(cron.WithSeconds())

	// ==================== 任务 A：排期清理（每天凌晨 2 点）====================
	// 表达式：秒 分 时 日 月 周
	_, err := cm.cron.AddFunc("0 0 2 * * *", cm.cleanExpiredScheduleSlots)
	if err != nil {
		return fmt.Errorf("注册排期清理任务失败: %w", err)
	}
	log.Println("✅ 定时任务已注册: 排期清理 (每天 02:00:00)")

	// ==================== 任务 B：超时订单提醒（每小时执行一次）====================
	_, err = cm.cron.AddFunc("0 0 * * * *", cm.remindOverdueOrders)
	if err != nil {
		return fmt.Errorf("注册超时订单提醒任务失败: %w", err)
	}
	log.Println("✅ 定时任务已注册: 超时订单提醒 (每小时执行)")

	// ==================== 任务 C：心跳检测（可选，每分钟）====================
	_, err = cm.cron.AddFunc("0 * * * * *", cm.heartbeat)
	if err != nil {
		return fmt.Errorf("注册心跳任务失败: %w", err)
	}
	log.Println("✅ 定时任务已注册: 心跳检测 (每分钟)")

	// ==================== 任务 D：清理过期可预约日期（每天凌晨 3 点）====================
	_, err = cm.cron.AddFunc("0 0 3 * * *", cm.cleanExpiredAvailableDates)
	if err != nil {
		return fmt.Errorf("注册过期可预约日期清理任务失败: %w", err)
	}
	log.Println("✅ 定时任务已注册: 过期可预约日期清理 (每天 03:00:00)")

	// 启动定时任务
	cm.cron.Start()
	log.Println("🚀 Cron 引擎已启动")

	return nil
}

// Stop 优雅停止定时任务
func (cm *CronManager) Stop() {
	if cm.cron != nil {
		ctx := cm.cron.Stop()
		// 等待正在执行的任务完成（最多等 10 秒）
		timeout := time.AfterFunc(10*time.Second, func() {
			log.Println("⚠️ 定时任务停止超时，强制退出")
		})
		<-ctx.Done()
		timeout.Stop()
		log.Println("✅ Cron 引擎已优雅停止")
	}
}

// ==================== Redis 分布式锁工具 ====================

// acquireLock 获取分布式锁
// key: 锁的名称
// expiry: 锁的过期时间（防止死锁）
// 返回值：是否获取成功，解锁函数
func (cm *CronManager) acquireLock(key string, expiry time.Duration) (bool, func()) {
	ctx := context.Background()
	
	// 使用 SET key value NX EX seconds 命令获取锁
	// NX: 只有当 key 不存在时才设置
	// EX: 设置过期时间
	success, err := cm.rdb.SetNX(ctx, key, "1", expiry).Result()
	if err != nil || !success {
		return false, nil
	}
	
	// 返回解锁函数
	unlock := func() {
		cm.rdb.Del(ctx, key)
	}
	
	return true, unlock
}

// ==================== 具体任务实现 ====================

// cleanExpiredScheduleSlots 任务 A：清理过期排期
// 每天凌晨 2 点执行，将已过期的 AVAILABLE 排期标记为 UNAVAILABLE
func (cm *CronManager) cleanExpiredScheduleSlots() {
	const lockKey = "cron:lock:clean_expired_slots"
	const lockExpiry = 5 * time.Minute // 锁有效期 5 分钟
	
	// 1. 获取分布式锁
	acquired, unlock := cm.acquireLock(lockKey, lockExpiry)
	if !acquired {
		log.Println("⏭️ 排期清理任务：未获取到锁，跳过本次执行")
		return
	}
	defer unlock()
	
	log.Println("🧹 开始执行排期清理任务...")
	
	// 2. 执行清理
	// 将 slot_date < 今天 且 status = 'AVAILABLE' 的记录更新为 'UNAVAILABLE'
	today := time.Now().Format("2006-01-02")
	
	result := cm.db.Model(&models.ScheduleSlot{}).
		Where("slot_date < ? AND status = ?", today, models.SlotStatusAvailable).
		Updates(map[string]interface{}{
			"status": models.SlotStatusUnavailable,
		})
	
	if result.Error != nil {
		log.Printf("❌ 排期清理任务失败: %v", result.Error)
		return
	}
	
	log.Printf("✅ 排期清理完成，共清理 %d 条过期排期", result.RowsAffected)
}

// remindOverdueOrders 任务 B：超时订单提醒
// 每小时执行一次，扫描超过 48 小时未处理的 SUBMITTED 订单
func (cm *CronManager) remindOverdueOrders() {
	const lockKey = "cron:lock:remind_overdue_orders"
	const lockExpiry = 10 * time.Minute // 锁有效期 10 分钟
	
	// 1. 获取分布式锁
	acquired, unlock := cm.acquireLock(lockKey, lockExpiry)
	if !acquired {
		log.Println("⏭️ 超时订单提醒任务：未获取到锁，跳过本次执行")
		return
	}
	defer unlock()
	
	log.Println("📧 开始执行超时订单提醒任务...")
	
	// 2. 查询超时订单（SUBMITTED 状态超过 48 小时）
	deadline := time.Now().Add(-48 * time.Hour)
	
	var orders []models.CommissionOrder
	err := cm.db.Preload("Artist").
		Where("status = ? AND created_at < ?", models.OrderStatusSubmitted, deadline).
		Find(&orders).Error
	
	if err != nil {
		log.Printf("❌ 查询超时订单失败: %v", err)
		return
	}
	
	if len(orders) == 0 {
		log.Println("ℹ️ 没有需要提醒的超时订单")
		return
	}
	
	log.Printf("📧 发现 %d 条超时订单，准备发送提醒...", len(orders))
	
	// 3. 模拟发送提醒（实际项目中这里调用邮件服务）
	for _, order := range orders {
		// TODO: 实际项目中发送邮件或站内信
		log.Printf("  📩 提醒订单 %s (画师: %s) - 已超过 48 小时未处理",
			order.OrderNo,
			order.Artist.Nickname,
		)
	}
	
	log.Printf("✅ 超时订单提醒完成，共提醒 %d 条订单", len(orders))
}

// heartbeat 任务 C：心跳检测（每分钟执行）
// 用于检测系统健康状态，记录日志
func (cm *CronManager) heartbeat() {
	// 这是一个简单的健康检查任务，用于确认 Cron 引擎正常运行
	// 可以在这里添加数据库连接检查、Redis 连接检查等
	
	// 🔥 检查 Redis 连接（如果 Redis 未连接则跳过）
	if cm.rdb != nil {
		ctx := context.Background()
		if err := cm.rdb.Ping(ctx).Err(); err != nil {
			log.Printf("⚠️ Cron 心跳检测: Redis 连接异常 - %v", err)
		}
	}
	
	// 只在特定时间打印（避免日志过多）
	now := time.Now()
	if now.Minute() == 0 { // 每小时打印一次
		log.Println("💓 Cron 心跳检测: 系统运行正常")
	}
}

// cleanExpiredAvailableDates 任务 D：清理过期可预约日期
// 每天凌晨 3 点执行，删除日期 < 今天的可预约日期记录
func (cm *CronManager) cleanExpiredAvailableDates() {
	const lockKey = "cron:lock:clean_expired_available_dates"
	const lockExpiry = 5 * time.Minute // 锁有效期 5 分钟
	
	// 1. 获取分布式锁
	acquired, unlock := cm.acquireLock(lockKey, lockExpiry)
	if !acquired {
		log.Println("⏭️ 过期可预约日期清理任务：未获取到锁，跳过本次执行")
		return
	}
	defer unlock()
	
	log.Println("🧹 开始执行过期可预约日期清理任务...")
	
	// 2. 执行清理：删除 date < 今天 的可预约日期
	today := time.Now().Format("2006-01-02")
	
	result := cm.db.Where("date < ?", today).Delete(&model.AvailableDate{})
	
	if result.Error != nil {
		log.Printf("❌ 过期可预约日期清理任务失败: %v", result.Error)
		return
	}
	
	log.Printf("✅ 过期可预约日期清理完成，共删除 %d 条过期记录", result.RowsAffected)
}

// ==================== 便捷方法 ====================

// GetCronEntries 获取所有定时任务信息（调试用）
func (cm *CronManager) GetCronEntries() []cron.Entry {
	if cm.cron == nil {
		return nil
	}
	return cm.cron.Entries()
}

// ScheduleJob 动态添加定时任务
func (cm *CronManager) ScheduleJob(spec string, cmd func()) (cron.EntryID, error) {
	if cm.cron == nil {
		return 0, fmt.Errorf("cron 引擎未初始化")
	}
	return cm.cron.AddFunc(spec, cmd)
}
