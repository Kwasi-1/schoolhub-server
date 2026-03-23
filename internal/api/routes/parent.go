package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
)

func SetupParentRoutes(rg *gin.RouterGroup, handler *handlers.ParentHandler) {
	rg.GET("/dashboard", handler.GetDashboard)
	rg.GET("/children", handler.GetChildren)
	rg.GET("/children/:studentId/overview", handler.GetChildOverview)
	rg.GET("/children/:studentId/subjects/:subjectId/grades", handler.GetChildSubjectGrades)
	rg.GET("/children/:studentId/fees", handler.GetChildFees)
}
