package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/accountant"
	"github.com/mhilson/scholarhub-backend/internal/service/admin"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type AdminHandler struct {
	service           *admin.Service
	accountantService *accountant.Service
}

func NewAdminHandler(service *admin.Service, accountantService *accountant.Service) *AdminHandler {
	return &AdminHandler{
		service:           service,
		accountantService: accountantService,
	}
}

// ==================== Dashboard ====================

func (h *AdminHandler) FetchDashboardInfo(c *gin.Context) {
	ctx := context.Background()

	response, err := h.service.FetchDashboardInfo(ctx)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch dashboard info", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Dashboard Info Fetched", response)
}

func (h *AdminHandler) FetchSchoolModules(c *gin.Context) {
	ctx := context.Background()
	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	if !exists {
		util.BadRequestError(c, "School ID not found in context", nil)
		return
	}

	schoolID := schoolIDVal.(uuid.UUID)
	modules, err := h.service.FetchSchoolModules(ctx, schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch school modules", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "School Modules Fetched", modules)
}

// ==================== User Management ====================

func (h *AdminHandler) CreateNewUser(c *gin.Context) {
	var req admin.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	schoolIDBytes, exists := c.Get(middleware.SchoolIDKey)
	var creatorSchoolID uuid.NullUUID
	if exists {
		// SchoolIDKey stores [16]byte (uuid.UUID)
		if b, ok := schoolIDBytes.(uuid.UUID); ok {
			creatorSchoolID = uuid.NullUUID{UUID: b, Valid: true}
		}
	}

	err := h.service.CreateUser(ctx, req, creatorSchoolID)
	if err != nil {
		switch err {
		case admin.ErrUserAlreadyExists:
			util.BadRequestError(c, "User already exists", nil)
		case admin.ErrInvalidRole:
			util.BadRequestError(c, "Invalid role", nil)
		default:
			util.InternalServerError(c, "Failed to create user", err)
		}
		return
	}

	util.SuccessResponse(c, http.StatusOK, "User added successfully", nil)
}

func (h *AdminHandler) BulkCreateNewUser(c *gin.Context) {
	var req []admin.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	schoolIDBytes, exists := c.Get(middleware.SchoolIDKey)
	var creatorSchoolID uuid.NullUUID
	if exists {
		if b, ok := schoolIDBytes.(uuid.UUID); ok {
			creatorSchoolID = uuid.NullUUID{UUID: b, Valid: true}
		}
	}

	err := h.service.BulkCreateUsers(ctx, req, creatorSchoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to create users", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Users added successfully", nil)
}

func (h *AdminHandler) GetAllUsers(c *gin.Context) {
	ctx := context.Background()
	userID, _ := c.Get(middleware.UserIDKey)

	schoolIDVal, exists := c.Get(middleware.SchoolIDKey)
	var schoolID uuid.NullUUID
	if exists {
		if sid, ok := schoolIDVal.(uuid.UUID); ok {
			schoolID = uuid.NullUUID{UUID: sid, Valid: true}
		}
	}

	users, err := h.service.GetAllUsers(ctx, userID.(uuid.UUID), schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch users", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Users fetched", users)
}

func (h *AdminHandler) FetchUserData(c *gin.Context) {
	ctx := context.Background()
	userIDStr := c.Param("id")

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid user ID", err)
		return
	}

	user, err := h.service.GetUserByID(ctx, userID)
	if err != nil {
		util.NotFoundError(c, "User not found")
		return
	}

	util.SuccessResponse(c, http.StatusOK, "User data fetched", user)
}

func (h *AdminHandler) UpdateUserCredentials(c *gin.Context) {
	var req admin.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	userIDStr := c.Param("id")

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid user ID", err)
		return
	}

	err = h.service.UpdateUser(ctx, userID, req)
	if err != nil {
		util.InternalServerError(c, "Failed to update user", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "User updated successfully", nil)
}

func (h *AdminHandler) DeleteUser(c *gin.Context) {
	ctx := context.Background()
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.BadRequestError(c, "Invalid user ID", err)
		return
	}

	err = h.service.DeleteUser(ctx, userID)
	if err != nil {
		util.InternalServerError(c, "Failed to delete user", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "User Deleted Successfully", nil)
}

// ==================== Class Management ====================

