package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/service/attendance"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type AttendanceHandler struct {
	service *attendance.Service
}

func NewAttendanceHandler(service *attendance.Service) *AttendanceHandler {
	return &AttendanceHandler{
		service: service,
	}
}

func (h *AttendanceHandler) CreateSession(c *gin.Context) {
	var req attendance.CreateAttendanceSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	schoolID := c.MustGet(middleware.SchoolIDKey).(uuid.UUID)
	instructorID, ok := c.Get(middleware.TeacherIDKey)
	if !ok {
		util.ForbiddenError(c, "Only teachers can create attendance sessions")
		return
	}

	session, err := h.service.CreateAttendanceSession(context.Background(), schoolID, instructorID.(uuid.UUID), req)
	if err != nil {
		util.InternalServerError(c, "Failed to create attendance session", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Session Created", session)
}

func (h *AttendanceHandler) MarkAttendance(c *gin.Context) {
	var req attendance.MarkAttendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequestError(c, "Invalid request body", err)
		return
	}

	userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
	role := c.MustGet(middleware.UserRoleKey).(string)

	var instructorID uuid.UUID
	if role == "teacher" {
		instructorID = c.MustGet(middleware.TeacherIDKey).(uuid.UUID)
	}

	err := h.service.MarkAttendance(context.Background(), userID, role, instructorID, req)
	if err != nil {
		if err == attendance.ErrSessionFinalized || err == attendance.ErrTeacherEditRestricted || err == attendance.ErrNoPermission {
			util.ForbiddenError(c, err.Error())
			return
		}
		util.InternalServerError(c, "Failed to mark attendance", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Attendance Marked", nil)
}

func (h *AttendanceHandler) GetSessionRecords(c *gin.Context) {
	sessionIDStr := c.Param("id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid session ID", err)
		return
	}

	records, err := h.service.GetAttendanceRecordsBySession(context.Background(), sessionID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch records", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Records Fetched", records)
}

func (h *AttendanceHandler) GetStudentHistory(c *gin.Context) {
	studentIDStr := c.Param("studentId")
	studentID, err := uuid.Parse(studentIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid student ID", err)
		return
	}

	history, err := h.service.GetStudentAttendanceHistory(context.Background(), studentID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch history", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "History Fetched", history)
}

func (h *AttendanceHandler) FinalizeSession(c *gin.Context) {
	sessionIDStr := c.Param("id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		util.BadRequestError(c, "Invalid session ID", err)
		return
	}

	session, err := h.service.FinalizeSession(context.Background(), sessionID)
	if err != nil {
		util.InternalServerError(c, "Failed to finalize session", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Session Finalized", session)
}

func (h *AttendanceHandler) GetStats(c *gin.Context) {
	classIDStr := c.Query("class_instance_id")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	schoolID := c.MustGet(middleware.SchoolIDKey).(uuid.UUID)

	var classID uuid.UUID
	var err error
	if classIDStr == "all" || classIDStr == "" {
		classID = uuid.Nil
	} else {
		classID, err = uuid.Parse(classIDStr)
		if err != nil {
			util.BadRequestError(c, "Invalid class ID", err)
			return
		}
	}

	startDate, err := time.Parse(time.RFC3339, startDateStr)
	if err != nil {
		startDate = time.Now().AddDate(0, -1, 0)
	}
	endDate, err := time.Parse(time.RFC3339, endDateStr)
	if err != nil {
		now := time.Now()
		endDate = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location())
	}

	stats, err := h.service.GetAttendanceStats(context.Background(), schoolID, classID, startDate, endDate)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch stats", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Stats Fetched", stats)
}

func (h *AttendanceHandler) GetSettings(c *gin.Context) {
	ctx := context.Background()
	schoolID := c.MustGet(middleware.SchoolIDKey).(uuid.UUID)

	settings, err := h.service.GetAttendanceSettings(ctx, schoolID)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch attendance settings", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Attendance Settings Fetched", settings)
}

func (h *AttendanceHandler) GetDetailedStats(c *gin.Context) {
	classIDStr := c.Query("class_instance_id")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	schoolID := c.MustGet(middleware.SchoolIDKey).(uuid.UUID)

	var classID uuid.UUID
	var err error
	if classIDStr == "all" || classIDStr == "" {
		classID = uuid.Nil
	} else {
		classID, err = uuid.Parse(classIDStr)
		if err != nil {
			util.BadRequestError(c, "Invalid class ID", err)
			return
		}
	}

	startDate, err := time.Parse(time.RFC3339, startDateStr)
	if err != nil {
		startDate = time.Now().AddDate(0, -1, 0)
	}
	endDate, err := time.Parse(time.RFC3339, endDateStr)
	if err != nil {
		now := time.Now()
		endDate = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location())
	}

	stats, err := h.service.GetDetailedAttendanceStats(context.Background(), schoolID, classID, startDate, endDate)
	if err != nil {
		util.InternalServerError(c, "Failed to fetch detailed stats", err)
		return
	}

	util.SuccessResponse(c, http.StatusOK, "Detailed Stats Fetched", stats)
}
