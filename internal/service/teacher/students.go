package teacher

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"
)

type StudentPerformance struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Avatar   *string   `json:"avatar"`
	Class    string    `json:"class"`
	Progress float64   `json:"progress"`
	Grade    string    `json:"grade"`
	Status   string    `json:"status"` // Excellent, Good, Average, Struggling
}

type StudentFilter struct {
	ClassID   uuid.UUID
	SubjectID uuid.UUID
	Status    string
	Search    string
}

// GetClassStudentsPerformance fetches all students in a class and calculates their performance for a specific subject
func (s *Service) GetClassStudentsPerformance(ctx context.Context, teacherID uuid.UUID, filters StudentFilter) ([]StudentPerformance, error) {
	// 1. Fetch Class Students
	students, err := s.store.ListStudentsWithUsersByClassInstance(ctx, filters.ClassID)
	if err != nil {
		return nil, err
	}

	// 2. Fetch Assignments for Subject to calculate max score and get submissions
	assignments, err := s.store.ListAssignmentsBySubject(ctx, filters.SubjectID)
	if err != nil {
		return nil, err
	}

	// 3. Fetch Quizzes for Subject
	quizzes, err := s.store.ListQuizzesBySubject(ctx, filters.SubjectID)
	if err != nil {
		return nil, err
	}

	// 4. Calculate Scores per Student
	studentScores := make(map[uuid.UUID]float64)
	totalSubjectMaxScore := 0.0

	// Process Assignments
	for _, assignment := range assignments {
		totalSubjectMaxScore += assignment.MaxScore

		// Fetch submissions for this assignment
		submissions, err := s.store.ListAssignmentSubmissionsByAssignment(ctx, assignment.ID)
		if err != nil {
			// Log error specifically? For now return.
			return nil, err
		}
		for _, sub := range submissions {
			// Only count graded or valid scores?
			// Assuming sub.Score is *float64
			if sub.Score != nil {
				studentScores[sub.StudentID] += *sub.Score
			}
		}
	}

	// Process Quizzes
	for _, quiz := range quizzes {
		// Calculate Max Score for Quiz
		// Questions is []byte JSON
		quizMaxScore := 0.0
		var questions []struct {
			Points float64 `json:"points"`
		}
		if len(quiz.Questions) > 0 {
			if err := json.Unmarshal(quiz.Questions, &questions); err == nil {
				for _, q := range questions {
					quizMaxScore += q.Points
				}
			}
		}
		totalSubjectMaxScore += quizMaxScore

		// Fetch submissions
		submissions, err := s.store.ListQuizSubmissionsByQuiz(ctx, quiz.ID)
		if err != nil {
			return nil, err
		}
		for _, sub := range submissions {
			if sub.Score != nil {
				studentScores[sub.StudentID] += *sub.Score
			}
		}
	}

	results := []StudentPerformance{}

	// Helper to calculate grade letter
	getGradeLetter := func(p float64) string {
		if p >= 90 {
			return "A"
		}
		if p >= 80 {
			return "B"
		}
		if p >= 70 {
			return "C"
		}
		if p >= 60 {
			return "D"
		}
		return "F"
	}

	// Helper to calculate status
	getStatus := func(p float64) string {
		if p >= 90 {
			return "Excellent"
		}
		if p >= 80 {
			return "Good"
		}
		if p >= 60 {
			return "Average"
		}
		return "Struggling"
	}

	for _, student := range students {
		// Filter by search term
		if filters.Search != "" {
			searchLower := strings.ToLower(filters.Search)
			name := strings.ToLower(student.FirstName + " " + student.LastName)
			email := ""
			if student.Email != nil {
				email = strings.ToLower(*student.Email)
			}
			if !strings.Contains(name, searchLower) && !strings.Contains(email, searchLower) {
				continue
			}
		}

		score := studentScores[student.StudentID]
		progress := 0.0
		if totalSubjectMaxScore > 0 {
			progress = (score / totalSubjectMaxScore) * 100
		}

		status := getStatus(progress)
		if filters.Status != "" && filters.Status != "all" && status != filters.Status {
			continue
		}

		email := ""
		if student.Email != nil {
			email = *student.Email
		}

		results = append(results, StudentPerformance{
			ID:     student.StudentID,
			Name:   student.FirstName + " " + student.LastName,
			Email:  email,
			Avatar: nil, // Avatar not available in student struct currently
			Class:  "",  // Class name not readily available in this query, frontend knows the class context anyway?
			// Check if ListStudentsWithUsersByClassInstanceRow has Class info? No.
			// But the filter has ClassID, so we know the class. Frontend can display it.
			Progress: progress,
			Grade:    getGradeLetter(progress),
			Status:   status,
		})
	}

	return results, nil
}
