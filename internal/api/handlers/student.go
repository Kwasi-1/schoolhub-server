package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/student"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type StudentHandler struct {
	service *student.Service
}

func NewStudentHandler(service *student.Service) *StudentHandler {
	return &StudentHandler{
		service: service,
	}
}

func (h *StudentHandler) getStudentID(c *gin.Context) uuid.UUID {
	studentID, _ := c.Get(middleware.StudentIDKey)
	return studentID.(uuid.UUID)
}

func (h *StudentHandler) getClassInstanceID(c *gin.Context) uuid.UUID {
	classInstanceID, _ := c.Get(middleware.ClassInstanceIDKey)
	return classInstanceID.(uuid.UUID)
}

// ==================== Dashboard ====================

func (h *StudentHandler) GetDashboardInfo(c *gin.Context) {
	ctx := context.Background()
	studentID := h.getStudentID(c)
	classInstanceID := h.getClassInstanceID(c)

	items, err := h.service.GetDashboardInfo(ctx, studentID, classInstanceID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch dashboard info", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Dashboard Info Fetched", items)
}

// ==================== Subjects ====================

func (h *StudentHandler) GetClassSubjects(c *gin.Context) {
	ctx := context.Background()
	classInstanceID := h.getClassInstanceID(c)

	subjects, err := h.service.GetClassSubjects(ctx, classInstanceID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch subjects", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subjects Fetched", subjects)
}

func (h *StudentHandler) GetSubjectsForSidebar(c *gin.Context) {
	ctx := context.Background()
	classInstanceID := h.getClassInstanceID(c)

	subjects, err := h.service.GetSubjectForSidebar(ctx, classInstanceID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch subjects", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subjects Fetched", subjects)
}

func (h *StudentHandler) GetSubject(c *gin.Context) {
	ctx := context.Background()
	studentID := h.getStudentID(c)
	subjectIDStr := c.Param("id")

	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid subject ID", err)
		return
	}

	subject, err := h.service.GetSubjectDetails(ctx, subjectID, studentID)
	if err != nil {
		util.NotFoundError(c, "Subject not found")
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subject Fetched", subject)
}

// ==================== Assignments ====================

func (h *StudentHandler) GetAllAssignments(c *gin.Context) {
	ctx := context.Background()
	studentID := h.getStudentID(c)
	classInstanceID := h.getClassInstanceID(c)

	assignments, err := h.service.GetAllAssignments(ctx, classInstanceID, studentID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch assignments", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Assignments Fetched", assignments)
}

func (h *StudentHandler) GetSubjectAssignments(c *gin.Context) {
	ctx := context.Background()
	studentID := h.getStudentID(c)
	subjectIDStr := c.Param("id")

	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid subject ID", err)
		return
	}

	assignments, err := h.service.GetSubjectAssignments(ctx, subjectID, studentID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch assignments", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Assignments Fetched", assignments)
}

