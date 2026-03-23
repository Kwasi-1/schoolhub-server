package teacher

import (
	"github.com/google/uuid"
)

// Dashboard
type DashboardResponse struct {
	Subjects    int64 `json:"subjects"`
	Quizzes     int64 `json:"quizzes"`
	Classes     int64 `json:"classes"`
	Assignments int64 `json:"assignments"`
}

// Assignment
type SubjectInfo struct {
	Name        string `json:"name"`
	Students    int64  `json:"students"`
	Description string `json:"description"`
	ClassCode   string `json:"classCode"`
}

type SubjectManagementInfo struct {
	Subject     SubjectInfo             `json:"subject"`
	Assignments []SubjectAssignmentItem `json:"assignments"`
	Quizzes     []SubjectQuizItem       `json:"quizzes"`
	Materials   []SubjectMaterialItem   `json:"materials"`
}

type SubjectAssignmentItem struct {
	ID          uuid.UUID `json:"_id"` // Frontend uses _id for assignment items in subject view too?
	Title       string    `json:"title"`
	DueDate     string    `json:"dueDate"`
	Submissions int64     `json:"submissions"`
	MaxScore    float64   `json:"maxScore"`
}

type SubjectQuizItem struct {
	ID                uuid.UUID `json:"_id"` // Frontend uses _id for quizzes
	Title             string    `json:"title"`
	EndTime           string    `json:"end_time"`
	Submissions       int64     `json:"submissions"`
	NumberOfQuestions int32     `json:"number_of_questions"`
}

type SubjectMaterialItem struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Type      string    `json:"type"`
	URL       string    `json:"url"`
	CreatedAt string    `json:"created_at"`
}

type CreateAssignmentRequest struct {
	Title               string      `json:"title" binding:"required"`
	MaxScore            float64     `json:"max_score" binding:"required"`
	DueDate             string      `json:"due_date" binding:"required"`
	Status              string      `json:"status"`
	Description         string      `json:"description" binding:"required"`
	AllowLateSubmission bool        `json:"allow_late_submission"`
	VisibleToStudents   bool        `json:"visible_to_students"`
	ResubmissionLimit   int32       `json:"resubmission_limit"`
	Attachments         interface{} `json:"attachments"`
	SubjectID           string      `json:"subject_id" binding:"required"`
}

type UpdateAssignmentRequest struct {
	Title               string      `json:"title"`
	MaxScore            float64     `json:"max_score"`
	DueDate             string      `json:"due_date"`
	Status              string      `json:"status"`
	Description         string      `json:"description"`
	AllowLateSubmission *bool       `json:"allow_late_submission"`
	VisibleToStudents   *bool       `json:"visible_to_students"`
	ResubmissionLimit   *int32      `json:"resubmission_limit"`
	Attachments         interface{} `json:"attachments"`
}

type GradeStudentRequest struct {
	SubmissionID string  `json:"submission_id"`
	Score        float64 `json:"score" binding:"required"`
	Feedback     string  `json:"feedback"`
}

// Quiz
type CreateQuizRequest struct {
	Title                  string      `json:"title" binding:"required"`
	Duration               int32       `json:"duration" binding:"required"`
	Type                   []string    `json:"type"`
	StartTime              string      `json:"start_time" binding:"required"`
	EndTime                string      `json:"end_time" binding:"required"`
	AllowRetake            bool        `json:"allow_retake"`
	AutoGrade              bool        `json:"auto_grade"`
	RevealAnswersAfterQuiz bool        `json:"reveal_answers_after_quiz"`
	ShuffleQuestions       bool        `json:"shuffle_questions"`
	NumberOfQuestions      int32       `json:"number_of_questions" binding:"required"`
	Status                 string      `json:"status"`
	ResubmissionLimit      int32       `json:"resubmission_limit"`
	Questions              interface{} `json:"questions"`
	SubjectID              string      `json:"subject_id" binding:"required"`
	Linear                 bool        `json:"linear"`
}

type UpdateQuizRequest struct {
	Title                  string      `json:"title"`
	Duration               int32       `json:"duration"`
	Type                   []string    `json:"type"`
	StartTime              string      `json:"start_time"`
	EndTime                string      `json:"end_time"`
	AllowRetake            *bool       `json:"allow_retake"`
	AutoGrade              *bool       `json:"auto_grade"`
	RevealAnswersAfterQuiz *bool       `json:"reveal_answers_after_quiz"`
	ShuffleQuestions       *bool       `json:"shuffle_questions"`
	NumberOfQuestions      *int32      `json:"number_of_questions"`
	Status                 string      `json:"status"`
	ResubmissionLimit      *int32      `json:"resubmission_limit"`
	Questions              interface{} `json:"questions"`
	Linear                 *bool       `json:"linear"`
}

// Resource
type CreateResourceRequest struct {
	Title           string  `json:"title" binding:"required"`
	Description     string  `json:"description" binding:"required"`
	URL             string  `json:"url" binding:"required"`
	Type            string  `json:"type" binding:"required"`
	Size            float64 `json:"size"`
	Thumbnail       string  `json:"thumbnail"`
	SubjectID       string  `json:"subject_id" binding:"required"`
	ClassInstanceID string  `json:"class_instance_id" binding:"required"`
}

