package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/itsupport"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type ITSupportHandler struct {
	service *itsupport.Service
}

func NewITSupportHandler(service *itsupport.Service) *ITSupportHandler {
	return &ITSupportHandler{
		service: service,
	}
}

// ==================== User Management ====================

func (h *ITSupportHandler) ResetUserPassword(c *gin.Context) {
	var req itsupport.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	targetUserID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.BadRequestError(c, "Invalid target user ID", err)
		return
	}

	itSupportIDVal, _ := c.Get(middleware.UserIDKey)
	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.BadRequestError(c, "School context is required. Please select a school.", nil)
		return
	}

	ctx := context.Background()
	err = h.service.ResetUserPassword(ctx, itSupportIDVal.(uuid.UUID), targetUserID, schoolIDVal.(uuid.UUID), req)
	if err != nil {
		util.InternalServerError(c, "Failed to reset password", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Password reset successfully", nil)
}

func (h *ITSupportHandler) LockUser(c *gin.Context) {
	var req itsupport.UpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	targetUserID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.BadRequestError(c, "Invalid target user ID", err)
		return
	}

	itSupportIDVal, _ := c.Get(middleware.UserIDKey)
	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.BadRequestError(c, "School context is required. Please select a school.", nil)
		return
	}

	ctx := context.Background()
	err = h.service.LockUser(ctx, itSupportIDVal.(uuid.UUID), targetUserID, schoolIDVal.(uuid.UUID), req)
	if err != nil {
		util.InternalServerError(c, "Failed to lock account", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Account locked successfully", nil)
}

func (h *ITSupportHandler) UnlockUser(c *gin.Context) {
	var req itsupport.UpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	targetUserID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.BadRequestError(c, "Invalid target user ID", err)
		return
	}

	itSupportIDVal, _ := c.Get(middleware.UserIDKey)
	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.BadRequestError(c, "School context is required. Please select a school.", nil)
		return
	}

	ctx := context.Background()
	err = h.service.UnlockUser(ctx, itSupportIDVal.(uuid.UUID), targetUserID, schoolIDVal.(uuid.UUID), req)
	if err != nil {
		util.InternalServerError(c, "Failed to unlock account", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Account unlocked successfully", nil)
}

func (h *ITSupportHandler) DeactivateUser(c *gin.Context) {
	var req itsupport.UpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	targetUserID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.BadRequestError(c, "Invalid target user ID", err)
		return
	}

	itSupportIDVal, _ := c.Get(middleware.UserIDKey)
	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.BadRequestError(c, "School context is required. Please select a school.", nil)
		return
	}

	ctx := context.Background()
	err = h.service.DeactivateUser(ctx, itSupportIDVal.(uuid.UUID), targetUserID, schoolIDVal.(uuid.UUID), req)
	if err != nil {
		util.InternalServerError(c, "Failed to deactivate account", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Account deactivated successfully", nil)
}

// ==================== System Support ====================

func (h *ITSupportHandler) GetSystemStatus(c *gin.Context) {
	ctx := context.Background()
	status, err := h.service.GetSystemStatus(ctx)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch system status", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "System status fetched", status)
}

func (h *ITSupportHandler) ListSupportLogs(c *gin.Context) {
	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.BadRequestError(c, "School context is required. Please select a school.", nil)
		return
	}

	ctx := context.Background()
	logs, err := h.service.ListSupportLogs(ctx, schoolIDVal.(uuid.UUID))
	if err != nil {
		util.InternalServerError(c, "Failed to fetch support logs", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Support logs fetched", logs)
}

// ==================== Data Operations ====================

func (h *ITSupportHandler) CreateDataOperationRequest(c *gin.Context) {
	var req itsupport.DataOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	requesterIDVal, _ := c.Get(middleware.UserIDKey)
	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.BadRequestError(c, "School context is required. Please select a school.", nil)
		return
	}

	ctx := context.Background()
	request, err := h.service.CreateDataOperationRequest(ctx, requesterIDVal.(uuid.UUID), schoolIDVal.(uuid.UUID), req)
	if err != nil {
		util.InternalServerError(c, "Failed to create data operation request", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Data operation request created", request)
}

func (h *ITSupportHandler) ListDataOperationRequests(c *gin.Context) {
	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.BadRequestError(c, "School context is required. Please select a school.", nil)
		return
	}

	ctx := context.Background()
	requests, err := h.service.ListDataOperationRequests(ctx, schoolIDVal.(uuid.UUID))
	if err != nil {
		util.InternalServerError(c, "Failed to fetch data operation requests", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Data operation requests fetched", requests)
}

func (h *ITSupportHandler) GetAllUsers(c *gin.Context) {
	itSupportIDVal, _ := c.Get(middleware.UserIDKey)
	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.BadRequestError(c, "School context is required. Please select a school.", nil)
		return
	}

	ctx := context.Background()
	users, err := h.service.GetAllUsers(ctx, itSupportIDVal.(uuid.UUID), schoolIDVal.(uuid.UUID))
	if err != nil {
		util.InternalServerError(c, "Failed to fetch users", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Users fetched", users)
}
