package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
)

func SetupITSupportRoutes(router *gin.RouterGroup, handler *handlers.ITSupportHandler) {
	// User Accounts
	users := router.Group("/users")
	{
		users.GET("", handler.GetAllUsers)
		users.PUT("/:id/reset-password", handler.ResetUserPassword)
		users.PUT("/:id/lock", handler.LockUser)
		users.PUT("/:id/unlock", handler.UnlockUser)
		users.PUT("/:id/deactivate", handler.DeactivateUser)
	}

	// System Support
	router.GET("/system/status", handler.GetSystemStatus)
	router.GET("/logs", handler.ListSupportLogs)

	// Data Operations
	data := router.Group("/data")
	{
		data.POST("/request", handler.CreateDataOperationRequest)
		data.GET("/requests", handler.ListDataOperationRequests)
	}
}
