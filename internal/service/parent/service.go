package parent

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type Service struct {
	store *db.Store
}

func NewService(store *db.Store) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) GetParentDashboard(ctx context.Context, userID uuid.UUID) (*DashboardResponse, error) {
	// 1. Get Guardian ID
	guardian, err := s.store.GetGuardianByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 2. Get Linked Students
	students, err := s.store.ListStudentsByGuardian(ctx, guardian.ID)
	if err != nil {
		return nil, err
	}

	// 3. Calculate Stats (Mocked or Simple Aggregation)
	childrenCount := len(students)
	avgGPA := 3.8 // Mocked for now, or calculate if data exists

	// Announcements (Mocked)
	announcements := []AnnouncementItem{
		{
			ID:      "1",
			Title:   "Parent-Teacher Conference",
			Content: "Conferences are scheduled for next month. Please sign up.",
			Date:    time.Now().Format("Jan 02, 2006"),
			Author:  "Principal's Office",
		},
		{
			ID:      "2",
			Title:   "School Holiday",
			Content: "School will be closed on Friday for Teacher Training.",
			Date:    time.Now().AddDate(0, 0, -2).Format("Jan 02, 2006"),
			Author:  "Administration",
		},
	}

	return &DashboardResponse{
		Stats: ParentDashboardStats{
			ChildrenCount: childrenCount,
			AvgGPA:        avgGPA,
			Messages:      3, // Mock
			Events:        5, // Mock
		},
		Announcements: announcements,
	}, nil
}

func (s *Service) GetChildren(ctx context.Context, userID uuid.UUID) (*ParentChildrenListResponse, error) {
	guardian, err := s.store.GetGuardianByUserID(ctx, userID)
	if err != nil {
		fmt.Printf("GetChildren: Guardian not found for UserID %s: %v\n", userID, err)
		return nil, err
	}
	fmt.Printf("GetChildren: Found Guardian %s for UserID %s\n", guardian.ID, userID)

	rows, err := s.store.ListStudentsByGuardian(ctx, guardian.ID)
	if err != nil {
		fmt.Printf("GetChildren: Error listing students for Guardian %s: %v\n", guardian.ID, err)
		return nil, err
	}
	fmt.Printf("GetChildren: Found %d students for Guardian %s\n", len(rows), guardian.ID)

	children := make([]ChildSummary, len(rows))
	for i, r := range rows {
		grade := r.Grade
		if r.ClassName != nil {
			grade = *r.ClassName // Or a mix
		}

		children[i] = ChildSummary{
			ID:           r.StudentID, // This is Student UUID
			UserID:       r.UserID,
			FirstName:    r.FirstName,
			LastName:     r.LastName,
			Grade:        grade,
			School:       "Mhilson High", // Fixed or from DB
			Avatar:       fmt.Sprintf("https://ui-avatars.com/api/?name=%s+%s&background=random&color=fff", r.FirstName, r.LastName),
			Relationship: r.Relationship,
			Age:          14, // Mock
		}
	}

	return &ParentChildrenListResponse{
		Children: children,
	}, nil
}