func (h *AdminHandler) CreateNewClass(c *gin.Context) {
	var req admin.CreateClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	schoolIDVal, _ := c.Get(middleware.SchoolIDKey)
	if schoolIDVal != nil {
		req.SchoolID = schoolIDVal.(uuid.UUID)
	}

	rigidClass, err := h.service.CreateClass(ctx, req)
	if err != nil {
		util.InternalServerError(c, "Failed to create class", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Class Structure Created (Rigid)", rigidClass)
}

func (h *AdminHandler) GetAllClasses(c *gin.Context) {
	ctx := context.Background()

	classes, err := h.service.GetAllClassInstances(ctx)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch classes", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Class Instances Fetched", classes)
}

func (h *AdminHandler) GetJustClasses(c *gin.Context) {
	ctx := context.Background()

	classes, err := h.service.GetAllClasses(ctx)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch classes", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Classes Fetched", classes)
}

func (h *AdminHandler) GetClassStudents(c *gin.Context) {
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

func (h *AdminHandler) GetClassTeachers(c *gin.Context) {
	ctx := context.Background()
	classIDStr := c.Param("id")

	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid class ID", err)
		return
	}

	teachers, err := h.service.GetClassTeachers(ctx, classID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch teachers", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Teachers Fetched", teachers)
}

func (h *AdminHandler) GetClassSubjects(c *gin.Context) {
	ctx := context.Background()
	classIDStr := c.Param("id")

	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid class ID", err)
		return
	}

	subjects, err := h.service.GetClassSubjects(ctx, classID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch subjects", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subjects Fetched", subjects)
}

func (h *AdminHandler) GetClassInfo(c *gin.Context) {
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

	util.SuccessResponse(c, http.StatusOK, "Class data successfully fetched", classInfo)
}

