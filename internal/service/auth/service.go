package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCustomID    = errors.New("invalid custom ID format. Must be 5 digits")
	ErrIncorrectPassword  = errors.New("current password is incorrect")
)

type Service struct {
	store       *db.Store
	tokenMaker  *util.PasetoMaker
	config      util.Config
	emailSender util.EmailSender
}

func NewService(store *db.Store, tokenMaker *util.PasetoMaker, config util.Config, emailSender util.EmailSender) *Service {
	return &Service{
		store:       store,
		tokenMaker:  tokenMaker,
		config:      config,
		emailSender: emailSender,
	}
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	// Check if it's a student login (custom_id) or staff login (email)
	isStudentLogin := !strings.Contains(req.Email, "@")

	var hashedPassword string
	var userID uuid.UUID
	var firstName, lastName string
	var email *string
	var gender, role, status interface{}
	var phone []string
	var customID *string

	var schoolID pgtype.UUID

	if isStudentLogin {
		// Validate custom_id format (5 digits)
		if len(req.Email) != 5 {
			fmt.Printf("Login Debug: Invalid custom ID length for %s\n", req.Email)
			return nil, ErrInvalidCustomID
		}
		user, err := s.store.GetUserByCustomID(ctx, &req.Email)
		if err != nil {
			fmt.Printf("Login Debug: GetUserByCustomID failed for %s: %v\n", req.Email, err)
			return nil, ErrInvalidCredentials
		}
		if user.ID == uuid.Nil {
			fmt.Printf("Login Debug: User ID is Nil for %s\n", req.Email)
			return nil, ErrInvalidCredentials
		}
		hashedPassword = user.Password
		userID = user.ID
		firstName = user.FirstName
		lastName = user.LastName
		email = user.Email
		gender = user.Gender
		role = user.Role
		status = user.Status
		phone = user.Phone
		customID = user.CustomID
		schoolID = user.SchoolID
	} else {
		// Normalize email to lowercase
		emailLower := strings.ToLower(req.Email)
		user, err := s.store.GetUserByEmail(ctx, &emailLower)
		if err != nil || user.ID == uuid.Nil {
			fmt.Printf("Login Debug: GetUserByEmail failed for %s: %v\n", emailLower, err)
			return nil, ErrInvalidCredentials
		}
		hashedPassword = user.Password
		// ... (rest of fields assignment)
		userID = user.ID
		firstName = user.FirstName
		lastName = user.LastName
		email = user.Email
		gender = user.Gender
		role = user.Role
		status = user.Status
		phone = user.Phone
		customID = user.CustomID
		schoolID = user.SchoolID
	}

	// Verify password
	if err := util.CheckPassword(req.Password, hashedPassword); err != nil {
		fmt.Printf("Login Debug: Password check failed for %s. Hash: %s, Input: %s\n", req.Email, hashedPassword, req.Password)
		return nil, ErrInvalidCredentials
	}

	fmt.Printf("Login Debug: Login successful for %s\n", req.Email)

	// Create token
	accessToken, _, err := s.tokenMaker.CreateToken(userID, uuid.NullUUID{UUID: schoolID.Bytes, Valid: schoolID.Valid}, s.config.AccessTokenDuration)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken: accessToken,
		UserInfo: UserResponse{
			ID:        userID,
			FirstName: firstName,
			LastName:  lastName,
			Email:     email,
			Gender:    interfaceToString(gender),
			Role:      interfaceToString(role),
			Status:    interfaceToString(status),
			Phone:     phone,
			CustomID:  customID,
			SchoolID: func() *uuid.UUID {
				if schoolID.Valid {
					id := uuid.UUID(schoolID.Bytes)
					return &id
				}
				return nil
			}(),
			SchoolCurrency: func() string {
				if schoolID.Valid {
					school, err := s.store.GetSchool(ctx, uuid.UUID(schoolID.Bytes))
					if err == nil && school.Currency != nil {
						return *school.Currency
					}
				}
				return "GHS"
			}(),
			ProfileID: func() *uuid.UUID {
				uRole := interfaceToString(role)
				if uRole == "student" {
					student, err := s.store.GetStudentByUserID(ctx, userID)
					if err == nil {
						return &student.ID
					}
				} else if uRole == "teacher" {
					teacher, err := s.store.GetTeacherByUserID(ctx, userID)
					if err == nil {
						return &teacher.ID
					}
				}
				return nil
			}(),
		},
	}, nil
}

func (s *Service) UpdatePassword(ctx context.Context, userID uuid.UUID, req UpdatePasswordRequest) error {
	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return ErrUserNotFound
	}

	// Verify old password
	if err := util.CheckPassword(req.OldPassword, user.Password); err != nil {
		return ErrIncorrectPassword
	}

	// Hash new password
	hashedPassword, err := util.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	// Update password
	_, err = s.store.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:       userID,
		Password: hashedPassword,
	})
	return err
}

func interfaceToString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch s := v.(type) {
	case string:
		return s
	case []byte:
		return string(s)
	default:
		return ""
	}
}

func (s *Service) ForgotPassword(ctx context.Context, req ForgotPasswordRequest) error {
	emailLower := strings.ToLower(req.Email)
	user, err := s.store.GetUserByEmail(ctx, &emailLower)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil
		}
		return nil
	}

	token, _, err := s.tokenMaker.CreateToken(user.ID, uuid.NullUUID{UUID: user.SchoolID.Bytes, Valid: user.SchoolID.Valid}, 15*time.Minute)
	if err != nil {
		return err
	}

	resetLink := fmt.Sprintf("http://localhost:3000/reset-password?token=%s", token)
	content := fmt.Sprintf("Hi %s,\n\nYou requested to reset your password.\nPlease click the link below to reset it:\n%s\n\nThis link will expire in 15 minutes.\n\nIf you did not request this, please ignore this email.", user.FirstName, resetLink)

	to := []string{*user.Email}
	return s.emailSender.SendEmail("Reset Password", content, to, nil, nil, nil)
}

func (s *Service) ResetPassword(ctx context.Context, req ResetPasswordRequest) error {
	payload, err := s.tokenMaker.VerifyToken(req.Token)
	if err != nil {
		return errors.New("invalid or expired token")
	}

	hashedPassword, err := util.HashPassword(req.Password)
	if err != nil {
		return err
	}

	_, err = s.store.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:       payload.UserID,
		Password: hashedPassword,
	})
	return err
}
