package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
)

func SetupAnnouncementRoutes(router *gin.RouterGroup, handler *handlers.AnnouncementHandler) {
	announcements := router.Group("/announcements")
	{
		announcements.GET("", handler.ListAnnouncements)
		announcements.GET("/:id", handler.GetAnnouncement)
		announcements.POST("/:id/view", handler.TrackView)
	}
}

func SetupAdminAnnouncementRoutes(router *gin.RouterGroup, handler *handlers.AnnouncementHandler) {
	announcements := router.Group("/announcements")
	{
		announcements.POST("", handler.CreateAnnouncement)
		announcements.DELETE("/:id", handler.DeleteAnnouncement)
		announcements.PUT("/:id", handler.UpdateAnnouncement)
	}
}
