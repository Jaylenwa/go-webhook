package routes

import (
	"go-webhook/controllers"
	"go-webhook/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes() *gin.Engine {
	r := gin.New()

	// 使用中间件
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())
	r.Use(middleware.RequestID())
	r.Use(middleware.ErrorHandler())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "go-webhook",
		})
	})

	// API版本组
	v1 := r.Group("/api/v1")
	{
		// 租户管理
		tenants := v1.Group("/tenants")
		{
			tenantController := controllers.NewTenantController()
			tenants.POST("/", tenantController.CreateTenant)
			tenants.GET("/", tenantController.ListTenants)
			tenants.GET("/:id", tenantController.GetTenant)
			tenants.PUT("/:id", tenantController.UpdateTenant)
			tenants.DELETE("/:id", tenantController.DeleteTenant)
			tenants.GET("/:id/stats", tenantController.GetTenantStats)
		}

		// 用户管理
		users := v1.Group("/users")
		{
			userController := controllers.NewUserController()
			users.POST("/", userController.CreateUser)
			users.GET("/", userController.ListUsers)
			users.GET("/:id", userController.GetUser)
			users.PUT("/:id", userController.UpdateUser)
			users.DELETE("/:id", userController.DeleteUser)
			users.GET("/:id/groups", userController.GetUserGroups)
		}

		// 群组管理
		groups := v1.Group("/groups")
		{
			groupController := controllers.NewGroupController()
			groups.POST("/", groupController.CreateGroup)
			groups.GET("/", groupController.ListGroups)
			groups.GET("/:id", groupController.GetGroup)
			groups.PUT("/:id", groupController.UpdateGroup)
			groups.DELETE("/:id", groupController.DeleteGroup)
			groups.GET("/:id/members", groupController.GetGroupMembers)
			groups.POST("/:id/members", groupController.AddMember)
			groups.DELETE("/:id/members/:member_id", groupController.RemoveMember)
			groups.PUT("/:id/members/:member_id/role", groupController.UpdateMemberRole)
		}

		// 机器人管理
		bots := v1.Group("/bots")
		{
			botController := controllers.NewBotController()
			bots.POST("/", botController.CreateBot)
			bots.GET("/", botController.ListBots)
			bots.GET("/:id", botController.GetBot)
			bots.PUT("/:id", botController.UpdateBot)
			bots.DELETE("/:id", botController.DeleteBot)
			bots.POST("/:id/regenerate-secret", botController.RegenerateSecret)
			bots.POST("/:id/regenerate-token", botController.RegenerateToken)
			bots.POST("/:id/enable", botController.EnableBot)
			bots.POST("/:id/disable", botController.DisableBot)
		}

		// 消息管理
		messages := v1.Group("/messages")
		{
			messageController := controllers.NewMessageController()
			messages.POST("/", messageController.CreateMessage)
			messages.GET("/", messageController.ListMessages)
			messages.GET("/:id", messageController.GetMessage)
			messages.DELETE("/:id", messageController.DeleteMessage)
			messages.GET("/search", messageController.SearchMessages)
			messages.GET("/stats", messageController.GetMessageStats)
		}

		// Webhook管理
		webhooks := v1.Group("/webhooks")
		{
			webhookController := controllers.NewWebhookController()
			webhooks.GET("/receipts/:bot_id", webhookController.GetWebhookReceipts)
			webhooks.POST("/retry/:receipt_id", webhookController.RetryWebhook)
			webhooks.POST("/send", webhookController.SendWebhook)
		}

		// 认证相关
		auth := v1.Group("/auth")
		{
			authController := controllers.NewAuthController()
			auth.POST("/login", authController.Login)
			auth.POST("/register", authController.Register)
			auth.POST("/refresh", authController.RefreshToken)
		}
	}

	// Webhook接收端点（不需要认证）
	r.POST("/bot/webhook/:token", controllers.NewWebhookController().HandleWebhook)

	// 管理后台路由（需要认证）
	admin := r.Group("/admin")
	admin.Use(middleware.Auth())
	{
		adminController := controllers.NewAdminController()
		admin.GET("/dashboard", adminController.GetDashboard)
		admin.GET("/logs", adminController.GetLogs)
		admin.GET("/metrics", adminController.GetMetrics)
	}

	return r
}
