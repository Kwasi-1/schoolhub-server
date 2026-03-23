package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
)

func SetupAdminRoutes(router *gin.RouterGroup, handler *handlers.AdminHandler) {
	// Dashboard
	router.GET("/dashboard", handler.FetchDashboardInfo)
	router.GET("/school/modules", handler.FetchSchoolModules)

	// Users
	users := router.Group("/users")
	{
		users.GET("", handler.GetAllUsers)
		users.POST("", handler.CreateNewUser)
		users.POST("/bulk", handler.BulkCreateNewUser)
		users.GET("/:id", handler.FetchUserData)
		users.PUT("/:id", handler.UpdateUserCredentials)
		users.DELETE("/:id", handler.DeleteUser)
	}

	// Classes (rigid class definitions)
	classes := router.Group("/classes")
	{
		classes.GET("", handler.GetJustClasses)
		classes.POST("", handler.CreateNewClass)
		classes.DELETE("/:id", handler.DeleteClass)
	}

	// Class Instances (class + term binding)
	classInstances := router.Group("/class-instances")
	{
		classInstances.GET("", handler.GetAllClasses)
		classInstances.POST("", handler.OpenClassInstance)
		classInstances.GET("/:id", handler.GetClassInfo)
		classInstances.DELETE("/:id", handler.DeleteClassInstance)
		classInstances.GET("/:id/students", handler.GetClassStudents)
		classInstances.POST("/:id/students", handler.AssignStudentsToClass)
		classInstances.DELETE("/:id/students", handler.RemoveStudentsFromClass)
		classInstances.GET("/:id/teachers", handler.GetClassTeachers)
		classInstances.POST("/:id/instructor", handler.AssignInstructorToClass)
		classInstances.GET("/:id/subjects", handler.GetClassSubjects)
		classInstances.POST("/:id/subjects", handler.AddSubjectToClass)
	}

	// Class Subjects (for teacher assignment)
	classSubjects := router.Group("/class-subjects")
	{
		classSubjects.POST("/:id/teacher", handler.AssignTeacherToClassSubject)
	}

	// Teachers
	teachers := router.Group("/teachers")
	{
		teachers.GET("", handler.GetAllTeachers)
		teachers.GET("/:id", handler.GetTeacherInfo)
	}

	// Students
	students := router.Group("/students")
	{
		students.GET("/:id", handler.GetStudentInfo)
	}

	// Subjects
	subjects := router.Group("/subjects")
	{
		subjects.GET("", handler.GetJustSubjects)
		subjects.PUT("/:id", handler.UpdateSubject)
		subjects.DELETE("/:id", handler.DeleteSubject)
	}

	// Academic Years
	academicYears := router.Group("/academic-years")
	{
		academicYears.GET("", handler.GetAcademicYears)
		academicYears.POST("", handler.CreateAcademicYear)
		academicYears.DELETE("/:id", handler.DeleteAcademicYear)
	}

	// Terms
	terms := router.Group("/terms")
	{
		terms.GET("", handler.GetTerms)
		terms.POST("", handler.CreateTerm)
		terms.DELETE("/:id", handler.DeleteTerm)
	}

	// Guardians
	guardians := router.Group("/guardians")
	{
		guardians.GET("", handler.GetAllGuardians)
		guardians.POST("", handler.CreateGuardian)
	}

	// Guardian-Student Links
	router.POST("/guardian-students", handler.LinkGuardianToStudent)

	// Activities
	activities := router.Group("/activities")
	{
		activities.GET("", handler.GetAllActivities)
		activities.POST("", handler.CreateActivity)
		activities.DELETE("/:id", handler.DeleteActivity)
	}

	// Grades
	grades := router.Group("/grades")
	{
		grades.GET("", handler.GetAllGrades)
		grades.GET("/by-subject", handler.GetAllSubjectGrades)
	}

	// Promotions
	router.POST("/promotions", handler.AutomaticPromotion)

	// Reports
	reports := router.Group("/reports")
	{
		reports.GET("/overview", handler.GetSystemOverview)
		reports.GET("/students", handler.GetStudentsReport)
		reports.GET("/teachers", handler.GetTeachersReport)
		reports.GET("/engagement", handler.GetEngagementMetrics)
		reports.GET("/student/:studentId", handler.GetAdminStudentGradeSummary)
		reports.GET("/student/:studentId/subject/:subjectId", handler.GetAdminStudentSubjectGrades)
	}

	// Fee Adjustments
	adjustments := router.Group("/adjustments")
	{
		adjustments.GET("", handler.ListAdjustmentRequests)
		adjustments.PATCH("/:id/status", handler.UpdateAdjustmentStatus)
	}

	// Fee Structures
	feeStructures := router.Group("/fee-structures")
	{
		feeStructures.GET("", handler.ListFeeStructures)
		feeStructures.PATCH("/:id/status", handler.UpdateFeeStructureStatus)
	}

	// Attendance Settings
	attendance := router.Group("/attendance")
	{
		attendance.PUT("/settings", handler.UpdateAttendanceSettings)
	}
}
