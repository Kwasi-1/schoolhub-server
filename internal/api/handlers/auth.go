package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/auth"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type AuthHandler struct {
	service *auth.Service
}

func NewAuthHandler(service *auth.Service) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req auth.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	response, err := h.service.Login(ctx, req)
	if err != nil {
		switch err {
		case auth.ErrInvalidCredentials:
			util.UnauthorizedError(c, "Invalid credentials")
		case auth.ErrInvalidCustomID:
			util.BadRequestError(c, err.Error(), nil)
		default:
			util.InternalServerError(c, "Login failed", err)
		}
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Login Successful", response)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	util.SuccessResponse(c, http.StatusOK, "Logout Successful", nil)
}

func (h *AuthHandler) UpdatePassword(c *gin.Context) {
	var req auth.UpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		util.UnauthorizedError(c, "Unauthorized")
		return
	}

	ctx := context.Background()
	err := h.service.UpdatePassword(ctx, userID.(uuid.UUID), req)
	if err != nil {
		switch err {
		case auth.ErrUserNotFound:
			util.NotFoundError(c, "User not found")
		case auth.ErrIncorrectPassword:
			util.BadRequestError(c, "Current password is incorrect", nil)
		default:
			util.InternalServerError(c, "Failed to update password", err)
		}
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Password updated successfully", nil)
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req auth.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	err := h.service.ForgotPassword(ctx, req)
	if err != nil {
		util.InternalServerError(c, "Failed to process request", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "If an account exists with that email, a password reset link has been sent.", nil)
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req auth.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	err := h.service.ResetPassword(ctx, req)
	if err != nil {
		util.InternalServerError(c, "Failed to reset password", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Password reset successfully", nil)
}
