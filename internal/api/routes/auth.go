package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
)

func SetupAuthRoutes(router *gin.RouterGroup, handler *handlers.AuthHandler, authMiddleware *middleware.AuthMiddleware) {
	auth := router.Group("/auth")
	{
		auth.POST("/login", handler.Login)
		auth.POST("/logout", handler.Logout)
		auth.POST("/forgot-password", handler.ForgotPassword)
		auth.POST("/reset-password", handler.ResetPassword)
		auth.PUT("/password", authMiddleware.AuthUser(), handler.UpdatePassword)
	}
}
