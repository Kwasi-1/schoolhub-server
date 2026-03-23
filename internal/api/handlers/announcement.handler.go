package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/announcement"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type AnnouncementHandler struct {
	service *announcement.Service
}

func NewAnnouncementHandler(service *announcement.Service) *AnnouncementHandler {
	return &AnnouncementHandler{
		service: service,
	}
}

func (h *AnnouncementHandler) CreateAnnouncement(c *gin.Context) {
	var req announcement.CreateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)

	res, err := h.service.CreateAnnouncement(c, userID, req)
	if err != nil {
		util.InternalServerError(c, "Failed to create announcement", err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (h *AnnouncementHandler) ListAnnouncements(c *gin.Context) {
	roleVal, _ := c.Get(middleware.UserRoleKey)
	role := interfaceToString(roleVal)

	// Get UserID for read status check
	// This might fail if the middleware doesn't set it (e.g. public route?), but we assume auth middleware
	userIDVal, exists := c.Get(middleware.UserIDKey)
	var userID uuid.UUID
	if exists {
		userID = userIDVal.(uuid.UUID)
	}

	var limit int32 = 20
	var offset int32 = 0

	if role == "admin" || role == "super_admin" {
		res, err := h.service.ListAnnouncements(c, limit, offset)
		if err != nil {
			util.InternalServerError(c, "Failed to list announcements", err)
			return
		}
		c.JSON(http.StatusOK, res)
	} else {
		// TODO: Fetch user's classes based on role/ID
		classIDs := []string{}
		// If student, get student's class
		if role == "student" {
			if classID, exists := c.Get(middleware.ClassInstanceIDKey); exists {
				if id, ok := classID.(uuid.UUID); ok {
					classIDs = append(classIDs, id.String())
				}
			}
		}
		// Logic for teacher/guardian would go here

		res, err := h.service.ListAnnouncementsForUser(c, userID, role, classIDs, limit, offset)
		if err != nil {
			util.InternalServerError(c, "Failed to list announcements", err)
			return
		}
		c.JSON(http.StatusOK, res)
	}
}

func (h *AnnouncementHandler) UpdateAnnouncement(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		util.BadRequestError(c, "Invalid announcement ID", err)
		return
	}

	var req announcement.UpdateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	res, err := h.service.UpdateAnnouncement(c, id, req)
	if err != nil {
		util.InternalServerError(c, "Failed to update announcement", err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AnnouncementHandler) GetAnnouncement(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		util.BadRequestError(c, "Invalid announcement ID", err)
		return
	}

	res, err := h.service.GetAnnouncement(c, id)
	if err != nil {
		util.InternalServerError(c, "Failed to get announcement", err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AnnouncementHandler) DeleteAnnouncement(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		util.BadRequestError(c, "Invalid announcement ID", err)
		return
	}

	err = h.service.DeleteAnnouncement(c, id)
	if err != nil {
		util.InternalServerError(c, "Failed to delete announcement", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "announcement deleted"})
}

func (h *AnnouncementHandler) TrackView(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		util.BadRequestError(c, "Invalid announcement ID", err)
		return
	}

	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)

	err = h.service.TrackView(c, id, userID)
	if err != nil {
		util.InternalServerError(c, "Failed to track view", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "captured"})
}

// Helper to convert interface to string safely
func interfaceToString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch s := v.(type) {
	case string:
		return s
	case []byte:
		return string(s)
	default:
		return fmt.Sprintf("%v", s)
	}
}
