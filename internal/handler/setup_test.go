package handler

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/crizybrick/commission-platform/internal/admin"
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
	uploadService := service.NewUploadService("/uploads")
	deliverableService := service.NewDeliverableService(db, uploadService, notificationService)
	meService := service.NewMeService(db)

	// 初始化 Handler
	orderHandler := NewOrderHandler(orderService)
	uploadHandler := NewUploadHandler(uploadService)
	deliverableHandler := NewDeliverableHandler(deliverableService)
	meHandler := NewMeHandler(meService)

	// 管理员服务
	adminService := admin.NewAdminService(db)
	adminHandler := admin.NewAdminHandler(adminService)

	// API v1 路由组
	apiV1 := r.Group("/api/v1")
	{
		// 公开路由
		apiV1.GET("/orders/:order_no", orderHandler.GetOrderByOrderNo)

		// 需要认证的路由
		authorized := apiV1.Group("/")
		authorized.Use(middleware.AuthMiddleware())
		{
			// 订单相关
			authorized.POST("/commissions", orderHandler.SubmitCommission)
			authorized.PATCH("/orders/:order_no/status", orderHandler.UpdateOrderStatus)
			authorized.PATCH("/orders/:order_no/payment", orderHandler.UpdatePayment)

			// 委托列表
			authorized.GET("/me/orders", meHandler.GetMyOrders)

			// 画师入驻申请
			authorized.POST("/me/artist-application", meHandler.SubmitArtistApplication)

			// 交付物管理
			authorized.POST("/orders/:order_no/deliverables", deliverableHandler.UploadDeliverable)
			authorized.GET("/orders/:order_no/deliverables", deliverableHandler.GetDeliverables)
			authorized.PATCH("/deliverables/:id/status", deliverableHandler.UpdateDeliverableStatus)

			// 上传
			authorized.POST("/upload", uploadHandler.UploadFile)

			// 管理员专属路由
			adminGroup := authorized.Group("/admin")
			adminGroup.Use(middleware.AdminRequired())
			{
				adminGroup.PATCH("/users/:uid/role", adminHandler.UpdateUserRole)
				adminGroup.DELETE("/users/:uid", adminHandler.DeleteUser)
				adminGroup.POST("/blacklist", adminHandler.AddToBlacklist)
				adminGroup.GET("/blacklist", adminHandler.GetBlacklist)
				adminGroup.DELETE("/blacklist/:id", adminHandler.RemoveFromBlacklist)

				// 画师入驻申请管理
				adminGroup.GET("/artist-applications", adminHandler.GetArtistApplications)
				adminGroup.PATCH("/artist-applications/:uid", adminHandler.ReviewArtistApplication)
			}
		}
	}

	return r
}
