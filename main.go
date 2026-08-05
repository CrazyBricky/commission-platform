package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/crizybrick/commission-platform/internal/admin"
	"github.com/crizybrick/commission-platform/internal/config"
	"github.com/crizybrick/commission-platform/internal/cron"
	"github.com/crizybrick/commission-platform/internal/database"
	"github.com/crizybrick/commission-platform/internal/handler"
	"github.com/crizybrick/commission-platform/internal/middleware"
	"github.com/crizybrick/commission-platform/internal/pkg/email"
	"github.com/crizybrick/commission-platform/internal/service"
	"github.com/crizybrick/commission-platform/internal/websocket"
)

var (
	ctx = context.Background()
	rdb *redis.Client
)

func main() {
	// 初始化配置（加载 .env 文件）
	config.Init()

	// 加载配置
	cfg := config.LoadConfig()

	// ==================== 初始化 MySQL ====================
	db, err := database.InitMySQL(&cfg.DB)
	if err != nil {
		log.Fatalf("❌ 数据库初始化失败: %v", err)
	}
	defer database.Close()

	// 执行数据库迁移（自动创建表结构）
	if err := database.Migrate(db); err != nil {
		log.Fatalf("❌ 数据库迁移失败: %v", err)
	}

	// ==================== 初始化 Redis ====================
	rdb = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// 测试 Redis 连接
	if _, err := rdb.Ping(ctx).Result(); err != nil {
		log.Fatalf("❌ 连接 Redis 失败: %v", err)
	}
	log.Println("✅ Redis 连接成功！")

	// ==================== 初始化邮件服务 ====================
	if cfg.Email.APIKey != "" {
		email.SetConfig(&email.Config{
			APIKey:    cfg.Email.APIKey,
			FromEmail: cfg.Email.FromEmail,
			FromName:  cfg.Email.FromName,
			Timeout:   10 * time.Second,
		})
		log.Printf("📧 邮件服务已配置: Resend API (from=%s)", cfg.Email.FromEmail)
	} else {
		if cfg.Environment == "production" {
			log.Fatal("❌ 生产环境必须配置 RESEND_API_KEY")
		}
		email.SetConsoleMode(true)
		log.Println("⚠️ 邮件服务未配置（缺少 RESEND_API_KEY），验证码将输出到控制台")
	}

	// ==================== 初始化 WebSocket Hub ====================
	hub := websocket.NewHub()
	go hub.Run() // 在后台运行 Hub 事件循环
	log.Println("✅ WebSocket Hub 已启动")

	// ==================== 初始化 Service & Handler ====================
	// 通知服务（先初始化，供其他服务注入埋点）
	notificationService := service.NewNotificationService(db)
	notificationHandler := handler.NewNotificationHandler(notificationService)

	// 用户服务
	userService := service.NewUserService(db)

	// 认证服务
	authService := service.NewAuthService(db, rdb)
	authHandler := handler.NewAuthHandler(authService, userService)

	// 订单服务（注入通知服务用于埋点）
	orderService := service.NewOrderService(db, userService, notificationService)
	orderHandler := handler.NewOrderHandler(orderService)

	// 个人中心服务
	meService := service.NewMeService(db, rdb, cfg)
	meHandler := handler.NewMeHandler(meService)

	// 站点配置服务
	siteConfigService := service.NewSiteConfigService(db)
	siteConfigHandler := handler.NewSiteConfigHandler(siteConfigService)

	// 聊天服务
	chatService := service.NewChatService(db, hub)
	chatHandler := handler.NewChatHandler(chatService)

	// 文件上传服务（Stage 8 新增）
	uploadService := service.NewUploadService("/uploads/files", db, rdb)
	uploadHandler := handler.NewUploadHandler(uploadService)

	// 交付物服务（注入通知服务用于埋点）
	deliverableService := service.NewDeliverableService(db, uploadService, notificationService)
	deliverableHandler := handler.NewDeliverableHandler(deliverableService)

	// 管理员服务
	adminService := admin.NewAdminService(db)
	adminHandler := admin.NewAdminHandler(adminService)

	// 画师空间（作品/关于/联系/动态/可约日期/日历/Todo）
	artistWorkHandler := handler.NewArtistWorkHandler(db)
	artistAboutHandler := handler.NewArtistAboutHandler(db)
	artistContactHandler := handler.NewArtistContactHandler(db)
	momentHandler := handler.NewMomentHandler(db)
	availableDateHandler := handler.NewAvailableDateHandler(db)
	calendarHandler := handler.NewCalendarHandler(db)
	todoHandler := handler.NewTodoHandler(db)

	// 空间主页信息 / 页面DIY配置 / 画师公开列表
	spaceHandler := handler.NewSpaceHandler(db)
	pageConfigHandler := handler.NewPageConfigHandler(db)
	artistHandler := handler.NewArtistHandler(db)

	// 平台公开画廊 / 平台主题预设
	galleryHandler := handler.NewGalleryHandler(db)
	themePresetHandler := handler.NewThemePresetHandler(db)

	// ==================== 初始化定时任务引擎 ====================
	cronManager := cron.NewCronManager(db, rdb, notificationService)
	if err := cronManager.InitCronJobs(); err != nil {
		log.Fatalf("❌ 定时任务初始化失败: %v", err)
	}
	defer cronManager.Stop() // 确保程序退出时停止 Cron

	// ==================== 初始化 Gin 服务 ====================
	r := gin.Default()

	// 静态文件服务：让前端能直接访问上传的文件与水印图
	registerPublicUploadRoutes(r, service.UploadDir, service.WatermarkDir)
	log.Println("📁 静态文件服务已配置: /uploads/files, /uploads/watermarks")

	// 健康检查接口（/healthz 为基础设施约定的兼容别名）
	healthHandler := func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":           "ok",
			"time":             time.Now().Format(time.RFC3339),
			"websocket_online": hub.GetOnlineCount(),
		})
	}
	r.GET("/health", healthHandler)
	r.GET("/healthz", healthHandler)

	// API v1 路由组
	apiV1 := r.Group("/api/v1")
	{
		// ==================== 公开路由（无需认证）====================

		// 认证相关
		auth := apiV1.Group("/auth")
		{
			auth.POST("/email/send-code", authHandler.SendEmailCode)
			auth.POST("/verify-code", authHandler.VerifyCode)
			auth.POST("/login-by-code", authHandler.LoginByCode)
			auth.POST("/login-by-password", authHandler.LoginByPassword)
			auth.POST("/refresh", authHandler.RefreshToken)

			// QQ登录
			auth.GET("/qq/auth-url", meHandler.QQAuthURL)  // 获取QQ授权URL
			auth.GET("/qq/callback", meHandler.QQCallback) // QQ登录回调

			// 兼容旧接口（已废弃）
			auth.POST("/register-or-login", authHandler.LoginByCode)  // 旧接口映射到新接口
			auth.POST("/login/password", authHandler.LoginByPassword) // 旧接口映射到新接口
		}

		// 订单查询（公开，但挂可选认证：当事人/管理员返回完整数据，游客返回脱敏数据）
		apiV1.GET("/orders/:order_no", middleware.OptionalAuthMiddleware(), orderHandler.GetOrderByOrderNo)

		// 委托列表查询（公开 - 供游客浏览大厅）
		apiV1.GET("/commissions", orderHandler.GetPublicCommissions)

		// 聊天附件下载（公开组注册，handler 内手工鉴权，支持 ?token= 供 <img> 使用）
		apiV1.GET("/chat/files/:id", chatHandler.DownloadChatFile)

		// 站点主页配置（公开）
		apiV1.GET("/site/home", siteConfigHandler.GetSiteHome)

		// 用户公开空间（无需认证）
		apiV1.GET("/space/:slug", spaceHandler.GetSpaceInfo)
		apiV1.GET("/space/:slug/works", artistWorkHandler.GetPublicWorks)
		apiV1.GET("/space/:slug/about", artistAboutHandler.GetPublicAbout)
		apiV1.GET("/space/:slug/contact", artistContactHandler.GetPublicContact)
		apiV1.GET("/space/:slug/moments", momentHandler.GetPublicMoments)
		apiV1.GET("/space/:slug/moments/:id", momentHandler.GetPublicMoment)
		apiV1.GET("/space/:slug/available-dates", availableDateHandler.GetPublicAvailableDates)
		apiV1.GET("/space/:slug/schedules", calendarHandler.GetPublicSchedules)
		apiV1.GET("/space/:slug/workload", todoHandler.GetPublicWorkload)
		apiV1.GET("/space/:slug/styles", todoHandler.GetPublicArtStyles)
		apiV1.GET("/space/:slug/notes", todoHandler.GetPublicMonthNotes)
		apiV1.GET("/space/:slug/page-config", pageConfigHandler.GetPublicPageConfig)

		// 公开留言（供首页使用）
		apiV1.GET("/public/notes", todoHandler.GetPublicDailyNote)

		// 画师公开列表与详情（无需认证）
		apiV1.GET("/artists", artistHandler.GetArtists)
		apiV1.GET("/artists/:uid", artistHandler.GetArtistDetail)

		// 平台公开画廊与主题预设（无需认证）
		apiV1.GET("/gallery", galleryHandler.GetGallery)
		apiV1.GET("/theme-presets", themePresetHandler.GetThemePresets)

		// ==================== 需要认证的路由 ====================
		authorized := apiV1.Group("/")
		authorized.Use(middleware.AuthMiddleware())
		{
			// 提交委托（需登录）
			authorized.POST("/commissions", orderHandler.SubmitCommission)

			// 订单状态更新
			authorized.PATCH("/orders/:order_no/status", orderHandler.UpdateOrderStatus)

			// 支付记录更新
			authorized.PATCH("/orders/:order_no/payment", orderHandler.UpdatePayment)

			// 个人资料（当前登录用户，含 slug；slug 仅管理员可改）
			authorized.GET("/me", meHandler.GetMe)
			authorized.PUT("/me", meHandler.UpdateMe)

			// 注销账号（软删除 + 停用）
			authorized.DELETE("/me", meHandler.DeleteMe)

			// 我的委托列表
			authorized.GET("/me/orders", meHandler.GetMyOrders)

			// 交付物管理（防白嫖核心功能）
			authorized.POST("/orders/:order_no/deliverables", deliverableHandler.UploadDeliverable)
			authorized.GET("/orders/:order_no/deliverables", deliverableHandler.GetDeliverables)
			authorized.GET("/deliverables/:id/original", deliverableHandler.DownloadOriginal)
			authorized.PATCH("/deliverables/:id/status", deliverableHandler.UpdateDeliverableStatus)

			// 通知系统（站内信与红点）
			authorized.GET("/me/notifications", notificationHandler.GetNotifications)
			authorized.GET("/me/notifications/unread-count", notificationHandler.GetUnreadCount)
			authorized.PATCH("/me/notifications/read-all", notificationHandler.MarkAllRead)
			authorized.PATCH("/me/notifications/:id/read", notificationHandler.MarkAsRead)

			// 站点配置更新（画师/管理员）
			authorized.PATCH("/artist/site-config", siteConfigHandler.UpdateSiteConfig)

			// 完整站点配置查询（仅管理员）
			authorized.GET("/admin/site-config", siteConfigHandler.GetFullSiteConfig)

			// 聊天相关
			authorized.POST("/chat/threads", chatHandler.CreateOrGetThread)
			authorized.GET("/chat/threads", chatHandler.GetThreads)
			authorized.POST("/chat/threads/:id/clear", chatHandler.ClearHistory)
			authorized.POST("/chat/messages", chatHandler.SendMessage)
			authorized.GET("/chat/messages", chatHandler.GetMessages)
			authorized.POST("/chat/read", chatHandler.MarkAsRead)

			// ==================== Stage 8 新增：绑定QQ号 ====================
			authorized.POST("/auth/bind-qq", authHandler.BindQQ)

			// ==================== 设置密码 ====================
			authorized.POST("/me/password", authHandler.SetPassword)

			// ==================== Stage 8 新增：文件上传 ====================
			authorized.POST("/upload", uploadHandler.UploadFile)
			authorized.POST("/upload/avatar", uploadHandler.UploadAvatar)

			// ==================== 画师入驻申请 ====================
			authorized.POST("/me/artist-application", meHandler.SubmitArtistApplication)

			// ==================== 我的主页经营（所有登录用户可用）====================
			// 作品管理
			authorized.GET("/user/works", artistWorkHandler.GetMyWorks)
			authorized.POST("/user/works", artistWorkHandler.CreateWork)
			authorized.PUT("/user/works/:id", artistWorkHandler.UpdateWork)
			authorized.DELETE("/user/works/:id", artistWorkHandler.DeleteWork)
			authorized.PATCH("/user/works/:id/status", artistWorkHandler.ToggleWorkStatus)

			// 关于页面
			authorized.GET("/user/about", artistAboutHandler.GetMyAbout)
			authorized.PUT("/user/about", artistAboutHandler.UpdateMyAbout)

			// 联系方式
			authorized.GET("/user/contact", artistContactHandler.GetMyContact)
			authorized.PUT("/user/contact", artistContactHandler.UpdateMyContact)

			// 动态管理
			authorized.GET("/user/moments", momentHandler.GetMyMoments)
			authorized.POST("/user/moments", momentHandler.CreateMoment)
			authorized.GET("/user/moments/:id", momentHandler.GetMyMoment)
			authorized.PUT("/user/moments/:id", momentHandler.UpdateMoment)
			authorized.DELETE("/user/moments/:id", momentHandler.DeleteMoment)

			// 页面DIY配置
			authorized.GET("/user/page-config", pageConfigHandler.GetMyPageConfig)
			authorized.PUT("/user/page-config", pageConfigHandler.UpsertMyPageConfig)

			// ==================== 画师专属（排期/日历/Todo）====================
			artist := authorized.Group("/")
			// ARTIST 专属功能，ADMIN 同样放行（便于管理员代为维护排期）
			artist.Use(middleware.RoleRequired("ARTIST", "ADMIN"))
			{
				// 可预约日期（注意：静态路径 batch 先于参数路径 :date 注册）
				artist.GET("/user/available-dates", availableDateHandler.GetMyAvailableDates)
				artist.POST("/user/available-dates", availableDateHandler.AddAvailableDate)
				artist.POST("/user/available-dates/batch", availableDateHandler.BatchAddAvailableDates)
				artist.PUT("/user/available-dates/:date", availableDateHandler.UpdateAvailableDate)
				artist.DELETE("/user/available-dates/:date", availableDateHandler.DeleteAvailableDate)

				// 日历事件
				artist.GET("/calendar", calendarHandler.GetCalendarEvents)
				artist.POST("/calendar", calendarHandler.CreateCalendarEvent)
				artist.PUT("/calendar/:id", calendarHandler.UpdateCalendarEvent)
				artist.DELETE("/calendar/:id", calendarHandler.DeleteCalendarEvent)

				// 画师资料更新（标签/价格区间/约稿须知/开放状态）
				artist.PUT("/me/artist-profile", meHandler.UpdateArtistProfile)

				// Todo：工作量配置 / 画风 / 每日留言
				artist.GET("/todo/workload", todoHandler.GetWorkloadConfig)
				artist.PUT("/todo/workload", todoHandler.UpdateWorkloadConfig)
				artist.GET("/todo/styles", todoHandler.GetArtStyles)
				artist.POST("/todo/styles", todoHandler.CreateArtStyle)
				artist.PUT("/todo/styles/:id", todoHandler.UpdateArtStyle)
				artist.DELETE("/todo/styles/:id", todoHandler.DeleteArtStyle)
				artist.GET("/todo/notes", todoHandler.GetDailyNote)
				artist.PUT("/todo/notes", todoHandler.SaveDailyNote)
			}

			// ==================== 管理员专属路由 ====================
			admin := authorized.Group("/admin")
			admin.Use(middleware.AdminRequired())
			{
				// 站点配置更新（handler 内校验 ADMIN 角色）
				admin.PATCH("/site-config", siteConfigHandler.UpdateSiteConfig)

				// 用户管理
				admin.GET("/stats", adminHandler.GetStats)
				admin.GET("/users", adminHandler.GetUsers)
				admin.PATCH("/users/:uid/role", adminHandler.UpdateUserRole)
				admin.PATCH("/users/:uid/slug", adminHandler.UpdateUserSlug)
				admin.PATCH("/users/:uid/directory", adminHandler.UpdateUserDirectoryVisibility)
				admin.DELETE("/users/:uid", adminHandler.DeleteUser)

				// 平台精选作品管理
				admin.GET("/works", adminHandler.GetPlatformWorks)
				admin.POST("/works", adminHandler.CreatePlatformWork)
				admin.DELETE("/works/:id", adminHandler.DeletePlatformWork)

				// 平台主题预设管理
				admin.GET("/theme-presets", themePresetHandler.GetAllThemePresets)
				admin.POST("/theme-presets", themePresetHandler.CreateThemePreset)
				admin.PUT("/theme-presets/:id", themePresetHandler.UpdateThemePreset)
				admin.DELETE("/theme-presets/:id", themePresetHandler.DeleteThemePreset)

				// 黑名单管理
				admin.POST("/blacklist", adminHandler.AddToBlacklist)
				admin.GET("/blacklist", adminHandler.GetBlacklist)
				admin.DELETE("/blacklist/:id", adminHandler.RemoveFromBlacklist)

				// 画师入驻申请管理
				admin.GET("/artist-applications", adminHandler.GetArtistApplications)
				admin.PATCH("/artist-applications/:uid", adminHandler.ReviewArtistApplication)
			}
		}

		// WebSocket 连接端点（通过 Query 参数传递 Token）
		apiV1.GET("/ws", func(c *gin.Context) {
			token := c.Query("token")
			if token == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "缺少 token 参数"})
				return
			}
			websocket.ServeWs(hub, db, token, c.Writer, c.Request)
		})
	}

	// ==================== 启动服务 ====================
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// 优雅关闭：在独立 goroutine 中启动服务
	go func() {
		log.Printf("🚀 服务器启动成功！监听端口: %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("服务器启动失败: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 正在关闭服务器...")

	// 设置关闭超时时间
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("服务器强制关闭: %v", err)
	}

	log.Println("✅ 服务器已优雅关闭")
}

// registerPublicUploadRoutes 注册上传文件的公开静态访问路由
func registerPublicUploadRoutes(r *gin.Engine, uploadDir, watermarkDir string) {
	r.StaticFS("/uploads/files", gin.Dir(uploadDir, false))
	r.StaticFS("/uploads/watermarks", gin.Dir(watermarkDir, false))
}
