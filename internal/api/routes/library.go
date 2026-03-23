package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
)

// SetupSharedLibraryRoutes sets up read-only library routes accessible by all roles.
// These routes share the same LibrarianHandler methods but are mounted under /library
// with broader role access. Write operations remain restricted to the librarian portal.
func SetupSharedLibraryRoutes(router *gin.RouterGroup, handler *handlers.LibrarianHandler) {
	// Resources (read-only)
	resources := router.Group("/resources")
	{
		resources.GET("", handler.ListResources)
		resources.GET("/:id", handler.GetResource)
	}

	// Categories (read-only)
	router.GET("/categories", handler.ListCategories)

	// Borrowings (read-only - filtered by user_id query param for personal views)
	router.GET("/borrowings", handler.ListBorrowings)

	// Overdue (read-only)
	router.GET("/overdue", handler.GetOverdueResources)

	// Reports (read-only)
	router.GET("/reports/inventory", handler.GetInventoryReport)
}
