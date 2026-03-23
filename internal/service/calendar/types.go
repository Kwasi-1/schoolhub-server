package calendar

import (
	"time"

	"github.com/google/uuid"
)

type CalendarEvent struct {
	ID       uuid.UUID              `json:"id"`
	Title    string                 `json:"title"`
	Type     string                 `json:"type"` // 'assignment', 'quiz', 'exam', 'attendance', 'report_card', 'library', 'past_question', 'school_event', 'holiday'
	Date     time.Time              `json:"date"`
	EndDate  *time.Time             `json:"end_date,omitempty"`
	Source   string                 `json:"source"` // table name or module name
	Scope    EventScope             `json:"scope"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
	Color    string                 `json:"color,omitempty"`
}

type EventScope struct {
	ClassID   *uuid.UUID `json:"class_id,omitempty"`
	SubjectID *uuid.UUID `json:"subject_id,omitempty"`
	TeacherID *uuid.UUID `json:"teacher_id,omitempty"`
}

type GetEventsParams struct {
	SchoolID  uuid.UUID
	UserID    uuid.UUID
	Role      string
	StartDate time.Time
	EndDate   time.Time
}

type CreateManualEventRequest struct {
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time" binding:"required"`
	EndTime     time.Time `json:"end_time" binding:"required"`
	Category    string    `json:"category" binding:"required"`
	IsHoliday   bool      `json:"is_holiday"`
}

type UpdateManualEventRequest struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	StartTime   *time.Time `json:"start_time"`
	EndTime     *time.Time `json:"end_time"`
	Category    *string    `json:"category"`
	IsHoliday   *bool      `json:"is_holiday"`
}
