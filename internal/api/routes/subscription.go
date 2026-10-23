package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
)

func SetupAdminSubscriptionRoutes(group *gin.RouterGroup, handler *handlers.SubscriptionHandler) {
	group.POST("", handler.CreateSubscription)
	group.GET("/pricing", handler.ListPricing)
	group.GET("/vouchers", handler.ListVouchers)
	group.GET("/:id/active", handler.GetActiveSubscription)
	group.GET("/:id/history", handler.GetSubscriptionHistory)
	group.POST("/upgrade", handler.UpgradeSubscription)
	group.POST("/downgrade", handler.DowngradeSubscription)
	group.POST("/:id/cancel", handler.CancelSubscription)
	group.POST("/:id/reactivate", handler.ReactivateSubscription)
	group.GET("/modules/:id/items", handler.GetSchoolModules)
}

func SetupSuperAdminSubscriptionRoutes(group *gin.RouterGroup, handler *handlers.SubscriptionHandler) {
	// SuperAdmin inherits all Admin routes
	SetupAdminSubscriptionRoutes(group, handler)

	// Add SuperAdmin only management routes
	group.PUT("/pricing", handler.UpdatePricing)
	group.POST("/vouchers", handler.CreateVoucher)
	group.POST("/:id/immediate-cancel", handler.ImmediateCancelSubscription)
	group.GET("/modules", handler.ListModules)
}
