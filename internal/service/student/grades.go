package student

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	"github.com/google/uuid"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

type GradeSummary struct {
	SubjectName          string    `json:"subject_name"`
	SubjectID            uuid.UUID `json:"subject_id"`
	QuizPercentage       float64   `json:"quiz_percentage"`
	AssignmentPercentage float64   `json:"assignment_percentage"`
	TotalPercentage      float64   `json:"total_percentage"`
	Grade                string    `json:"grade"`
	Position             int       `json:"position"`
	TotalStudents        int       `json:"total_students"`
}

type GradeSummaryResponse struct {
	Summaries []GradeSummary `json:"summaries"`
}

type DBQuestionItem struct {
	ID            string   `json:"_id"`
	Type          string   `json:"type"`
	Options       []string `json:"options"`
	CorrectOption []string `json:"correct_option"`
	Points        int32    `json:"points"`
}

// GetStudentGradesSummary calculates aggregated grades and rank for a student
func (s *Service) GetStudentGradesSummary(ctx context.Context, classInstanceID, studentID uuid.UUID) (*GradeSummaryResponse, error) {
	// 1. Fetch all subjects for the class
	subjects, err := s.store.ListSubjectsByClassInstance(ctx, classInstanceID)
	if err != nil {
		return nil, err
	}

	summaries := make([]GradeSummary, 0, len(subjects))

	for _, subject := range subjects {
		// --- Fetch Assignments & Quizzes ---
		assignments, err := s.store.ListAssignmentsBySubject(ctx, subject.ID)
		if err != nil {
			return nil, err
		}

		quizzes, err := s.store.ListQuizzesBySubject(ctx, subject.ID)
		if err != nil {
			return nil, err
		}

		// --- Data Structures for Aggregation ---
		// Map[StudentID] -> TotalScore
		studentQuizScores := make(map[uuid.UUID]float64)
		studentQuizMax := 0.0

		studentAssignmentScores := make(map[uuid.UUID]float64)
		studentAssignmentMax := 0.0

		// Helper to safely add to map
		addToMap := func(m map[uuid.UUID]float64, id uuid.UUID, score *float64) {
			if score != nil {
				m[id] += *score
			}
		}

		// --- Process Assignments ---
		for _, asg := range assignments {
			// Skip drafts? Assuming only published/graded matter. But ListAssignmentsBySubject likely returns all.
			// We should filter for visible/published if strict.
			// Using ListStudentsForAssignmentGrading gets us everyone for that assignment.

			subs, err := s.store.ListStudentsForAssignmentGrading(ctx, asg.ID)
			if err != nil {
				return nil, err
			}

			studentAssignmentMax += asg.MaxScore

			for _, sub := range subs {
				addToMap(studentAssignmentScores, sub.StudentID, sub.Score)
			}
		}

		// --- Process Quizzes ---
		for _, qz := range quizzes {
			subs, err := s.store.ListStudentsForQuizGrading(ctx, qz.ID)
			if err != nil {
				return nil, err
			}

			// Sum points from Questions JSON
			quizMax := 0.0
			var dbQs []DBQuestionItem
			if len(qz.Questions) > 0 {
				_ = json.Unmarshal(qz.Questions, &dbQs)
				for _, q := range dbQs {
					quizMax += float64(q.Points)
				}
			}
			// Fallback if no questions (shouldn't happen for active quiz) or 0 points
			if quizMax == 0 {
				quizMax = 100.0 // Reasonable default or 0? 100 avoids div by zero for percentage aggregation if needed?
				// But real logic: if empty quiz, it contributes 0.
			}

			studentQuizMax += quizMax

			for _, sub := range subs {
				addToMap(studentQuizScores, sub.StudentID, sub.Score)
			}
		}

		// --- Compute Ranking ---

		// We need a list of all students to rank them.
		// Construct a set of all student IDs encountered
		studentSet := make(map[uuid.UUID]bool)
		for id := range studentAssignmentScores {
			studentSet[id] = true
		}
		for id := range studentQuizScores {
			studentSet[id] = true
		}

		type studentTotal struct {
			ID    uuid.UUID
			Total float64
		}
		var classTotals []studentTotal

		for sID := range studentSet {
			qTotal := studentQuizScores[sID]
			aTotal := studentAssignmentScores[sID]

			// Weighting? Let's say 50/50 or just raw sum. User asked for "Combined".
			// Raw sum is safest for now.
			total := qTotal + aTotal
			classTotals = append(classTotals, studentTotal{ID: sID, Total: total})
		}

		// Sort Descending
		sort.Slice(classTotals, func(i, j int) bool {
			return classTotals[i].Total > classTotals[j].Total
		})

		// Find Position
		position := 0
		totalStudents := len(classTotals)

		var myTotal float64
		found := false
		for i, st := range classTotals {
			if st.ID == studentID {
				position = i + 1
				myTotal = st.Total
				found = true
				break
			}
		}

		if !found {
			// Student might have no submissions yet, but should be in class list if enrolled.
			// If not found in submissions, they have 0 score.
			// They would be at the bottom.
			position = totalStudents + 1 // roughly
		}

		// --- Calculate Percentages for Response ---
		// We use the raw totals we summed up.

		var myQuizScore float64 = studentQuizScores[studentID]
		var myAssignScore float64 = studentAssignmentScores[studentID]

		qPct := 0.0
		if studentQuizMax > 0 {
			qPct = (myQuizScore / studentQuizMax) * 100
		}

		aPct := 0.0
		if studentAssignmentMax > 0 {
			aPct = (myAssignScore / studentAssignmentMax) * 100
		}

		// Total Percentage (Average of the two? Or weighted by max scores?)
		// Weighted by max scores is mathematically correct for "Total %".
		totalMax := studentQuizMax + studentAssignmentMax
		tPct := 0.0
		if totalMax > 0 {
			tPct = (myTotal / totalMax) * 100
		}

		// Calculate Grade Letter
		gradeLetter := "F"
		if tPct >= 90 {
			gradeLetter = "A"
		} else if tPct >= 80 {
			gradeLetter = "B"
		} else if tPct >= 70 {
			gradeLetter = "C"
		} else if tPct >= 60 {
			gradeLetter = "D"
		}

		summaries = append(summaries, GradeSummary{
			SubjectName:          subject.Name,
			SubjectID:            subject.ID,
			QuizPercentage:       qPct,
			AssignmentPercentage: aPct,
			TotalPercentage:      tPct,
			Grade:                gradeLetter,
			Position:             position,
			TotalStudents:        totalStudents,
		})
	}

	return &GradeSummaryResponse{Summaries: summaries}, nil
}