func (s *Service) GetChildOverview(ctx context.Context, parentUserID, studentID uuid.UUID) (*ChildOverviewResponse, error) {
	// Verify relationship
	guardian, err := s.store.GetGuardianByUserID(ctx, parentUserID)
	if err != nil {
		return nil, err
	}

	students, err := s.store.ListStudentsByGuardian(ctx, guardian.ID)
	if err != nil {
		return nil, err
	}

	var studentDetails db.ListStudentsByGuardianRow
	isLinked := false
	for _, st := range students {
		if st.StudentID == studentID {
			isLinked = true
			studentDetails = st
			break
		}
	}
	if !isLinked {
		return nil, fmt.Errorf("unauthorized access to student")
	}

	// 1. Fetch Class Instance ID
	// studentDetails.ClassInstanceID is uuid.UUID
	classInstanceID := studentDetails.ClassInstanceID

	// 2. Fetch Data
	// Assignments
	assignments, _ := s.store.ListVisibleAssignmentsForStudent(ctx, db.ListVisibleAssignmentsForStudentParams{
		ClassInstanceID: classInstanceID,
		StudentID:       studentID,
	})
	assignmentSubs, _ := s.store.ListAssignmentSubmissionsByStudent(ctx, studentID)

	// Quizzes
	quizzes, _ := s.store.ListVisibleQuizzesForStudent(ctx, db.ListVisibleQuizzesForStudentParams{
		ClassInstanceID: classInstanceID,
		StudentID:       studentID,
	})
	quizSubs, _ := s.store.ListQuizSubmissionsByStudent(ctx, studentID)

	// 4. Calculate Academic Stats
	totalEarned := 0.0
	totalPossible := 0.0

	// Process Assignment Scores
	assignMap := make(map[uuid.UUID]db.ListVisibleAssignmentsForStudentRow)
	for _, a := range assignments {
		assignMap[a.ID] = a
	}

	for _, sub := range assignmentSubs {
		if a, ok := assignMap[sub.AssignmentID]; ok {
			if sub.Score != nil {
				totalEarned += *sub.Score
				totalPossible += a.MaxScore
			}
		}
	}

	// Process Quiz Scores
	quizMap := make(map[uuid.UUID]db.ListVisibleQuizzesForStudentRow)
	for _, q := range quizzes {
		quizMap[q.ID] = q
	}

	for _, sub := range quizSubs {
		if q, ok := quizMap[sub.QuizID]; ok {
			if sub.Score != nil {
				totalEarned += *sub.Score
				totalPossible += float64(q.NumberOfQuestions)
			}
		}
	}

	averagePercent := 0.0
	if totalPossible > 0 {
		averagePercent = (totalEarned / totalPossible) * 100
	}

	// GPA Calculation based on percentage (Simplified)
	gpa := 0.0
	if averagePercent >= 90 {
		gpa = 4.0
	} else if averagePercent >= 80 {
		gpa = 3.0
	} else if averagePercent >= 70 {
		gpa = 2.0
	} else if averagePercent >= 60 {
		gpa = 1.0
	}

	// Quiz Progress
	totalQuizzes := len(quizzes)
	completedQuizzes := 0
	for _, q := range quizzes {
		if q.SubmissionID.Valid {
			completedQuizzes++
		}
	}

	// 5. Recent Activity
	activities := []RecentActivity{}
	// Take last 5 submissions of any type
	count := 0
	for i := len(assignmentSubs) - 1; i >= 0 && count < 3; i-- {
		sub := assignmentSubs[i]
		if a, ok := assignMap[sub.AssignmentID]; ok {
			scoreStr := "-"
			if sub.Score != nil {
				scoreStr = fmt.Sprintf("%.1f/%.0f", *sub.Score, a.MaxScore)
			}
			activities = append(activities, RecentActivity{
				Type:   "Assignment Submitted",
				Course: a.SubjectName,
				Date:   sub.SubmittedAt.Time.Format("2006-01-02"),
				Score:  &scoreStr,
			})
			count++
		}
	}
	for i := len(quizSubs) - 1; i >= 0 && count < 5; i-- {
		sub := quizSubs[i]
		if q, ok := quizMap[sub.QuizID]; ok {
			scoreStr := "-"
			if sub.Score != nil {
				scoreStr = fmt.Sprintf("%.1f/%.0f", *sub.Score, float64(q.NumberOfQuestions))
			}
			activities = append(activities, RecentActivity{
				Type:   "Quiz Completed",
				Course: q.SubjectName,
				Date:   sub.SubmittedAt.Time.Format("2006-01-02"),
				Score:  &scoreStr,
			})
			count++
		}
	}

	// 6. Subjects Progress
	childSubjects := []ChildCourseProgress{}
	subjectsList, _ := s.store.ListSubjectsWithDetailsByClassInstance(ctx, classInstanceID)

	for _, subj := range subjectsList {
		// Calculate subject specific progress
		subjEarned := 0.0
		subjPossible := 0.0

		for _, sub := range assignmentSubs {
			if a, ok := assignMap[sub.AssignmentID]; ok && a.SubjectID == subj.ID {
				if sub.Score != nil {
					subjEarned += *sub.Score
					subjPossible += a.MaxScore
				}
			}
		}
		for _, sub := range quizSubs {
			if q, ok := quizMap[sub.QuizID]; ok && q.SubjectID == subj.ID {
				if sub.Score != nil {
					subjEarned += *sub.Score
					subjPossible += float64(q.NumberOfQuestions)
				}
			}
		}

		progress := 0.0
		if subjPossible > 0 {
			progress = (subjEarned / subjPossible) * 100
		}

		teacherName := "Unknown"
		if subj.TeacherFirstName != nil && subj.TeacherLastName != nil {
			teacherName = fmt.Sprintf("%s %s", *subj.TeacherFirstName, *subj.TeacherLastName)
		}

		childSubjects = append(childSubjects, ChildCourseProgress{
			ID:         subj.ID,
			Name:       subj.Name,
			Instructor: teacherName,
			Progress:   int(progress),
		})
	}

	grade := studentDetails.Grade
	if studentDetails.ClassName != nil {
		grade = *studentDetails.ClassName
	}

	// Attendance Calculation
	attendanceStats, _ := s.store.GetAttendanceStatsByStudent(ctx, studentID)
	counts := AttendanceCounts{}
	totalAtt := 0
	presentAtt := 0
	for _, st := range attendanceStats {
		totalAtt += int(st.Count)
		switch st.Status {
		case db.AttendanceStatusPresent:
			counts.Present = int(st.Count)
			presentAtt += int(st.Count)
		case db.AttendanceStatusAbsent:
			counts.Absent = int(st.Count)
		case db.AttendanceStatusLate:
			counts.Late = int(st.Count)
			presentAtt += int(st.Count)
		case db.AttendanceStatusExcused:
			counts.Excused = int(st.Count)
			presentAtt += int(st.Count)
		}
	}
	attendancePercent := 100.0
	if totalAtt > 0 {
		attendancePercent = (float64(presentAtt) / float64(totalAtt)) * 100
	}

	return &ChildOverviewResponse{
		Child: ChildSummary{
			ID:        studentDetails.StudentID,
			UserID:    studentDetails.UserID,
			FirstName: studentDetails.FirstName,
			LastName:  studentDetails.LastName,
			Grade:     grade,
			School:    "Mhilson High",
			Avatar:    fmt.Sprintf("https://ui-avatars.com/api/?name=%s+%s&background=random&color=fff", studentDetails.FirstName, studentDetails.LastName),
			Age:       14,
		},
		GPA:              gpa,
		AveragePercent:   averagePercent,
		Attendance:       attendancePercent,
		AttendanceCounts: counts,
		Assignments: AssignmentStats{
			Completed: len(assignmentSubs),
			Total:     len(assignments),
		},
		Quizzes: QuizStats{
			Completed: completedQuizzes,
			Total:     totalQuizzes,
		},
		Activities: activities,
		Courses:    childSubjects,
	}, nil
}

