package report_card

import (
	"time"

	"github.com/google/uuid"
	"github.com/mhilson/scholarhub-backend/internal/service/grading"
)

type ReportCardResponse struct {
	ID             uuid.UUID              `json:"id"`
	StudentID      uuid.UUID              `json:"student_id"`
	StudentName    string                 `json:"student_name"`
	ClassID        uuid.UUID              `json:"class_id"`
	ClassName      string                 `json:"class_name"`
	TermID         uuid.UUID              `json:"term_id"`
	TermName       string                 `json:"term_name"`
	AcademicYear   string                 `json:"academic_year"`
	SubjectGrades  []SubjectGradeResponse `json:"subject_grades"`
	OverallAverage float64                `json:"overall_average"`
	OverallGrade   string                 `json:"overall_grade"`
	Rank           int                    `json:"rank"`
	TotalStudents  int                    `json:"total_students"`
	DaysPresent    int                    `json:"days_present"`
	TotalDays      int                    `json:"total_days"`
	Status         string                 `json:"status"`
	AdminRemarks   string                 `json:"admin_remarks"`
	HeadRemarks    string                 `json:"head_remarks"`
	PublishedAt    *time.Time             `json:"published_at,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

type SubjectGradeResponse struct {
	SubjectID       uuid.UUID                   `json:"subject_id"`
	SubjectName     string                      `json:"subject_name"`
	TotalScore      float64                     `json:"score"`
	Grade           string                      `json:"grade"`
	Remarks         string                      `json:"remark"`
	ClassAverage    float64                     `json:"class_average"`
	SubjectPosition int                         `json:"subject_position"`
	TeacherName     string                      `json:"teacher_name"`
	Detail          *grading.StudentGradeDetail `json:"detail,omitempty"`
}

type GenerateReportCardRequest struct {
	ClassInstanceID *uuid.UUID `json:"class_instance_id"`
	TermID          uuid.UUID  `json:"term_id" binding:"required"`
}

type PublishReportCardsRequest struct {
	TermID          uuid.UUID  `json:"term_id" binding:"required"`
	ClassInstanceID *uuid.UUID `json:"class_instance_id"`
}

type SummarizedReportCardResponse struct {
	ID             uuid.UUID `json:"id"`
	StudentID      uuid.UUID `json:"student_id"`
	StudentName    string    `json:"student_name"`
	ClassID        uuid.UUID `json:"class_id"`
	ClassName      string    `json:"class_name"`
	TermID         uuid.UUID `json:"term_id"`
	OverallAverage float64   `json:"overall_average"`
	OverallGrade   string    `json:"overall_grade"`
	Rank           int       `json:"rank"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type UpdateReportCardRemarksRequest struct {
	AdminRemarks *string `json:"admin_remarks"`
	HeadRemarks  *string `json:"head_remarks"`
}

type UpdateSubjectGradeRemarksRequest struct {
	Remarks string `json:"remarks" binding:"required"`
}
