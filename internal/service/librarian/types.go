package librarian

import (
	"time"

	"github.com/google/uuid"
)

// Resource types
type CreateResourceRequest struct {
	Title             string     `json:"title" binding:"required"`
	Author            string     `json:"author"`
	ISBN              string     `json:"isbn"`
	Description       string     `json:"description"`
	CategoryID        *uuid.UUID `json:"category_id"`
	Type              string     `json:"type" binding:"required"`
	Status            string     `json:"status" binding:"required"`
	Quantity          int32      `json:"quantity" binding:"required,min=1"`
	AvailableQuantity int32      `json:"available_quantity" binding:"required,min=0"`
	URL               string     `json:"url"`
	CoverImage        string     `json:"cover_image"`
}

type UpdateResourceRequest struct {
	Title             *string    `json:"title"`
	Author            *string    `json:"author"`
	ISBN              *string    `json:"isbn"`
	Description       *string    `json:"description"`
	CategoryID        *uuid.UUID `json:"category_id"`
	Type              *string    `json:"type"`
	Status            *string    `json:"status"`
	Quantity          *int32     `json:"quantity"`
	AvailableQuantity *int32     `json:"available_quantity"`
	URL               *string    `json:"url"`
	CoverImage        *string    `json:"cover_image"`
}

type ResourceResponse struct {
	ID                uuid.UUID  `json:"id"`
	Title             string     `json:"title"`
	Author            *string    `json:"author"`
	ISBN              *string    `json:"isbn"`
	Description       *string    `json:"description"`
	CategoryID        *uuid.UUID `json:"category_id"`
	CategoryName      *string    `json:"category_name"`
	Type              string     `json:"type"`
	Status            string     `json:"status"`
	Quantity          int32      `json:"quantity"`
	AvailableQuantity int32      `json:"available_quantity"`
	URL               *string    `json:"url"`
	CoverImage        *string    `json:"cover_image"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// Category types
type CreateCategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type UpdateCategoryRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

type CategoryResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Borrowing types
type CreateBorrowingRequest struct {
	ResourceID uuid.UUID `json:"resource_id" binding:"required"`
	UserID     uuid.UUID `json:"user_id" binding:"required"`
	DueDate    time.Time `json:"due_date" binding:"required"`
	Notes      string    `json:"notes"`
}

type UpdateBorrowingRequest struct {
	ReturnedAt *time.Time `json:"returned_at"`
	Status     *string    `json:"status"`
	Notes      *string    `json:"notes"`
}

type BorrowingResponse struct {
	ID            uuid.UUID  `json:"id"`
	ResourceID    uuid.UUID  `json:"resource_id"`
	ResourceTitle string     `json:"resource_title"`
	UserID        uuid.UUID  `json:"user_id"`
	UserName      string     `json:"user_name"`
	UserEmail     *string    `json:"user_email"`
	BorrowedAt    time.Time  `json:"borrowed_at"`
	DueDate       time.Time  `json:"due_date"`
	ReturnedAt    *time.Time `json:"returned_at"`
	Status        string     `json:"status"`
	Notes         *string    `json:"notes"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// Report types
type InventoryReportResponse struct {
	CategoryName      *string `json:"category_name"`
	TotalItems        int64   `json:"total_items"`
	TotalQuantity     int64   `json:"total_quantity"`
	AvailableQuantity int64   `json:"available_quantity"`
}

type AuditLogResponse struct {
	ID            uuid.UUID  `json:"id"`
	LibrarianID   uuid.UUID  `json:"librarian_id"`
	LibrarianName string     `json:"librarian_name"`
	Action        string     `json:"action"`
	ResourceID    *uuid.UUID `json:"resource_id"`
	ResourceTitle *string    `json:"resource_title"`
	Details       *string    `json:"details"`
	CreatedAt     time.Time  `json:"created_at"`
}

type UserSearchResponse struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
}
