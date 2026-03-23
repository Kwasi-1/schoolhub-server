package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/accountant"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type AccountantHandler struct {
	service *accountant.Service
}

func NewAccountantHandler(service *accountant.Service) *AccountantHandler {
	return &AccountantHandler{
		service: service,
	}
}

func (h *AccountantHandler) CreateFeeStructure(c *gin.Context) {
	var req accountant.CreateFeeStructureRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid request payload",
			Error:   err.Error(),
		})
		return
	}

	schoolID := getSchoolID(c)

	feeStructures, err := h.service.CreateFeeStructure(c.Request.Context(), schoolID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to create fee structure",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusCreated, "Fee structures created successfully", feeStructures)
}

func (h *AccountantHandler) ListFeeStructures(c *gin.Context) {
	schoolID := getSchoolID(c)

	fees, err := h.service.ListFeeStructures(c.Request.Context(), schoolID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to list fee structures",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Fee structures retrieved successfully", fees)
}

func (h *AccountantHandler) AssignFee(c *gin.Context) {
	var req accountant.AssignFeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid request payload",
			Error:   err.Error(),
		})
		return
	}

	assignment, err := h.service.AssignFeeToStudent(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to assign fee",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusCreated, "Fee assigned successfully", assignment)
}

func (h *AccountantHandler) RecordPayment(c *gin.Context) {
	var req accountant.RecordPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid request payload",
			Error:   err.Error(),
		})
		return
	}

	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, util.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
		})
		return
	}
	accountantID := userID.(uuid.UUID)

	payment, err := h.service.RecordPayment(c.Request.Context(), accountantID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to record payment",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusCreated, "Payment recorded successfully", payment)
}

func (h *AccountantHandler) ListPayments(c *gin.Context) {
	schoolID := getSchoolID(c)

	payments, err := h.service.ListPayments(c.Request.Context(), schoolID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to list payments",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Payments retrieved successfully", payments)
}

func (h *AccountantHandler) GetDashboardStats(c *gin.Context) {
	schoolID := getSchoolID(c)

	stats, err := h.service.GetDashboardStats(c.Request.Context(), schoolID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to fetch dashboard stats",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Dashboard stats retrieved successfully", stats)
}

func (h *AccountantHandler) ListClasses(c *gin.Context) {
	schoolID := getSchoolID(c)

	classes, err := h.service.ListClasses(c.Request.Context(), schoolID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to list classes",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Classes retrieved successfully", classes)
}

func (h *AccountantHandler) ListClassDefinitions(c *gin.Context) {
	schoolID := getSchoolID(c)

	classes, err := h.service.ListClassDefinitions(c.Request.Context(), schoolID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to list class definitions",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Class definitions retrieved successfully", classes)
}

func (h *AccountantHandler) ListAcademicYears(c *gin.Context) {
	years, err := h.service.ListAcademicYears(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to list academic years",
			Error:   err.Error(),
		})
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Academic years retrieved successfully", years)
}

func (h *AccountantHandler) ListTerms(c *gin.Context) {
	terms, err := h.service.ListTerms(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to list terms",
			Error:   err.Error(),
		})
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Terms retrieved successfully", terms)
}

func (h *AccountantHandler) GetClassStudents(c *gin.Context) {
	id := c.Param("id")
	classID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid class ID",
			Error:   err.Error(),
		})
		return
	}

	students, err := h.service.GetClassStudents(c.Request.Context(), classID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to list students",
			Error:   err.Error(),
		})
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Students retrieved successfully", students)
}

func (h *AccountantHandler) CreateAdjustmentRequest(c *gin.Context) {
	var req accountant.CreateFeeAdjustmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid request payload",
			Error:   err.Error(),
		})
		return
	}

	schoolID := getSchoolID(c)
	userID, _ := c.Get(middleware.UserIDKey)
	requesterID := userID.(uuid.UUID)

	adjustments, err := h.service.CreateFeeAdjustmentRequest(c.Request.Context(), schoolID, requesterID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to create adjustment requests",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusCreated, "Adjustment requests created successfully", adjustments)
}

func (h *AccountantHandler) ListAdjustmentRequests(c *gin.Context) {
	schoolID := getSchoolID(c)
	requests, err := h.service.ListFeeAdjustmentRequests(c.Request.Context(), schoolID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to list adjustment requests",
			Error:   err.Error(),
		})
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Adjustment requests retrieved successfully", requests)
}

func (h *AccountantHandler) ListUnpaidStudents(c *gin.Context) {
	schoolID := getSchoolID(c)
	students, err := h.service.ListUnpaidStudents(c.Request.Context(), schoolID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to list unpaid students",
			Error:   err.Error(),
		})
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Unpaid students retrieved successfully", students)
}

func (h *AccountantHandler) GetFinancialSummary(c *gin.Context) {
	schoolID := getSchoolID(c)
	summary, err := h.service.GetFinancialSummary(c.Request.Context(), schoolID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to get financial summary",
			Error:   err.Error(),
		})
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Financial summary retrieved successfully", summary)
}

func (h *AccountantHandler) GetStudentUnpaidBalance(c *gin.Context) {
	studentIDStr := c.Param("id")
	studentID, err := uuid.Parse(studentIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid student ID",
		})
		return
	}

	schoolID := getSchoolID(c)
	balance, err := h.service.GetStudentUnpaidBalance(c.Request.Context(), schoolID, studentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to fetch student balance",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Student balance retrieved successfully", gin.H{"balance": balance})
}

func getSchoolID(c *gin.Context) uuid.UUID {
	val, _ := c.Get(middleware.SchoolIDKey)
	return val.(uuid.UUID)
}
