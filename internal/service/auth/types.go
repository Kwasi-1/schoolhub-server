package auth

import "github.com/google/uuid"

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	AccessToken string       `json:"access_token"`
	UserInfo    UserResponse `json:"user_info"`
}

type UserResponse struct {
	ID             uuid.UUID  `json:"id"`
	FirstName      string     `json:"first_name"`
	LastName       string     `json:"last_name"`
	Email          *string    `json:"email"`
	Gender         string     `json:"gender"`
	Role           string     `json:"role"`
	Status         string     `json:"status"`
	Phone          []string   `json:"phone"`
	CustomID       *string    `json:"custom_id"`
	SchoolID       *uuid.UUID `json:"school_id"`
	SchoolCurrency string     `json:"school_currency"`
	ProfileID      *uuid.UUID `json:"profile_id,omitempty"`
}

type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}