func (s *Service) GetChildFees(ctx context.Context, parentUserID, studentID uuid.UUID) (*ChildFeesResponse, error) {
	// 1. Verify relationship
	guardian, err := s.store.GetGuardianByUserID(ctx, parentUserID)
	if err != nil {
		return nil, err
	}

	students, err := s.store.ListStudentsByGuardian(ctx, guardian.ID)
	if err != nil {
		return nil, err
	}

	isLinked := false
	for _, st := range students {
		if st.StudentID == studentID {
			isLinked = true
			break
		}
	}
	if !isLinked {
		return nil, fmt.Errorf("unauthorized access to student fees")
	}

	// 2. Fetch Fees
	fees, err := s.store.ListStudentFees(ctx, studentID)
	if err != nil {
		return nil, err
	}

	// 3. Fetch Payments
	payments, err := s.store.ListPaymentsByStudent(ctx, studentID)
	if err != nil {
		return nil, err
	}

	// 4. Fetch Adjustments
	adjustments, err := s.store.ListAdjustmentsByStudent(ctx, studentID)
	if err != nil {
		return nil, err
	}

	// 5. Convert and aggregate
	res := &ChildFeesResponse{
		OutstandingFees: []StudentFeeItem{},
		PaymentHistory:  []ParentPaymentItem{},
		Adjustments:     []ParentAdjustmentItem{},
	}

	totalFees := 0.0
	for _, f := range fees {
		amount := util.NumericToFloat64(f.AmountDue)
		totalFees += amount

		desc := ""
		if f.Description != nil {
			desc = *f.Description
		}

		res.OutstandingFees = append(res.OutstandingFees, StudentFeeItem{
			ID:          util.PgTypeUUIDToUUID(f.ID),
			FeeName:     f.FeeName,
			Description: desc,
			Amount:      amount,
		})
	}

	totalPaid := 0.0
	for _, p := range payments {
		amount := util.NumericToFloat64(p.Amount)
		if p.Status.Valid && p.Status.PaymentStatusType == db.PaymentStatusTypeCompleted {
			totalPaid += amount
		}

		ref := ""
		if p.Reference != nil {
			ref = *p.Reference
		}

		res.PaymentHistory = append(res.PaymentHistory, ParentPaymentItem{
			ID:              p.ID,
			Amount:          amount,
			Method:          string(p.Method),
			Reference:       ref,
			Status:          string(p.Status.PaymentStatusType),
			TransactionDate: p.TransactionDate.Time.Format("2006-01-02"),
		})
	}

	totalAdjustments := 0.0
	for _, a := range adjustments {
		status := "pending"
		if a.Status.Valid {
			status = string(a.Status.OperationStatus)
		}

		adjAmount := util.NumericToFloat64(a.Amount)
		if status == "approved" {
			if a.AdjustmentType == db.FeeAdjustmentTypeScholarship ||
				a.AdjustmentType == db.FeeAdjustmentTypeWaiver ||
				a.AdjustmentType == db.FeeAdjustmentTypeDiscount {
				totalAdjustments += adjAmount
			} else if a.AdjustmentType == db.FeeAdjustmentTypeAdjustment ||
				a.AdjustmentType == db.FeeAdjustmentTypeCorrection {
				// These could be either way, but usually they are corrections (reductions)
				// For now let's treat them as reductions if positive
				totalAdjustments += adjAmount
			}
		}

		res.Adjustments = append(res.Adjustments, ParentAdjustmentItem{
			ID:             a.ID,
			FeeName:        a.FeeName,
			AdjustmentType: string(a.AdjustmentType),
			Amount:         adjAmount,
			Status:         status,
			CreatedAt:      a.CreatedAt.Time.Format("2006-01-02"),
		})
	}

	currency := "GHS"
	if len(fees) > 0 {
		if fees[0].SchoolCurrency != nil {
			currency = *fees[0].SchoolCurrency
		}
	}

	res.Summary = ChildFeeSummary{
		TotalFees:        totalFees,
		TotalOutstanding: totalFees - totalPaid,
		TotalPaid:        totalPaid,
		Currency:         currency,
	}

	return res, nil
}
