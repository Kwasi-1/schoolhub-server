package student

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"strconv"
	"time"

	"github.com/google/uuid"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

var (
	ErrAssignmentNotFound   = errors.New("assignment not found")
	ErrQuizNotFound         = errors.New("quiz not found")
	ErrSubjectNotFound      = errors.New("subject not found")
	ErrAlreadySubmitted     = errors.New("already submitted")
	ErrSubmissionNotAllowed = errors.New("submission not allowed")
)

type Service struct {
	store *db.Store
}

func NewService(store *db.Store) *Service {
	return &Service{
		store: store,
	}
}

// ==================== Dashboard ====================

func (s *Service) GetDashboardInfo(ctx context.Context, studentID, classInstanceID uuid.UUID) ([]DashboardItem, error) {
	items := make([]DashboardItem, 0)

	// Get visible assignments with submission status
	assignments, err := s.store.ListVisibleAssignmentsForStudent(ctx, db.ListVisibleAssignmentsForStudentParams{
		ClassInstanceID: classInstanceID,
		StudentID:       studentID,
	})
	if err == nil {
		for _, a := range assignments {
			status := "not_submitted"
			if a.SubmissionStatus.Valid {
				status = string(a.SubmissionStatus.SubmissionStatus)
			}
			items = append(items, DashboardItem{
				ID:        a.ID,
				Title:     a.Title,
				Type:      "assignment",
				SubjectID: a.SubjectID,
				Subject:   a.SubjectName,
				DueDate:   a.DueDate.Time,
				Score:     a.SubmissionScore,
				MaxScore:  a.MaxScore,
				Status:    status,
			})
		}
	}

	// Get visible quizzes with submission status
	quizzes, err := s.store.ListVisibleQuizzesForStudent(ctx, db.ListVisibleQuizzesForStudentParams{
		ClassInstanceID: classInstanceID,
		StudentID:       studentID,
	})
	if err == nil {
		for _, q := range quizzes {
			status := "not_submitted"
			if q.SubmissionStatus.Valid {
				status = string(q.SubmissionStatus.SubmissionStatus)
			}
			items = append(items, DashboardItem{
				ID:        q.ID,
				Title:     q.Title,
				Type:      "quiz",
				SubjectID: q.SubjectID,
				Subject:   q.SubjectName,
				DueDate:   q.EndTime.Time,
				Score:     q.SubmissionScore,
				MaxScore:  float64(q.NumberOfQuestions),
				Status:    status,
			})
		}
	}

	return items, nil
}

// ==================== Subjects ====================

func (s *Service) GetClassSubjects(ctx context.Context, classInstanceID uuid.UUID) (*SubjectsListResponse, error) {
	rows, err := s.store.ListSubjectsWithDetailsByClassInstance(ctx, classInstanceID)
	if err != nil {
		return nil, err
	}

	subjects := make([]StudentSubjectItem, len(rows))
	for i, r := range rows {
		firstName := ""
		if r.TeacherFirstName != nil {
			firstName = *r.TeacherFirstName
		}
		lastName := ""
		if r.TeacherLastName != nil {
			lastName = *r.TeacherLastName
		}

		subjects[i] = StudentSubjectItem{
			ID:          r.ID,
			Name:        r.Name,
			Description: r.Description,
			Teacher: TeacherInfo{
				Info: UserInfo{
					FirstName: firstName,
					LastName:  lastName,
					// Avatar:    r.TeacherAvatar, // If available in future query
				},
			},
		}
	}

	// Mocking number of students for now as query doesn't provide it
	// In a real scenario, we might query count of students in classInstance
	return &SubjectsListResponse{
		Subjects:         subjects,
		NumberOfStudents: 0,
	}, nil
}

func (s *Service) GetSubjectForSidebar(ctx context.Context, classInstanceID uuid.UUID) ([]db.Subject, error) {
	return s.store.ListSubjectsByClassInstance(ctx, classInstanceID)
}

