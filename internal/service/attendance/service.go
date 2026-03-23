package attendance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

var (
	ErrSessionFinalized      = errors.New("attendance session is finalized and cannot be modified")
	ErrTeacherEditRestricted = errors.New("teachers can only edit attendance on the same day")
	ErrNoPermission          = errors.New("you do not have permission to mark attendance for this class")
)

type Service struct {
	store db.Querier
}

func NewService(store db.Querier) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) CreateAttendanceSession(ctx context.Context, schoolID uuid.UUID, instructorID uuid.UUID, req CreateAttendanceSessionRequest) (db.AttendanceSession, error) {
	// Check if session already exists
	var subjectID pgtype.UUID
	if req.SubjectID != nil {
		subjectID = pgtype.UUID{Bytes: *req.SubjectID, Valid: true}
	}

	existingSession, err := s.store.GetAttendanceSessionByParams(ctx, db.GetAttendanceSessionByParamsParams{
		ClassInstanceID: req.ClassInstanceID,
		SubjectID:       subjectID,
		Date:            pgtype.Date{Time: req.Date, Valid: true},
	})

	if err == nil {
		return existingSession, nil
	}

	return s.store.CreateAttendanceSession(ctx, db.CreateAttendanceSessionParams{
		SchoolID:        schoolID,
		ClassInstanceID: req.ClassInstanceID,
		SubjectID:       subjectID,
		Date:            pgtype.Date{Time: req.Date, Valid: true},
		InstructorID:    instructorID,
	})
}

func (s *Service) MarkAttendance(ctx context.Context, userID uuid.UUID, role string, instructorID uuid.UUID, req MarkAttendanceRequest) error {
	session, err := s.store.GetAttendanceSession(ctx, req.SessionID)
	if err != nil {
		return err
	}

	if session.IsFinalized {
		return ErrSessionFinalized
	}

	// Teacher specific rules
	if role == "teacher" {
		// Same day check
		now := time.Now()
		if session.Date.Time.Year() != now.Year() || session.Date.Time.Month() != now.Month() || session.Date.Time.Day() != now.Day() {
			return ErrTeacherEditRestricted
		}

		// Check if teacher is assigned to this class/subject
		if session.SubjectID.Valid {
			subject, err := s.store.GetSubjectByID(ctx, session.SubjectID.Bytes)
			if err != nil || !subject.TeacherID.Valid || subject.TeacherID.Bytes != instructorID {
				return ErrNoPermission
			}
		} else {
			classInstance, err := s.store.GetClassInstanceByID(ctx, session.ClassInstanceID)
			if err != nil || !classInstance.InstructorID.Valid || classInstance.InstructorID.Bytes != instructorID {
				return ErrNoPermission
			}
		}
	}

	for _, record := range req.Records {
		oldRecord, err := s.store.UpsertAttendanceRecord(ctx, db.UpsertAttendanceRecordParams{
			SessionID: req.SessionID,
			StudentID: record.StudentID,
			Status:    db.AttendanceStatus(record.Status),
			Remarks:   &record.Remarks,
		})
		if err != nil {
			return fmt.Errorf("failed to upsert attendance record for student %s: %w", record.StudentID, err)
		}

		// Log audit trail
		_, err = s.store.CreateAttendanceAuditLog(ctx, db.CreateAttendanceAuditLogParams{
			AttendanceRecordID: oldRecord.ID,
			ChangedBy:          userID,
			OldStatus:          db.NullAttendanceStatus{AttendanceStatus: oldRecord.Status, Valid: true},
			NewStatus:          db.AttendanceStatus(record.Status),
		})
		if err != nil {
			// We log the audit error but maybe don't fail the whole request?
			// Actually, let's fail it for consistency in this system.
			return fmt.Errorf("failed to log attendance audit for student %s: %w", record.StudentID, err)
		}
	}

	return nil
}

func (s *Service) GetAttendanceRecordsBySession(ctx context.Context, sessionID uuid.UUID) ([]db.GetAttendanceRecordsBySessionRow, error) {
	return s.store.GetAttendanceRecordsBySession(ctx, sessionID)
}

func (s *Service) FinalizeSession(ctx context.Context, sessionID uuid.UUID) (db.AttendanceSession, error) {
	return s.store.FinalizeAttendanceSession(ctx, sessionID)
}

