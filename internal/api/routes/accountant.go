package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
)

func SetupAccountantRoutes(group *gin.RouterGroup, handler *handlers.AccountantHandler) {
	group.POST("/fees", handler.CreateFeeStructure)
	group.GET("/fees", handler.ListFeeStructures)
	group.POST("/fees/assign", handler.AssignFee)

	group.POST("/payments", handler.RecordPayment)
	group.GET("/payments", handler.ListPayments)

	group.POST("/adjustments", handler.CreateAdjustmentRequest)
	group.GET("/adjustments", handler.ListAdjustmentRequests)
	group.GET("/unpaid-students", handler.ListUnpaidStudents)
	group.GET("/financial-summary", handler.GetFinancialSummary)

	group.GET("/dashboard/stats", handler.GetDashboardStats)
	group.GET("/classes", handler.ListClasses)
	group.GET("/class-definitions", handler.ListClassDefinitions)
	group.GET("/academic-years", handler.ListAcademicYears)
	group.GET("/terms", handler.ListTerms)
	group.GET("/classes/:id/students", handler.GetClassStudents)
	group.GET("/students/:id/unpaid-balance", handler.GetStudentUnpaidBalance)
}
