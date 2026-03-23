package itsupport

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

// Helper to convert uuid.UUID to pgtype.UUID
func toPgUUID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: true}
}

// Helper to convert pgtype.UUID to *uuid.UUID
func fromPgUUID(p pgtype.UUID) uuid.UUID {
	if !p.Valid {
		return uuid.Nil
	}
	return uuid.UUID(p.Bytes)
}

var (
	ErrUserNotFound = errors.New("user not found")
)

type Service struct {
	store *db.Store
}

func NewService(store *db.Store) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) ResetUserPassword(ctx context.Context, itSupportID, targetUserID uuid.UUID, schoolID uuid.UUID, req ResetPasswordRequest) error {
	hashedPassword, err := util.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	_, err = s.store.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:       targetUserID,
		Password: hashedPassword,
	})
	if err != nil {
		return err
	}

	var reasonPtr *string
	if req.Reason != "" {
		reasonPtr = &req.Reason
	}

	_, err = s.store.CreateAuditLog(ctx, db.CreateAuditLogParams{
		ActorID:    itSupportID,
		TargetID:   toPgUUID(targetUserID),
		Action:     "password_reset",
		EntityType: "user",
		EntityID:   toPgUUID(targetUserID),
		Reason:     reasonPtr,
	})

	return err
}

func (s *Service) LockUser(ctx context.Context, itSupportID, targetUserID uuid.UUID, schoolID uuid.UUID, req UpdateUserStatusRequest) error {
	_, err := s.store.LockUser(ctx, targetUserID)
	if err != nil {
		return err
	}

	var reasonPtr *string
	if req.Reason != "" {
		reasonPtr = &req.Reason
	}

	_, err = s.store.CreateAuditLog(ctx, db.CreateAuditLogParams{
		ActorID:    itSupportID,
		TargetID:   toPgUUID(targetUserID),
		Action:     "account_lock",
		EntityType: "user",
		EntityID:   toPgUUID(targetUserID),
		Reason:     reasonPtr,
	})

	return err
}

func (s *Service) UnlockUser(ctx context.Context, itSupportID, targetUserID uuid.UUID, schoolID uuid.UUID, req UpdateUserStatusRequest) error {
	_, err := s.store.UnlockUser(ctx, targetUserID)
	if err != nil {
		return err
	}

	var reasonPtr *string
	if req.Reason != "" {
		reasonPtr = &req.Reason
	}

	_, err = s.store.CreateAuditLog(ctx, db.CreateAuditLogParams{
		ActorID:    itSupportID,
		TargetID:   toPgUUID(targetUserID),
		Action:     "account_unlock",
		EntityType: "user",
		EntityID:   toPgUUID(targetUserID),
		Reason:     reasonPtr,
	})

	return err
}

func (s *Service) DeactivateUser(ctx context.Context, itSupportID, targetUserID uuid.UUID, schoolID uuid.UUID, req UpdateUserStatusRequest) error {
	_, err := s.store.UpdateUser(ctx, db.UpdateUserParams{
		ID:     targetUserID,
		Status: db.NullStatusType{StatusType: db.StatusTypeBlocked, Valid: true},
	})
	if err != nil {
		return err
	}

	var reasonPtr *string
	if req.Reason != "" {
		reasonPtr = &req.Reason
	}

	_, err = s.store.CreateAuditLog(ctx, db.CreateAuditLogParams{
		ActorID:    itSupportID,
		TargetID:   toPgUUID(targetUserID),
		Action:     "account_deactivate",
		EntityType: "user",
		EntityID:   toPgUUID(targetUserID),
		Reason:     reasonPtr,
	})

	return err
}

func (s *Service) GetSystemStatus(ctx context.Context) (SystemStatusResponse, error) {
	err := s.store.Ping(ctx)
	dbConnected := err == nil

	return SystemStatusResponse{
		DatabaseConnected: dbConnected,
		ServerTime:        time.Now(),
		Environment:       os.Getenv("ENVIRONMENT"),	
	}, nil
}

