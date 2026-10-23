package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/subscription"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type SubscriptionHandler struct {
	service *subscription.Service
}

func NewSubscriptionHandler(service *subscription.Service) *SubscriptionHandler {
	return &SubscriptionHandler{
		service: service,
	}
}

func (h *SubscriptionHandler) CreateSubscription(c *gin.Context) {
	var req subscription.CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	// Extract SchoolID from context if not in body
	if req.SchoolID == uuid.Nil {
		schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
		if exists {
			req.SchoolID = schoolIDVal.(uuid.UUID)
		}
	}

	if req.SchoolID == uuid.Nil {
		util.BadRequestError(c, "School ID is required", nil)
		return
	}

	res, err := h.service.CreateSubscription(context.Background(), req)
	if err != nil {
		util.InternalServerError(c, "Failed to create subscription", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subscription Created", res)
}

func (h *SubscriptionHandler) GetActiveSubscription(c *gin.Context) {
	schoolIDStr := c.Param("id")
	schoolID, err := uuid.Parse(schoolIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid school ID", err)
		return
	}

	res, err := h.service.GetActiveSubscription(context.Background(), schoolID)
	if err != nil {
		util.InternalServerError(c, "No active subscription found", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Active Subscription Fetched", res)
}

func (h *SubscriptionHandler) ListPricing(c *gin.Context) {
	res, err := h.service.ListPricing(context.Background())
	if err != nil {
		util.InternalServerError(c, "Failed to fetch pricing list", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Pricing List Fetched", res)
}

func (h *SubscriptionHandler) ListVouchers(c *gin.Context) {
	res, err := h.service.ListVouchers(context.Background())
	if err != nil {
		util.InternalServerError(c, "Failed to fetch vouchers", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Vouchers Fetched", res)
}

func (h *SubscriptionHandler) UpdatePricing(c *gin.Context) {
	var req subscription.UpdatePricingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	res, err := h.service.UpdateModulePricing(context.Background(), req)
	if err != nil {
		util.InternalServerError(c, "Failed to update pricing", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Pricing Updated", res)
}

func (h *SubscriptionHandler) CreateVoucher(c *gin.Context) {
	var req subscription.CreateVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	res, err := h.service.CreateVoucher(context.Background(), req)
	if err != nil {
		util.InternalServerError(c, "Failed to create voucher", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Voucher Created", res)
}
func (h *SubscriptionHandler) UpgradeSubscription(c *gin.Context) {
	var req subscription.UpgradeSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	// Extract SchoolID from context if not in body
	if req.SchoolID == uuid.Nil {
		schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
		if exists {
			req.SchoolID = schoolIDVal.(uuid.UUID)
		}
	}

	if req.SchoolID == uuid.Nil {
		util.BadRequestError(c, "School ID is required", nil)
		return
	}

	res, err := h.service.UpgradeSubscription(context.Background(), req)
	if err != nil {
		util.InternalServerError(c, "Failed to upgrade subscription", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subscription Upgraded", res)
}

func (h *SubscriptionHandler) DowngradeSubscription(c *gin.Context) {
	var req subscription.DowngradeSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	// Extract SchoolID from context if not in body
	if req.SchoolID == uuid.Nil {
		schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
		if exists {
			req.SchoolID = schoolIDVal.(uuid.UUID)
		}
	}

	if req.SchoolID == uuid.Nil {
		util.BadRequestError(c, "School ID is required", nil)
		return
	}

	err := h.service.DowngradeSubscription(context.Background(), req)
	if err != nil {
		util.InternalServerError(c, "Failed to schedule downgrade", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subscription Downgrade Scheduled", nil)
}

func (h *SubscriptionHandler) CancelSubscription(c *gin.Context) {
	schoolIDStr := c.Param("id")
	schoolID, err := uuid.Parse(schoolIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid school ID", err)
		return
	}

	err = h.service.CancelSubscription(context.Background(), schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to cancel subscription", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subscription Cancellation Scheduled", nil)
}

func (h *SubscriptionHandler) ImmediateCancelSubscription(c *gin.Context) {
	schoolIDStr := c.Param("id")
	schoolID, err := uuid.Parse(schoolIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid school ID", err)
		return
	}

	err = h.service.ImmediateCancelSubscription(context.Background(), schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to perform immediate cancellation", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subscription Cancelled Immediately", nil)
}

func (h *SubscriptionHandler) GetSubscriptionHistory(c *gin.Context) {
	schoolIDStr := c.Param("id")
	schoolID, err := uuid.Parse(schoolIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid school ID", err)
		return
	}

	res, err := h.service.GetSubscriptionHistory(context.Background(), schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch subscription history", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subscription History Fetched", res)
}

func (h *SubscriptionHandler) ReactivateSubscription(c *gin.Context) {
	schoolIDStr := c.Param("id")
	schoolID, err := uuid.Parse(schoolIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid school ID", err)
		return
	}

	err = h.service.ReactivateSubscription(context.Background(), schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to reactivate subscription", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subscription Reactivated", nil)
}

func (h *SubscriptionHandler) ListModules(c *gin.Context) {
	res, err := h.service.ListModules(context.Background())
	if err != nil {
		util.InternalServerError(c, "Failed to fetch modules", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Modules Fetched", res)
}

func (h *SubscriptionHandler) GetSchoolModules(c *gin.Context) {
	schoolIDStr := c.Param("id")
	schoolID, err := uuid.Parse(schoolIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid school ID", err)
		return
	}

	res, err := h.service.GetSchoolModules(context.Background(), schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch school modules", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "School Modules Fetched", res)
}
