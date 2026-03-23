package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
)

func SetupGradingRoutes(group *gin.RouterGroup, handler *handlers.GradingHandler, authMiddleware *middleware.AuthMiddleware) {
	// Public/Shared grading routes
	{
		group.GET("/structures", handler.GetGradingStructure)
	}

	// Admin routes
	adminGroup := group.Group("")
	adminGroup.Use(authMiddleware.RequireRoles("admin", "super_admin"))
	{
		adminGroup.POST("/structures", handler.CreateGradingStructure)
		adminGroup.POST("/structures/bulk", handler.BatchCreateGradingStructure)
		adminGroup.PATCH("/structures/:id/lock", handler.LockGradingStructure)
		adminGroup.PATCH("/structures/:id/unlock", handler.UnlockGradingStructure)
	}

	// Teacher routes
	teacherGroup := group.Group("")
	teacherGroup.Use(authMiddleware.RequireRoles("teacher"))
	{
		teacherGroup.POST("/manual", handler.SubmitManualGrades)
		teacherGroup.GET("/manual/:id", handler.GetManualGradesByComponent)
	}

	// Common grade view
	group.GET("/students/:student_id", handler.GetStudentGradeDetail)
}
