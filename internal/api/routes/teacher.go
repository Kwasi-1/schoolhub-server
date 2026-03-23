package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
)

func SetupTeacherRoutes(router *gin.RouterGroup, handler *handlers.TeacherHandler) {
	// Dashboard
	router.GET("/dashboard", handler.GetDashboardInfo)
	router.GET("/classes-subjects", handler.GetClassesAndSubjects)
	router.GET("/students", handler.GetStudents)

	// Classes
	classes := router.Group("/classes")
	{
		classes.GET("/dashboard", handler.GetMyClassesDashboardInfo)
		classes.GET("/instructed", handler.GetMyInstructedClasses)
		classes.GET("/:id", handler.GetClassInfo)
		classes.GET("/:id/students", handler.GetClassStudents)
		classes.GET("/:id/resources", handler.GetClassResources)
		classes.GET("/:id/subjects/:subjectId/assignments", handler.GetClassAssignments)
		classes.GET("/:id/subjects/:subjectId/quizzes", handler.GetClassQuizzes)
	}

	// Subjects
	subjects := router.Group("/subjects")
	{
		subjects.GET("/:id", handler.GetSubjectInfo)
	}

	// Assignments
	assignments := router.Group("/assignments")
	{
		assignments.GET("", handler.GetAllAssignments)
		assignments.POST("", handler.CreateAssignment)
		assignments.GET("/:id", handler.GetAssignment)
		assignments.PUT("/:id", handler.UpdateAssignment)
		assignments.DELETE("/:id", handler.DeleteAssignment)
		assignments.GET("/:id/submissions", handler.GetStudentsForAssignmentGrading)
	}

	// Assignment Submissions (for grading)
	assignmentSubmissions := router.Group("/assignment-submissions")
	{
		assignmentSubmissions.POST("/:id/grade", handler.GradeStudent)
	}

	// Quizzes
	quizzes := router.Group("/quizzes")
	{
		quizzes.GET("", handler.GetAllQuizzes)
		quizzes.POST("", handler.CreateQuiz)
		quizzes.GET("/:id", handler.GetQuiz)
		quizzes.PUT("/:id", handler.UpdateQuiz)
		quizzes.DELETE("/:id", handler.DeleteQuiz)
		quizzes.GET("/:id/submissions", handler.GetStudentsForQuizGrading)
	}

	// Resources
	resources := router.Group("/resources")
	{
		resources.POST("", handler.AddResource)
		resources.GET("/:id", handler.GetResource)
		resources.PUT("/:id", handler.UpdateResource)
		resources.DELETE("/:id", handler.DeleteResource)
	}

	// Reports
	reports := router.Group("/reports")
	{
		reports.GET("/class/:classId", handler.GetClassReportsOverview)
		reports.GET("/student/:studentId", handler.GetStudentFullReport)
	}
}
