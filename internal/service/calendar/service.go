package calendar

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

type Service struct {
	store db.Querier
}

func NewService(store db.Querier) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) GetEvents(ctx context.Context, params GetEventsParams) ([]CalendarEvent, error) {
	events := make([]CalendarEvent, 0)

	// 1. Fetch Manual School Events (Always aggregate, it's free)
	schoolEvents, err := s.store.ListSchoolEvents(ctx, db.ListSchoolEventsParams{
		SchoolID:  params.SchoolID,
		StartDate: pgtype.Timestamptz{Time: params.StartDate, Valid: true},
		EndDate:   pgtype.Timestamptz{Time: params.EndDate, Valid: true},
	})
	if err == nil {
		for _, e := range schoolEvents {
			color := "#3b82f6" // Default blue
			if e.IsHoliday != nil && *e.IsHoliday {
				color = "#ef4444" // Red for holidays
			} else if e.Category == "admin" {
				color = "#f59e0b" // Orange for admin events
			}
			events = append(events, CalendarEvent{
				ID:      e.ID,
				Title:   e.Title,
				Type:    e.Category,
				Date:    e.StartTime.Time,
				EndDate: &e.EndTime.Time,
				Source:  "school_events",
				Color:   color,
				Metadata: map[string]interface{}{
					"description": e.Description,
				},
			})
		}
	}

	// 2. Check Subscriptions for other modules
	activeSub, err := s.store.GetActiveSubscriptionBySchool(ctx, params.SchoolID)
	if err != nil {
		// If no active subscription, return only free events
		return events, nil
	}

	subItems, _ := s.store.GetSubscribedItems(ctx, activeSub.ID)
	subscribedModules := make(map[string]bool)
	for _, item := range subItems {
		subscribedModules[item.ModuleName] = true
	}

	// 3. Aggregate Module Events based on Role and Scope

	// Assignments & Quizzes (if teacher or student module enabled)
	if subscribedModules["teacher"] || subscribedModules["student"] {
		s.aggregateAcademicEvents(ctx, params, subscribedModules, &events)
	}

	// Library (if librarian module enabled)
	if subscribedModules["librarian"] {
		s.aggregateLibraryEvents(ctx, params, &events)
	}

	// Grading / Report Cards
	if subscribedModules["grading"] {
		s.aggregateGradingEvents(ctx, params, &events)
	}

	// Past Questions
	if subscribedModules["past_questions"] {
		s.aggregatePastQuestionEvents(ctx, params, &events)
	}

	return events, nil
}

func (s *Service) aggregateAcademicEvents(ctx context.Context, params GetEventsParams, subscribed map[string]bool, events *[]CalendarEvent) {
	// Logic depends on Role
	switch params.Role {
	case "admin":
		// For admin, we might need a global list.
		// For now, let's skip admin-specific academic aggregation if no global query exists,
		// or use existing list queries.
	case "teacher":
		teacher, err := s.store.GetTeacherByUserID(ctx, params.UserID)
		if err == nil {
			teacherID := pgtype.UUID{Bytes: teacher.ID, Valid: true}
			// Assignments
			assignments, _ := s.store.ListAssignmentsByTeacher(ctx, teacherID)
			for _, a := range assignments {
				if a.DueDate.Time.After(params.StartDate) && a.DueDate.Time.Before(params.EndDate) {
					*events = append(*events, CalendarEvent{
						ID:     a.ID,
						Title:  a.Title,
						Type:   "assignment",
						Date:   a.DueDate.Time,
						Source: "assignments",
						Color:  "#10b981", // Green
						Scope: EventScope{
							SubjectID: &a.SubjectID,
						},
					})
				}
			}
			// Quizzes
			quizzes, _ := s.store.ListQuizzesByTeacher(ctx, teacherID)
			for _, q := range quizzes {
				if q.StartTime.Time.After(params.StartDate) && q.StartTime.Time.Before(params.EndDate) {
					*events = append(*events, CalendarEvent{
						ID:      q.ID,
						Title:   q.Title,
						Type:    "quiz",
						Date:    q.StartTime.Time,
						EndDate: &q.EndTime.Time,
						Source:  "quizzes",
						Color:   "#8b5cf6", // Purple
						Scope: EventScope{
							SubjectID: &q.SubjectID,
						},
					})
				}
			}
		}
	case "student":
		student, err := s.store.GetStudentByUserID(ctx, params.UserID)
		if err == nil {
			// Assignments
			assignments, _ := s.store.ListVisibleAssignmentsForStudent(ctx, db.ListVisibleAssignmentsForStudentParams{
				ClassInstanceID: student.ClassInstanceID,
				StudentID:       student.ID,
			})
			for _, a := range assignments {
				if a.DueDate.Time.After(params.StartDate) && a.DueDate.Time.Before(params.EndDate) {
					*events = append(*events, CalendarEvent{
						ID:     a.ID,
						Title:  a.Title,
						Type:   "assignment",
						Date:   a.DueDate.Time,
						Source: "assignments",
						Color:  "#10b981",
						Scope: EventScope{
							SubjectID: &a.SubjectID,
						},
					})
				}
			}
			// Quizzes
			quizzes, _ := s.store.ListVisibleQuizzesForStudent(ctx, db.ListVisibleQuizzesForStudentParams{
				ClassInstanceID: student.ClassInstanceID,
				StudentID:       student.ID,
			})
			for _, q := range quizzes {
				if q.StartTime.Time.After(params.StartDate) && q.StartTime.Time.Before(params.EndDate) {
					*events = append(*events, CalendarEvent{
						ID:      q.ID,
						Title:   q.Title,
						Type:    "quiz",
						Date:    q.StartTime.Time,
						EndDate: &q.EndTime.Time,
						Source:  "quizzes",
						Color:   "#8b5cf6",
						Scope: EventScope{
							SubjectID: &q.SubjectID,
						},
					})
				}
			}
		}
	case "parent":
		// Parents see their children's events
		guardian, err := s.store.GetGuardianByUserID(ctx, params.UserID)
		if err == nil {
			children, _ := s.store.ListStudentsByGuardian(ctx, guardian.ID)
			for _, child := range children {
				s.aggregateAcademicEvents(ctx, GetEventsParams{
					SchoolID:  params.SchoolID,
					UserID:    child.UserID, // Child's user ID
					Role:      "student",
					StartDate: params.StartDate,
					EndDate:   params.EndDate,
				}, subscribed, events)
			}
		}
	}
}

