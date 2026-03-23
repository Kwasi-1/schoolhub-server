package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
)

func SetupCalendarRoutes(router *gin.RouterGroup, handler *handlers.CalendarHandler) {
	router.GET("/events", handler.GetEvents)
	router.POST("/events", handler.CreateManualEvent)
}
