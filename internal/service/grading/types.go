package grading

import (
	"time"

	"github.com/google/uuid"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

type GradingStructureResponse struct {
	ID              uuid.UUID                  `json:"id"`
	ClassInstanceID uuid.UUID                  `json:"class_instance_id"`
	SubjectID       uuid.UUID                  `json:"subject_id"`
	IsLocked        bool                       `json:"is_locked"`
	Components      []GradingComponentResponse `json:"components"`
	CreatedAt       time.Time                  `json:"created_at"`
	UpdatedAt       time.Time                  `json:"updated_at"`
}

type GradingComponentResponse struct {
	ID                 uuid.UUID               `json:"id"`
	GradingStructureID uuid.UUID               `json:"grading_structure_id"`
	ComponentName      string                  `json:"component_name"`
	Type               db.GradingComponentType `json:"type"`
	Weighting          string                  `json:"weighting"`
	MaxScore           string                  `json:"max_score"`
	IsManual           bool                    `json:"is_manual"`
	CreatedAt          time.Time               `json:"created_at"`
	UpdatedAt          time.Time               `json:"updated_at"`
}

type CreateGradingStructureRequest struct {
	ClassInstanceID uuid.UUID                `json:"class_instance_id" binding:"required"`
	SubjectID       uuid.UUID                `json:"subject_id" binding:"required"`
	Components      []CreateComponentRequest `json:"components" binding:"required,dive"`
}

type BatchCreateGradingStructureRequest struct {
	ClassInstanceIDs []uuid.UUID              `json:"class_instance_ids" binding:"required"`
	SubjectIDs       []uuid.UUID              `json:"subject_ids" binding:"required"`
	Components       []CreateComponentRequest `json:"components" binding:"required,dive"`
}

type CreateComponentRequest struct {
	ComponentName string                  `json:"component_name" binding:"required"`
	Type          db.GradingComponentType `json:"type" binding:"required"`
	Weighting     float64                 `json:"weighting"`
	MaxScore      float64                 `json:"max_score"`
	IsManual      bool                    `json:"is_manual"`
}

type ManualGradeRequest struct {
	StudentID uuid.UUID `json:"student_id" binding:"required"`
	Score     float64   `json:"score"`
}

type BatchManualGradeRequest struct {
	GradingComponentID uuid.UUID            `json:"grading_component_id" binding:"required"`
	Grades             []ManualGradeRequest `json:"grades" binding:"required,dive"`
}

type StudentGradeDetail struct {
	StudentID          uuid.UUID        `json:"student_id"`
	StudentName        string           `json:"student_name"`
	StudentCustomID    string           `json:"student_custom_id"`
	ComponentScores    []ComponentScore `json:"component_scores"`
	ClassScore         float64          `json:"class_score"`
	ExamScore          float64          `json:"exam_score"`
	TotalWeightedScore float64          `json:"total_weighted_score"`
}

type ComponentScore struct {
	ComponentName string  `json:"component_name"`
	Type          string  `json:"type"`
	RawScore      float64 `json:"raw_score"`
	MaxScore      float64 `json:"max_score"`
	Weighting     float64 `json:"weighting"`
	WeightedScore float64 `json:"weighted_score"`
}

type ManualGradeResponse struct {
	GradingComponentID uuid.UUID `json:"grading_component_id"`
	StudentID          uuid.UUID `json:"student_id"`
	StudentName        string    `json:"student_name"`
	StudentCustomID    string    `json:"student_custom_id"`
	Score              float64   `json:"score"`
	UpdatedAt          time.Time `json:"updated_at"`
}
