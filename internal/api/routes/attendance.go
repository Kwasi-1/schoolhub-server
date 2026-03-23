package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
)

func SetupAttendanceRoutes(group *gin.RouterGroup, handler *handlers.AttendanceHandler) {
	group.POST("/sessions", handler.CreateSession)
	group.GET("/sessions/:id", handler.GetSessionRecords)
	group.POST("/mark", handler.MarkAttendance)
	group.PUT("/finalize/:id", handler.FinalizeSession)
	group.GET("/student/:studentId", handler.GetStudentHistory)
	group.GET("/stats", handler.GetStats)
	group.GET("/stats/detailed", handler.GetDetailedStats)
	group.GET("/settings", handler.GetSettings)
}