type UpdateResourceRequest struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	URL         string  `json:"url"`
	Type        string  `json:"type"`
	Size        float64 `json:"size"`
	Thumbnail   string  `json:"thumbnail"`
}

// Grades
type GetSubjectGradesRequest struct {
	SubjectID string `json:"subjectId" binding:"required"`
	ClassID   string `json:"classId" binding:"required"`
}

type GetStudentSubjectGradesRequest struct {
	SubjectID string `json:"subjectId" binding:"required"`
	StudentID string `json:"studentId" binding:"required"`
}

// Classes
type ClassWithDetails struct {
	ID           uuid.UUID `json:"id"`
	CustomName   *string   `json:"custom_name"`
	ClassCode    string    `json:"class_code"`
	Name         *string   `json:"name"`
	Grade        string    `json:"grade"`
	TermName     string    `json:"term_name"`
	AcademicYear string    `json:"academic_year"`
	StudentCount int64     `json:"studentCount"`
	Assignments  int64     `json:"assignments"`
	Quizzes      int64     `json:"quizzes"`
}

type SubjectItem struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Code string    `json:"code"`
}

type AssignmentResponse struct {
	ID                  uuid.UUID   `json:"id"`
	Title               string      `json:"title"`
	MaxScore            float64     `json:"max_score"`
	DueDate             string      `json:"due_date"`
	Status              string      `json:"status"`
	Description         string      `json:"description"`
	AllowLateSubmission bool        `json:"allow_late_submission"`
	VisibleToStudents   bool        `json:"visible_to_students"`
	ResubmissionLimit   *int32      `json:"resubmission_limit"`
	Attachments         interface{} `json:"attachments"`
	SubjectID           uuid.UUID   `json:"subject_id"`
	Class               ClassItem   `json:"class"`
	Subject             SubjectItem `json:"subject"`
	Submissions         int64       `json:"submissions"`
	CreatedAt           string      `json:"created_at"`
	UpdatedAt           string      `json:"updated_at"`
}

type ClassSubjectsResponse struct {
	ID            uuid.UUID     `json:"id"`
	ClassCode     string        `json:"classCode"`
	ClassSubjects []SubjectItem `json:"classSubjects"`
}

type ClassSubjectDetail struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Assignments int64     `json:"assignments"`
	Quizzes     int64     `json:"quizzes"`
}

type QuizResponse struct {
	ID                     uuid.UUID   `json:"id"`
	Title                  string      `json:"title"`
	Duration               int32       `json:"duration"`
	Type                   []string    `json:"type"`
	StartTime              string      `json:"start_time"`
	EndTime                string      `json:"end_time"`
	AllowRetake            bool        `json:"allow_retake"`
	AutoGrade              bool        `json:"auto_grade"`
	RevealAnswersAfterQuiz bool        `json:"reveal_answers_after_quiz"`
	ShuffleQuestions       bool        `json:"shuffle_questions"`
	NumberOfQuestions      int32       `json:"number_of_questions"`
	Status                 interface{} `json:"status"`
	ResubmissionLimit      *int32      `json:"resubmission_limit"`
	Questions              interface{} `json:"questions"`
	SubjectID              uuid.UUID   `json:"subject_id"`
	Class                  ClassItem   `json:"class"`
	Subject                SubjectItem `json:"subject"`
	Submissions            int64       `json:"submissions"`
	CreatedAt              string      `json:"created_at"`
	UpdatedAt              string      `json:"updated_at"`
}

type ClassItem struct {
	ID   uuid.UUID `json:"_id"`
	Code string    `json:"code"`
}

type QuizGradingResponse struct {
	Quiz           QuizResponse           `json:"quiz"`
	AllSubmissions []QuizSubmissionRecord `json:"allSubmissions"`
}

type StudentSimpleInfo struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
}

type StudentRecordInfo struct {
	Info StudentSimpleInfo `json:"info"`
}

type QuizSubmissionRecord struct {
	ID          uuid.UUID         `json:"id"`
	Student     StudentRecordInfo `json:"student"`
	Status      string            `json:"status"`
	SubmittedAt string            `json:"submitted_at"`
	Scores      []float64         `json:"scores"`
	Feedback    string            `json:"feedback"`
	SourceID    uuid.UUID         `json:"source_id"` // quiz_id
}

type AssignmentGradingResponse struct {
	Assignment     AssignmentResponse           `json:"assignment"`
	AllSubmissions []AssignmentSubmissionRecord `json:"allSubmissions"`
}

type AssignmentSubmissionRecord struct {
	ID          uuid.UUID         `json:"id"`
	Student     StudentRecordInfo `json:"student"`
	Status      string            `json:"status"`
	SubmittedAt string            `json:"submitted_at"`
	Scores      []float64         `json:"scores"`
	Feedback    string            `json:"feedback"`
	SourceID    uuid.UUID         `json:"source_id"` // assignment_id
	Attachments []AttachmentItem  `json:"attachments"`
}

type AttachmentItem struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Type string `json:"type"`
	Size int64  `json:"size"`
}