func (s *Service) ListSupportLogs(ctx context.Context, schoolID uuid.UUID) ([]SupportLogResponse, error) {
	logs, err := s.store.ListAuditLogsBySchool(ctx, pgtype.UUID{Bytes: schoolID, Valid: true})
	if err != nil {
		return nil, err
	}

	response := make([]SupportLogResponse, len(logs))
	for i, l := range logs {
		targetUserID := l.TargetID

		response[i] = SupportLogResponse{
			ID:             l.ID,
			ITSupportID:    l.ActorID,
			ITSupportName:  l.ActorFirstName + " " + l.ActorLastName,
			TargetUserID:   fromPgUUID(targetUserID),
			TargetUserName: "User " + fromPgUUID(targetUserID).String(),
			Action:         l.Action,
			Reason:         l.Reason,
			CreatedAt:      l.CreatedAt,
		}
	}

	return response, nil
}

func (s *Service) CreateDataOperationRequest(ctx context.Context, requesterID, schoolID uuid.UUID, req DataOperationRequest) (DataOperationResponse, error) {
	// Map ResourceName and Notes to Details JSON
	details := map[string]string{
		"resource_name": req.ResourceName,
		"notes":         req.Notes,
	}
	detailsBytes, _ := json.Marshal(details)

	result, err := s.store.CreateDataAccessRequest(ctx, db.CreateDataAccessRequestParams{
		RequesterID: requesterID,
		SchoolID:    schoolID,
		RequestType: req.OperationType,
		Details:     json.RawMessage(detailsBytes),
		Status:      "pending",
	})
	if err != nil {
		return DataOperationResponse{}, err
	}

	return DataOperationResponse{
		ID:            result.ID,
		OperationType: result.RequestType,
		ResourceName:  req.ResourceName,
		Status:        result.Status,
		CreatedAt:     result.CreatedAt,
		UpdatedAt:     result.UpdatedAt,
	}, nil
}

func (s *Service) ListDataOperationRequests(ctx context.Context, schoolID uuid.UUID) ([]DataOperationResponse, error) {
	requests, err := s.store.ListDataAccessRequestsBySchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	response := make([]DataOperationResponse, len(requests))
	for i, r := range requests {
		var approverName *string
		if r.ApproverFirstName != nil && *r.ApproverFirstName != "" {
			name := *r.ApproverFirstName + " " + *r.ApproverLastName
			approverName = &name
		}

		var detailsMap map[string]string
		if len(r.Details) > 0 {
			json.Unmarshal(r.Details, &detailsMap)
		}
		resourceName := detailsMap["resource_name"]

		response[i] = DataOperationResponse{
			ID:            r.ID,
			RequesterName: r.RequesterFirstName + " " + r.RequesterLastName,
			ApproverName:  approverName,
			OperationType: r.RequestType,
			ResourceName:  resourceName,
			Status:        r.Status,
			CreatedAt:     r.CreatedAt,
			UpdatedAt:     r.UpdatedAt,
		}
	}

	return response, nil
}

func (s *Service) GetAllUsers(ctx context.Context, excludeUserID uuid.UUID, schoolID uuid.UUID) ([]UserResponse, error) {
	users, err := s.store.ListUsersBySchool(ctx, pgtype.UUID{Bytes: schoolID, Valid: true})
	if err != nil {
		return nil, err
	}

	result := make([]UserResponse, 0)
	for _, u := range users {
		if u.ID == excludeUserID {
			continue
		}
		result = append(result, UserResponse{
			ID:        u.ID,
			FirstName: u.FirstName,
			LastName:  u.LastName,
			Email:     u.Email,
			Role:      interfaceToString(u.Role),
			Gender:    interfaceToString(u.Gender),
			Status:    interfaceToString(u.Status),
			Phone:     u.Phone,
			CustomID:  u.CustomID,
		})
	}

	return result, nil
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
