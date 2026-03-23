package attendance

import (
	"time"

	"github.com/google/uuid"
)

type CreateAttendanceSessionRequest struct {
	ClassInstanceID uuid.UUID  `json:"class_instance_id" binding:"required"`
	SubjectID       *uuid.UUID `json:"subject_id"`
	Date            time.Time  `json:"date" binding:"required"`
}

type MarkAttendanceRequest struct {
	SessionID uuid.UUID       `json:"session_id" binding:"required"`
	Records   []StudentRecord `json:"records" binding:"required"`
}

type StudentRecord struct {
	StudentID uuid.UUID `json:"student_id" binding:"required"`
	Status    string    `json:"status" binding:"required"`
	Remarks   string    `json:"remarks"`
}

type AttendanceSessionResponse struct {
	ID              uuid.UUID  `json:"id"`
	ClassInstanceID uuid.UUID  `json:"class_instance_id"`
	SubjectID       *uuid.UUID `json:"subject_id"`
	Date            time.Time  `json:"date"`
	InstructorID    uuid.UUID  `json:"instructor_id"`
	IsFinalized     bool       `json:"is_finalized"`
}

type AttendanceRecordResponse struct {
	ID               uuid.UUID `json:"id"`
	StudentID        uuid.UUID `json:"student_id"`
	StudentFirstName string    `json:"student_first_name"`
	StudentLastName  string    `json:"student_last_name"`
	StudentEmail     string    `json:"student_email"`
	Status           string    `json:"status"`
	Remarks          *string   `json:"remarks"`
}

type AttendanceSettings struct {
	Mode string `json:"mode"` // "subject" or "general"
}

type AttendanceStatItem struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

type StudentAttendanceStats struct {
	StudentID       uuid.UUID `json:"student_id"`
	FirstName       string    `json:"first_name"`
	LastName        string    `json:"last_name"`
	ClassCustomName *string   `json:"class_custom_name"`
	ClassName       string    `json:"class_name"`
	ClassCode       string    `json:"class_code"`
	PresentCount    int64     `json:"present_count"`
	AbsentCount     int64     `json:"absent_count"`
	LateCount       int64     `json:"late_count"`
	ExcusedCount    int64     `json:"excused_count"`
	TotalSessions   int64     `json:"total_sessions"`
}

type ClassDetailedAttendanceStats struct {
	TotalSessions int64                    `json:"total_sessions"`
	StudentStats  []StudentAttendanceStats `json:"student_stats"`
	OverallStats  []AttendanceStatItem     `json:"overall_stats"`
}