func (s *Service) GetSubjectDetails(ctx context.Context, subjectID, studentID uuid.UUID) (*SubjectWithDetails, error) {
	subject, err := s.store.GetSubjectWithDetails(ctx, subjectID)
	if err != nil {
		return nil, ErrSubjectNotFound
	}

	// Get recent assignments
	assignments, _ := s.store.ListAssignmentsBySubjectForStudent(ctx, db.ListAssignmentsBySubjectForStudentParams{
		SubjectID: subjectID,
		StudentID: studentID,
	})

	var recentAssignment *AssignmentItem
	// Simple logic: find first assignment that is not submitted or graded
	for _, a := range assignments {
		status := "not_submitted"
		if a.SubmissionStatus.Valid {
			status = string(a.SubmissionStatus.SubmissionStatus)
		}

		// Map strict status for record_status
		recordStatus := status
		if status == "submitted" {
			recordStatus = "completed"
		} else if status == "not_submitted" {
			recordStatus = "not_started"
		}

		if recordStatus == "not_started" || recordStatus == "in_progress" {
			recentAssignment = &AssignmentItem{
				ID:                a.ID,
				Title:             a.Title,
				Description:       a.Description,
				DueDate:           a.DueDate.Time.Format(time.RFC3339),
				MaxScore:          a.MaxScore,
				Status:            interfaceToString(a.Status),
				RecordStatus:      recordStatus,
				VisibleToStudents: a.VisibleToStudents,
			}
			break
		}
	}

	// Get recent quizzes
	quizzes, _ := s.store.ListQuizzesBySubjectForStudent(ctx, db.ListQuizzesBySubjectForStudentParams{
		SubjectID: subjectID,
		StudentID: studentID,
	})

	var recentQuiz *QuizItem
	// Simple logic: find first quiz that is upcoming and not taken
	for _, q := range quizzes {
		status := "not_submitted"
		if q.SubmissionStatus.Valid {
			status = string(q.SubmissionStatus.SubmissionStatus)
		}

		recordStatus := status
		if status == "submitted" {
			recordStatus = "completed"
		} else if status == "not_submitted" {
			recordStatus = "not_started"
		}

		if recordStatus == "not_started" {
			recentQuiz = &QuizItem{
				ID:    q.ID,
				Title: q.Title,
				// Description:  q.Description, // SQL row might not have description, check
				EndTime:      q.EndTime.Time.Format(time.RFC3339),
				Duration:     q.Duration,
				RecordStatus: recordStatus,
				Status:       interfaceToString(q.Status),
			}
			break
		}
	}

	// Get records
	records := make([]RecordItem, 0)

	// Assignment Records
	assignmentMap := make(map[uuid.UUID]db.ListAssignmentsBySubjectForStudentRow)
	for _, a := range assignments {
		assignmentMap[a.ID] = a
	}

	allAssignmentSubs, _ := s.store.ListAssignmentSubmissionsByStudent(ctx, studentID)
	for _, sub := range allAssignmentSubs {
		if assignment, ok := assignmentMap[sub.AssignmentID]; ok {
			records = append(records, RecordItem{
				ID:          sub.ID,
				SubjectID:   subjectID,
				Score:       sub.Score,
				MaxScore:    assignment.MaxScore,
				Type:        "assignment",
				SubmittedAt: sub.SubmittedAt.Time.Format(time.RFC3339),
			})
		}
	}

	// Quiz Records
	quizMap := make(map[uuid.UUID]db.ListQuizzesBySubjectForStudentRow)
	for _, q := range quizzes {
		quizMap[q.ID] = q
	}

	allQuizSubs, _ := s.store.ListQuizSubmissionsByStudent(ctx, studentID)
	for _, sub := range allQuizSubs {
		if quiz, ok := quizMap[sub.QuizID]; ok {
			records = append(records, RecordItem{
				ID:          sub.ID,
				SubjectID:   subjectID,
				Score:       sub.Score,
				MaxScore:    float64(quiz.NumberOfQuestions), // Approximation or need max score from quiz? Quiz usually implies score per question or total. Let's assume numberOfQuestions * 1 for now or 100? Frontend chart needs %.
				Type:        "quiz",
				SubmittedAt: sub.SubmittedAt.Time.Format(time.RFC3339),
			})
		}
	}

	return &SubjectWithDetails{
		Subject: SubjectItem{
			ID:               subject.ID,
			Name:             subject.Name,
			Description:      subject.Description,
			TeacherFirstName: subject.TeacherFirstName,
			TeacherLastName:  subject.TeacherLastName,
		},
		RecentAssignment: recentAssignment,
		RecentQuiz:       recentQuiz,
		Records:          records,
	}, nil
}

// ==================== Assignments ====================

