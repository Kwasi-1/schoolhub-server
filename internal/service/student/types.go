package student

import "github.com/google/uuid"

// Dashboard
type DashboardItem struct {
	ID        uuid.UUID   `json:"id"`
	Title     string      `json:"title"`
	Type      string      `json:"type"` // "assignment" or "quiz"
	SubjectID uuid.UUID   `json:"subject_id"`
	Subject   string      `json:"subject"`
	DueDate   interface{} `json:"due_date"`
	Score     *float64    `json:"score"`
	MaxScore  float64     `json:"max_score"`
	Status    string      `json:"status"`
}

// Submissions
type SubmitAssignmentRequest struct {
	AssignmentID      string      `json:"assignment_id" binding:"required"`
	SubmissionContent string      `json:"submission_content"`
	Attachments       interface{} `json:"attachments"`
}

type SubmitQuizRequest struct {
	QuizID  string      `json:"quiz_id" binding:"required"`
	Answers interface{} `json:"answers" binding:"required"`
}

// Subject
type SubjectWithDetails struct {
	Subject          SubjectItem     `json:"subject"`
	RecentAssignment *AssignmentItem `json:"recentAssignment"`
	RecentQuiz       *QuizItem       `json:"recentQuiz"`
	Records          []RecordItem    `json:"records"`
}

type SubjectItem struct {
	ID               uuid.UUID `json:"id"`
	Name             string    `json:"name"`
	Description      *string   `json:"description"`
	TeacherFirstName *string   `json:"teacher_first_name"`
	TeacherLastName  *string   `json:"teacher_last_name"`
}

type AssignmentItem struct {
	ID                uuid.UUID `json:"id"`
	Title             string    `json:"title"`
	Description       string    `json:"description"`
	DueDate           string    `json:"due_date"`
	MaxScore          float64   `json:"max_score"`
	Status            string    `json:"status"`        // "published", etc.
	RecordStatus      string    `json:"record_status"` // "not_started", "in_progress", etc.
	VisibleToStudents bool      `json:"visible_to_students"`
}

type StudentQuizDetailResponse struct {
	ID                     uuid.UUID          `json:"_id"` // Frontend expects _id
	Title                  string             `json:"title"`
	Class                  ClassInfo          `json:"class"`
	Subject                SubjectSimpleInfo  `json:"subject"`
	Teacher                TeacherProfile     `json:"teacher"`
	Duration               int32              `json:"duration"`
	StartTime              string             `json:"start_time"`
	EndTime                string             `json:"end_time"`
	Type                   []string           `json:"type"`
	ShuffleQuestions       bool               `json:"shuffle_questions"`
	AllowRetake            bool               `json:"allow_retake"`
	AutoGrade              bool               `json:"auto_grade"`
	RevealAnswersAfterQuiz bool               `json:"reveal_answers_after_quiz"`
	NumberOfQuestions      int32              `json:"number_of_questions"`
	Submissions            int64              `json:"submissions"` // You might need to calc this
	Graded                 int64              `json:"graded"`      // You might need to calc this
	Status                 string             `json:"status"`
	Linear                 bool               `json:"linear"`
	Questions              []QuizQuestionItem `json:"questions"`
}

type TeacherProfile struct {
	ID   uuid.UUID `json:"id"`
	Info UserInfo  `json:"info"`
}

type QuizQuestionItem struct {
	ID            string   `json:"_id"` // Frontend uses _id for questions
	Title         string   `json:"title"`
	Type          string   `json:"type"`
	Options       []string `json:"options"`
	CorrectOption []string `json:"correctOption"`
	Points        int32    `json:"points"` // Frontend uses number
}

