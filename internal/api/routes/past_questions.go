package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
)

func SetupPastQuestionRoutes(
	router *gin.RouterGroup,
	handler *handlers.PastQuestionsHandler,
	authMiddleware *middleware.AuthMiddleware,
) {
	// Super Admin Management (Global Bank)
	// Note: These routes should likely be mounted under /api/v1/superadmin/past-questions
	superAdmin := router.Group("/superadmin/past-questions")
	superAdmin.Use(authMiddleware.AuthUser())
	superAdmin.Use(authMiddleware.RequireRoles("super_admin"))
	{
		// Exam Types
		superAdmin.POST("/exam-types", handler.CreateExamType)
		superAdmin.GET("/exam-types", handler.GetExamTypes)
		superAdmin.PUT("/exam-types/:id", handler.UpdateExamType)
		superAdmin.DELETE("/exam-types/:id", handler.DeleteExamType)

		// Subjects
		superAdmin.POST("/subjects", handler.CreateSubject)
		superAdmin.GET("/subjects", handler.GetSubjects)
		superAdmin.PUT("/subjects/:id", handler.UpdateSubject)
		superAdmin.DELETE("/subjects/:id", handler.DeleteSubject)

		// Years
		superAdmin.POST("/years", handler.CreateYear)
		superAdmin.GET("/years", handler.GetYears)
		superAdmin.PUT("/years/:id", handler.UpdateYear)
		superAdmin.DELETE("/years/:id", handler.DeleteYear)

		// Topics
		superAdmin.POST("/topics", handler.CreateTopic)
		superAdmin.GET("/topics", handler.GetTopics)
		superAdmin.PUT("/topics/:id", handler.UpdateTopic)
		superAdmin.DELETE("/topics/:id", handler.DeleteTopic)

		// Questions
		superAdmin.POST("/questions", handler.CreateQuestion)
		superAdmin.GET("/questions", handler.GetQuestions)
		superAdmin.PUT("/questions/:id", handler.UpdateQuestion)
		superAdmin.DELETE("/questions/:id", handler.DeleteQuestion)
	}

	// Teacher Access (Module Subscribed)
	teacher := router.Group("/teacher/past-questions")
	teacher.Use(authMiddleware.AuthUser())
	teacher.Use(authMiddleware.RequireRoles("teacher"))
	teacher.Use(authMiddleware.SubscriptionMiddleware("past_questions"))
	{
		// Read-only access to bank
		teacher.GET("/exam-types", handler.GetExamTypes)
		teacher.GET("/subjects", handler.GetSubjects)
		teacher.GET("/years", handler.GetYears)
		teacher.GET("/topics", handler.GetTopics)
		teacher.GET("/questions", handler.GetQuestions)
	}

	// Student Access (Module Subscribed)
	student := router.Group("/student/past-questions")
	student.Use(authMiddleware.AuthUser())
	student.Use(authMiddleware.RequireRoles("student"))
	student.Use(authMiddleware.SubscriptionMiddleware("past_questions"))
	{
		student.GET("/exam-types", handler.GetExamTypes)
		student.GET("/subjects", handler.GetSubjects)
		student.GET("/years", handler.GetYears)
		student.GET("/topics", handler.GetTopics)
		// Students fetch questions via Practice Session creation usually,
		// but simple browse might be allowed?
		student.GET("/questions", handler.GetQuestions)
		student.POST("/practice", handler.StartPracticeSession)
		student.POST("/practice/:session_id/submit", handler.SubmitPracticeAnswers)
		student.GET("/practice/history", handler.GetPracticeHistory)
		student.GET("/practice/:session_id", handler.GetPracticeSession)
	}

	// School Admin Access (Module Subscribed)
	admin := router.Group("/admin/past-questions")
	admin.Use(authMiddleware.AuthUser())
	admin.Use(authMiddleware.RequireRoles("admin", "super_admin"))
	admin.Use(authMiddleware.SubscriptionMiddleware("past_questions"))
	{
		admin.GET("/settings", handler.GetSchoolSettings)
		admin.PUT("/settings", handler.UpsertSchoolSetting)

		// Browse access (same as teacher/student)
		admin.GET("/exam-types", handler.GetExamTypes)
		admin.GET("/subjects", handler.GetSubjects)
		admin.GET("/years", handler.GetYears)
		admin.GET("/topics", handler.GetTopics)
		admin.GET("/questions", handler.GetQuestions)
		admin.GET("/default-exam-type", handler.GetDefaultExamType)
	}

	// Parent Access
	parent := router.Group("/parent/past-questions")
	parent.Use(authMiddleware.AuthUser())
	parent.Use(authMiddleware.RequireRoles("parent"))
	{
		parent.GET("/students/:student_id/history", handler.GetStudentPracticeHistory)
	}
}
