package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/teacher"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type TeacherHandler struct {
	service *teacher.Service
}

func NewTeacherHandler(service *teacher.Service) *TeacherHandler {
	return &TeacherHandler{
		service: service,
	}
}

func (h *TeacherHandler) getTeacherID(c *gin.Context) uuid.UUID {
	teacherID, _ := c.Get(middleware.TeacherIDKey)
	return teacherID.(uuid.UUID)
}

// ==================== Dashboard ====================

func (h *TeacherHandler) GetDashboardInfo(c *gin.Context) {
	ctx := context.Background()
	teacherID := h.getTeacherID(c)

	response, err := h.service.GetDashboardInfo(ctx, teacherID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch dashboard info", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Dashboard Info Fetched", response)
}

func (h *TeacherHandler) GetMyClassesDashboardInfo(c *gin.Context) {
	ctx := context.Background()
	teacherID := h.getTeacherID(c)

	classes, err := h.service.GetMyClassesDashboardInfo(ctx, teacherID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch classes", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Classes Fetched", classes)
}

func (h *TeacherHandler) GetClassesAndSubjects(c *gin.Context) {
	ctx := context.Background()
	teacherID := h.getTeacherID(c)

	data, err := h.service.GetClassesAndSubjects(ctx, teacherID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch classes and subjects", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Classes and Subjects Fetched", data)
}

func (h *TeacherHandler) GetMyInstructedClasses(c *gin.Context) {
	ctx := context.Background()
	teacherID := h.getTeacherID(c)

	data, err := h.service.GetInstructedClasses(ctx, teacherID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch instructed classes", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Instructed Classes Fetched", data)
}

// ==================== Assignments ====================

