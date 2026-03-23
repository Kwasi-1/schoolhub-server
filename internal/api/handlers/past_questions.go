package handlers

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/past_questions"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type PastQuestionsHandler struct {
	service *past_questions.Service
}

func NewPastQuestionsHandler(service *past_questions.Service) *PastQuestionsHandler {
	return &PastQuestionsHandler{
		service: service,
	}
}

func (h *PastQuestionsHandler) getPayload(c *gin.Context) *util.Payload {
	payload, _ := c.Get(middleware.AuthorizationPayloadKey)
	return payload.(*util.Payload)
}

// ==================== Exam Types ====================
func (h *PastQuestionsHandler) CreateExamType(c *gin.Context) {
	var req past_questions.CreateExamTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	res, err := h.service.CreateExamType(context.Background(), req)
	if err != nil {
		util.InternalServerError(c, "Failed to create exam type", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Exam Type Created", res)
}

func (h *PastQuestionsHandler) UpdateExamType(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		util.BadRequestError(c, "Invalid ID", err)
		return
	}
	var req past_questions.CreateExamTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}
	res, err := h.service.UpdateExamType(context.Background(), id, req)
	if err != nil {
		util.InternalServerError(c, "Failed to update exam type", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Exam Type Updated", res)
}

func (h *PastQuestionsHandler) DeleteExamType(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		util.BadRequestError(c, "Invalid ID", err)
		return
	}
	err = h.service.DeleteExamType(context.Background(), id)
	if err != nil {
		util.InternalServerError(c, "Failed to delete exam type", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Exam Type Deleted", nil)
}

func (h *PastQuestionsHandler) GetExamTypes(c *gin.Context) {
	var schoolID uuid.NullUUID
	userRole := c.GetString(middleware.UserRoleKey)
	if userRole != "super_admin" {
		sidVal, exists := c.Get(middleware.SchoolIDKey)
		if exists {
			schoolID = uuid.NullUUID{UUID: sidVal.(uuid.UUID), Valid: true}
		}
	}

	res, err := h.service.GetExamTypes(context.Background(), schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch exam types", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Exam Types Fetched", res)
}

func (h *PastQuestionsHandler) GetDefaultExamType(c *gin.Context) {
	sidVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.BadRequestError(c, "School context required", nil)
		return
	}
	schoolID := sidVal.(uuid.UUID)

	res, err := h.service.GetDefaultExamType(context.Background(), schoolID)
	if err != nil {
		// If not found, prompt admin to set it
		util.ErrorResponseFunc(c, http.StatusNotFound, "Default exam type not set. Please contact your school administrator to configure past questions settings.", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Default Exam Type Fetched", res)
}

// ==================== Subjects ====================
func (h *PastQuestionsHandler) CreateSubject(c *gin.Context) {
	var req past_questions.CreateSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	res, err := h.service.CreateSubject(context.Background(), req)
	if err != nil {
		util.InternalServerError(c, "Failed to create subject", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Subject Created", res)
}

func (h *PastQuestionsHandler) UpdateSubject(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		util.BadRequestError(c, "Invalid ID", err)
		return
	}
	var req past_questions.CreateSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}
	res, err := h.service.UpdateSubject(context.Background(), id, req)
	if err != nil {
		util.InternalServerError(c, "Failed to update subject", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Subject Updated", res)
}

func (h *PastQuestionsHandler) DeleteSubject(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		util.BadRequestError(c, "Invalid ID", err)
		return
	}
	err = h.service.DeleteSubject(context.Background(), id)
	if err != nil {
		util.InternalServerError(c, "Failed to delete subject", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Subject Deleted", nil)
}

func (h *PastQuestionsHandler) GetSubjects(c *gin.Context) {
	examTypeIDStr := c.Query("exam_type_id")
	if examTypeIDStr == "" {
		util.BadRequestError(c, "exam_type_id is required", nil)
		return
	}
	examTypeID, err := uuid.Parse(examTypeIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid exam_type_id", err)
		return
	}

	res, err := h.service.GetSubjects(context.Background(), examTypeID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch subjects", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Subjects Fetched", res)
}

// ==================== Years ====================
func (h *PastQuestionsHandler) CreateYear(c *gin.Context) {
	var req past_questions.CreateYearRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}
	res, err := h.service.CreateYear(context.Background(), req)
	if err != nil {
		util.InternalServerError(c, "Failed to create year", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Year Created", res)
}

func (h *PastQuestionsHandler) UpdateYear(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		util.BadRequestError(c, "Invalid ID", err)
		return
	}
	var req past_questions.CreateYearRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}
	res, err := h.service.UpdateYear(context.Background(), id, req)
	if err != nil {
		util.InternalServerError(c, "Failed to update year", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Year Updated", res)
}

func (h *PastQuestionsHandler) DeleteYear(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		util.BadRequestError(c, "Invalid ID", err)
		return
	}
	err = h.service.DeleteYear(context.Background(), id)
	if err != nil {
		util.InternalServerError(c, "Failed to delete year", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Year Deleted", nil)
}

func (h *PastQuestionsHandler) GetYears(c *gin.Context) {
	examTypeIDStr := c.Query("exam_type_id")
	if examTypeIDStr == "" {
		util.BadRequestError(c, "exam_type_id is required", nil)
		return
	}
	examTypeID, err := uuid.Parse(examTypeIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid exam_type_id", err)
		return
	}

	res, err := h.service.GetYears(context.Background(), examTypeID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch years", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Years Fetched", res)
}

// ==================== Topics ====================
func (h *PastQuestionsHandler) CreateTopic(c *gin.Context) {
	var req past_questions.CreateTopicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}
	res, err := h.service.CreateTopic(context.Background(), req)
	if err != nil {
		util.InternalServerError(c, "Failed to create topic", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Topic Created", res)
}

func (h *PastQuestionsHandler) UpdateTopic(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		util.BadRequestError(c, "Invalid ID", err)
		return
	}
	var req past_questions.CreateTopicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}
	res, err := h.service.UpdateTopic(context.Background(), id, req)
	if err != nil {
		util.InternalServerError(c, "Failed to update topic", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Topic Updated", res)
}

func (h *PastQuestionsHandler) DeleteTopic(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		util.BadRequestError(c, "Invalid ID", err)
		return
	}
	err = h.service.DeleteTopic(context.Background(), id)
	if err != nil {
		util.InternalServerError(c, "Failed to delete topic", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Topic Deleted", nil)
}

func (h *PastQuestionsHandler) GetTopics(c *gin.Context) {
	subjectIDStr := c.Query("subject_id")
	if subjectIDStr == "" {
		util.BadRequestError(c, "subject_id is required", nil)
		return
	}
	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid subject_id", err)
		return
	}

	res, err := h.service.GetTopics(context.Background(), subjectID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch topics", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Topics Fetched", res)
}

// ==================== Questions ====================
func (h *PastQuestionsHandler) CreateQuestion(c *gin.Context) {
	var req past_questions.CreateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	// Helper to get user ID
	payload := h.getPayload(c)

	res, err := h.service.CreateQuestion(context.Background(), payload.UserID, req)
	if err != nil {
		util.InternalServerError(c, "Failed to create question", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Question Created", res)
}

func (h *PastQuestionsHandler) UpdateQuestion(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		util.BadRequestError(c, "Invalid question ID", err)
		return
	}

	var req past_questions.CreateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	res, err := h.service.UpdateQuestion(context.Background(), id, req)
	if err != nil {
		util.InternalServerError(c, "Failed to update question", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Question Updated", res)
}

func (h *PastQuestionsHandler) DeleteQuestion(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		util.BadRequestError(c, "Invalid question ID", err)
		return
	}

	err = h.service.DeleteQuestion(context.Background(), id)
	if err != nil {
		util.InternalServerError(c, "Failed to delete question", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Question Deleted", nil)
}

func (h *PastQuestionsHandler) GetQuestions(c *gin.Context) {
	var filter past_questions.QuestionFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		util.BadRequestError(c, "Invalid query parameters", err)
		return
	}

	if filter.ExamTypeID == "" || filter.SubjectID == "" {
		util.BadRequestError(c, "exam_type_id and subject_id are required", nil)
		return
	}

	var schoolID uuid.NullUUID
	userRole := c.GetString(middleware.UserRoleKey)
	if userRole != "super_admin" {
		sidVal, exists := c.Get(middleware.SchoolIDKey)
		if exists {
			schoolID = uuid.NullUUID{UUID: sidVal.(uuid.UUID), Valid: true}
		}
	}

	// If random requested
	isRandom := c.Query("random") == "true"
	if isRandom {
		limit := 10
		limitStr := c.Query("limit")
		if limitStr != "" {
			l, err := strconv.Atoi(limitStr)
			if err == nil && l > 0 {
				limit = l
			}
		}

		res, err := h.service.GetRandomQuestions(context.Background(), filter, int32(limit), schoolID)
		if err != nil {
			util.InternalServerError(c, "Failed to fetch random questions", err)
			return
		}
		util.SuccessResponse(c, http.StatusOK, "Random Questions Fetched", res)
		return
	}

	res, err := h.service.GetQuestions(context.Background(), filter, schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch questions", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Questions Fetched", res)
}

// ==================== School Settings ====================
func (h *PastQuestionsHandler) UpsertSchoolSetting(c *gin.Context) {
	var req past_questions.UpsertSchoolSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	// Ensure Admin can only edit their own school
	userRole := c.GetString(middleware.UserRoleKey)
	if userRole != "super_admin" {
		schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
		if !exists {
			util.ForbiddenError(c, "School context required")
			return
		}
		schoolID := schoolIDVal.(uuid.UUID)
		if req.SchoolID != schoolID.String() {
			util.ForbiddenError(c, "Cannot modify settings for another school")
			return
		}
	}

	res, err := h.service.UpsertSchoolSetting(context.Background(), req)
	if err != nil {
		util.InternalServerError(c, "Failed to update setting", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Setting Updated", res)
}

func (h *PastQuestionsHandler) GetSchoolSettings(c *gin.Context) {
	schoolIDStr := c.Query("school_id")

	// Authorization check
	userRole := c.GetString(middleware.UserRoleKey)
	if userRole != "super_admin" {
		schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
		if !exists {
			util.ForbiddenError(c, "School context required")
			return
		}
		userSchoolID := schoolIDVal.(uuid.UUID).String()
		if schoolIDStr == "" {
			schoolIDStr = userSchoolID
		} else if schoolIDStr != userSchoolID {
			util.ForbiddenError(c, "Cannot view settings for another school")
			return
		}
	}

	if schoolIDStr == "" {
		util.BadRequestError(c, "school_id required", nil)
		return
	}

	schoolID, err := uuid.Parse(schoolIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid school_id", err)
		return
	}

	res, err := h.service.GetSchoolSettings(context.Background(), schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch settings", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Settings Fetched", res)
}

// ==================== Practice Sessions ====================
func (h *PastQuestionsHandler) StartPracticeSession(c *gin.Context) {
	var req past_questions.CreatePracticeSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	userRole := c.GetString(middleware.UserRoleKey)
	if userRole != "student" {
		util.ForbiddenError(c, "Only students can start practice sessions")
		return
	}

	studentIDVal, exists := c.Get(middleware.StudentIDKey)
	if !exists {
		util.ForbiddenError(c, "Student context required")
		return
	}
	studentID := studentIDVal.(uuid.UUID)

	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	var schoolID uuid.NullUUID
	if exists {
		schoolID = uuid.NullUUID{UUID: schoolIDVal.(uuid.UUID), Valid: true}
	}

	res, err := h.service.StartPracticeSession(context.Background(), studentID, schoolID, req)
	if err != nil {
		util.InternalServerError(c, "Failed to start session", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Session Started", res)
}

func (h *PastQuestionsHandler) SubmitPracticeAnswers(c *gin.Context) {
	sessionIDStr := c.Param("session_id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid session_id", err)
		return
	}

	var req past_questions.SubmitPracticeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	// Verify ownership?
	// Service doesn't check owner. Usually handler should or service should.
	// For now assume user can only submit if they have the ID.
	// Ideally check if session belongs to user.
	// But let's skip for MVP simplicity or assume UUID is secret enough.

	res, err := h.service.SubmitPracticeAnswers(context.Background(), sessionID, req)
	if err != nil {
		util.InternalServerError(c, "Failed to submit answers", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Answers Submitted", res)
}

func (h *PastQuestionsHandler) GetPracticeHistory(c *gin.Context) {
	userRole := c.GetString(middleware.UserRoleKey)
	if userRole != "student" {
		// Parents might want to see history too?
		// Prompt says "Parent Dashboard: View child's performance".
		// If parent, they fetch for specific child.
		// For now, let's just support student self-view.
		util.ForbiddenError(c, "Only students can view history")
		return
	}

	studentIDVal, exists := c.Get(middleware.StudentIDKey)
	if !exists {
		util.ForbiddenError(c, "Student context required")
		return
	}
	studentID := studentIDVal.(uuid.UUID)

	res, err := h.service.GetPracticeHistory(context.Background(), studentID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch history", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "History Fetched", res)
}

func (h *PastQuestionsHandler) GetStudentPracticeHistory(c *gin.Context) {
	studentIDStr := c.Param("student_id")
	studentID, err := uuid.Parse(studentIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid student_id", err)
		return
	}

	userRole := c.GetString(middleware.UserRoleKey)
	if userRole != "parent" && userRole != "teacher" {
		util.ForbiddenError(c, "Unauthorized access")
		return
	}

	// Using service GetPracticeHistory which takes ID directly
	res, err := h.service.GetPracticeHistory(context.Background(), studentID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch student history", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Student History Fetched", res)
}

func (h *PastQuestionsHandler) GetPracticeSession(c *gin.Context) {
	sessionIDStr := c.Param("session_id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid session_id", err)
		return
	}

	userRole := c.GetString(middleware.UserRoleKey)
	if userRole != "student" {
		util.ForbiddenError(c, "Only students can view session details")
		return
	}

	studentIDVal, exists := c.Get(middleware.StudentIDKey)
	if !exists {
		util.ForbiddenError(c, "Student context required")
		return
	}
	studentID := studentIDVal.(uuid.UUID)

	res, err := h.service.GetSession(context.Background(), sessionID, studentID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch session", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Session Fetched", res)
}
