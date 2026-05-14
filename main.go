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

	"github.com/gin-contrib/cors"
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
	if cfg.Email.SMTPUser != "" && cfg.Email.SMTPPassword != "" {
		email.SetConfig(&email.Config{
			SMTPHost:     cfg.Email.SMTPHost,
			SMTPPort:     cfg.Email.SMTPPort,
			SMTPUser:     cfg.Email.SMTPUser,
			SMTPPassword: cfg.Email.SMTPPassword,
			FromName:     cfg.Email.FromName,
			FromEmail:    cfg.Email.FromEmail,
			EnableTLS:    cfg.Email.EnableTLS,
			Timeout:      10 * time.Second,
		})
		log.Printf("📧 邮件服务已配置: %s@%s:%d", cfg.Email.SMTPUser, cfg.Email.SMTPHost, cfg.Email.SMTPPort)
	} else {
		log.Println("⚠️ 邮件服务未配置（缺少 SMTP_USER 或 SMTP_PASSWORD），验证码将输出到控制台")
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
	uploadService := service.NewUploadService("/uploads")
	uploadHandler := handler.NewUploadHandler(uploadService)
	
	// 画师个人空间服务（SaaS 化核心）
	spaceService := service.NewSpaceService(db)
	spaceHandler := handler.NewSpaceHandler(spaceService)
	
	// 日历排期服务
	calendarHandler := handler.NewCalendarHandler(db)
	
	// 可预约日期服务
	availableDateHandler := handler.NewAvailableDateHandler(db)
	
	// Todo / 每日留言服务
	todoHandler := handler.NewTodoHandler(db)
	
	// 个性化配置服务（作品、关于、联系、动态）
	workHandler := handler.NewArtistWorkHandler(db)
	aboutHandler := handler.NewArtistAboutHandler(db)
	contactHandler := handler.NewArtistContactHandler(db)
	momentHandler := handler.NewMomentHandler(db)

	// 交付物服务（注入通知服务用于埋点）
	deliverableService := service.NewDeliverableService(db, uploadService, notificationService)
	deliverableHandler := handler.NewDeliverableHandler(deliverableService)
	
	// 管理员服务
	adminService := admin.NewAdminService(db)
	adminHandler := admin.NewAdminHandler(adminService)

	// ==================== 初始化定时任务引擎 ====================
	cronManager := cron.NewCronManager(db, rdb)
	if err := cronManager.InitCronJobs(); err != nil {
		log.Fatalf("❌ 定时任务初始化失败: %v", err)
	}
	defer cronManager.Stop() // 确保程序退出时停止 Cron

	// ==================== 初始化 Gin 服务 ====================
	r := gin.Default()

	// ==================== CORS 跨域配置 ====================
	// 允许前端开发服务器跨域访问
	// 注意：AllowCredentials=true 时，AllowOrigins 不能为 ["*"]，必须指定具体域名
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://127.0.0.1:3000"}, // 前端开发服务器地址
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 静态文件服务（Stage 8 新增）：让前端能直接访问上传的文件
	// 访问路径: /uploads/filename -> 本地文件 ./uploads/filename
	r.Static("/uploads", "./uploads")
	log.Println("📁 静态文件服务已配置: /uploads -> ./uploads")

	// 健康检查接口
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Format(time.RFC3339),
			"websocket_online": hub.GetOnlineCount(),
		})
	})

	// API v1 路由组
	apiV1 := r.Group("/api/v1")
	{
		// ==================== 公开路由（无需认证）====================
		
		// 认证相关
		auth := apiV1.Group("/auth")
		{
			// 发送邮箱验证码
			auth.POST("/email/send-code", authHandler.SendEmailCode)
			
			// 双模登录：验证码快捷登录/自动注册
			auth.POST("/login-by-code", authHandler.LoginByCode)
			
			// 双模登录：密码登录
			auth.POST("/login-by-password", authHandler.LoginByPassword)
			
			// Token 刷新
			auth.POST("/refresh", authHandler.RefreshToken)
			
			// QQ登录
			auth.GET("/qq/auth-url", meHandler.QQAuthURL)       // 获取QQ授权URL
			auth.GET("/qq/callback", meHandler.QQCallback)      // QQ登录回调
			
			// 兼容旧接口（已废弃）
			auth.POST("/register-or-login", authHandler.LoginByCode)   // 旧接口映射到新接口
			auth.POST("/login/password", authHandler.LoginByPassword) // 旧接口映射到新接口
		}
		
		// 订单查询（公开）
		apiV1.GET("/orders/:order_no", orderHandler.GetOrderByOrderNo)
		
		// 委托列表查询（公开 - 供游客浏览大厅）
		apiV1.GET("/commissions", orderHandler.GetPublicCommissions)
		
		// 站点主页配置（公开）
		apiV1.GET("/site/home", siteConfigHandler.GetSiteHome)
		
		// ==================== SaaS 化：画师个人空间（公开）====================
		apiV1.GET("/space/:slug/works", workHandler.GetPublicWorks)
		apiV1.GET("/space/:slug/about", aboutHandler.GetPublicAbout)
		apiV1.GET("/space/:slug/contact", contactHandler.GetPublicContact)
		apiV1.GET("/space/:slug/moments", momentHandler.GetPublicMoments)
		apiV1.GET("/space/:slug/moments/:id", momentHandler.GetPublicMoment)
		apiV1.GET("/space/:slug/available-dates", availableDateHandler.GetPublicAvailableDates)
		apiV1.GET("/space/:slug/workload", todoHandler.GetPublicWorkload)
		apiV1.GET("/space/:slug/styles", todoHandler.GetPublicArtStyles)
		apiV1.GET("/space/:slug/schedules", calendarHandler.GetPublicSchedules)
		apiV1.GET("/space/:slug/notes", todoHandler.GetPublicMonthNotes)
		apiV1.GET("/space/:slug", spaceHandler.GetSpaceBySlug)
		
		apiV1.GET("/public/notes", todoHandler.GetPublicDailyNote)
		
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
			
			// 我的委托列表
			authorized.GET("/me/orders", meHandler.GetMyOrders)

			// ==================== 个人中心 ====================
			// 获取个人信息
			authorized.GET("/user/profile", meHandler.GetProfile)
			// 更新个人资料
			authorized.PUT("/user/profile", meHandler.UpdateProfile)
			// 修改/设置密码
			authorized.PUT("/user/password", meHandler.UpdatePassword)
			// 绑定QQ（已登录用户）
			authorized.GET("/user/qq/bind", meHandler.QQAuthURL)
			// 注销账号
			authorized.DELETE("/user/account", meHandler.DeleteAccount)
			
			// ==================== SaaS 化：画师个人空间装修 ====================
			// 更新页面配置（画师装修）
			authorized.PUT("/user/page-config", spaceHandler.UpdatePageConfig)
			// 更新专属 URL 标识
			authorized.PUT("/user/slug", spaceHandler.UpdateSlug)
			// 获取我的空间信息
			authorized.GET("/user/space", spaceHandler.GetMySpace)

			// 交付物管理（防白嫖核心功能）
			authorized.POST("/orders/:order_no/deliverables", deliverableHandler.UploadDeliverable)
			authorized.GET("/orders/:order_no/deliverables", deliverableHandler.GetDeliverables)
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
			authorized.GET("/calendar", calendarHandler.GetCalendarEvents)
			authorized.POST("/calendar", calendarHandler.CreateCalendarEvent)
			authorized.DELETE("/calendar/:id", calendarHandler.DeleteCalendarEvent)
			
			authorized.GET("/todo/workload", todoHandler.GetWorkloadConfig)
			authorized.PUT("/todo/workload", todoHandler.UpdateWorkloadConfig)
			authorized.GET("/todo/styles", todoHandler.GetArtStyles)
			authorized.POST("/todo/styles", todoHandler.CreateArtStyle)
			authorized.PUT("/todo/styles/:id", todoHandler.UpdateArtStyle)
			authorized.DELETE("/todo/styles/:id", todoHandler.DeleteArtStyle)
			authorized.GET("/todo/notes", todoHandler.GetDailyNote)
			authorized.PUT("/todo/notes", todoHandler.SaveDailyNote)
			
			authorized.GET("/user/available-dates", availableDateHandler.GetMyAvailableDates)
			authorized.POST("/user/available-dates", availableDateHandler.AddAvailableDate)
			authorized.POST("/user/available-dates/batch", availableDateHandler.BatchAddAvailableDates)
			authorized.PUT("/user/available-dates/:date", availableDateHandler.UpdateAvailableDate)
			authorized.DELETE("/user/available-dates/:date", availableDateHandler.DeleteAvailableDate)
			
			authorized.GET("/user/works", workHandler.GetMyWorks)
			authorized.POST("/user/works", workHandler.CreateWork)
			authorized.PUT("/user/works/:id", workHandler.UpdateWork)
			authorized.DELETE("/user/works/:id", workHandler.DeleteWork)
			authorized.PATCH("/user/works/:id/status", workHandler.ToggleWorkStatus)
			
			authorized.GET("/user/about", aboutHandler.GetMyAbout)
			authorized.PUT("/user/about", aboutHandler.UpdateMyAbout)
			
			authorized.GET("/user/contact", contactHandler.GetMyContact)
			authorized.PUT("/user/contact", contactHandler.UpdateMyContact)
			
			authorized.GET("/user/moments", momentHandler.GetMyMoments)
			authorized.GET("/user/moments/:id", momentHandler.GetMyMoment)
			authorized.POST("/user/moments", momentHandler.CreateMoment)
			authorized.PUT("/user/moments/:id", momentHandler.UpdateMoment)
			authorized.DELETE("/user/moments/:id", momentHandler.DeleteMoment)
			
			authorized.GET("/chat/threads", chatHandler.GetThreads)
			authorized.POST("/chat/threads", chatHandler.CreateOrGetThread)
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
			
			// ==================== 管理员专属路由 ====================
			admin := authorized.Group("/admin")
			admin.Use(middleware.AdminRequired())
			{
				// 用户管理
				admin.PATCH("/users/:uid/role", adminHandler.UpdateUserRole)
				admin.DELETE("/users/:uid", adminHandler.DeleteUser)
				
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
			websocket.ServeWs(hub, token, c.Writer, c.Request)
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
