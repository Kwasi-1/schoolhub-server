package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
)

func SetupSchoolRoutes(router *gin.RouterGroup, handler *handlers.SchoolsHandler) {
	router.POST("", handler.CreateSchool)
	router.GET("", handler.ListSchools)
	router.GET("/:id", handler.GetSchool)
	router.PUT("/:id", handler.UpdateSchool)
	router.POST("/:id/modules", handler.UpdateSchoolModule)
	router.POST("/:id/features", handler.UpdateSchoolFeature)
}
