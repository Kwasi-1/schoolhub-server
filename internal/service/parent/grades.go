package parent

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

type DBQuestionItem struct {
	ID            string   `json:"_id"`
	Type          string   `json:"type"`
	Options       []string `json:"options"`
	CorrectOption []string `json:"correct_option"`
	Points        int32    `json:"points"`
}

// GetChildRecords fetches filtered grade records for a specific child
func (s *Service) GetChildRecords(ctx context.Context, parentID, studentID uuid.UUID, filters RecordFilters) (*GetChildRecordsResponse, error) {
	// 1. Verify Parent-Child Relationship
	// (Reusing logic from GetChildOverview really, maybe extract verification later)
	guardian, err := s.store.GetGuardianByUserID(ctx, parentID)
	if err != nil {
		return nil, err
	}
	// Check link
	students, err := s.store.ListStudentsByGuardian(ctx, guardian.ID)
	if err != nil {
		return nil, err
	}
	isLinked := false
	var studentDetails db.ListStudentsByGuardianRow
	for _, st := range students {
		if st.StudentID == studentID {
			isLinked = true
			studentDetails = st
			break
		}
	}
	// Security: If not linked, fail
	// Security: If not linked, fail
	if !isLinked {
		return nil, fmt.Errorf("unauthorized access to student")
	}

	classInstanceID := studentDetails.ClassInstanceID // uuid.UUID directly

	// 2. Fetch Subjects (for filters sidebar/response)
	subjects, err := s.store.ListSubjectsByClassInstance(ctx, classInstanceID)
	if err != nil {
		return nil, err
	}
	simpleSubjects := make([]SubjectSimpleInfo, len(subjects))
	for i, sub := range subjects {
		simpleSubjects[i] = SubjectSimpleInfo{
			ID:   sub.ID,
			Name: sub.Name,
		}
	}

	// 3. Fetch Assignments & Quizzes
	assignments, err := s.store.ListVisibleAssignmentsForStudent(ctx, db.ListVisibleAssignmentsForStudentParams{
		ClassInstanceID: classInstanceID,
		StudentID:       studentID,
	})
	if err != nil {
		return nil, err
	}

	quizzes, err := s.store.ListVisibleQuizzesForStudent(ctx, db.ListVisibleQuizzesForStudentParams{
		ClassInstanceID: classInstanceID,
		StudentID:       studentID,
	})
	if err != nil {
		return nil, err
	}

	records := make([]ChildGradeRecord, 0)

	// interfaceToString removed as unused

	// --- Process Assignments ---
	for _, a := range assignments {
		// Filter by Subject
		if filters.SubjectID != uuid.Nil && a.SubjectID != filters.SubjectID {
			continue
		}

		// Status calculation
		subStatus := "not_submitted"
		if a.SubmissionStatus.Valid {
			subStatus = string(a.SubmissionStatus.SubmissionStatus)
		}

		// Scores
		var scores []float64
		if a.SubmissionScore != nil {
			scores = []float64{*a.SubmissionScore}
		}

		// Filter by Tab/Status
		if filters.Status == "graded" {
			hasScore := len(scores) > 0 && scores[0] > 0
			if !hasScore && subStatus != "graded" {
				continue
			}
		} else if filters.Status == "pending" {
			if subStatus != "submitted" {
				continue
			}
			if len(scores) > 0 {
				continue
			}
		}

		rec := ChildGradeRecord{
			ID: a.ID,
			Source: GradeSource{
				ID:    a.ID,
				Title: a.Title,
				Type:  "assignment",
			},
			Subject: SubjectSimpleInfo{
				ID:   a.SubjectID,
				Name: a.SubjectName,
			},
			Scores:    scores,
			MaxScore:  a.MaxScore,
			Status:    subStatus,
			UpdatedAt: a.UpdatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
			// Feedback? Assignment query row might not have it.
			// ListVisibleAssignmentsForStudentRow has: ...
			// It has SubmissionFeedback? Let's check `assignments.sql.go`.
			// It likely DOES NOT have feedback in the "Visible Assignments" list query unless joined.
			// Student service fetches `ListAssignmentsBySubjectForStudent` maybe?
			// Actually StudentService uses `ListVisibleAssignmentsForStudent`.
			// Let's check `assignments.sql.go` for `ListVisibleAssignmentsForStudentRow` fields.
		}
		records = append(records, rec)
	}

	// --- Process Quizzes ---
	for _, q := range quizzes {
		if filters.SubjectID != uuid.Nil && q.SubjectID != filters.SubjectID {
			continue
		}

		subStatus := "not_submitted"
		if q.SubmissionStatus.Valid {
			subStatus = string(q.SubmissionStatus.SubmissionStatus)
		}

		var scores []float64
		if q.SubmissionScore != nil {
			scores = []float64{*q.SubmissionScore}
		}

		if filters.Status == "graded" {
			hasScore := len(scores) > 0 && scores[0] > 0
			if !hasScore && subStatus != "graded" {
				continue
			}
		} else if filters.Status == "pending" {
			if subStatus != "submitted" {
				continue
			}
			if len(scores) > 0 {
				continue
			}
		}

		// Calc Max Score
		quizMax := 0.0
		var dbQs []DBQuestionItem
		if len(q.Questions) > 0 {
			_ = json.Unmarshal(q.Questions, &dbQs)
			for _, qst := range dbQs {
				quizMax += float64(qst.Points)
			}
		}
		if quizMax == 0 {
			quizMax = float64(q.NumberOfQuestions) * 10.0 // Consistent default
		}

		rec := ChildGradeRecord{
			ID: q.ID,
			Source: GradeSource{
				ID:    q.ID,
				Title: q.Title,
				Type:  "quiz",
			},
			Subject: SubjectSimpleInfo{
				ID:   q.SubjectID,
				Name: q.SubjectName,
			},
			Scores:    scores,
			MaxScore:  quizMax,
			Status:    subStatus,
			UpdatedAt: q.UpdatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
		}
		records = append(records, rec)
	}

	// 4. Search Filter
	if filters.Search != "" {
		filtered := make([]ChildGradeRecord, 0)
		search := strings.ToLower(filters.Search)
		for _, r := range records {
			titleMatch := strings.Contains(strings.ToLower(r.Source.Title), search)
			subjectMatch := strings.Contains(strings.ToLower(r.Subject.Name), search)
			if titleMatch || subjectMatch {
				filtered = append(filtered, r)
			}
		}
		records = filtered
	}

	// 5. Sort by Date Descending
	sort.Slice(records, func(i, j int) bool {
		return records[i].UpdatedAt > records[j].UpdatedAt
	})

	return &GetChildRecordsResponse{
		Records:  records,
		Subjects: simpleSubjects,
	}, nil
}