func (s *Service) GetStudentAttendanceHistory(ctx context.Context, studentID uuid.UUID) ([]db.GetStudentAttendanceHistoryRow, error) {
	return s.store.GetStudentAttendanceHistory(ctx, studentID)
}

func (s *Service) GetAttendanceStats(ctx context.Context, schoolID, classInstanceID uuid.UUID, startDate, endDate time.Time) ([]AttendanceStatItem, error) {
	rows, err := s.store.GetAttendanceStatsByClass(ctx, db.GetAttendanceStatsByClassParams{
		SchoolID:        schoolID,
		StartDate:       pgtype.Date{Time: startDate, Valid: true},
		EndDate:         pgtype.Date{Time: endDate, Valid: true},
		ClassInstanceID: classInstanceID,
	})
	if err != nil {
		return nil, err
	}

	stats := make([]AttendanceStatItem, len(rows))
	for i, r := range rows {
		stats[i] = AttendanceStatItem{
			Status: string(r.Status),
			Count:  r.Count,
		}
	}
	return stats, nil
}

func (s *Service) GetDetailedAttendanceStats(ctx context.Context, schoolID, classInstanceID uuid.UUID, startDate, endDate time.Time) (*ClassDetailedAttendanceStats, error) {
	studentRows, err := s.store.GetStudentAttendanceStatsByClass(ctx, db.GetStudentAttendanceStatsByClassParams{
		SchoolID:        schoolID,
		StartDate:       pgtype.Date{Time: startDate, Valid: true},
		EndDate:         pgtype.Date{Time: endDate, Valid: true},
		ClassInstanceID: classInstanceID,
	})
	if err != nil {
		return nil, err
	}

	totalSessions, err := s.store.CountAttendanceSessionsByClass(ctx, db.CountAttendanceSessionsByClassParams{
		SchoolID:        schoolID,
		StartDate:       pgtype.Date{Time: startDate, Valid: true},
		EndDate:         pgtype.Date{Time: endDate, Valid: true},
		ClassInstanceID: classInstanceID,
	})
	if err != nil {
		return nil, err
	}

	overallRows, err := s.store.GetAttendanceStatsByClass(ctx, db.GetAttendanceStatsByClassParams{
		SchoolID:        schoolID,
		StartDate:       pgtype.Date{Time: startDate, Valid: true},
		EndDate:         pgtype.Date{Time: endDate, Valid: true},
		ClassInstanceID: classInstanceID,
	})
	if err != nil {
		return nil, err
	}

	studentStats := make([]StudentAttendanceStats, len(studentRows))
	for i, r := range studentRows {
		className := ""
		if r.ClassName != nil {
			className = *r.ClassName
		}

		studentStats[i] = StudentAttendanceStats{
			StudentID:       r.StudentID,
			FirstName:       r.FirstName,
			LastName:        r.LastName,
			ClassCustomName: r.ClassCustomName,
			ClassName:       className,
			ClassCode:       r.ClassCode,
			PresentCount:    r.PresentCount,
			AbsentCount:     r.AbsentCount,
			LateCount:       r.LateCount,
			ExcusedCount:    r.ExcusedCount,
			TotalSessions:   r.StudentTotalSessions,
		}
	}

	overallStats := make([]AttendanceStatItem, len(overallRows))
	for i, r := range overallRows {
		overallStats[i] = AttendanceStatItem{
			Status: string(r.Status),
			Count:  r.Count,
		}
	}

	return &ClassDetailedAttendanceStats{
		TotalSessions: totalSessions,
		StudentStats:  studentStats,
		OverallStats:  overallStats,
	}, nil
}

func (s *Service) GetAttendanceSettings(ctx context.Context, schoolID uuid.UUID) (*AttendanceSettings, error) {
	features, err := s.store.GetSchoolFeatures(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	for _, f := range features {
		if f.FeatureName == "attendance" {
			if f.Config == nil {
				return &AttendanceSettings{Mode: "subject"}, nil
			}

			var settings AttendanceSettings
			err := json.Unmarshal(f.Config, &settings)
			if err != nil {
				return &AttendanceSettings{Mode: "subject"}, nil
			}
			return &settings, nil
		}
	}

	return &AttendanceSettings{Mode: "subject"}, nil
}