func (s *Service) GetAllAssignments(ctx context.Context, classInstanceID, studentID uuid.UUID) ([]StudentAssignmentItem, error) {
	rows, err := s.store.ListVisibleAssignmentsForStudent(ctx, db.ListVisibleAssignmentsForStudentParams{
		ClassInstanceID: classInstanceID,
		StudentID:       studentID,
	})
	if err != nil {
		return nil, err
	}

	items := make([]StudentAssignmentItem, len(rows))
	for i, r := range rows {
		status := "not_submitted"
		if r.SubmissionStatus.Valid {
			status = string(r.SubmissionStatus.SubmissionStatus)
		}

		recordStatus := status
		if status == "submitted" {
			recordStatus = "completed"
		} else if status == "not_submitted" {
			recordStatus = "not_started"
		}

		items[i] = StudentAssignmentItem{
			ID:      r.ID,
			Title:   r.Title,
			DueDate: r.DueDate.Time.Format(time.RFC3339),
			Subject: SubjectSimpleInfo{
				ID:   r.SubjectID,
				Name: r.SubjectName,
			},
			RecordStatus: recordStatus,
			Status:       interfaceToString(r.Status),
		}
	}

	return items, nil
}

func (s *Service) GetSubjectAssignments(ctx context.Context, subjectID, studentID uuid.UUID) ([]AssignmentItem, error) {
	rows, err := s.store.ListAssignmentsBySubjectForStudent(ctx, db.ListAssignmentsBySubjectForStudentParams{
		SubjectID: subjectID,
		StudentID: studentID,
	})
	if err != nil {
		return nil, err
	}

	items := make([]AssignmentItem, len(rows))
	for i, r := range rows {
		status := "not_submitted"
		if r.SubmissionStatus.Valid {
			status = string(r.SubmissionStatus.SubmissionStatus)
		}

		recordStatus := status
		if status == "submitted" {
			recordStatus = "completed"
		} else if status == "not_submitted" {
			recordStatus = "not_started"
		}

		items[i] = AssignmentItem{
			ID:                r.ID,
			Title:             r.Title,
			Description:       r.Description,
			DueDate:           r.DueDate.Time.Format(time.RFC3339),
			MaxScore:          r.MaxScore,
			Status:            interfaceToString(r.Status),
			RecordStatus:      recordStatus,
			VisibleToStudents: r.VisibleToStudents,
		}
	}
	return items, nil
}

func (s *Service) GetAssignmentByID(ctx context.Context, assignmentID, studentID uuid.UUID) (*StudentAssignmentDetailResponse, error) {
	assignment, err := s.store.GetAssignmentWithDetails(ctx, assignmentID)
	if err != nil {
		return nil, ErrAssignmentNotFound
	}

	// Fetch Submission
	submission, err := s.store.GetAssignmentSubmissionByAssignmentAndStudent(ctx, db.GetAssignmentSubmissionByAssignmentAndStudentParams{
		AssignmentID: assignmentID,
		StudentID:    studentID,
	})

	var record *AssignmentSubmissionRecord
	if err == nil && submission.ID != uuid.Nil {
		var attachments []AttachmentItem
		if submission.Attachments != nil {
			_ = json.Unmarshal(submission.Attachments, &attachments)
		}

		textResponse := ""
		if submission.SubmissionContent != nil {
			textResponse = *submission.SubmissionContent
		}

		feedback := ""
		if submission.Feedback != nil {
			feedback = *submission.Feedback
		}

		status := "submitted"
		if submission.Status.Valid {
			status = string(submission.Status.SubmissionStatus)
		}

		var scores []float64
		if submission.Score != nil {
			scores = append(scores, *submission.Score)
		}

		record = &AssignmentSubmissionRecord{
			ID:           submission.ID,
			Attachments:  attachments,
			TextResponse: textResponse,
			Status:       status,
			Feedback:     feedback,
			Scores:       scores,
		}
	}

	resubLimit := int32(1) // Default or handling validation logic elsewhere? Frontend expects number
	if assignment.ResubmissionLimit != nil {
		resubLimit = *assignment.ResubmissionLimit
	}

	// Attachments for assignment (if any)
	// Assignment table has 'attachments' column too? Yes.
	// Frontend expects simple url for single resource in 'attachment' field usually?
	// The new specific struct has 'Attachment *AttachmentInfo'.
	// Let's assume assignment.Attachments byte array might contain one or more docs.
	// For now let's just leave null or implement if we know format.
	// Based on types.go change: `Attachment *AttachmentInfo`.

	return &StudentAssignmentDetailResponse{
		Assignment: AssignmentDetail{
			ID:                assignment.ID,
			Title:             assignment.Title,
			Description:       assignment.Description,
			DueDate:           assignment.DueDate.Time.Format(time.RFC3339),
			MaxScore:          assignment.MaxScore,
			Status:            interfaceToString(assignment.Status),
			VisibleToStudents: assignment.VisibleToStudents,
			ResubmissionLimit: resubLimit,
			Subject: SubjectSimpleInfo{
				ID:   assignment.SubjectID,
				Name: assignment.SubjectName,
			},
			// Attachment: ... logic to parse assignment.Attachments if needed
		},
		Record: record,
	}, nil
}

