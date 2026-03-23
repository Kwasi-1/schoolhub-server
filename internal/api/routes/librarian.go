package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
)

func SetupLibrarianRoutes(router *gin.RouterGroup, handler *handlers.LibrarianHandler) {
	// Categories
	categories := router.Group("/categories")
	{
		categories.POST("", handler.CreateCategory)
		categories.GET("", handler.ListCategories)
		categories.PUT("/:id", handler.UpdateCategory)
		categories.DELETE("/:id", handler.DeleteCategory)
	}

	// Users
	router.GET("/users/search", handler.SearchUsers)

	// Resources
	resources := router.Group("/resources")
	{
		resources.POST("", handler.CreateResource)
		resources.GET("", handler.ListResources)
		resources.GET("/:id", handler.GetResource)
		resources.PUT("/:id", handler.UpdateResource)
		resources.DELETE("/:id", handler.DeleteResource)
	}

	// Borrowing
	router.POST("/borrow", handler.BorrowResource)
	router.POST("/return/:id", handler.ReturnResource)
	router.GET("/borrowings", handler.ListBorrowings)
	router.GET("/overdue", handler.GetOverdueResources)

	// Reports \u0026 Logs
	router.GET("/reports/inventory", handler.GetInventoryReport)
	router.GET("/logs", handler.ListAuditLogs)
}