func (h *AdminHandler) OpenClassInstance(c *gin.Context) {
	var req admin.OpenClassInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	instance, err := h.service.OpenClassInstance(ctx, req)
	if err != nil {
		if err == admin.ErrClassAlreadyOpen {
			util.BadRequestError(c, "Class already open for this term", nil)
			return
		}
		util.InternalServerError(c, "Failed to open class instance", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Class Opened (Instance Created)", instance)
}

func (h *AdminHandler) DeleteClassInstance(c *gin.Context) {
	ctx := context.Background()
	classIDStr := c.Param("id")

	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid class instance ID", err)
		return
	}

	err = h.service.DeleteClassInstance(ctx, classID)
	if err != nil {
		if err == admin.ErrClassNotFound {
			util.NotFoundError(c, "Class instance not found")
			return
		}
		util.InternalServerError(c, "Failed to delete class instance", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Class Instance Deleted Successfully", nil)
}

func (h *AdminHandler) DeleteClass(c *gin.Context) {
	ctx := context.Background()
	classIDStr := c.Param("id")

	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid class ID", err)
		return
	}

	err = h.service.DeleteClass(ctx, classID)
	if err != nil {
		if err == admin.ErrClassNotFound {
			util.NotFoundError(c, "Class not found")
			return
		}
		util.InternalServerError(c, "Failed to delete class", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Class Deleted Successfully", nil)
}

// ==================== Teacher Management ====================

func (h *AdminHandler) GetAllTeachers(c *gin.Context) {
	ctx := context.Background()

	teachers, err := h.service.GetAllTeachers(ctx)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch teachers", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "All Teachers Fetched", teachers)
}

func (h *AdminHandler) GetJustTeachers(c *gin.Context) {
	ctx := context.Background()

	teachers, err := h.service.GetJustTeachers(ctx)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch teachers", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Teachers Fetched", teachers)
}

func (h *AdminHandler) GetTeacherInfo(c *gin.Context) {
	ctx := context.Background()
	teacherIDStr := c.Param("id")

	teacherID, err := uuid.Parse(teacherIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid teacher ID", err)
		return
	}

	teacherInfo, err := h.service.GetTeacherInfo(ctx, teacherID)
	if err != nil {
		util.NotFoundError(c, "Teacher not found")
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Teacher Info Fetched", []interface{}{teacherInfo})
}

func (h *AdminHandler) AssignInstructorToClass(c *gin.Context) {
	var req admin.AssignInstructorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	err := h.service.AssignInstructorToClass(ctx, req)
	if err != nil {
		util.InternalServerError(c, "Failed to assign instructor", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Instructor Assigned to Class Instance", nil)
}

func (h *AdminHandler) AssignTeacherToClassSubject(c *gin.Context) {
	util.SuccessResponse(c, http.StatusOK, "Method not implemented", nil)
}

// ==================== Student Management ====================

func (h *AdminHandler) GetStudentInfo(c *gin.Context) {
	ctx := context.Background()
	studentIDStr := c.Param("id")

	studentID, err := uuid.Parse(studentIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid student ID", err)
		return
	}

	studentInfo, err := h.service.GetStudentInfo(ctx, studentID)
	if err != nil {
		util.NotFoundError(c, "Student not found")
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Student Info Fetched", studentInfo)
}

func (h *AdminHandler) AssignStudentsToClass(c *gin.Context) {
	var req admin.AssignStudentsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	err := h.service.AssignStudentsToClass(ctx, req)
	if err != nil {
		util.InternalServerError(c, "Failed to assign students", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Students Assigned to Class", nil)
}

func (h *AdminHandler) RemoveStudentsFromClass(c *gin.Context) {
	util.BadRequestError(c, "Cannot remove student from class (Schema requirement)", nil)
}

// ==================== Subject Management ====================

func (h *AdminHandler) GetJustSubjects(c *gin.Context) {
	ctx := context.Background()

	subjects, err := h.service.GetAllSubjects(ctx)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch subjects", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subjects Fetched", subjects)
}

func (h *AdminHandler) AddSubjectToClass(c *gin.Context) {
	var req admin.AddSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	err := h.service.AddSubjectToClass(ctx, req)
	if err != nil {
		util.InternalServerError(c, "Failed to add subject", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subject Added to Class", nil)
}

func (h *AdminHandler) UpdateSubject(c *gin.Context) {
	var req admin.UpdateSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	subjectIDStr := c.Param("id")
	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid subject ID", err)
		return
	}

	ctx := context.Background()
	err = h.service.UpdateSubject(ctx, subjectID, req)
	if err != nil {
		util.InternalServerError(c, "Failed to update subject", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subject Updated Successfully", nil)
}

func (h *AdminHandler) DeleteSubject(c *gin.Context) {
	subjectIDStr := c.Param("id")
	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid subject ID", err)
		return
	}

	ctx := context.Background()
	err = h.service.DeleteSubject(ctx, subjectID)
	if err != nil {
		util.InternalServerError(c, "Failed to delete subject", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Subject Deleted Successfully", nil)
}

// ==================== Academic Year & Term Management ====================

func (h *AdminHandler) CreateAcademicYear(c *gin.Context) {
	var req admin.CreateAcademicYearRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	ay, err := h.service.CreateAcademicYear(ctx, req)
	if err != nil {
		util.InternalServerError(c, "Failed to create academic year", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Academic Year Created", ay)
}

func (h *AdminHandler) GetAcademicYears(c *gin.Context) {
	ctx := context.Background()

	years, err := h.service.GetAcademicYears(ctx)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch academic years", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Academic Years Fetched", years)
}

func (h *AdminHandler) CreateTerm(c *gin.Context) {
	var req admin.CreateTermRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	term, err := h.service.CreateTerm(ctx, req)
	if err != nil {
		util.InternalServerError(c, "Failed to create term", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Term Created", term)
}

func (h *AdminHandler) GetTerms(c *gin.Context) {
	ctx := context.Background()

	ayIDStr := c.Query("academic_year_id")
	var ayID *uuid.UUID
	if ayIDStr != "" {
		id, err := uuid.Parse(ayIDStr)
		if err != nil {
			util.BadRequestError(c, "Invalid academic year ID", err)
			return
		}
		ayID = &id
	}

	terms, err := h.service.GetTerms(ctx, ayID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch terms", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Terms Fetched", terms)
}

func (h *AdminHandler) DeleteAcademicYear(c *gin.Context) {
	ctx := context.Background()
	ayIDStr := c.Param("id")

	ayID, err := uuid.Parse(ayIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid academic year ID", err)
		return
	}

	err = h.service.DeleteAcademicYear(ctx, ayID)
	if err != nil {
		if err == admin.ErrAcademicYearNotFound {
			util.NotFoundError(c, "Academic year not found")
			return
		}
		util.InternalServerError(c, "Failed to delete academic year", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Academic Year Deleted Successfully", nil)
}

func (h *AdminHandler) DeleteTerm(c *gin.Context) {
	ctx := context.Background()
	termIDStr := c.Param("id")

	termID, err := uuid.Parse(termIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid term ID", err)
		return
	}

	err = h.service.DeleteTerm(ctx, termID)
	if err != nil {
		if err == admin.ErrTermNotFound {
			util.NotFoundError(c, "Term not found")
			return
		}
		util.InternalServerError(c, "Failed to delete term", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Term Deleted Successfully", nil)
}

// ==================== Guardian Management ====================

func (h *AdminHandler) GetAllGuardians(c *gin.Context) {
	ctx := context.Background()

	guardians, err := h.service.GetAllGuardians(ctx)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch guardians", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Guardians Fetched", guardians)
}

func (h *AdminHandler) CreateGuardian(c *gin.Context) {
	var req admin.CreateGuardianRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	result, err := h.service.CreateGuardian(ctx, req)
	if err != nil {
		if err == admin.ErrEmailAlreadyExists {
			util.BadRequestError(c, "Email already exists", nil)
			return
		}
		util.InternalServerError(c, "Failed to create guardian", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Guardian Created", result)
}

func (h *AdminHandler) LinkGuardianToStudent(c *gin.Context) {
	var req admin.LinkGuardianStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	err := h.service.LinkGuardianToStudent(ctx, req)
	if err != nil {
		util.InternalServerError(c, "Failed to link guardian to student", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Guardian linked to Student", nil)
}

// ==================== Activity Management ====================

func (h *AdminHandler) GetAllActivities(c *gin.Context) {
	ctx := context.Background()

	activities, err := h.service.GetAllActivities(ctx)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch activities", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Activities Fetched", activities)
}

func (h *AdminHandler) CreateActivity(c *gin.Context) {
	var req admin.CreateActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	userID, _ := c.Get(middleware.UserIDKey)

	activity, err := h.service.CreateActivity(ctx, userID.(uuid.UUID), req)
	if err != nil {
		util.InternalServerError(c, "Failed to create activity", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Activity Created", activity)
}

func (h *AdminHandler) DeleteActivity(c *gin.Context) {
	ctx := context.Background()
	activityIDStr := c.Param("id")

	activityID, err := uuid.Parse(activityIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid activity ID", err)
		return
	}

	err = h.service.DeleteActivity(ctx, activityID)
	if err != nil {
		util.InternalServerError(c, "Failed to delete activity", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Activity Deleted", nil)
}

// ==================== Grades ====================

func (h *AdminHandler) GetAllSubjectGrades(c *gin.Context) {
	var req admin.GetSubjectGradesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Class Id and subject id required", err)
		return
	}

	ctx := context.Background()
	grades, err := h.service.GetSubjectGrades(ctx, req)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch grades", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Grades Fetched", grades)
}

func (h *AdminHandler) GetAllGrades(c *gin.Context) {
	ctx := context.Background()

	grades, err := h.service.GetAllGrades(ctx)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch grades", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Grades Fetched", grades)
}

// ==================== Automatic Promotion ====================

func (h *AdminHandler) AutomaticPromotion(c *gin.Context) {
	var req admin.AutomaticPromotionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	err := h.service.AutomaticPromotion(ctx, req)
	if err != nil {
		util.InternalServerError(c, "Failed to process promotion", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Promotion Process Processed (Classes/Instances Created)", nil)
}

// ==================== Reports ====================

func (h *AdminHandler) GetSystemOverview(c *gin.Context) {
	ctx := context.Background()
	stats, err := h.service.GetSystemOverviewStats(ctx)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch system overview", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "System Overview Fetched", stats)
}

func (h *AdminHandler) GetStudentsReport(c *gin.Context) {
	ctx := context.Background()
	classID := c.Query("class_id") // Optional filter

	report, err := h.service.GetStudentsReport(ctx, classID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch students report", err)
		return
	}
	util.SuccessResponse(c, http.StatusOK, "Students Report Fetched", report)
}

func (h *AdminHandler) GetTeachersReport(c *gin.Context) {
	ctx := context.Background()
	reports, err := h.service.GetTeachersReport(ctx)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch teachers report", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Teachers Report Fetched", reports)
}

func (h *AdminHandler) GetEngagementMetrics(c *gin.Context) {
	ctx := context.Background()
	// Role filter optional
	role := c.Query("role")

	metrics, err := h.service.GetEngagementMetrics(ctx, role)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch engagement metrics", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Engagement Metrics Fetched", metrics)
}

func (h *AdminHandler) GetAdminStudentGradeSummary(c *gin.Context) {
	ctx := context.Background()
	studentIDStr := c.Param("studentId")

	studentID, err := uuid.Parse(studentIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid student ID", err)
		return
	}

	summary, err := h.service.GetAdminStudentGradeSummary(ctx, studentID)
	if err != nil {
		util.NotFoundError(c, "Student report not found")
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Student Grade Summary Fetched", summary)
}

func (h *AdminHandler) GetAdminStudentSubjectGrades(c *gin.Context) {
	ctx := context.Background()
	studentIDStr := c.Param("studentId")
	subjectIDStr := c.Param("subjectId")

	studentID, err := uuid.Parse(studentIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid student ID", err)
		return
	}

	subjectID, err := uuid.Parse(subjectIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid subject ID", err)
		return
	}

	details, err := h.service.GetAdminStudentSubjectGrades(ctx, studentID, subjectID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch student subject grades", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Student Subject Grades Fetched", details)
}
func (h *AdminHandler) ListAdjustmentRequests(c *gin.Context) {
	schoolID := getAdminSchoolID(c)
	requests, err := h.accountantService.ListFeeAdjustmentRequests(c.Request.Context(), schoolID)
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

func (h *AdminHandler) UpdateAdjustmentStatus(c *gin.Context) {
	var req struct {
		Status string `json:"status" binding:"required,oneof=approved rejected"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid status",
			Error:   err.Error(),
		})
		return
	}

	idStr := c.Param("id")
	adjustmentID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid adjustment ID",
		})
		return
	}

	schoolID := getAdminSchoolID(c)
	userID, _ := c.Get(middleware.UserIDKey)
	approverID := userID.(uuid.UUID)

	updated, err := h.service.UpdateFeeAdjustmentStatus(c.Request.Context(), schoolID, approverID, adjustmentID, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to update adjustment status",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Adjustment status updated successfully", updated)
}

func (h *AdminHandler) ListFeeStructures(c *gin.Context) {
	schoolID := getAdminSchoolID(c)
	structures, err := h.service.ListFeeStructures(c.Request.Context(), schoolID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to list fee structures",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Fee structures fetched successfully", structures)
}

func (h *AdminHandler) UpdateFeeStructureStatus(c *gin.Context) {
	var req struct {
		Status string `json:"status" binding:"required,oneof=approved rejected"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid status",
		})
		return
	}

	idStr := c.Param("id")
	structureID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ErrorResponse{
			Success: false,
			Message: "Invalid structure ID",
		})
		return
	}

	schoolID := getAdminSchoolID(c)

	updated, err := h.service.UpdateFeeStructureStatus(c.Request.Context(), schoolID, structureID, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrorResponse{
			Success: false,
			Message: "Failed to update fee structure status",
			Error:   err.Error(),
		})
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Fee structure status updated successfully", updated)
}
func (h *AdminHandler) GetAttendanceSettings(c *gin.Context) {
	ctx := context.Background()
	schoolID := getAdminSchoolID(c)

	settings, err := h.service.GetAttendanceSettings(ctx, schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch attendance settings", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Attendance Settings Fetched", settings)
}

func (h *AdminHandler) UpdateAttendanceSettings(c *gin.Context) {
	var req admin.UpdateAttendanceSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	ctx := context.Background()
	schoolID := getAdminSchoolID(c)

	err := h.service.UpdateAttendanceSettings(ctx, schoolID, req)
	if err != nil {
		util.InternalServerError(c, "Failed to update attendance settings", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Attendance Settings Updated", nil)
}

func getAdminSchoolID(c *gin.Context) uuid.UUID {
	val, _ := c.Get(middleware.SchoolIDKey)
	return val.(uuid.UUID)
}