func (s *Service) SubmitAssignment(ctx context.Context, studentID uuid.UUID, req SubmitAssignmentRequest) error {
	assignmentID, err := uuid.Parse(req.AssignmentID)
	if err != nil {
		return err
	}

	// Check if already submitted
	existing, _ := s.store.GetAssignmentSubmissionByAssignmentAndStudent(ctx, db.GetAssignmentSubmissionByAssignmentAndStudentParams{
		AssignmentID: assignmentID,
		StudentID:    studentID,
	})
	if existing.ID != uuid.Nil {
		return ErrAlreadySubmitted
	}

	var attachments []byte
	if req.Attachments != nil {
		attachments, _ = json.Marshal(req.Attachments)
	}

	var content *string
	if req.SubmissionContent != "" {
		content = &req.SubmissionContent
	}

	_, err = s.store.CreateAssignmentSubmission(ctx, db.CreateAssignmentSubmissionParams{
		AssignmentID:      assignmentID,
		StudentID:         studentID,
		SubmissionContent: content,
		Attachments:       attachments,
		Status:            db.NullSubmissionStatus{SubmissionStatus: db.SubmissionStatusSubmitted, Valid: true},
	})
	return err
}

// ==================== Quizzes ====================

func (s *Service) GetAllQuizzes(ctx context.Context, classInstanceID, studentID uuid.UUID) ([]QuizItem, error) {
	rows, err := s.store.ListVisibleQuizzesForStudent(ctx, db.ListVisibleQuizzesForStudentParams{
		ClassInstanceID: classInstanceID,
		StudentID:       studentID,
	})
	if err != nil {
		return nil, err
	}

	items := make([]QuizItem, len(rows))
	for i, r := range rows {
		status := "not_submitted"
		if r.SubmissionStatus.Valid {
			status = string(r.SubmissionStatus.SubmissionStatus)
		}

		recordStatus := status
		if status == "submitted" || status == "graded" {
			recordStatus = "completed"
		} else if status == "not_submitted" {
			recordStatus = "not_started"
		}

		items[i] = QuizItem{
			ID:           r.ID,
			Title:        r.Title,
			SubjectName:  r.SubjectName,
			EndTime:      r.EndTime.Time.Format(time.RFC3339),
			Duration:     r.Duration,
			RecordStatus: recordStatus,
			Status:       interfaceToString(r.Status),
			Score:        r.SubmissionScore,
		}
	}
	return items, nil
}

func (s *Service) GetSubjectQuizzes(ctx context.Context, subjectID, studentID uuid.UUID) ([]QuizItem, error) {
	rows, err := s.store.ListQuizzesBySubjectForStudent(ctx, db.ListQuizzesBySubjectForStudentParams{
		SubjectID: subjectID,
		StudentID: studentID,
	})
	if err != nil {
		return nil, err
	}

	items := make([]QuizItem, len(rows))
	for i, r := range rows {
		status := "not_submitted"
		if r.SubmissionStatus.Valid {
			status = string(r.SubmissionStatus.SubmissionStatus)
		}

		recordStatus := status
		if status == "submitted" || status == "graded" {
			recordStatus = "completed"
		} else if status == "not_submitted" {
			recordStatus = "not_started"
		}

		items[i] = QuizItem{
			ID:    r.ID,
			Title: r.Title,
			// Description: r.Description, // Check if available
			EndTime:      r.EndTime.Time.Format(time.RFC3339),
			Duration:     r.Duration,
			RecordStatus: recordStatus,
			Status:       interfaceToString(r.Status),
			Score:        r.SubmissionScore,
		}
	}
	return items, nil
}

