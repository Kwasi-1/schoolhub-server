package attendance

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	mockdb "github.com/mhilson/scholarhub-backend/db/mock"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCreateAttendanceSession(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	store := mockdb.NewMockQuerier(ctrl)
	service := NewService(store)

	schoolID := uuid.New()
	instructorID := uuid.New()
	classInstanceID := uuid.New()
	attendanceDate := time.Now().Truncate(24 * time.Hour)

	req := CreateAttendanceSessionRequest{
		ClassInstanceID: classInstanceID,
		Date:            attendanceDate,
	}

	t.Run("Success", func(t *testing.T) {
		// Mock checks if session exists
		store.EXPECT().
			GetAttendanceSessionByParams(gomock.Any(), gomock.Any()).
			Return(db.AttendanceSession{}, errors.New("not found"))

		store.EXPECT().
			CreateAttendanceSession(gomock.Any(), gomock.Any()).
			Return(db.AttendanceSession{
				ID:              uuid.New(),
				SchoolID:        schoolID,
				ClassInstanceID: classInstanceID,
				Date:            pgtype.Date{Time: attendanceDate, Valid: true},
				InstructorID:    instructorID,
			}, nil)

		session, err := service.CreateAttendanceSession(context.Background(), schoolID, instructorID, req)
		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, session.ID)
	})
}

func TestMarkAttendance(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	store := mockdb.NewMockQuerier(ctrl)
	service := NewService(store)

	userID := uuid.New()
	sessionID := uuid.New()
	studentID := uuid.New()

	req := MarkAttendanceRequest{
		SessionID: sessionID,
		Records: []StudentRecord{
			{
				StudentID: studentID,
				Status:    string(db.AttendanceStatusPresent),
			},
		},
	}

	t.Run("Success_Admin", func(t *testing.T) {
		store.EXPECT().
			GetAttendanceSession(gomock.Any(), gomock.Eq(sessionID)).
			Return(db.AttendanceSession{
				ID:          sessionID,
				IsFinalized: false,
			}, nil)

		store.EXPECT().
			UpsertAttendanceRecord(gomock.Any(), gomock.Any()).
			Return(db.AttendanceRecord{}, nil)

		store.EXPECT().
			CreateAttendanceAuditLog(gomock.Any(), gomock.Any()).
			Return(db.AttendanceAuditLog{}, nil)

		err := service.MarkAttendance(context.Background(), userID, "admin", uuid.Nil, req)
		require.NoError(t, err)
	})

	t.Run("ErrSessionFinalized", func(t *testing.T) {
		store.EXPECT().
			GetAttendanceSession(gomock.Any(), gomock.Eq(sessionID)).
			Return(db.AttendanceSession{
				ID:          sessionID,
				IsFinalized: true,
			}, nil)

		err := service.MarkAttendance(context.Background(), userID, "admin", uuid.Nil, req)
		require.Error(t, err)
		require.Equal(t, ErrSessionFinalized, err)
	})
}
