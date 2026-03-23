package announcement

import (
	"time"

	"github.com/google/uuid"
)

type CreateAnnouncementRequest struct {
	Title         string   `json:"title" binding:"required"`
	Body          string   `json:"body" binding:"required"`
	Category      string   `json:"category" binding:"required,oneof=general academic events finance"`
	TargetRoles   []string `json:"target_roles" binding:"required,min=1"`
	TargetClasses []string `json:"target_classes"` // Optional: list of class IDs
	ExpiresAt     *string  `json:"expires_at"`     // RFC3339 string
	IsActive      bool     `json:"is_active"`
}

type UpdateAnnouncementRequest struct {
	Title         *string  `json:"title"`
	Body          *string  `json:"body"`
	Category      *string  `json:"category"`
	TargetRoles   []string `json:"target_roles"`
	TargetClasses []string `json:"target_classes"`
	ExpiresAt     *string  `json:"expires_at"`
	IsActive      *bool    `json:"is_active"`
}

type AnnouncementResponse struct {
	ID            uuid.UUID      `json:"id"`
	Title         string         `json:"title"`
	Body          string         `json:"body"`
	Category      string         `json:"category"`
	TargetRoles   []string       `json:"target_roles"`
	TargetClasses []ClassSummary `json:"target_classes,omitempty"`
	CreatedBy     uuid.UUID      `json:"created_by"`
	ExpiresAt     *time.Time     `json:"expires_at"`
	IsActive      bool           `json:"is_active"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	ViewCount     int64          `json:"view_count,omitempty"`
	IsRead        bool           `json:"is_read,omitempty"` // For user view
}

type ClassSummary struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Code string    `json:"code"`
}

type AnnouncementListResponse struct {
	Announcements []AnnouncementResponse `json:"announcements"`
	Total         int64                  `json:"total"` // Optional if we want filtering
}