func (s *Service) aggregateLibraryEvents(ctx context.Context, params GetEventsParams, events *[]CalendarEvent) {
	// Library Borrowings due dates
	// Depends on role.
	// Librarian sees all.
	// Users (Students/Teachers) see their own.

	switch params.Role {
	case "librarian":
		// Librarian sees all active borrowings for the school
		borrowings, _ := s.store.ListLibraryBorrowings(ctx, db.ListLibraryBorrowingsParams{
			SchoolID: params.SchoolID,
			Status:   "active",
		})
		for _, b := range borrowings {
			if b.DueDate.Time.After(params.StartDate) && b.DueDate.Time.Before(params.EndDate) {
				*events = append(*events, CalendarEvent{
					ID:     b.ID,
					Title:  "Return: " + b.ResourceTitle + " (" + b.FirstName + ")",
					Type:   "library",
					Date:   b.DueDate.Time,
					Source: "library_borrowings",
					Color:  "#f43f5e", // Rose
				})
			}
		}
	case "student", "teacher":
		// Get borrowings for this user
		borrowings, _ := s.store.ListBorrowingsByUserID(ctx, db.ListBorrowingsByUserIDParams{
			UserID: params.UserID,
			Status: "active",
		})
		for _, b := range borrowings {
			if b.DueDate.Time.After(params.StartDate) && b.DueDate.Time.Before(params.EndDate) {
				*events = append(*events, CalendarEvent{
					ID:     b.ID,
					Title:  "Book Due: " + b.ResourceTitle,
					Type:   "library",
					Date:   b.DueDate.Time,
					Source: "library_borrowings",
					Color:  "#f43f5e", // Rose
				})
			}
		}
	}
}

func (s *Service) aggregateGradingEvents(ctx context.Context, params GetEventsParams, events *[]CalendarEvent) {
	// Report Card release dates
	// TODO: Add logic for report cards if they have a release date or published_at
}

func (s *Service) aggregatePastQuestionEvents(ctx context.Context, params GetEventsParams, events *[]CalendarEvent) {
	// Practice sessions
	if params.Role == "student" {
		student, err := s.store.GetStudentByUserID(ctx, params.UserID)
		if err == nil {
			sessions, _ := s.store.GetStudentPracticeHistory(ctx, student.ID)
			for _, sess := range sessions {
				if sess.StartTime.Time.After(params.StartDate) && sess.StartTime.Time.Before(params.EndDate) {
					*events = append(*events, CalendarEvent{
						ID:     sess.ID,
						Title:  "Practice Test: " + sess.SubjectName,
						Type:   "past_question",
						Date:   sess.StartTime.Time,
						Source: "student_practice_sessions",
						Color:  "#06b6d4", // Cyan
					})
				}
			}
		}
	}
}

func (s *Service) CreateManualEvent(ctx context.Context, schoolID uuid.UUID, creatorID uuid.UUID, req CreateManualEventRequest) (db.SchoolEvent, error) {
	return s.store.CreateSchoolEvent(ctx, db.CreateSchoolEventParams{
		SchoolID:    schoolID,
		Title:       req.Title,
		Description: &req.Description,
		StartTime:   pgtype.Timestamptz{Time: req.StartTime, Valid: true},
		EndTime:     pgtype.Timestamptz{Time: req.EndTime, Valid: true},
		Category:    req.Category,
		IsHoliday:   &req.IsHoliday,
		CreatedBy:   pgtype.UUID{Bytes: creatorID, Valid: true},
	})
}
