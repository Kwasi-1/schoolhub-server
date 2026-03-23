package itsupport

import (
	"time"

	"github.com/google/uuid"
)

type ResetPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required"`
	Reason      string `json:"reason" binding:"required"`
}

type UpdateUserStatusRequest struct {
	Reason string `json:"reason" binding:"required"`
}

type SystemStatusResponse struct {
	DatabaseConnected bool      `json:"database_connected"`
	ServerTime        time.Time `json:"server_time"`
	Environment       string    `json:"environment"`
}

type SupportLogResponse struct {
	ID             uuid.UUID `json:"id"`
	ITSupportID    uuid.UUID `json:"it_support_id"`
	ITSupportName  string    `json:"it_support_name"`
	TargetUserID   uuid.UUID `json:"target_user_id"`
	TargetUserName string    `json:"target_user_name"`
	Action         string    `json:"action"`
	Reason         *string   `json:"reason"`
	CreatedAt      time.Time `json:"created_at"`
}

type DataOperationRequest struct {
	OperationType string `json:"operation_type" binding:"required"` // import/export
	ResourceName  string `json:"resource_name" binding:"required"`
	Notes         string `json:"notes"`
}

type DataOperationResponse struct {
	ID            uuid.UUID `json:"id"`
	RequesterName string    `json:"requester_name"`
	ApproverName  *string   `json:"approver_name"`
	OperationType string    `json:"operation_type"`
	ResourceName  string    `json:"resource_name"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     *string   `json:"email"`
	Role      string    `json:"role"`
	Gender    string    `json:"gender"`
	Status    string    `json:"status"`
	Phone     []string  `json:"phone"`
	CustomID  *string   `json:"custom_id,omitempty"`
}
