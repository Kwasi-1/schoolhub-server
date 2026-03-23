package past_questions

import (
	"github.com/google/uuid"
)

// Exam Types
type CreateExamTypeRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type ExamTypeResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
}

// Subjects
type CreateSubjectRequest struct {
	Name       string `json:"name" binding:"required"`
	ExamTypeID string `json:"exam_type_id" binding:"required"`
}

type SubjectResponse struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	ExamTypeID uuid.UUID `json:"exam_type_id"`
}

// Topics
type CreateTopicRequest struct {
	Name      string `json:"name" binding:"required"`
	SubjectID string `json:"subject_id" binding:"required"`
}

type TopicResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	SubjectID uuid.UUID `json:"subject_id"`
}

// Years
type CreateYearRequest struct {
	Year       int32  `json:"year" binding:"required"`
	ExamTypeID string `json:"exam_type_id" binding:"required"`
}

type YearResponse struct {
	ID         uuid.UUID `json:"id"`
	Year       int32     `json:"year"`
	ExamTypeID uuid.UUID `json:"exam_type_id"`
}

// Questions
type CreateQuestionRequest struct {
	QuestionText    string   `json:"question_text" binding:"required"`
	QuestionType    string   `json:"question_type" binding:"required,oneof=multiple_choice true_false multiple_answers essay"`
	Options         []string `json:"options"`
	CorrectOptions  []string `json:"correct_options"`
	Points          int32    `json:"points"`
	ImageURL        string   `json:"image_url"`
	Explanation     string   `json:"explanation"`
	TopicID         string   `json:"topic_id"`
	YearID          string   `json:"year_id"`
	Year            string   `json:"year"` // e.g. "2024"
	SubjectID       string   `json:"subject_id" binding:"required"`
	ExamTypeID      string   `json:"exam_type_id" binding:"required"`
	QuestionNumber  int32    `json:"question_number"`
	QuestionSubPart string   `json:"question_subpart"`
}

type UpdateQuestionRequest struct {
	QuestionText    *string   `json:"question_text"`
	QuestionType    *string   `json:"question_type"`
	Options         *[]string `json:"options"`
	CorrectOptions  *[]string `json:"correct_options"`
	Points          *int32    `json:"points"`
	ImageURL        *string   `json:"image_url"`
	Explanation     *string   `json:"explanation"`
	TopicID         *string   `json:"topic_id"`
	YearID          *string   `json:"year_id"`
	SubjectID       *string   `json:"subject_id"`
	ExamTypeID      *string   `json:"exam_type_id"`
	QuestionNumber  *int32    `json:"question_number"`
	QuestionSubPart *string   `json:"question_subpart"`
}

type QuestionResponse struct {
	ID              uuid.UUID `json:"id"`
	QuestionText    string    `json:"question_text"`
	QuestionType    string    `json:"question_type"`
	Options         []string  `json:"options"`
	CorrectOptions  []string  `json:"correct_options,omitempty"` // Hidden for students during test
	Points          int32     `json:"points"`
	ImageURL        string    `json:"image_url,omitempty"`
	Explanation     string    `json:"explanation,omitempty"` // Hidden for students during test
	TopicID         uuid.UUID `json:"topic_id"`
	YearID          uuid.UUID `json:"year_id"`
	SubjectID       uuid.UUID `json:"subject_id"`
	ExamTypeID      uuid.UUID `json:"exam_type_id"`
	IsActive        bool      `json:"is_active"`
	QuestionNumber  int32     `json:"question_number"`
	QuestionSubPart string    `json:"question_subpart"`
}

type QuestionFilter struct {
	ExamTypeID    string   `form:"exam_type_id"`
	SubjectID     string   `form:"subject_id"`
	YearID        string   `form:"year_id"`
	YearIDs       []string `form:"year_ids"`
	TopicID       string   `form:"topic_id"`
	TopicIDs      []string `form:"topic_ids"`
	QuestionTypes []string `form:"question_types"`
	Search        string   `form:"search"`
	Limit         int32    `form:"limit"`
}

// Practice Session
type CreatePracticeSessionRequest struct {
	ExamTypeID    string   `json:"exam_type_id" binding:"required"`
	SubjectID     string   `json:"subject_id" binding:"required"`
	YearIDs       []string `json:"year_ids"`       // Multi-select or empty for All
	TopicIDs      []string `json:"topic_ids"`      // Multi-select or empty for All
	QuestionTypes []string `json:"question_types"` // e.g. ["multiple_choice", "essay"]
	QuestionCount int32    `json:"question_count" binding:"required,min=1,max=50"`
	TimerLimit    int32    `json:"timer_limit"` // In minutes, 0 or null for untimed
}

type SubmitPracticeRequest struct {
	Answers []SubmitAnswerItem `json:"answers" binding:"required"`
}

type SubmitAnswerItem struct {
	QuestionID string   `json:"question_id" binding:"required"`
	Answer     []string `json:"answer"` // For MCQ/Multiple Answers
}

type PracticeSessionResponse struct {
	ID             uuid.UUID                `json:"id"`
	ExamTypeID     uuid.UUID                `json:"exam_type_id"`
	SubjectID      uuid.UUID                `json:"subject_id"`
	SubjectName    string                   `json:"subject_name,omitempty"`
	ExamTypeName   string                   `json:"exam_type_name,omitempty"`
	StartTime      string                   `json:"start_time"`
	EndTime        string                   `json:"end_time,omitempty"`
	TotalQuestions int32                    `json:"total_questions"`
	Score          float64                  `json:"score"`
	Status         string                   `json:"status"`
	TimerLimit     int32                    `json:"timer_limit"`
	Questions      []QuestionResponse       `json:"questions,omitempty"` // For taking the test
	Answers        []PracticeAnswerResponse `json:"answers,omitempty"`   // For review
}

type PracticeAnswerResponse struct {
	QuestionID    uuid.UUID `json:"question_id"`
	StudentAnswer []string  `json:"student_answer"`
	IsCorrect     bool      `json:"is_correct"`
	ScoreAwarded  float64   `json:"score_awarded"`
	CorrectAnswer []string  `json:"correct_answer"` // Revealed after submission
	Explanation   string    `json:"explanation"`    // Revealed after submission
}
