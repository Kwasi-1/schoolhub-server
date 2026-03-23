package handlers

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/service/school"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type SchoolsHandler struct {
	service *school.Service
}

func NewSchoolsHandler(service *school.Service) *SchoolsHandler {
	return &SchoolsHandler{
		service: service,
	}
}

func (h *SchoolsHandler) CreateSchool(c *gin.Context) {
	var req school.CreateSchoolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	createdSchool, err := h.service.CreateSchool(ctx, req)
	if err != nil {
		util.InternalServerError(c, "Failed to create school", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "School Created", createdSchool)
}

func (h *SchoolsHandler) ListSchools(c *gin.Context) {
	ctx := context.Background()
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)
	offset := (page - 1) * limit

	search := c.Query("search")
	var searchPtr *string
	if search != "" {
		searchPtr = &search
	}

	schools, err := h.service.ListSchools(ctx, int32(limit), int32(offset), searchPtr)
	if err != nil {
		util.InternalServerError(c, "Failed to list schools", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Schools Fetched", schools)
}

func (h *SchoolsHandler) GetSchool(c *gin.Context) {
	ctx := context.Background()
	schoolIDStr := c.Param("id")
	schoolID, err := uuid.Parse(schoolIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid school ID", err)
		return
	}

	schoolRes, err := h.service.GetSchool(ctx, schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to get school", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "School Details Fetched", schoolRes)
}

func (h *SchoolsHandler) UpdateSchool(c *gin.Context) {
	var req school.UpdateSchoolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	schoolIDStr := c.Param("id")
	schoolID, err := uuid.Parse(schoolIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid school ID", err)
		return
	}

	updatedSchool, err := h.service.UpdateSchool(ctx, schoolID, req)
	if err != nil {
		util.InternalServerError(c, "Failed to update school", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "School Updated", updatedSchool)
}

func (h *SchoolsHandler) UpdateSchoolModule(c *gin.Context) {
	var req school.UpdateModuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	schoolIDStr := c.Param("id")
	schoolID, err := uuid.Parse(schoolIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid school ID", err)
		return
	}

	module, err := h.service.UpdateModule(ctx, schoolID, req)
	if err != nil {
		util.InternalServerError(c, "Failed to update module", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Module Updated", module)
}

func (h *SchoolsHandler) UpdateSchoolFeature(c *gin.Context) {
	var req school.UpdateFeatureRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	schoolIDStr := c.Param("id")
	schoolID, err := uuid.Parse(schoolIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid school ID", err)
		return
	}

	feature, err := h.service.UpdateFeature(ctx, schoolID, req)
	if err != nil {
		util.InternalServerError(c, "Failed to update feature", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Feature Updated", feature)
}
