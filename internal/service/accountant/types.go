package accountant

import (
	"github.com/google/uuid"
)

type CreateFeeStructureRequest struct {
	Name           string   `json:"name" binding:"required"`
	Amount         float64  `json:"amount" binding:"required"`
	Description    string   `json:"description"`
	Type           string   `json:"type" binding:"required,oneof=tuition exam transport activity other"`
	ClassIDs       []string `json:"class_ids" binding:"omitempty"` // Optional array
	AcademicYearID string   `json:"academic_year_id" binding:"required,uuid"`
	TermID         string   `json:"term_id" binding:"required,uuid"`
}

type UpdateFeeStructureRequest struct {
	Name        *string  `json:"name"`
	Amount      *float64 `json:"amount"`
	Description *string  `json:"description"`
	Type        *string  `json:"type"`
	ClassID     *string  `json:"class_id" binding:"omitempty,uuid"`
	TermID      *string  `json:"term_id" binding:"omitempty,uuid"`
}

type AssignFeeRequest struct {
	StudentID      string  `json:"student_id" binding:"required,uuid"`
	FeeStructureID string  `json:"fee_structure_id" binding:"required,uuid"`
	AmountDue      float64 `json:"amount_due"` // Optional override
}

type RecordPaymentRequest struct {
	StudentID string  `json:"student_id" binding:"required,uuid"`
	Amount    float64 `json:"amount" binding:"required"`
	Method    string  `json:"method" binding:"required,oneof=cash bank_transfer mobile_money online cheque other"`
	Reference string  `json:"reference"`
	Notes     string  `json:"notes"`
}

type DashboardStats struct {
	TotalCollected float64 `json:"total_collected"`
	TotalPending   float64 `json:"total_pending"`
}

type CreateFeeAdjustmentRequest struct {
	StudentIDs     []string `json:"student_ids" binding:"required,min=1"`
	FeeStructureID string   `json:"fee_structure_id" binding:"required,uuid"`
	AdjustmentType string   `json:"adjustment_type" binding:"required,oneof=waiver scholarship correction other"`
	Amount         float64  `json:"amount" binding:"required"`
	Notes          string   `json:"notes"`
}

type UnpaidStudentResponse struct {
	StudentID       uuid.UUID `json:"student_id"`
	FirstName       string    `json:"first_name"`
	LastName        string    `json:"last_name"`
	StudentCustomID *string   `json:"student_custom_id"`
	ClassCode       string    `json:"class_code"`
	TotalUnpaid     float64   `json:"total_unpaid"`
}

type FinancialSummaryResponse struct {
	FeeType     string  `json:"fee_type"`
	TotalAmount float64 `json:"total_amount"`
}

type FeeStructureResponse struct {
	ID               uuid.UUID  `json:"id"`
	Name             string     `json:"name"`
	Amount           float64    `json:"amount"`
	Description      *string    `json:"description"`
	Type             string     `json:"type"`
	ClassID          *uuid.UUID `json:"class_id,omitempty"`
	ClassName        *string    `json:"class_name,omitempty"`
	ClassCode        *string    `json:"class_code,omitempty"`
	AcademicYearID   uuid.UUID  `json:"academic_year_id"`
	AcademicYearName string     `json:"academic_year_name"`
	TermID           uuid.UUID  `json:"term_id"`
	TermName         string     `json:"term_name"`
	Status           string     `json:"status"`
}

type PaymentResponse struct {
	ID              uuid.UUID `json:"id"`
	StudentID       uuid.UUID `json:"student_id"`
	StudentName     string    `json:"student_name"`
	StudentCustomID *string   `json:"student_custom_id"`
	ClassCode       string    `json:"class_code"`
	Amount          float64   `json:"amount"`
	Method          string    `json:"method"`
	Reference       *string   `json:"reference"`
	Status          string    `json:"status"`
	TransactionDate string    `json:"transaction_date"`
	Notes           *string   `json:"notes"`
}

type FeeAdjustmentRequestResponse struct {
	ID                 uuid.UUID  `json:"id"`
	StudentID          uuid.UUID  `json:"student_id"`
	StudentFirstName   string     `json:"student_first_name"`
	StudentLastName    string     `json:"student_last_name"`
	StudentCustomID    *string    `json:"student_custom_id"`
	FeeStructureID     uuid.UUID  `json:"fee_structure_id"`
	RequesterID        uuid.UUID  `json:"requester_id"`
	RequesterFirstName string     `json:"requester_first_name"`
	RequesterLastName  string     `json:"requester_last_name"`
	ApproverID         *uuid.UUID `json:"approver_id,omitempty"`
	ApproverFirstName  *string    `json:"approver_first_name,omitempty"`
	ApproverLastName   *string    `json:"approver_last_name,omitempty"`
	AdjustmentType     string     `json:"adjustment_type"`
	Amount             float64    `json:"amount"`
	Notes              *string    `json:"notes"`
	Status             string     `json:"status"`
	CreatedAt          string     `json:"created_at"`
}
