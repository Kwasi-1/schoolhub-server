package school

import (
	"time"

	"github.com/google/uuid"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

type CreateSchoolRequest struct {
	Name               string `json:"name" binding:"required"`
	Address            string `json:"address"`
	Email              string `json:"email" binding:"required,email"`
	Phone              string `json:"phone"`
	SubscriptionActive bool   `json:"subscription_active"`
}

type UpdateSchoolRequest struct {
	Name               *string `json:"name"`
	Address            *string `json:"address"`
	Email              *string `json:"email"`
	Phone              *string `json:"phone"`
	Status             *string `json:"status"`
	SubscriptionActive *bool   `json:"subscription_active"`
}

type SchoolResponse struct {
	ID                 uuid.UUID          `json:"id"`
	Name               string             `json:"name"`
	Address            *string            `json:"address"`
	Email              *string            `json:"email"`
	Phone              *string            `json:"phone"`
	Status             string             `json:"status"`
	SubscriptionActive bool               `json:"subscription_active"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
	Modules            []db.SchoolModule  `json:"modules,omitempty"`
	Features           []db.SchoolFeature `json:"features,omitempty"`
	Admins             []SchoolAdmin      `json:"admins,omitempty"`
}

type SchoolAdmin struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
}

type UpdateModuleRequest struct {
	ModuleName string `json:"module_name" binding:"required"`
	IsEnabled  bool   `json:"is_enabled"`
}

type UpdateFeatureRequest struct {
	FeatureName string `json:"feature_name" binding:"required"`
	IsEnabled   bool   `json:"is_enabled"`
	Config      []byte `json:"config"` // JSON raw message
}
