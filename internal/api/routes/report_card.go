package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
)

func SetupReportCardRoutes(group *gin.RouterGroup, handler *handlers.ReportCardHandler, authMiddleware *middleware.AuthMiddleware) {
	// Admin routes
	adminGroup := group.Group("")
	adminGroup.Use(authMiddleware.RequireRoles("admin", "super_admin"))
	{
		adminGroup.POST("/generate", handler.GenerateReportCards)
		adminGroup.POST("/publish", handler.PublishReportCards)
		adminGroup.PATCH("/:id/remarks", handler.UpdateReportCardRemarks)
		adminGroup.GET("", handler.ListReportCards)
	}

	// Teacher/Admin routes for subject remarks
	teacherGroup := group.Group("")
	teacherGroup.Use(authMiddleware.RequireRoles("teacher", "admin", "super_admin"))
	{
		teacherGroup.PATCH("/subject-grades/:id/remarks", handler.UpdateSubjectRemarks)
	}

	// Dynamic group for viewing (Student/Parent/Teacher/Admin)
	group.GET("/students/:student_id", authMiddleware.RequireRoles("admin", "super_admin", "teacher", "student", "parent"), handler.GetStudentReportCard)
}
