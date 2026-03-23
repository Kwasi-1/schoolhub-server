package teacher

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/google/uuid"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

type StudentReportOverview struct {
	StudentID     uuid.UUID `json:"student_id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	OverallGrade  string    `json:"overall_grade"`
	OverallScore  float64   `json:"overall_score"`
	ClassRank     int       `json:"class_rank"`
	TotalStudents int       `json:"total_students"`
}

type StudentFullReport struct {
	Student    StudentReportOverview `json:"student"`
	Subjects   []SubjectReport       `json:"subjects"`
	Attendance float64               `json:"attendance_percentage"` // Placeholder for now
}

type SubjectReport struct {
	SubjectName     string    `json:"subject_name"`
	SubjectID       uuid.UUID `json:"subject_id"`
	QuizScore       float64   `json:"quiz_score"`
	QuizMax         float64   `json:"quiz_max"`
	AssignmentScore float64   `json:"assignment_score"`
	AssignmentMax   float64   `json:"assignment_max"`
	TotalScore      float64   `json:"total_score"`
	TotalMax        float64   `json:"total_max"`
	Percentage      float64   `json:"percentage"`
	Grade           string    `json:"grade"`
}

// GetClassReportsOverview calculates overall performance for all students in a class
func (s *Service) GetClassReportsOverview(ctx context.Context, classID uuid.UUID) ([]StudentReportOverview, error) {
	// 1. Fetch all students in the class
	students, err := s.store.ListStudentsWithUsersByClassInstance(ctx, classID)
	if err != nil {
		return nil, err
	}

	if len(students) == 0 {
		return []StudentReportOverview{}, nil
	}

	// 2. Fetch all subjects for the class
	subjects, err := s.store.ListSubjectsByClassInstance(ctx, classID)
	if err != nil {
		return nil, err
	}

	// 3. Prepare data structures to hold scores per student
	// map[StudentID] -> TotalScoreAcrossAllSubjects
	studentTotalScores := make(map[uuid.UUID]float64)
	studentTotalMax := make(map[uuid.UUID]float64)

	// We iterate per subject to fetch grades efficiently (grouping by subject usually matches DB access patterns)
	for _, subject := range subjects {
		// Fetch Assignments & Quizzes
		assignments, err := s.store.ListAssignmentsBySubject(ctx, subject.ID)
		if err != nil {
			return nil, err
		}
		quizzes, err := s.store.ListQuizzesBySubject(ctx, subject.ID)
		if err != nil {
			return nil, err
		}

		// Process Assignments
		for _, asg := range assignments {
			subs, err := s.store.ListStudentsForAssignmentGrading(ctx, asg.ID)
			if err != nil {
				return nil, err
			}
			for _, sub := range subs {
				if sub.Score != nil {
					studentTotalScores[sub.StudentID] += *sub.Score
				}
			}
			// Add MaxScore to all students (even if they didn't submit, they could have earned it)
			// OR: Should we only count max score if they were assigned?
			// Assumption: All students in class are assigned all assignments in class subjects.
			for _, stu := range students {
				studentTotalMax[stu.StudentID] += asg.MaxScore
			}
		}

		// Process Quizzes
		for _, qz := range quizzes {
			subs, err := s.store.ListStudentsForQuizGrading(ctx, qz.ID)
			if err != nil {
				return nil, err
			}

			// Calculate Quiz Max
			quizMax := 0.0
			var questions []struct {
				Points float64 `json:"points"`
			}
			if len(qz.Questions) > 0 {
				if err := json.Unmarshal(qz.Questions, &questions); err == nil {
					for _, q := range questions {
						quizMax += q.Points
					}
				}
			}
			if quizMax == 0 {
				quizMax = 100.0 // Default fallback if no points defined but quiz exists
			}

			for _, sub := range subs {
				if sub.Score != nil {
					studentTotalScores[sub.StudentID] += *sub.Score
				}
			}

			for _, stu := range students {
				studentTotalMax[stu.StudentID] += quizMax
			}
		}
	}

	// 4. Calculate Ranks
	type rankItem struct {
		ID    uuid.UUID
		Score float64 // Percentage? Or Raw Total?
		// Percentage is fairer if max scores differ per student (unlikely in same class), but "Average Percentage" is best for GPA.
		// Let's use Overall Percentage = (Total Earned / Total Max) * 100
		Percentage float64
	}
	rankList := make([]rankItem, 0, len(students))

	for _, stu := range students {
		earned := studentTotalScores[stu.StudentID]
		max := studentTotalMax[stu.StudentID]
		pct := 0.0
		if max > 0 {
			pct = (earned / max) * 100
		}
		rankList = append(rankList, rankItem{ID: stu.StudentID, Score: earned, Percentage: pct})
	}

	// Sort by Percentage Descending
	sort.Slice(rankList, func(i, j int) bool {
		return rankList[i].Percentage > rankList[j].Percentage
	})

	// Map ID to Rank
	rankMap := make(map[uuid.UUID]int)
	for i, item := range rankList {
		rankMap[item.ID] = i + 1
	}

	// 5. Build Result
	results := make([]StudentReportOverview, 0, len(students))
	for _, stu := range students {
		earned := studentTotalScores[stu.StudentID]
		max := studentTotalMax[stu.StudentID]
		pct := 0.0
		if max > 0 {
			pct = (earned / max) * 100
		}

		results = append(results, StudentReportOverview{
			StudentID:     stu.StudentID,
			Name:          stu.FirstName + " " + stu.LastName,
			Email:         strOrEmpty(stu.Email),
			OverallGrade:  getGradeLetter(pct),
			OverallScore:  pct,
			ClassRank:     rankMap[stu.StudentID],
			TotalStudents: len(students),
		})
	}

	// Sort by Name? Or Rank? User probably wants Rank or Name. Let's sort by Name for the list, or Rank.
	// Rank seems more useful for "Performance" overview, but "Reports" might be alphabetical.
	// Let's sort by Name for now as it's a list for teachers to find students.
	sort.Slice(results, func(i, j int) bool {
		return results[i].Name < results[j].Name
	})

	return results, nil
}

// GetStudentFullReport generates a detailed report card for a student
func (s *Service) GetStudentFullReport(ctx context.Context, studentID, classID uuid.UUID) (*StudentFullReport, error) {
	// Reusing similar logic but focused on one student and broken down by subject

	students, err := s.store.ListStudentsWithUsersByClassInstance(ctx, classID)
	if err != nil {
		return nil, err
	}

	// Find our student
	var targetStudent *db.ListStudentsWithUsersByClassInstanceRow
	for _, stu := range students {
		if stu.StudentID == studentID {
			sCopy := stu
			targetStudent = &sCopy
			break
		}
	}
	if targetStudent == nil {
		// Should return error or empty?
		return nil, nil // Or specific error "Student not found in class"
	}

	subjects, err := s.store.ListSubjectsByClassInstance(ctx, classID)
	if err != nil {
		return nil, err
	}

	subjectReports := make([]SubjectReport, 0, len(subjects))

	// Totals for overall calculation
	grandTotalEarned := 0.0
	grandTotalMax := 0.0

	// We need class rank for the *overall* report card too.
	// Optimized approach: We could call GetClassReportsOverview to get the rank and overall stats?
	// Yes, that's DRYer and ensures consistency. But it might be heavy.
	// However, generating a single report card often happens in isolation.
	// But without processing all students, we can't get Rank.
	// So we DO need to process all students to get the Rank.
	// Let's call GetClassReportsOverview internally to get the ranking/overall part!

	overviewList, err := s.GetClassReportsOverview(ctx, classID)
	if err != nil {
		return nil, err
	}

	var studentOverview StudentReportOverview
	for _, o := range overviewList {
		if o.StudentID == studentID {
			studentOverview = o
			break
		}
	}

	// Now calculate subject breakdowns for THIS student
	for _, sub := range subjects {
		assignments, err := s.store.ListAssignmentsBySubject(ctx, sub.ID)
		if err != nil {
			return nil, err
		}

		// Optimization: ListAssignmentSubmissionsByStudent is lighter than fetching all class submissions
		assignSubs, err := s.store.ListAssignmentSubmissionsByStudent(ctx, studentID)
		if err != nil {
			return nil, err
		}
		// Convert to map for quick lookup? Or just iterate.
		// Need to match assignment ID.
		assignSubMap := make(map[uuid.UUID]float64)
		for _, sub := range assignSubs {
			if sub.Score != nil {
				assignSubMap[sub.AssignmentID] = *sub.Score
			}
		}

		assignTotal := 0.0
		assignMax := 0.0
		for _, a := range assignments {
			assignMax += a.MaxScore
			if score, ok := assignSubMap[a.ID]; ok {
				assignTotal += score
			}
		}

		// Quizzes
		quizzes, err := s.store.ListQuizzesBySubject(ctx, sub.ID)
		if err != nil {
			return nil, err
		}
		quizSubs, err := s.store.ListQuizSubmissionsByStudent(ctx, studentID)
		if err != nil {
			return nil, err
		}
		quizSubMap := make(map[uuid.UUID]float64)
		for _, sub := range quizSubs {
			if sub.Score != nil {
				quizSubMap[sub.QuizID] = *sub.Score
			}
		}

		quizTotal := 0.0
		quizMaxTotal := 0.0
		for _, q := range quizzes {
			// Calculate Quiz Max (Reuse logic)
			qMax := 0.0
			var questions []struct {
				Points float64 `json:"points"`
			}
			if len(q.Questions) > 0 {
				if err := json.Unmarshal(q.Questions, &questions); err == nil {
					for _, qst := range questions {
						qMax += qst.Points
					}
				}
			}
			if qMax == 0 {
				qMax = 100.0
			}
			quizMaxTotal += qMax

			if score, ok := quizSubMap[q.ID]; ok {
				quizTotal += score
			}
		}

		total := assignTotal + quizTotal
		max := assignMax + quizMaxTotal
		pct := 0.0
		if max > 0 {
			pct = (total / max) * 100
		}

		grandTotalEarned += total
		grandTotalMax += max

		subjectReports = append(subjectReports, SubjectReport{
			SubjectName:     sub.Name,
			SubjectID:       sub.ID,
			QuizScore:       quizTotal,
			QuizMax:         quizMaxTotal,
			AssignmentScore: assignTotal,
			AssignmentMax:   assignMax,
			TotalScore:      total,
			TotalMax:        max,
			Percentage:      pct,
			Grade:           getGradeLetter(pct),
		})
	}

	return &StudentFullReport{
		Student:    studentOverview,
		Subjects:   subjectReports,
		Attendance: 95.0, // Mock Attendance
	}, nil
}

// Helper functions (duplicated from students.go for now, or move to shared util)
func getGradeLetter(p float64) string {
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

func strOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
