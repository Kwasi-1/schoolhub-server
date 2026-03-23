package secretary

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

var (
	ErrUserExists       = errors.New("user already exists")
	ErrGuardianNotFound = errors.New("guardian not found")
	ErrStudentNotFound  = errors.New("student not found")
)

type Service struct {
	store *db.Store
}

func NewService(store *db.Store) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) GetDashboardInfo(ctx context.Context, schoolId uuid.UUID) (*DashboardResponse, error) {
	// TODO: Implement actual counts
	return &DashboardResponse{
		Students: 0,
		Parents:  0,
	}, nil
}

func (s *Service) CreateStudent(ctx context.Context, req CreateStudentRequest, schoolID uuid.UUID) (*StudentResponse, error) {
	hashedPassword, err := util.HashPassword("Student123")
	if err != nil {
		return nil, err
	}

	arg := db.CreateUserParams{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     &req.Email,
		Gender:    req.Gender,
		Role:      string(db.UserRoleStudent),
		Password:  hashedPassword,
		Phone:     []string{req.Phone},
		Status:    db.NullStatusType{StatusType: db.StatusTypeActive, Valid: true},
		SchoolID:  pgtype.UUID{Bytes: schoolID, Valid: true},
	}

	user, err := s.store.CreateUser(ctx, arg)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "23505" {
				return nil, ErrUserExists
			}
		}
		return nil, err
	}

	classInstanceID, err := uuid.Parse(req.ClassID)
	if err != nil {
		return nil, fmt.Errorf("invalid class id: %w", err)
	}

	studentArg := db.CreateStudentParams{
		UserID:          user.ID,
		ClassInstanceID: classInstanceID,
	}

	student, err := s.store.CreateStudent(ctx, studentArg)
	if err != nil {
		return nil, err
	}

	return &StudentResponse{
		ID:        student.ID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     *user.Email,
		ClassID:   student.ClassInstanceID,
		CreatedAt: student.CreatedAt.Time,
	}, nil
}

func (s *Service) CreateParent(ctx context.Context, req CreateParentRequest, schoolID uuid.UUID) (*ParentResponse, error) {
	hashedPassword, err := util.HashPassword("Parent123")
	if err != nil {
		return nil, err
	}

	arg := db.CreateUserParams{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     &req.Email,
		Gender:    req.Gender,
		Role:      string(db.UserRoleParent),
		Password:  hashedPassword,
		Phone:     []string{req.Phone},
		Status:    db.NullStatusType{StatusType: db.StatusTypeActive, Valid: true},
		SchoolID:  pgtype.UUID{Bytes: schoolID, Valid: true},
	}

	user, err := s.store.CreateUser(ctx, arg)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "23505" {
				return nil, ErrUserExists
			}
		}
		return nil, err
	}

	guardianArg := user.ID

	guardian, err := s.store.CreateGuardian(ctx, guardianArg)
	if err != nil {
		return nil, err
	}

	// Link students if provided
	if len(req.LinkedStudents) > 0 {
		for _, studentIDStr := range req.LinkedStudents {
			studentID, err := uuid.Parse(studentIDStr)
			if err != nil {
				// Log error or ignore? For now ignore invalid IDs or return partial error?
				// Better to return error if critical, but partial success might be better.
				// Let's return error to be safe.
				return nil, fmt.Errorf("invalid student id %s: %w", studentIDStr, err)
			}

			arg := db.LinkGuardianStudentParams{
				GuardianID: guardian.ID,
				StudentID:  studentID,
			}
			if err := s.store.LinkGuardianStudent(ctx, arg); err != nil {
				return nil, fmt.Errorf("failed to link student %s: %w", studentIDStr, err)
			}
		}
	}

	return &ParentResponse{
		ID:        guardian.ID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     *user.Email,
		CreatedAt: guardian.CreatedAt.Time,
	}, nil
}

func (s *Service) LinkParentToStudent(ctx context.Context, req LinkParentRequest) error {
	// 1. Find User by Email
	user, err := s.store.GetUserByEmail(ctx, &req.ParentEmail)
	if err != nil {
		return ErrGuardianNotFound
	}

	// 2. Find Guardian by UserID
	guardian, err := s.store.GetGuardianByUserID(ctx, user.ID)
	if err != nil {
		return ErrGuardianNotFound
	}

	studentID, err := uuid.Parse(req.StudentID)
	if err != nil {
		return fmt.Errorf("invalid student id: %w", err)
	}

	// 3. Link
	arg := db.LinkGuardianStudentParams{
		GuardianID: guardian.ID,
		StudentID:  studentID,
	}

	return s.store.LinkGuardianStudent(ctx, arg)
}

func (s *Service) ListStudents(ctx context.Context, schoolID uuid.UUID) ([]db.User, error) {
	arg := db.ListUsersByRoleAndSchoolParams{
		Role:     string(db.UserRoleStudent),
		SchoolID: pgtype.UUID{Bytes: schoolID, Valid: true},
	}
	return s.store.ListUsersByRoleAndSchool(ctx, arg)
}

func (s *Service) ListParents(ctx context.Context, schoolID uuid.UUID) ([]db.User, error) {
	arg := db.ListUsersByRoleAndSchoolParams{
		Role:     string(db.UserRoleParent),
		SchoolID: pgtype.UUID{Bytes: schoolID, Valid: true},
	}
	return s.store.ListUsersByRoleAndSchool(ctx, arg)
}

func (s *Service) ListClasses(ctx context.Context, schoolID uuid.UUID) ([]db.ListClassInstancesBySchoolRow, error) {
	return s.store.ListClassInstancesBySchool(ctx, pgtype.UUID{Bytes: schoolID, Valid: true})
}
