package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
)

func SetupSecretaryRoutes(group *gin.RouterGroup, h *handlers.SecretaryHandler) {
	// Dashboard
	group.GET("/dashboard", h.GetDashboardInfo)
	group.GET("/students", h.ListStudents)
	group.POST("/students", h.CreateStudent)
	group.GET("/parents", h.ListParents)
	group.POST("/parents", h.CreateParent)
	group.POST("/parents/link", h.LinkParent)
	group.GET("/classes", h.ListClasses)
}
