package handler

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/crizybrick/commission-platform/internal/admin"
	"github.com/crizybrick/commission-platform/internal/config"
	"github.com/crizybrick/commission-platform/internal/middleware"
	"github.com/crizybrick/commission-platform/internal/service"
)

// SetupTestRouter 创建测试用的 Gin 路由
// 注意：此函数在 handler 包内部，避免循环导入
func SetupTestRouter(db *gorm.DB) *gin.Engine {
	// 设置 Gin 为测试模式
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// 初始化所有 Service
	userService := service.NewUserService(db)
	notificationService := service.NewNotificationService(db)
	orderService := service.NewOrderService(db, userService, notificationService)
	uploadService := service.NewUploadService("/uploads", db)
	deliverableService := service.NewDeliverableService(db, uploadService, notificationService)
	meService := service.NewMeService(db, nil, &config.Config{})
	siteConfigService := service.NewSiteConfigService(db)
	chatService := service.NewChatService(db, nil)

	// 初始化 Handler
	orderHandler := NewOrderHandler(orderService)
	uploadHandler := NewUploadHandler(uploadService)
	deliverableHandler := NewDeliverableHandler(deliverableService)
	meHandler := NewMeHandler(meService)
	siteConfigHandler := NewSiteConfigHandler(siteConfigService)
	artistHandler := NewArtistHandler(db)
	chatHandler := NewChatHandler(chatService)
	galleryHandler := NewGalleryHandler(db)
	themePresetHandler := NewThemePresetHandler(db)

	// 管理员服务
	adminService := admin.NewAdminService(db)
	adminHandler := admin.NewAdminHandler(adminService)

	// API v1 路由组
	apiV1 := r.Group("/api/v1")
	{
		// 游客返回脱敏进度，参与方和管理员返回完整详情。
		apiV1.GET("/orders/:order_no", middleware.OptionalAuthMiddleware(db), orderHandler.GetOrderByOrderNo)
		apiV1.GET("/site/home", siteConfigHandler.GetSiteHome)

		// 画师公开信息：名录 / 主页
		apiV1.GET("/artists", artistHandler.GetArtists)
		apiV1.GET("/artists/:uid", artistHandler.GetArtistDetail)

		// 平台公开画廊与主题预设
		apiV1.GET("/gallery", galleryHandler.GetGallery)
		apiV1.GET("/theme-presets", themePresetHandler.GetThemePresets)

		// 聊天附件下载（公开组注册，handler 内手工鉴权）
		apiV1.GET("/chat/files/:id", chatHandler.DownloadChatFile)

		// 需要认证的路由
		authorized := apiV1.Group("/")
		authorized.Use(middleware.AuthMiddleware(db))
		{
			// 订单相关
			authorized.POST("/commissions", orderHandler.SubmitCommission)
			authorized.PATCH("/orders/:order_no/status", orderHandler.UpdateOrderStatus)
			authorized.PATCH("/orders/:order_no/payment", orderHandler.UpdatePayment)

			// 委托列表
			authorized.GET("/me/orders", meHandler.GetMyOrders)

			// 画师入驻申请
			authorized.POST("/me/artist-application", meHandler.SubmitArtistApplication)

			// 聊天相关
			authorized.POST("/chat/threads", chatHandler.CreateOrGetThread)
			authorized.POST("/chat/messages", chatHandler.SendMessage)
			authorized.GET("/chat/messages", chatHandler.GetMessages)
			authorized.POST("/chat/read", chatHandler.MarkAsRead)

			// 交付物管理
			authorized.POST("/orders/:order_no/deliverables", deliverableHandler.UploadDeliverable)
			authorized.GET("/orders/:order_no/deliverables", deliverableHandler.GetDeliverables)
			authorized.PATCH("/deliverables/:id/status", deliverableHandler.UpdateDeliverableStatus)
			authorized.GET("/deliverables/:id/original", deliverableHandler.DownloadOriginal)

			// 上传
			authorized.POST("/upload",
				middleware.UploadBodyLimit(service.MaxFileSize+service.MultipartOverhead),
				uploadHandler.UploadFile)

			// 管理员专属路由
			adminGroup := authorized.Group("/admin")
			adminGroup.Use(middleware.AdminRequired())
			{
				adminGroup.GET("/site-config", siteConfigHandler.GetFullSiteConfig)
				adminGroup.PATCH("/site-config", siteConfigHandler.UpdateSiteConfig)
				adminGroup.PATCH("/users/:uid/role", adminHandler.UpdateUserRole)
				adminGroup.PATCH("/users/:uid/directory", adminHandler.UpdateUserDirectoryVisibility)
				adminGroup.DELETE("/users/:uid", adminHandler.DeleteUser)
				adminGroup.POST("/blacklist", adminHandler.AddToBlacklist)
				adminGroup.GET("/blacklist", adminHandler.GetBlacklist)
				adminGroup.DELETE("/blacklist/:id", adminHandler.RemoveFromBlacklist)

				// 平台精选作品管理
				adminGroup.GET("/works", adminHandler.GetPlatformWorks)
				adminGroup.POST("/works", adminHandler.CreatePlatformWork)
				adminGroup.DELETE("/works/:id", adminHandler.DeletePlatformWork)

				// 平台主题预设管理
				adminGroup.GET("/theme-presets", themePresetHandler.GetAllThemePresets)
				adminGroup.POST("/theme-presets", themePresetHandler.CreateThemePreset)
				adminGroup.PUT("/theme-presets/:id", themePresetHandler.UpdateThemePreset)
				adminGroup.DELETE("/theme-presets/:id", themePresetHandler.DeleteThemePreset)

				// 画师入驻申请管理
				adminGroup.GET("/artist-applications", adminHandler.GetArtistApplications)
				adminGroup.PATCH("/artist-applications/:uid", adminHandler.ReviewArtistApplication)
			}
		}
	}

	return r
}