func (s *Service) GetQuizByID(ctx context.Context, quizID, studentID uuid.UUID) (*StudentQuizDetailResponse, error) {
	quiz, err := s.store.GetQuizWithDetails(ctx, quizID)
	if err != nil {
		return nil, ErrQuizNotFound
	}

	// Fetch Subject Details for Teacher Info
	subject, err := s.store.GetSubjectWithDetails(ctx, quiz.SubjectID)
	// If err, we might just proceed with empty teacher info or return error. Return error safer.
	if err != nil {
		return nil, ErrSubjectNotFound
	}

	// Fetch Student Submission for Status
	submission, err := s.store.GetQuizSubmissionByQuizAndStudent(ctx, db.GetQuizSubmissionByQuizAndStudentParams{
		QuizID:    quizID,
		StudentID: studentID,
	})

	submissionStatus := "not_submitted"
	submissionsCount := int64(0)
	gradedCount := int64(0)

	// If no error, we have a submission
	if err == nil && submission.ID != uuid.Nil {
		submissionsCount = 1
		if submission.Status.Valid {
			submissionStatus = string(submission.Status.SubmissionStatus)
		}
		if submissionStatus == "graded" {
			gradedCount = 1
		}
	}

	// Calc Record Status
	recordStatus := submissionStatus
	if submissionStatus == "submitted" || submissionStatus == "graded" {
		recordStatus = "completed"
	} else if submissionStatus == "not_submitted" {
		recordStatus = "not_started"
	}

	// Parse Questions
	type DBQuestionItem struct {
		ID            string   `json:"_id"`
		Title         string   `json:"title"`
		Type          string   `json:"type"`
		Options       []string `json:"options"`
		CorrectOption []string `json:"correct_option"`
		Points        int32    `json:"points"`
	}
	var dbQs []DBQuestionItem
	if len(quiz.Questions) > 0 {
		_ = json.Unmarshal(quiz.Questions, &dbQs)
	}

	questions := make([]QuizQuestionItem, len(dbQs))
	for i, q := range dbQs {
		questions[i] = QuizQuestionItem{
			ID:      q.ID,
			Title:   q.Title,
			Type:    q.Type,
			Options: q.Options,
			// CorrectOption: q.CorrectOption, // SECURITY: Do not send correct options to student
			Points: q.Points,
		}
	}

	// Shuffle Questions if enabled
	// Only shuffle if all questions have valid IDs, otherwise fallback index mapping (q-0) will be shuffled and cause mismatch with DB order.
	canShuffle := true
	for _, q := range questions {
		if q.ID == "" {
			canShuffle = false
			break
		}
	}

	if quiz.ShuffleQuestions && canShuffle {
		rand.New(rand.NewSource(time.Now().UnixNano())).Shuffle(len(questions), func(i, j int) {
			questions[i], questions[j] = questions[j], questions[i]
		})
	}

	// Handle Teacher Name safely
	teacherFirstName := ""
	if subject.TeacherFirstName != nil {
		teacherFirstName = *subject.TeacherFirstName
	}
	teacherLastName := ""
	if subject.TeacherLastName != nil {
		teacherLastName = *subject.TeacherLastName
	}

	// Handle Class Name
	className := ""
	if quiz.ClassName != nil {
		className = *quiz.ClassName
	}

	return &StudentQuizDetailResponse{
		ID:    quiz.ID,
		Title: quiz.Title,
		Class: ClassInfo{
			ID:   quiz.ClassInstanceID,
			Name: className,
			Code: quiz.ClassCode,
		},
		Subject: SubjectSimpleInfo{
			ID:   quiz.SubjectID,
			Name: quiz.SubjectName,
		},
		Teacher: TeacherProfile{
			ID: uuid.UUID(subject.TeacherID.Bytes),
			Info: UserInfo{
				FirstName: teacherFirstName,
				LastName:  teacherLastName,
			},
		},
		Duration:               quiz.Duration,
		StartTime:              quiz.StartTime.Time.Format(time.RFC3339),
		EndTime:                quiz.EndTime.Time.Format(time.RFC3339),
		Type:                   quiz.Type,
		ShuffleQuestions:       quiz.ShuffleQuestions,
		AllowRetake:            quiz.AllowRetake,
		AutoGrade:              quiz.AutoGrade,
		RevealAnswersAfterQuiz: quiz.RevealAnswersAfterQuiz,
		NumberOfQuestions:      quiz.NumberOfQuestions,
		Submissions:            submissionsCount,
		Graded:                 gradedCount,
		Status:                 recordStatus, // Frontend expects record status in "status" field for QuizItem usually, check types.ts
		Linear:                 quiz.Linear != nil && *quiz.Linear,
		Questions:              questions,
	}, nil
}