func (h *TeacherHandler) CreateAssignment(c *gin.Context) {
	var req teacher.CreateAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	teacherID := h.getTeacherID(c)

	assignment, err := h.service.CreateAssignment(ctx, teacherID, req)
	if err != nil {
		if err == teacher.ErrUnauthorized {
			util.ForbiddenError(c, "Not authorized for this subject")
			return
		}
		util.InternalServerError(c, "Failed to create assignment", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Assignment Created", assignment)
}

func (h *TeacherHandler) GetAllAssignments(c *gin.Context) {
	ctx := context.Background()
	teacherID := h.getTeacherID(c)

	assignments, err := h.service.GetAllAssignments(ctx, teacherID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch assignments", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Assignments Fetched", assignments)
}

func (h *TeacherHandler) GetAssignment(c *gin.Context) {
	ctx := context.Background()
	assignmentIDStr := c.Param("id")

	assignmentID, err := uuid.Parse(assignmentIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid assignment ID", err)
		return
	}

	assignment, err := h.service.GetAssignmentByID(ctx, assignmentID)
	if err != nil {
		util.NotFoundError(c, "Assignment not found")
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Assignment Fetched", assignment)
}

func (h *TeacherHandler) GetClassAssignments(c *gin.Context) {
	ctx := context.Background()
	classIDStr := c.Param("id")
	subjectIDStr := c.Param("subjectId")

	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid class ID", err)
		return
	}

	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid subject ID", err)
		return
	}

	assignments, err := h.service.GetClassAssignments(ctx, classID, subjectID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch assignments", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Assignments Fetched", assignments)
}

func (h *TeacherHandler) UpdateAssignment(c *gin.Context) {
	var req teacher.UpdateAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	teacherID := h.getTeacherID(c)
	assignmentIDStr := c.Param("id")

	assignmentID, err := uuid.Parse(assignmentIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid assignment ID", err)
		return
	}

	err = h.service.UpdateAssignment(ctx, teacherID, assignmentID, req)
	if err != nil {
		if err == teacher.ErrUnauthorized {
			util.ForbiddenError(c, "Not authorized")
			return
		}
		util.InternalServerError(c, "Failed to update assignment", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Assignment Updated", nil)
}

func (h *TeacherHandler) DeleteAssignment(c *gin.Context) {
	ctx := context.Background()
	teacherID := h.getTeacherID(c)
	assignmentIDStr := c.Param("id")

	assignmentID, err := uuid.Parse(assignmentIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid assignment ID", err)
		return
	}

	err = h.service.DeleteAssignment(ctx, teacherID, assignmentID)
	if err != nil {
		if err == teacher.ErrUnauthorized {
			util.ForbiddenError(c, "Not authorized")
			return
		}
		util.InternalServerError(c, "Failed to delete assignment", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Assignment Deleted", nil)
}

func (h *TeacherHandler) GetStudentsForAssignmentGrading(c *gin.Context) {
	ctx := context.Background()
	assignmentIDStr := c.Param("id")

	assignmentID, err := uuid.Parse(assignmentIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid assignment ID", err)
		return
	}

	students, err := h.service.GetStudentsForAssignmentGrading(ctx, assignmentID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch students", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Students Fetched", students)
}

func (h *TeacherHandler) GradeStudent(c *gin.Context) {
	var req teacher.GradeStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}
	req.SubmissionID = c.Param("id")

	ctx := context.Background()

	err := h.service.GradeAssignmentSubmission(ctx, req)
	if err != nil {
		util.InternalServerError(c, "Failed to grade submission", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Grade Submitted", nil)
}

// ==================== Quizzes ====================

func (h *TeacherHandler) CreateQuiz(c *gin.Context) {
	var req teacher.CreateQuizRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	teacherID := h.getTeacherID(c)

	quiz, err := h.service.CreateQuiz(ctx, teacherID, req)
	if err != nil {
		if err == teacher.ErrUnauthorized {
			util.ForbiddenError(c, "Not authorized for this subject")
			return
		}
		util.InternalServerError(c, "Failed to create quiz", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Quiz Created", quiz)
}

func (h *TeacherHandler) GetAllQuizzes(c *gin.Context) {
	ctx := context.Background()
	teacherID := h.getTeacherID(c)

	quizzes, err := h.service.GetAllQuizzes(ctx, teacherID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch quizzes", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Quizzes Fetched", quizzes)
}

func (h *TeacherHandler) GetQuiz(c *gin.Context) {
	ctx := context.Background()
	quizIDStr := c.Param("id")

	quizID, err := uuid.Parse(quizIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid quiz ID", err)
		return
	}

	quiz, err := h.service.GetQuizByID(ctx, quizID)
	if err != nil {
		util.NotFoundError(c, "Quiz not found")
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Quiz Fetched", quiz)
}

func (h *TeacherHandler) GetClassQuizzes(c *gin.Context) {
	ctx := context.Background()
	classIDStr := c.Param("id")
	subjectIDStr := c.Param("subjectId")

	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid class ID", err)
		return
	}

	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid subject ID", err)
		return
	}

	quizzes, err := h.service.GetClassQuizzes(ctx, classID, subjectID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch quizzes", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Quizzes Fetched", quizzes)
}

func (h *TeacherHandler) UpdateQuiz(c *gin.Context) {
	var req teacher.UpdateQuizRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	teacherID := h.getTeacherID(c)
	quizIDStr := c.Param("id")

	quizID, err := uuid.Parse(quizIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid quiz ID", err)
		return
	}

	err = h.service.UpdateQuiz(ctx, teacherID, quizID, req)
	if err != nil {
		if err == teacher.ErrUnauthorized {
			util.ForbiddenError(c, "Not authorized")
			return
		}
		util.InternalServerError(c, "Failed to update quiz", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Quiz Updated", nil)
}

func (h *TeacherHandler) DeleteQuiz(c *gin.Context) {
	ctx := context.Background()
	teacherID := h.getTeacherID(c)
	quizIDStr := c.Param("id")

	quizID, err := uuid.Parse(quizIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid quiz ID", err)
		return
	}

	err = h.service.DeleteQuiz(ctx, teacherID, quizID)
	if err != nil {
		if err == teacher.ErrUnauthorized {
			util.ForbiddenError(c, "Not authorized")
			return
		}
		util.InternalServerError(c, "Failed to delete quiz", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Quiz Deleted", nil)
}

func (h *TeacherHandler) GetStudentsForQuizGrading(c *gin.Context) {
	ctx := context.Background()
	quizIDStr := c.Param("id")

	quizID, err := uuid.Parse(quizIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid quiz ID", err)
		return
	}

	students, err := h.service.GetStudentsForQuizGrading(ctx, quizID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch students", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Students Fetched", students)
}

// ==================== Resources ====================

func (h *TeacherHandler) AddResource(c *gin.Context) {
	var req teacher.CreateResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	teacherID := h.getTeacherID(c)

	resource, err := h.service.CreateResource(ctx, teacherID, req)
	if err != nil {
		util.InternalServerError(c, "Failed to create resource", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Resource Added", resource)
}

func (h *TeacherHandler) GetClassResources(c *gin.Context) {
	ctx := context.Background()
	classIDStr := c.Param("id")

	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid class ID", err)
		return
	}

	resources, err := h.service.GetClassResources(ctx, classID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch resources", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Resources Fetched", resources)
}

func (h *TeacherHandler) GetResource(c *gin.Context) {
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

func (h *TeacherHandler) UpdateResource(c *gin.Context) {
	var req teacher.UpdateResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	teacherID := h.getTeacherID(c)
	resourceIDStr := c.Param("id")

	resourceID, err := uuid.Parse(resourceIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid resource ID", err)
		return
	}

	err = h.service.UpdateResource(ctx, teacherID, resourceID, req)
	if err != nil {
		if err == teacher.ErrUnauthorized {
			util.ForbiddenError(c, "Not authorized")
			return
		}
		util.InternalServerError(c, "Failed to update resource", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Resource Updated", nil)
}

func (h *TeacherHandler) DeleteResource(c *gin.Context) {
	ctx := context.Background()
	teacherID := h.getTeacherID(c)
	resourceIDStr := c.Param("id")

	resourceID, err := uuid.Parse(resourceIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid resource ID", err)
		return
	}

	err = h.service.DeleteResource(ctx, teacherID, resourceID)
	if err != nil {
		if err == teacher.ErrUnauthorized {
			util.ForbiddenError(c, "Not authorized")
			return
		}
		util.InternalServerError(c, "Failed to delete resource", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Resource Deleted", nil)
}

// ==================== Class & Subject ====================

func (h *TeacherHandler) GetClassInfo(c *gin.Context) {
	ctx := context.Background()
	classIDStr := c.Param("id")

	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid class ID", err)
		return
	}

	classInfo, err := h.service.GetClassInfo(ctx, classID)
	if err != nil {
		util.NotFoundError(c, "Class not found")
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Class Info Fetched", classInfo)
}

func (h *TeacherHandler) GetClassStudents(c *gin.Context) {
	ctx := context.Background()
	classIDStr := c.Param("id")

	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid class ID", err)
		return
	}

	students, err := h.service.GetClassStudents(ctx, classID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch students", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Students Fetched", students)
}

func (h *TeacherHandler) GetSubjectInfo(c *gin.Context) {
	ctx := context.Background()
	subjectIDStr := c.Param("id")

	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid subject ID", err)
		return
	}

	subject, err := h.service.GetSubjectInfo(ctx, subjectID)
	if err != nil {
		util.NotFoundError(c, "Subject not found")
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subject Info Fetched", subject)
}

func (h *TeacherHandler) GetStudents(c *gin.Context) {
	ctx := context.Background()

	// Parse Query Params
	classIDStr := c.Query("class_id")
	subjectIDStr := c.Query("subject_id")
	status := c.Query("status")
	search := c.Query("search")

	if classIDStr == "" || subjectIDStr == "" {
		util.BadRequestError(c, "Class ID and Subject ID are required", nil)
		return
	}

	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid class ID", err)
		return
	}

	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid subject ID", err)
		return
	}

	// Teacher ID from context
	teacherID := h.getTeacherID(c)

	filters := teacher.StudentFilter{
		ClassID:   classID,
		SubjectID: subjectID,
		Status:    status,
		Search:    search,
	}

	students, err := h.service.GetClassStudentsPerformance(ctx, teacherID, filters)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch student performance", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Students Fetched", students)
}

// ==================== Reports ====================

func (h *TeacherHandler) GetClassReportsOverview(c *gin.Context) {
	ctx := context.Background()
	classIDStr := c.Param("classId")

	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid class ID", err)
		return
	}

	reports, err := h.service.GetClassReportsOverview(ctx, classID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch class reports", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Class Reports Fetched", reports)
}

func (h *TeacherHandler) GetStudentFullReport(c *gin.Context) {
	ctx := context.Background()
	studentIDStr := c.Param("studentId")
	classIDStr := c.Query("class_id")

	studentID, err := uuid.Parse(studentIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid student ID", err)
		return
	}

	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid class ID", err)
		return
	}

	report, err := h.service.GetStudentFullReport(ctx, studentID, classID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch student report", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Student Report Fetched", report)
}
