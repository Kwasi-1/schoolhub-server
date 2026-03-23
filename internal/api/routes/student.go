package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
)

func SetupStudentRoutes(router *gin.RouterGroup, handler *handlers.StudentHandler) {
	// Profile
	router.GET("/profile", handler.GetProfile)

	// Dashboard
	router.GET("/dashboard", handler.GetDashboardInfo)

	// Subjects
	subjects := router.Group("/subjects")
	{
		subjects.GET("", handler.GetClassSubjects)
		subjects.GET("/sidebar", handler.GetSubjectsForSidebar)
		subjects.GET("/:id", handler.GetSubject)
		subjects.GET("/:id/assignments", handler.GetSubjectAssignments)
		subjects.GET("/:id/quizzes", handler.GetSubjectQuizzes)
		subjects.GET("/:id/resources", handler.GetSubjectResources)
		subjects.GET("/:id/grades", handler.GetSubjectRecords)
	}

	// Assignments
	assignments := router.Group("/assignments")
	{
		assignments.GET("", handler.GetAllAssignments)
		assignments.GET("/:id", handler.GetAssignment)
	}

	// Assignment Submissions
	router.POST("/assignment-submissions", handler.SubmitAssignment)

	// Quizzes
	quizzes := router.Group("/quizzes")
	{
		quizzes.GET("", handler.GetAllQuizzes)
		quizzes.GET("/:id", handler.GetQuiz)
	}

	// Quiz Submissions
	quizSubmissions := router.Group("/quiz-submissions")
	{
		quizSubmissions.POST("", handler.SubmitQuiz)
		quizSubmissions.GET("/:id", handler.GetQuizResults)
	}

	// Resources
	resources := router.Group("/resources")
	{
		resources.GET("", handler.GetAllResources)
		resources.GET("/:id", handler.GetResource)
	}

	// Grades
	router.GET("/grades", handler.GetAllRecords)
	router.GET("/grades/summary", handler.GetStudentGradesSummary)
}