func (s *Service) SubmitQuiz(ctx context.Context, studentID uuid.UUID, req SubmitQuizRequest) error {
	quizID, err := uuid.Parse(req.QuizID)
	if err != nil {
		return err
	}

	// Fetch quiz details for auto-grading config and questions
	quiz, err := s.store.GetQuizWithDetails(ctx, quizID)
	if err != nil {
		return ErrQuizNotFound
	}

	// Check if already submitted
	existing, _ := s.store.GetQuizSubmissionByQuizAndStudent(ctx, db.GetQuizSubmissionByQuizAndStudentParams{
		QuizID:    quizID,
		StudentID: studentID,
	})
	if existing.ID != uuid.Nil {
		if !quiz.AllowRetake {
			return ErrAlreadySubmitted
		}
		// Delete existing submission to allow retake
		_, err = s.store.DeleteQuizSubmission(ctx, existing.ID)
		if err != nil {
			return err
		}
	}

	var answers []byte
	if req.Answers != nil {
		answers, _ = json.Marshal(req.Answers)
	}

	// Auto-grading Logic
	var score *float64
	status := "submitted"

	// Parse questions
	type DBQuestionItem struct {
		ID            string   `json:"_id"`
		Type          string   `json:"type"`
		Options       []string `json:"options"`
		CorrectOption []string `json:"correct_option"`
		Points        int32    `json:"points"`
	}
	var dbQs []DBQuestionItem
	if len(quiz.Questions) > 0 {
		_ = json.Unmarshal(quiz.Questions, &dbQs)
	}

	// Parse student answers
	// Try to convert req.Answers to map[string]string or map[string]interface{}
	studentAnswers := make(map[string]string)
	if m, ok := req.Answers.(map[string]interface{}); ok {
		for k, v := range m {
			if strV, ok := v.(string); ok {
				studentAnswers[k] = strV
			}
		}
	}

	if quiz.AutoGrade {
		calculatedScore := float64(0)
		for idx, q := range dbQs {
			if q.Type == "essay" {
				// Cannot auto-grade essay, so skip full auto-grade?
				// Usually if there's an essay, status remains "submitted" for manual review.
				// But we can score the objective parts.
				// For now, if any essay exists, maybe we shouldn't set status to 'graded' fully?
				// Let's assume partial grading or leave as 'submitted' if mixed.
				// Strict mode: Only set 'graded' if ALL questions are objective.
				status = "submitted"
				// But we can still calculate objective score as a starting point?
				// Let's just sum what we can.
				continue
			}

			studentAns, submitted := studentAnswers[q.ID]
			if !submitted {
				// Fallback: check q-{index}
				fallbackKey := "q-" + strconv.Itoa(idx)
				studentAns, submitted = studentAnswers[fallbackKey]
			}

			if !submitted {
				continue
			}

			// Grading Logic
			isCorrect := false
			if len(q.CorrectOption) > 0 {
				correctVal := q.CorrectOption[0] // e.g. "1" or "True"

				// Logic 1: Direct match (value match - e.g. True/False)
				if studentAns == correctVal {
					isCorrect = true
				} else {
					// Logic 2: Index match (e.g. MCQ where correctVal is "0" but studentAns is "Paris")
					// Find index of studentAns in q.Options
					for i, opt := range q.Options {
						if opt == studentAns {
							// Check if this index matches the correctVal index string
							idxStr := strconv.Itoa(i)
							// Check if idxStr is in CorrectOption list (or matches first one)
							for _, co := range q.CorrectOption {
								if co == idxStr {
									isCorrect = true
									break
								}
							}
							break
						}
					}
				}
			}

			if isCorrect {
				calculatedScore += float64(q.Points)
			}
		}

		// If NO essay questions, we can mark as graded
		hasEssay := false
		for _, q := range dbQs {
			if q.Type == "essay" {
				hasEssay = true
				break
			}
		}

		if !hasEssay {
			status = "graded"
			score = &calculatedScore
		}
	}

	_, err = s.store.CreateQuizSubmission(ctx, db.CreateQuizSubmissionParams{
		QuizID:    quizID,
		StudentID: studentID,
		Answers:   answers,
		Score:     score,
		Status:    db.NullSubmissionStatus{SubmissionStatus: db.SubmissionStatus(status), Valid: true},
	})
	return err
}

