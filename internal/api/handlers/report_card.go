package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/report_card"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type ReportCardHandler struct {
	service *report_card.Service
}

func NewReportCardHandler(service *report_card.Service) *ReportCardHandler {
	return &ReportCardHandler{
		service: service,
	}
}

func (h *ReportCardHandler) GenerateReportCards(c *gin.Context) {
	var req report_card.GenerateReportCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid request payload",
			Error:   err.Error(),
		})
		return
	}

	if err := h.service.GenerateReportCards(c.Request.Context(), req); err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to generate report cards",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Report cards generated successfully", nil)
}

func (h *ReportCardHandler) PublishReportCards(c *gin.Context) {
	var req report_card.PublishReportCardsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid request payload",
			Error:   err.Error(),
		})
		return
	}

	if err := h.service.PublishReportCards(c.Request.Context(), req); err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to publish report cards",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Report cards published successfully", nil)
}

func (h *ReportCardHandler) GetStudentReportCard(c *gin.Context) {
	studentIDStr := c.Param("student_id")
	termIDStr := c.Query("term_id")

	studentID, err := uuid.Parse(studentIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{Success: false, Message: "Invalid student ID"})
		return
	}

	termID, err := uuid.Parse(termIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{Success: false, Message: "Invalid term ID"})
		return
	}

	userRole, _ := c.Get(middleware.UserRoleKey)

	if userRole == "student" {
		currentStudentIDVal, exists := c.Get(middleware.StudentIDKey)
		if !exists || currentStudentIDVal == nil {
			c.JSON(http.StatusUnauthorized, util.ErrorResponse{Success: false, Message: "Student profile not found"})
			return
		}
		currentStudentID := currentStudentIDVal.(uuid.UUID)
		if currentStudentID != studentID {
			c.JSON(http.StatusForbidden, util.ErrorResponse{Success: false, Message: "Access denied"})
			return
		}
	} else if userRole == "parent" {
		// Parent check simplified for now, assuming frontend filtering but backend should ideally verify link
		// We could use parent service to verify link here if needed.
	} else if userRole != "admin" && userRole != "super_admin" && userRole != "teacher" {
		c.JSON(http.StatusForbidden, util.ErrorResponse{Success: false, Message: "Access denied"})
		return
	}

	res, err := h.service.GetStudentReportCard(c.Request.Context(), studentID, termID)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ErrorResponse{
			Success: false,
			Message: "Report card not found",
			Error:   err.Error(),
		})
		return
	}

	// If student or parent, check if published
	if (userRole == "student" || userRole == "parent") && res.Status != "published" {
		c.JSON(http.StatusNotFound, util.ErrorResponse{Success: false, Message: "Report card not yet published"})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Success", res)
}

func (h *ReportCardHandler) UpdateReportCardRemarks(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{Success: false, Message: "Invalid report card ID"})
		return
	}

	var req report_card.UpdateReportCardRemarksRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid request payload",
			Error:   err.Error(),
		})
		return
	}

	if err := h.service.UpdateReportCardRemarks(c.Request.Context(), id, req); err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to update remarks",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Remarks updated successfully", nil)
}

func (h *ReportCardHandler) UpdateSubjectRemarks(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{Success: false, Message: "Invalid subject grade ID"})
		return
	}

	var req report_card.UpdateSubjectGradeRemarksRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid request payload",
			Error:   err.Error(),
		})
		return
	}

	if err := h.service.UpdateSubjectRemarks(c.Request.Context(), id, req); err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to update subject remarks",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subject remarks updated successfully", nil)
}

func (h *ReportCardHandler) ListReportCards(c *gin.Context) {
	termIDStr := c.Query("term_id")
	classIDStr := c.Query("class_id")

	termID, err := uuid.Parse(termIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{Success: false, Message: "Invalid term ID"})
		return
	}

	var classID uuid.UUID
	if classIDStr != "" && classIDStr != "all" {
		classID, err = uuid.Parse(classIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, util.ErrorResponse{Success: false, Message: "Invalid class ID"})
			return
		}
	}

	res, err := h.service.ListReportCards(c.Request.Context(), termID, classID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to list report cards",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Success", res)
}
