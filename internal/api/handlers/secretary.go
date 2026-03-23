package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/secretary"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type SecretaryHandler struct {
	service *secretary.Service
}

func NewSecretaryHandler(service *secretary.Service) *SecretaryHandler {
	return &SecretaryHandler{
		service: service,
	}
}

func (h *SecretaryHandler) GetDashboardInfo(c *gin.Context) {
	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.UnauthorizedError(c, "Unauthorized")
		return
	}
	schoolID := schoolIDVal.(uuid.UUID)

	dashboard, err := h.service.GetDashboardInfo(c, schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to retrieve dashboard info", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Dashboard info retrieved successfully", dashboard)
}

func (h *SecretaryHandler) CreateStudent(c *gin.Context) {
	var req secretary.CreateStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.UnauthorizedError(c, "Unauthorized")
		return
	}
	schoolID := schoolIDVal.(uuid.UUID)

	student, err := h.service.CreateStudent(c, req, schoolID)
	if err != nil {
		if err == secretary.ErrUserExists {
			util.ConflictError(c, "User already exists", err)
			return
		}
		util.InternalServerError(c, "Failed to create student", err)
		return
	}

	util.SuccessResponse(c, http.StatusCreated, "Student created successfully", student)
}

func (h *SecretaryHandler) CreateParent(c *gin.Context) {
	var req secretary.CreateParentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.UnauthorizedError(c, "Unauthorized")
		return
	}
	schoolID := schoolIDVal.(uuid.UUID)

	parent, err := h.service.CreateParent(c, req, schoolID)
	if err != nil {
		if err == secretary.ErrUserExists {
			util.ConflictError(c, "User already exists", err)
			return
		}
		util.InternalServerError(c, "Failed to create parent", err)
		return
	}

	util.SuccessResponse(c, http.StatusCreated, "Parent created successfully", parent)
}

func (h *SecretaryHandler) LinkParent(c *gin.Context) {
	var req secretary.LinkParentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	if err := h.service.LinkParentToStudent(c, req); err != nil {
		if err == secretary.ErrGuardianNotFound || err == secretary.ErrStudentNotFound {
			util.NotFoundError(c, err.Error())
			return
		}
		util.InternalServerError(c, "Failed to link parent to student", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Parent linked to student successfully", nil)
}

func (h *SecretaryHandler) ListStudents(c *gin.Context) {
	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.UnauthorizedError(c, "Unauthorized")
		return
	}
	schoolID := schoolIDVal.(uuid.UUID)

	students, err := h.service.ListStudents(c, schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to list students", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Students retrieved successfully", students)
}

func (h *SecretaryHandler) ListParents(c *gin.Context) {
	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.UnauthorizedError(c, "Unauthorized")
		return
	}
	schoolID := schoolIDVal.(uuid.UUID)

	parents, err := h.service.ListParents(c, schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to list parents", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Parents retrieved successfully", parents)
}

func (h *SecretaryHandler) ListClasses(c *gin.Context) {
	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.UnauthorizedError(c, "Unauthorized")
		return
	}
	schoolID := schoolIDVal.(uuid.UUID)

	classes, err := h.service.ListClasses(c, schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to list classes", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Classes retrieved successfully", classes)
}