func (s *Service) GetQuizResults(ctx context.Context, quizID, studentID uuid.UUID) (*db.QuizSubmission, error) {
	submission, err := s.store.GetQuizSubmissionByQuizAndStudent(ctx, db.GetQuizSubmissionByQuizAndStudentParams{
		QuizID:    quizID,
		StudentID: studentID,
	})
	if err != nil {
		return nil, err
	}
	return &submission, nil
}

// ==================== Resources ====================

func (s *Service) GetAllResources(ctx context.Context, classInstanceID uuid.UUID) ([]db.ListResourcesWithDetailsByClassInstanceRow, error) {
	return s.store.ListResourcesWithDetailsByClassInstance(ctx, classInstanceID)
}

func (s *Service) GetSubjectResources(ctx context.Context, subjectID uuid.UUID) ([]ResourceItem, error) {
	rows, err := s.store.ListResourcesWithDetailsBySubject(ctx, subjectID)
	if err != nil {
		return nil, err
	}

	items := make([]ResourceItem, len(rows))
	for i, r := range rows {
		typeStr := r.Type
		if typeStr == "" {
			typeStr = "document"
		}

		var size float64
		if r.Size != nil {
			size = *r.Size
		}

		items[i] = ResourceItem{
			ID:          r.ID,
			Title:       r.Title,
			Description: r.Description,
			URL:         r.Url,
			Type:        typeStr,
			Size:        size,
			CreatedAt:   r.CreatedAt.Time.Format(time.RFC3339),
			UpdatedAt:   r.UpdatedAt.Time.Format(time.RFC3339),
			Subject: SubjectItem{
				ID: r.SubjectID,
				// Name: r.SubjectName, // Need Subject Name if available, check query row
			},
			Class: ClassInfo{
				ID: r.ClassInstanceID,
				// Name: r.ClassName, // Check query row
			},
		}
	}
	return items, nil
}

func (s *Service) GetResourceByID(ctx context.Context, resourceID uuid.UUID) (*db.GetResourceWithDetailsRow, error) {
	resource, err := s.store.GetResourceWithDetails(ctx, resourceID)
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

// ==================== Records ====================

func (s *Service) GetAllRecords(ctx context.Context, studentID uuid.UUID) (interface{}, error) {
	assignmentSubs, _ := s.store.ListAssignmentSubmissionsByStudent(ctx, studentID)
	quizSubs, _ := s.store.ListQuizSubmissionsByStudent(ctx, studentID)

	return map[string]interface{}{
		"assignments": assignmentSubs,
		"quizzes":     quizSubs,
	}, nil
}

func (s *Service) GetSubjectRecords(ctx context.Context, subjectID, studentID uuid.UUID) (interface{}, error) {
	// Get assignments for subject
	assignments, _ := s.store.ListAssignmentsBySubjectForStudent(ctx, db.ListAssignmentsBySubjectForStudentParams{
		SubjectID: subjectID,
		StudentID: studentID,
	})

	// Get quizzes for subject
	quizzes, _ := s.store.ListQuizzesBySubjectForStudent(ctx, db.ListQuizzesBySubjectForStudentParams{
		SubjectID: subjectID,
		StudentID: studentID,
	})

	return map[string]interface{}{
		"assignments": assignments,
		"quizzes":     quizzes,
	}, nil
}

func (s *Service) GetProfile(ctx context.Context, userID uuid.UUID) (*StudentProfile, error) {
	student, err := s.store.GetStudentByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &StudentProfile{
		ID:              student.ID,
		UserID:          student.UserID,
		ClassInstanceID: student.ClassInstanceID,
		FirstName:       user.FirstName,
		LastName:        user.LastName,
		Email:           user.Email,
	}, nil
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
	case db.NullAssignmentStatus:
		if s.Valid {
			return string(s.AssignmentStatus)
		}
		return ""
	case db.NullSubmissionStatus:
		if s.Valid {
			return string(s.SubmissionStatus)
		}
		return ""
	default:
		return ""
	}
}