// Keeping QuizItem for list view if needed, or we can unify?
// The list view uses QuizItem which is lighter.
type QuizItem struct {
	ID           uuid.UUID `json:"id"`
	SubjectName  string    `json:"subject_name"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	EndTime      string    `json:"end_time"`
	Duration     int32     `json:"duration"`
	RecordStatus string    `json:"record_status"`
	Status       string    `json:"status"`
	Score        *float64  `json:"score"`
}

type RecordItem struct {
	ID          uuid.UUID   `json:"id"`
	SubjectID   uuid.UUID   `json:"subject_id"`
	Score       *float64    `json:"score"`
	MaxScore    float64     `json:"max_score"`
	Type        string      `json:"type"` // "quiz" or "assignment"
	SubmittedAt interface{} `json:"submitted_at"`
}

type ResourceItem struct {
	ID          uuid.UUID   `json:"_id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	URL         string      `json:"url"`
	Type        string      `json:"type"`
	Size        float64     `json:"size"`
	CreatedAt   string      `json:"createdAt"`
	UpdatedAt   string      `json:"updatedAt"`
	Subject     SubjectItem `json:"subject"`
	Class       ClassInfo   `json:"class"`
}

type ClassInfo struct {
	ID   uuid.UUID `json:"id"`
	Code string    `json:"code"`
	Name string    `json:"name"`
}

// Student Courses List
type SubjectsListResponse struct {
	Subjects         []StudentSubjectItem `json:"subjects"`
	NumberOfStudents int64                `json:"numberOfStudents"`
}

type StudentSubjectItem struct {
	ID          uuid.UUID   `json:"id"`
	Name        string      `json:"name"`
	Description *string     `json:"description"`
	Teacher     TeacherInfo `json:"teacher"`
}

type TeacherInfo struct {
	Info UserInfo `json:"info"`
}

type UserInfo struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Avatar    string `json:"avatar"`
}

// Student Assignments List
type StudentAssignmentItem struct {
	ID           uuid.UUID         `json:"id"`
	Title        string            `json:"title"`
	DueDate      string            `json:"due_date"`
	Subject      SubjectSimpleInfo `json:"subject"`
	RecordStatus string            `json:"record_status"`
	Status       string            `json:"status"`
}

type SubjectSimpleInfo struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type StudentAssignmentDetailResponse struct {
	Assignment AssignmentDetail            `json:"assignment"`
	Record     *AssignmentSubmissionRecord `json:"record"`
}

type AssignmentDetail struct {
	ID                uuid.UUID         `json:"id"`
	Title             string            `json:"title"`
	Description       string            `json:"description"`
	DueDate           string            `json:"due_date"`
	MaxScore          float64           `json:"max_score"`
	Status            string            `json:"status"`
	VisibleToStudents bool              `json:"visible_to_students"`
	ResubmissionLimit int32             `json:"resubmission_limit"`
	Subject           SubjectSimpleInfo `json:"subject"`
	Attachment        *AttachmentInfo   `json:"attachment"`
}

type AttachmentInfo struct {
	URL string `json:"url"`
}

type AssignmentSubmissionRecord struct {
	ID           uuid.UUID        `json:"id"`
	Attachments  []AttachmentItem `json:"attachments"`
	TextResponse string           `json:"text_response"`
	Status       string           `json:"status"`
	Feedback     string           `json:"feedback"`
	Scores       []float64        `json:"scores"`
}

type AttachmentItem struct {
	Name string  `json:"name"`
	URL  string  `json:"url"`
	Size float64 `json:"size"`
	Type string  `json:"type"`
}

// Grades Records
type StudentGradeRecord struct {
	ID        uuid.UUID         `json:"id"`
	Source    GradeSource       `json:"source"`
	Subject   SubjectSimpleInfo `json:"subject"`
	Scores    []float64         `json:"scores"`
	MaxScore  float64           `json:"max_score"`
	Status    string            `json:"status"`
	UpdatedAt string            `json:"updated_at"`
	Feedback  string            `json:"feedback,omitempty"`
}

type GradeSource struct {
	ID    uuid.UUID `json:"_id"`
	Title string    `json:"title"`
	Type  string    `json:"type"`
}

type GetStudentRecordsResponse struct {
	Records  []StudentGradeRecord `json:"records"`
	Subjects []SubjectSimpleInfo  `json:"subjects"`
}

type StudentProfile struct {
	ID              uuid.UUID `json:"id"`
	UserID          uuid.UUID `json:"user_id"`
	ClassInstanceID uuid.UUID `json:"class_instance_id"`
	FirstName       string    `json:"first_name"`
	LastName        string    `json:"last_name"`
	Email           *string   `json:"email"`
}
