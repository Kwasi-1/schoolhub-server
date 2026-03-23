package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/grading"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type GradingHandler struct {
	service *grading.Service
}

func NewGradingHandler(service *grading.Service) *GradingHandler {
	return &GradingHandler{
		service: service,
	}
}

func (h *GradingHandler) CreateGradingStructure(c *gin.Context) {
	var req grading.CreateGradingStructureRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid request payload",
			Error:   err.Error(),
		})
		return
	}

	res, err := h.service.CreateGradingStructure(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to create grading structure",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusCreated, "Grading structure created successfully", res)
}

func (h *GradingHandler) BatchCreateGradingStructure(c *gin.Context) {
	var req grading.BatchCreateGradingStructureRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid request payload",
			Error:   err.Error(),
		})
		return
	}

	err := h.service.BatchCreateGradingStructure(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to create grading structures",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusCreated, "Grading structures created successfully", nil)
}

func (h *GradingHandler) GetGradingStructure(c *gin.Context) {
	classIDStr := c.Query("class_instance_id")
	subjectIDStr := c.Query("subject_id")

	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{Success: false, Message: "Invalid class instance ID"})
		return
	}

	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{Success: false, Message: "Invalid subject ID"})
		return
	}

	res, err := h.service.GetGradingStructure(c.Request.Context(), classID, subjectID)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ErrorResponse{
			Success: false,
			Message: "Grading structure not found",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Success", res)
}

func (h *GradingHandler) LockGradingStructure(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{Success: false, Message: "Invalid ID"})
		return
	}

	if err := h.service.LockGradingStructure(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to lock grading structure",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Grading structure locked successfully", nil)
}

func (h *GradingHandler) UnlockGradingStructure(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{Success: false, Message: "Invalid ID"})
		return
	}

	if err := h.service.UnlockGradingStructure(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to unlock grading structure",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Grading structure unlocked successfully", nil)
}

func (h *GradingHandler) SubmitManualGrades(c *gin.Context) {
	var req grading.BatchManualGradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid request payload",
			Error:   err.Error(),
		})
		return
	}

	teacherIDVal, _ := c.Get(middleware.TeacherIDKey)
	teacherID := teacherIDVal.(uuid.UUID)

	if err := h.service.SubmitBatchManualGrades(c.Request.Context(), teacherID, req); err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to submit grades",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Grades submitted successfully", nil)
}

func (h *GradingHandler) GetStudentGradeDetail(c *gin.Context) {
	studentID, _ := uuid.Parse(c.Param("student_id"))
	subjectID, _ := uuid.Parse(c.Query("subject_id"))
	classID, _ := uuid.Parse(c.Query("class_instance_id"))

	res, err := h.service.GetStudentGradeDetail(c.Request.Context(), studentID, subjectID, classID)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ErrorResponse{
			Success: false,
			Message: "Grade details not found",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Success", res)
}

func (h *GradingHandler) GetManualGradesByComponent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{Success: false, Message: "Invalid ID"})
		return
	}

	res, err := h.service.GetManualGradesByComponent(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to fetch manual grades",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Success", res)
}
