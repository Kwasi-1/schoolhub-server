package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/parent"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type ParentHandler struct {
	service *parent.Service
}

func NewParentHandler(service *parent.Service) *ParentHandler {
	return &ParentHandler{
		service: service,
	}
}

func (h *ParentHandler) GetDashboard(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		util.UnauthorizedError(c, "Unauthorized")
		return
	}

	dashboard, err := h.service.GetParentDashboard(c, userID.(uuid.UUID))
	if err != nil {
		util.InternalServerError(c, "Failed to get dashboard", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Dashboard data", dashboard)
}

func (h *ParentHandler) GetChildren(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		util.UnauthorizedError(c, "Unauthorized")
		return
	}

	children, err := h.service.GetChildren(c, userID.(uuid.UUID))
	if err != nil {
		util.InternalServerError(c, "Failed to get children", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Children list", children)
}

func (h *ParentHandler) GetChildOverview(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		util.UnauthorizedError(c, "Unauthorized")
		return
	}

	studentIDStr := c.Param("studentId")
	studentID, err := uuid.Parse(studentIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid student ID", err)
		return
	}

	overview, err := h.service.GetChildOverview(c, userID.(uuid.UUID), studentID)
	if err != nil {
		util.InternalServerError(c, "Failed to get child overview", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Child overview", overview)
}

func (h *ParentHandler) GetChildSubjectGrades(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		util.UnauthorizedError(c, "Unauthorized")
		return
	}

	childIDStr := c.Param("studentId")
	childID, err := uuid.Parse(childIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid child ID", err)
		return
	}

	subjectIDStr := c.Param("subjectId")
	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid subject ID", err)
		return
	}

	status := c.Query("status")
	search := c.Query("search")

	filters := parent.RecordFilters{
		Status:    status,
		SubjectID: subjectID,
		Search:    search,
	}

	records, err := h.service.GetChildRecords(c, userID.(uuid.UUID), childID, filters)
	if err != nil {
		util.InternalServerError(c, "Failed to get child records", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Child grades", records)
}

func (h *ParentHandler) GetChildFees(c *gin.Context) {
	ctx := c.Request.Context()
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		util.UnauthorizedError(c, "Unauthorized")
		return
	}

	studentIDStr := c.Param("studentId")
	studentID, err := uuid.Parse(studentIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid student ID", err)
		return
	}

	fees, err := h.service.GetChildFees(ctx, userID.(uuid.UUID), studentID)
	if err != nil {
		util.InternalServerError(c, "Failed to get child fees", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Child fees and payments", fees)
}