func (h *StudentHandler) GetAssignment(c *gin.Context) {
	ctx := context.Background()
	assignmentIDStr := c.Param("id")
	studentID := h.getStudentID(c)

	assignmentID, err := uuid.Parse(assignmentIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid assignment ID", err)
		return
	}

	assignment, err := h.service.GetAssignmentByID(ctx, assignmentID, studentID)
	if err != nil {
		util.NotFoundError(c, "Assignment not found")
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Assignment Fetched", assignment)
}

func (h *StudentHandler) SubmitAssignment(c *gin.Context) {
	var req student.SubmitAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	studentID := h.getStudentID(c)

	err := h.service.SubmitAssignment(ctx, studentID, req)
	if err != nil {
		if err == student.ErrAlreadySubmitted {
			util.BadRequestError(c, "Already submitted", nil)
			return
		}
		util.InternalServerError(c, "Failed to submit assignment", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Assignment Submitted", nil)
}

// ==================== Quizzes ====================

func (h *StudentHandler) GetAllQuizzes(c *gin.Context) {
	ctx := context.Background()
	studentID := h.getStudentID(c)
	classInstanceID := h.getClassInstanceID(c)

	quizzes, err := h.service.GetAllQuizzes(ctx, classInstanceID, studentID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch quizzes", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Quizzes Fetched", quizzes)
}

func (h *StudentHandler) GetSubjectQuizzes(c *gin.Context) {
	ctx := context.Background()
	studentID := h.getStudentID(c)
	subjectIDStr := c.Param("id")

	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid subject ID", err)
		return
	}

	quizzes, err := h.service.GetSubjectQuizzes(ctx, subjectID, studentID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch quizzes", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Quizzes Fetched", quizzes)
}

func (h *StudentHandler) GetQuiz(c *gin.Context) {
	ctx := context.Background()
	quizIDStr := c.Param("id")
	studentID := h.getStudentID(c)

	quizID, err := uuid.Parse(quizIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid quiz ID", err)
		return
	}

	quiz, err := h.service.GetQuizByID(ctx, quizID, studentID)
	if err != nil {
		util.NotFoundError(c, "Quiz not found")
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Quiz Fetched", quiz)
}

func (h *StudentHandler) SubmitQuiz(c *gin.Context) {
	var req student.SubmitQuizRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	studentID := h.getStudentID(c)

	err := h.service.SubmitQuiz(ctx, studentID, req)
	if err != nil {
		if err == student.ErrAlreadySubmitted {
			util.BadRequestError(c, "Already submitted", nil)
			return
		}
		util.InternalServerError(c, "Failed to submit quiz", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Quiz Submitted", nil)
}

func (h *StudentHandler) GetQuizResults(c *gin.Context) {
	ctx := context.Background()
	studentID := h.getStudentID(c)
	quizIDStr := c.Param("id")

	quizID, err := uuid.Parse(quizIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid quiz ID", err)
		return
	}

	results, err := h.service.GetQuizResults(ctx, quizID, studentID)
	if err != nil {
		util.NotFoundError(c, "Results not found")
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Quiz Results Fetched", results)
}

// ==================== Resources ====================

func (h *StudentHandler) GetAllResources(c *gin.Context) {
	ctx := context.Background()
	classInstanceID := h.getClassInstanceID(c)

	resources, err := h.service.GetAllResources(ctx, classInstanceID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch resources", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Resources Fetched", resources)
}

func (h *StudentHandler) GetSubjectResources(c *gin.Context) {
	ctx := context.Background()
	subjectIDStr := c.Param("id")

	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid subject ID", err)
		return
	}

	resources, err := h.service.GetSubjectResources(ctx, subjectID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch resources", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Resources Fetched", resources)
}

func (h *StudentHandler) GetResource(c *gin.Context) {
	ctx := context.Background()
	resourceIDStr := c.Param("id")

	resourceID, err := uuid.Parse(resourceIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid resource ID", err)
		return
	}

	resource, err := h.service.GetResourceByID(ctx, resourceID)
	if err != nil {
		util.NotFoundError(c, "Resource not found")
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Resource Fetched", resource)
}

// ==================== Records ====================

func (h *StudentHandler) GetAllRecords(c *gin.Context) {
	ctx := context.Background()
	studentID := h.getStudentID(c)
	classInstanceID := h.getClassInstanceID(c)

	status := c.Query("status")
	subjectIDStr := c.Query("subject_id")
	search := c.Query("search")

	var subjectID uuid.UUID
	if subjectIDStr != "" {
		var err error
		subjectID, err = uuid.Parse(subjectIDStr)
		if err != nil {
			util.BadRequestError(c, "Invalid subject ID", err)
			return
		}
	}

	filters := student.RecordFilters{
		Status:    status,
		SubjectID: subjectID,
		Search:    search,
	}

	records, err := h.service.GetStudentRecords(ctx, classInstanceID, studentID, filters)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch records", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Records Fetched", records)
}

func (h *StudentHandler) GetSubjectRecords(c *gin.Context) {
	ctx := context.Background()
	studentID := h.getStudentID(c)
	classInstanceID := h.getClassInstanceID(c) // Use GetStudentRecords needs classInstanceID
	subjectIDStr := c.Param("id")

	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid subject ID", err)
		return
	}

	status := c.Query("status")
	search := c.Query("search")

	filters := student.RecordFilters{
		Status:    status,
		SubjectID: subjectID,
		Search:    search,
	}

	records, err := h.service.GetStudentRecords(ctx, classInstanceID, studentID, filters)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch records", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Records Fetched", records)
}

func (h *StudentHandler) GetStudentGradesSummary(c *gin.Context) {
	ctx := context.Background()
	studentID := h.getStudentID(c)
	classInstanceID := h.getClassInstanceID(c)

	summary, err := h.service.GetStudentGradesSummary(ctx, classInstanceID, studentID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch grades summary", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Grades Summary Fetched", summary)
}

func (h *StudentHandler) GetProfile(c *gin.Context) {
	ctx := context.Background()
	userID, _ := c.Get(middleware.UserIDKey)

	profile, err := h.service.GetProfile(ctx, userID.(uuid.UUID))
	if err != nil {
		util.InternalServerError(c, "Failed to fetch student profile", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Student Profile Fetched", profile)
}
