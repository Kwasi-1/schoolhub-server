package secretary

import (
	"time"

	"github.com/google/uuid"
)

type DashboardResponse struct {
	Students int64 `json:"students"`
	Parents  int64 `json:"parents"`
	// Add more counts as needed
}

type CreateStudentRequest struct {
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Gender    string `json:"gender" binding:"required,oneof=male female"`
	Phone     string `json:"phone" binding:"required"` // Frontend might send array or string, existing User has text[]
	ClassID   string `json:"class_id" binding:"required"`
}

type CreateParentRequest struct {
	FirstName      string   `json:"first_name" binding:"required"`
	LastName       string   `json:"last_name" binding:"required"`
	Email          string   `json:"email" binding:"required,email"`
	Gender         string   `json:"gender" binding:"required,oneof=male female"`
	Phone          string   `json:"phone" binding:"required"`
	LinkedStudents []string `json:"linked_students"`
}

type LinkParentRequest struct {
	ParentEmail string `json:"parent_email" binding:"required,email"`
	StudentID   string `json:"student_id" binding:"required"`
}

type StudentResponse struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	ClassID   uuid.UUID `json:"class_id"`
	CreatedAt time.Time `json:"created_at"`
}

type ParentResponse struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}