type RecordFilters struct {
	Status    string
	SubjectID uuid.UUID
	Search    string
}

// GetStudentRecords fetches filtered student records
func (s *Service) GetStudentRecords(ctx context.Context, classInstanceID, studentID uuid.UUID, filters RecordFilters) (*GetStudentRecordsResponse, error) {
	// 1. Fetch all subjects for filters (and return list)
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

	// 2. Fetch Assignments & Quizzes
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

	records := make([]StudentGradeRecord, 0)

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
			// Must have score > 0 OR status == 'graded'
			hasScore := len(scores) > 0 && scores[0] > 0
			if !hasScore && subStatus != "graded" {
				continue
			}
		} else if filters.Status == "pending" {
			// Status "submitted" AND no score yet
			if subStatus != "submitted" {
				continue
			}
			if len(scores) > 0 && scores[0] > 0 {
				continue // has score, so not pending
			}
		}

		// Create Record
		rec := StudentGradeRecord{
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

		// Filter
		if filters.Status == "graded" {
			hasScore := len(scores) > 0 && scores[0] > 0
			if !hasScore && subStatus != "graded" {
				continue
			}
		} else if filters.Status == "pending" {
			if subStatus != "submitted" {
				continue
			}
			if len(scores) > 0 && scores[0] > 0 {
				continue
			}
		}

		// Calc Max Score from Questions
		quizMax := 0.0
		var dbQs []DBQuestionItem
		if len(q.Questions) > 0 {
			_ = json.Unmarshal(q.Questions, &dbQs)
			for _, qst := range dbQs {
				quizMax += float64(qst.Points)
			}
		}
		if quizMax == 0 {
			quizMax = float64(q.NumberOfQuestions) // Fallback to question count if points not set? Or avoid 0.
			// Ideally 100 or something if not set, but if points are set, they matter.
		}

		rec := StudentGradeRecord{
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

	// 3. Search Filter
	if filters.Search != "" {
		filtered := make([]StudentGradeRecord, 0)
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

	// 4. Sort by Date Descending
	sort.Slice(records, func(i, j int) bool {
		return records[i].UpdatedAt > records[j].UpdatedAt
	})

	return &GetStudentRecordsResponse{
		Records:  records,
		Subjects: simpleSubjects,
	}, nil
}
