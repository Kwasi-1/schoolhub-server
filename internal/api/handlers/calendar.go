package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/calendar"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type CalendarHandler struct {
	service *calendar.Service
}

func NewCalendarHandler(service *calendar.Service) *CalendarHandler {
	return &CalendarHandler{
		service: service,
	}
}

func (h *CalendarHandler) GetEvents(c *gin.Context) {
	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)
	userIDVal, _ := c.Get(middleware.UserIDKey)
	roleVal, _ := c.Get(middleware.UserRoleKey)

	// Parse date range
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	var startDate, endDate time.Time
	var err error

	if startDateStr != "" {
		startDate, err = time.Parse(time.RFC3339, startDateStr)
		if err != nil {
			util.BadRequestError(c, "Invalid start_date format", err)
			return
		}
	} else {
		// Default to start of current month
		now := time.Now()
		startDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	}

	if endDateStr != "" {
		endDate, err = time.Parse(time.RFC3339, endDateStr)
		if err != nil {
			util.BadRequestError(c, "Invalid end_date format", err)
			return
		}
	} else {
		// Default to end of current month
		now := time.Now()
		endDate = time.Date(now.Year(), now.Month()+1, 0, 23, 59, 59, 0, now.Location())
	}

	ctx := context.Background()
	events, err := h.service.GetEvents(ctx, calendar.GetEventsParams{
		SchoolID:  schoolIDVal.(uuid.UUID),
		UserID:    userIDVal.(uuid.UUID),
		Role:      roleVal.(string),
		StartDate: startDate,
		EndDate:   endDate,
	})
	if err != nil {
		util.InternalServerError(c, "Failed to fetch calendar events", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Calendar events fetched successfully", events)
}

func (h *CalendarHandler) CreateManualEvent(c *gin.Context) {
	var req calendar.CreateManualEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)
	userIDVal, _ := c.Get(middleware.UserIDKey)

	ctx := context.Background()
	event, err := h.service.CreateManualEvent(ctx, schoolIDVal.(uuid.UUID), userIDVal.(uuid.UUID), req)
	if err != nil {
		util.InternalServerError(c, "Failed to create calendar event", err)
		return
	}

	util.SuccessResponse(c, http.StatusCreated, "Calendar event created successfully", event)
}
