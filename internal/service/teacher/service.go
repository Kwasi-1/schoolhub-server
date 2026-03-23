package teacher

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

var (
	ErrAssignmentNotFound = errors.New("assignment not found")
	ErrQuizNotFound       = errors.New("quiz not found")
	ErrResourceNotFound   = errors.New("resource not found")
	ErrSubjectNotFound    = errors.New("subject not found")
	ErrUnauthorized       = errors.New("unauthorized")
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

func (s *Service) GetDashboardInfo(ctx context.Context, teacherID uuid.UUID) (*DashboardResponse, error) {
	tid := pgtype.UUID{Bytes: teacherID, Valid: true}

	subjectCount, _ := s.store.CountSubjectsByTeacher(ctx, tid)
	quizCount, _ := s.store.CountQuizzesByTeacher(ctx, tid)
	assignmentCount, _ := s.store.CountAssignmentsByTeacher(ctx, tid)

	// Count distinct classes
	classes, _ := s.store.ListClassInstancesByInstructor(ctx)
	classCount := int64(len(classes))

	return &DashboardResponse{
		Subjects:    subjectCount,
		Quizzes:     quizCount,
		Classes:     classCount,
		Assignments: assignmentCount,
	}, nil
}

func (s *Service) GetMyClassesDashboardInfo(ctx context.Context, teacherID uuid.UUID) ([]ClassWithDetails, error) {
	tid := pgtype.UUID{Bytes: teacherID, Valid: true}

	classes, err := s.store.ListTeacherClassesWithStats(ctx, tid)
	if err != nil {
		return nil, err
	}

	result := make([]ClassWithDetails, len(classes))
	for i, cl := range classes {
		result[i] = ClassWithDetails{
			ID:           cl.ID,
			CustomName:   cl.CustomName,
			ClassCode:    cl.ClassCode,
			Name:         cl.ClassName,
			Grade:        cl.Grade,
			TermName:     cl.TermName,
			AcademicYear: cl.AcademicYear,
			StudentCount: cl.StudentCount,
			Assignments:  cl.AssignmentCount,
			Quizzes:      cl.QuizCount,
		}
	}

	return result, nil
}

func (s *Service) GetClassesAndSubjects(ctx context.Context, teacherID uuid.UUID) (interface{}, error) {
	tid := pgtype.UUID{Bytes: teacherID, Valid: true}

	subjects, err := s.store.ListSubjectsWithDetailsByTeacher(ctx, tid)
	if err != nil {
		return nil, err
	}

	classMap := make(map[uuid.UUID]*ClassSubjectsResponse)
	var classes []*ClassSubjectsResponse

	for _, row := range subjects {
		if _, exists := classMap[row.ClassInstanceID]; !exists {
			name := ""
			if row.ClassCustomName != nil {
				name = *row.ClassCustomName
			} else if row.ClassName != nil {
				name = *row.ClassName
			}

			newItem := &ClassSubjectsResponse{
				ID:            row.ClassInstanceID,
				ClassCode:     name,
				ClassSubjects: []SubjectItem{},
			}
			classMap[row.ClassInstanceID] = newItem
			classes = append(classes, newItem)
		}

		classMap[row.ClassInstanceID].ClassSubjects = append(classMap[row.ClassInstanceID].ClassSubjects, SubjectItem{
			ID:   row.ID,
			Name: row.Name,
			Code: row.Name,
		})
	}

	return classes, nil
}

func (s *Service) GetInstructedClasses(ctx context.Context, teacherID uuid.UUID) ([]ClassWithDetails, error) {
	tid := pgtype.UUID{Bytes: teacherID, Valid: true}

	classes, err := s.store.ListTeacherClassesWithStats(ctx, tid)
	if err != nil {
		return nil, err
	}

	result := make([]ClassWithDetails, len(classes))
	for i, cl := range classes {
		result[i] = ClassWithDetails{
			ID:           cl.ID,
			CustomName:   cl.CustomName,
			ClassCode:    cl.ClassCode,
			Name:         cl.ClassName,
			Grade:        cl.Grade,
			TermName:     cl.TermName,
			AcademicYear: cl.AcademicYear,
			StudentCount: cl.StudentCount,
			Assignments:  cl.AssignmentCount,
			Quizzes:      cl.QuizCount,
		}
	}

	return result, nil
}

// ==================== Assignments ====================

func (s *Service) CreateAssignment(ctx context.Context, teacherID uuid.UUID, req CreateAssignmentRequest) (*db.Assignment, error) {
	subjectID, err := uuid.Parse(req.SubjectID)
	if err != nil {
		return nil, err
	}

	// Verify teacher owns this subject
	subject, err := s.store.GetSubjectByID(ctx, subjectID)
	if err != nil {
		return nil, ErrSubjectNotFound
	}
	if !subject.TeacherID.Valid || subject.TeacherID.Bytes != teacherID {
		return nil, ErrUnauthorized
	}

	dueDate, err := parseTimestamp(req.DueDate)
	if err != nil {
		return nil, err
	}

	status := "draft"
	if req.Status != "" {
		status = req.Status
	}

	var attachments []byte
	if req.Attachments != nil {
		attachments, _ = json.Marshal(req.Attachments)
	}

	assignment, err := s.store.CreateAssignment(ctx, db.CreateAssignmentParams{
		Title:               req.Title,
		MaxScore:            req.MaxScore,
		DueDate:             dueDate,
		Status:              db.NullAssignmentStatus{AssignmentStatus: db.AssignmentStatus(status), Valid: true},
		Description:         req.Description,
		AllowLateSubmission: req.AllowLateSubmission,
		VisibleToStudents:   req.VisibleToStudents,
		ResubmissionLimit:   &req.ResubmissionLimit,
		Attachments:         attachments,
		SubjectID:           subjectID,
	})
	if err != nil {
		return nil, err
	}

	return &assignment, nil
}

func (s *Service) GetAllAssignments(ctx context.Context, teacherID uuid.UUID) ([]AssignmentResponse, error) {
	tid := pgtype.UUID{Bytes: teacherID, Valid: true}
	assignments, err := s.store.ListAssignmentsByTeacher(ctx, tid)
	if err != nil {
		return nil, err
	}

	result := make([]AssignmentResponse, len(assignments))
	for i, a := range assignments {
		var attachments interface{}
		if len(a.Attachments) > 0 {
			_ = json.Unmarshal(a.Attachments, &attachments)
		}

		status := "draft"
		if a.Status.Valid {
			status = string(a.Status.AssignmentStatus)
		}

		result[i] = AssignmentResponse{
			ID:                  a.ID,
			Title:               a.Title,
			MaxScore:            a.MaxScore,
			DueDate:             a.DueDate.Time.Format(time.RFC3339),
			Status:              status,
			Description:         a.Description,
			AllowLateSubmission: a.AllowLateSubmission,
			VisibleToStudents:   a.VisibleToStudents,
			ResubmissionLimit:   a.ResubmissionLimit,
			Attachments:         attachments,
			SubjectID:           a.SubjectID,
			Class: ClassItem{
				ID:   a.ClassInstanceID,
				Code: a.ClassCode,
			},
			Subject: SubjectItem{
				ID:   a.SubjectID,
				Name: a.SubjectName,
				Code: a.SubjectName,
			},
			Submissions: a.SubmissionCount,
			CreatedAt:   a.CreatedAt.Time.Format(time.RFC3339),
			UpdatedAt:   a.UpdatedAt.Time.Format(time.RFC3339),
		}
	}

	return result, nil
}

func (s *Service) GetAssignmentByID(ctx context.Context, assignmentID uuid.UUID) (*AssignmentResponse, error) {
	a, err := s.store.GetAssignmentWithDetails(ctx, assignmentID)
	if err != nil {
		return nil, ErrAssignmentNotFound
	}

	var attachments interface{}
	if len(a.Attachments) > 0 {
		_ = json.Unmarshal(a.Attachments, &attachments)
	}

	status := "draft"
	if a.Status.Valid {
		status = string(a.Status.AssignmentStatus)
	}

	return &AssignmentResponse{
		ID:                  a.ID,
		Title:               a.Title,
		MaxScore:            a.MaxScore,
		DueDate:             a.DueDate.Time.Format(time.RFC3339),
		Status:              status,
		Description:         a.Description,
		AllowLateSubmission: a.AllowLateSubmission,
		VisibleToStudents:   a.VisibleToStudents,
		ResubmissionLimit:   a.ResubmissionLimit,
		Attachments:         attachments,
		SubjectID:           a.SubjectID,
		Class: ClassItem{
			ID:   a.ClassInstanceID,
			Code: a.ClassCode,
		},
		Subject: SubjectItem{
			ID:   a.SubjectID,
			Name: a.SubjectName,
			Code: a.SubjectName,
		},
		CreatedAt: a.CreatedAt.Time.Format(time.RFC3339),
		UpdatedAt: a.UpdatedAt.Time.Format(time.RFC3339),
	}, nil
}

func (s *Service) GetClassAssignments(ctx context.Context, classID, subjectID uuid.UUID) ([]AssignmentResponse, error) {
	rows, err := s.store.ListAssignmentsByClassAndSubject(ctx, db.ListAssignmentsByClassAndSubjectParams{
		ClassInstanceID: classID,
		ID:              subjectID,
	})
	if err != nil {
		return nil, err
	}

	result := make([]AssignmentResponse, len(rows))
	for i, a := range rows {
		var attachments interface{}
		if len(a.Attachments) > 0 {
			_ = json.Unmarshal(a.Attachments, &attachments)
		}

		status := "draft"
		if a.Status.Valid {
			status = string(a.Status.AssignmentStatus)
		}

		result[i] = AssignmentResponse{
			ID:                  a.ID,
			Title:               a.Title,
			MaxScore:            a.MaxScore,
			DueDate:             a.DueDate.Time.Format(time.RFC3339),
			Status:              status,
			Description:         a.Description,
			AllowLateSubmission: a.AllowLateSubmission,
			VisibleToStudents:   a.VisibleToStudents,
			ResubmissionLimit:   a.ResubmissionLimit,
			Attachments:         attachments,
			SubjectID:           a.SubjectID,
			Class: ClassItem{
				ID: classID,
			},
			Subject: SubjectItem{
				ID:   a.SubjectID,
				Name: a.SubjectName,
			},
			Submissions: a.SubmissionCount,
			CreatedAt:   a.CreatedAt.Time.Format(time.RFC3339),
			UpdatedAt:   a.UpdatedAt.Time.Format(time.RFC3339),
		}
	}

	return result, nil
}

func (s *Service) UpdateAssignment(ctx context.Context, teacherID, assignmentID uuid.UUID, req UpdateAssignmentRequest) error {
	// Verify assignment exists and belongs to teacher
	assignment, err := s.store.GetAssignmentWithDetails(ctx, assignmentID)
	if err != nil {
		return ErrAssignmentNotFound
	}
	if assignment.TeacherID.Bytes != teacherID {
		return ErrUnauthorized
	}

	var dueDate pgtype.Timestamptz
	if req.DueDate != "" {
		dt, err := parseTimestamp(req.DueDate)
		if err == nil {
			dueDate = dt
		}
	}

	var attachments []byte
	if req.Attachments != nil {
		attachments, _ = json.Marshal(req.Attachments)
	}

	status := req.Status
	if status == "" {
		if assignment.Status.Valid {
			status = string(assignment.Status.AssignmentStatus)
		}
	}

	_, err = s.store.UpdateAssignment(ctx, db.UpdateAssignmentParams{
		ID:                  assignmentID,
		Title:               &req.Title,
		MaxScore:            &req.MaxScore,
		DueDate:             dueDate,
		Status:              db.NullAssignmentStatus{AssignmentStatus: db.AssignmentStatus(status), Valid: true},
		Description:         &req.Description,
		AllowLateSubmission: req.AllowLateSubmission,
		VisibleToStudents:   req.VisibleToStudents,
		ResubmissionLimit:   req.ResubmissionLimit,
		Attachments:         attachments,
	})
	return err
}

func (s *Service) DeleteAssignment(ctx context.Context, teacherID, assignmentID uuid.UUID) error {
	assignment, err := s.store.GetAssignmentWithDetails(ctx, assignmentID)
	if err != nil {
		return ErrAssignmentNotFound
	}
	if assignment.TeacherID.Bytes != teacherID {
		return ErrUnauthorized
	}

	_, err = s.store.DeleteAssignment(ctx, assignmentID)
	return err
}

func (s *Service) GetStudentsForAssignmentGrading(ctx context.Context, assignmentID uuid.UUID) (*AssignmentGradingResponse, error) {
	// 1. Fetch Assignment Details
	assignment, err := s.GetAssignmentByID(ctx, assignmentID)
	if err != nil {
		return nil, err
	}

	// 2. Fetch Students/Submissions
	rows, err := s.store.ListStudentsForAssignmentGrading(ctx, assignmentID)
	if err != nil {
		return nil, err
	}

	submissions := make([]AssignmentSubmissionRecord, len(rows))
	for i, r := range rows {
		scores := []float64{}
		if r.Score != nil {
			scores = []float64{*r.Score}
		}

		feedback := ""
		if r.Feedback != nil {
			feedback = *r.Feedback
		}

		status := "not-submitted"
		if r.SubmissionStatus.Valid {
			status = string(r.SubmissionStatus.SubmissionStatus)
		}

		submittedAt := ""
		if r.SubmittedAt.Valid {
			submittedAt = r.SubmittedAt.Time.Format(time.RFC3339)
		}

		recID := uuid.Nil
		if r.SubmissionID.Valid {
			recID = r.SubmissionID.Bytes
		}

		studentIDStr := r.StudentID.String()

		var attachments []AttachmentItem
		if len(r.Attachments) > 0 {
			_ = json.Unmarshal(r.Attachments, &attachments)
		}

		submissions[i] = AssignmentSubmissionRecord{
			ID: recID,
			Student: StudentRecordInfo{
				Info: StudentSimpleInfo{
					ID:        studentIDStr,
					FirstName: r.FirstName,
					LastName:  r.LastName,
					Email:     "", // Map if available
				},
			},
			Status:      status,
			SubmittedAt: submittedAt,
			Scores:      scores,
			Feedback:    feedback,
			SourceID:    assignmentID,
			Attachments: attachments,
		}
	}

	return &AssignmentGradingResponse{
		Assignment:     *assignment,
		AllSubmissions: submissions,
	}, nil
}

func (s *Service) GradeAssignmentSubmission(ctx context.Context, req GradeStudentRequest) error {
	submissionID, err := uuid.Parse(req.SubmissionID)
	if err != nil {
		return err
	}

	var feedback *string
	if req.Feedback != "" {
		feedback = &req.Feedback
	}

	_, err = s.store.GradeAssignmentSubmission(ctx, db.GradeAssignmentSubmissionParams{
		ID:       submissionID,
		Score:    &req.Score,
		Feedback: feedback,
	})
	return err
}

// ==================== Quizzes ====================

func (s *Service) CreateQuiz(ctx context.Context, teacherID uuid.UUID, req CreateQuizRequest) (*db.Quiz, error) {
	subjectID, err := uuid.Parse(req.SubjectID)
	if err != nil {
		return nil, err
	}

	subject, err := s.store.GetSubjectByID(ctx, subjectID)
	if err != nil {
		return nil, ErrSubjectNotFound
	}
	if !subject.TeacherID.Valid || subject.TeacherID.Bytes != teacherID {
		return nil, ErrUnauthorized
	}

	startTime, err := parseTimestamp(req.StartTime)
	if err != nil {
		return nil, err
	}

	endTime, err := parseTimestamp(req.EndTime)
	if err != nil {
		return nil, err
	}

	status := "draft"
	if req.Status != "" {
		status = req.Status
	}

	var questions []byte
	if req.Questions != nil {
		questions, _ = json.Marshal(req.Questions)
	}

	// Convert type strings to interface slice
	typeSlice := make([]interface{}, len(req.Type))
	for i, t := range req.Type {
		typeSlice[i] = t
	}

	maxScore := s.calculateQuizMaxScore(req.Questions)

	quiz, err := s.store.CreateQuiz(ctx, db.CreateQuizParams{
		Title:                  req.Title,
		Duration:               req.Duration,
		Column3:                req.Type,
		StartTime:              startTime,
		EndTime:                endTime,
		AllowRetake:            req.AllowRetake,
		AutoGrade:              req.AutoGrade,
		RevealAnswersAfterQuiz: req.RevealAnswersAfterQuiz,
		ShuffleQuestions:       req.ShuffleQuestions,
		NumberOfQuestions:      req.NumberOfQuestions,
		Status:                 db.NullAssignmentStatus{AssignmentStatus: db.AssignmentStatus(status), Valid: true},
		ResubmissionLimit:      &req.ResubmissionLimit,
		Questions:              questions,
		SubjectID:              subjectID,
		Linear:                 &req.Linear,
		MaxScore:               &maxScore,
	})
	if err != nil {
		return nil, err
	}

	return &quiz, nil
}

func (s *Service) GetAllQuizzes(ctx context.Context, teacherID uuid.UUID) ([]QuizResponse, error) {
	tid := pgtype.UUID{Bytes: teacherID, Valid: true}
	quizzes, err := s.store.ListQuizzesByTeacher(ctx, tid)
	if err != nil {
		return nil, err
	}

	result := make([]QuizResponse, len(quizzes))
	for i, q := range quizzes {
		var questions interface{}
		if len(q.Questions) > 0 {
			_ = json.Unmarshal(q.Questions, &questions)
		}

		status := "draft"
		if q.Status.Valid {
			status = string(q.Status.AssignmentStatus)
		}

		result[i] = QuizResponse{
			ID:                     q.ID,
			Title:                  q.Title,
			Duration:               q.Duration,
			Type:                   q.Type,
			StartTime:              q.StartTime.Time.Format(time.RFC3339),
			EndTime:                q.EndTime.Time.Format(time.RFC3339),
			AllowRetake:            q.AllowRetake,
			AutoGrade:              q.AutoGrade,
			RevealAnswersAfterQuiz: q.RevealAnswersAfterQuiz,
			ShuffleQuestions:       q.ShuffleQuestions,
			NumberOfQuestions:      q.NumberOfQuestions,
			Status:                 status,
			ResubmissionLimit:      q.ResubmissionLimit,
			Questions:              questions,
			SubjectID:              q.SubjectID,
			Class: ClassItem{
				ID:   q.ClassInstanceID,
				Code: q.ClassCode,
			},
			Subject: SubjectItem{
				ID:   q.SubjectID,
				Name: q.SubjectName,
				Code: q.SubjectName,
			},
			Submissions: q.SubmissionCount,
			CreatedAt:   q.CreatedAt.Time.Format(time.RFC3339),
			UpdatedAt:   q.UpdatedAt.Time.Format(time.RFC3339),
		}
	}

	return result, nil
}

func (s *Service) GetQuizByID(ctx context.Context, quizID uuid.UUID) (*QuizResponse, error) {
	q, err := s.store.GetQuizWithDetails(ctx, quizID)
	if err != nil {
		return nil, ErrQuizNotFound
	}

	var questions interface{}
	if len(q.Questions) > 0 {
		_ = json.Unmarshal(q.Questions, &questions)
	}

	status := "draft"
	if q.Status.Valid {
		status = string(q.Status.AssignmentStatus)
	}

	return &QuizResponse{
		ID:                     q.ID,
		Title:                  q.Title,
		Duration:               q.Duration,
		Type:                   q.Type,
		StartTime:              q.StartTime.Time.Format(time.RFC3339),
		EndTime:                q.EndTime.Time.Format(time.RFC3339),
		AllowRetake:            q.AllowRetake,
		AutoGrade:              q.AutoGrade,
		RevealAnswersAfterQuiz: q.RevealAnswersAfterQuiz,
		ShuffleQuestions:       q.ShuffleQuestions,
		NumberOfQuestions:      q.NumberOfQuestions,
		Status:                 status,
		ResubmissionLimit:      q.ResubmissionLimit,
		Questions:              questions,
		SubjectID:              q.SubjectID,
		Class: ClassItem{
			ID:   q.ClassInstanceID,
			Code: q.ClassCode,
		},
		Subject: SubjectItem{
			ID:   q.SubjectID,
			Name: q.SubjectName,
			Code: q.SubjectName,
		},
		CreatedAt: q.CreatedAt.Time.Format(time.RFC3339),
		UpdatedAt: q.UpdatedAt.Time.Format(time.RFC3339),
	}, nil
}

func (s *Service) GetClassQuizzes(ctx context.Context, classID, subjectID uuid.UUID) ([]QuizResponse, error) {
	rows, err := s.store.ListQuizzesByClassAndSubject(ctx, db.ListQuizzesByClassAndSubjectParams{
		ClassInstanceID: classID,
		ID:              subjectID,
	})
	if err != nil {
		return nil, err
	}

	result := make([]QuizResponse, len(rows))
	for i, q := range rows {
		var questions interface{}
		if len(q.Questions) > 0 {
			_ = json.Unmarshal(q.Questions, &questions)
		}

		status := "draft"
		if q.Status.Valid {
			status = string(q.Status.AssignmentStatus)
		}

		result[i] = QuizResponse{
			ID:                     q.ID,
			Title:                  q.Title,
			Duration:               q.Duration,
			Type:                   q.Type,
			StartTime:              q.StartTime.Time.Format(time.RFC3339),
			EndTime:                q.EndTime.Time.Format(time.RFC3339),
			AllowRetake:            q.AllowRetake,
			AutoGrade:              q.AutoGrade,
			RevealAnswersAfterQuiz: q.RevealAnswersAfterQuiz,
			ShuffleQuestions:       q.ShuffleQuestions,
			NumberOfQuestions:      q.NumberOfQuestions,
			Status:                 status,
			ResubmissionLimit:      q.ResubmissionLimit,
			Questions:              questions,
			SubjectID:              q.SubjectID,
			Class: ClassItem{
				ID: classID,
			},
			Subject: SubjectItem{
				ID:   q.SubjectID,
				Name: q.SubjectName,
			},
			Submissions: q.SubmissionCount,
			CreatedAt:   q.CreatedAt.Time.Format(time.RFC3339),
			UpdatedAt:   q.UpdatedAt.Time.Format(time.RFC3339),
		}
	}
	return result, nil
}

func (s *Service) UpdateQuiz(ctx context.Context, teacherID, quizID uuid.UUID, req UpdateQuizRequest) error {
	quiz, err := s.store.GetQuizWithDetails(ctx, quizID)
	if err != nil {
		return ErrQuizNotFound
	}
	if quiz.TeacherID.Bytes != teacherID {
		return ErrUnauthorized
	}

	var startTime, endTime pgtype.Timestamptz
	if req.StartTime != "" {
		st, err := parseTimestamp(req.StartTime)
		if err == nil {
			startTime = st
		}
	}
	if req.EndTime != "" {
		et, err := parseTimestamp(req.EndTime)
		if err == nil {
			endTime = et
		}
	}

	var questions []byte
	if req.Questions != nil {
		questions, _ = json.Marshal(req.Questions)
	}

	var maxScore *float64
	if req.Questions != nil {
		ms := s.calculateQuizMaxScore(req.Questions)
		maxScore = &ms
	}

	_, err = s.store.UpdateQuiz(ctx, db.UpdateQuizParams{
		ID:                     quizID,
		Title:                  &req.Title,
		Duration:               &req.Duration,
		Type:                   req.Type,
		StartTime:              startTime,
		EndTime:                endTime,
		AllowRetake:            req.AllowRetake,
		AutoGrade:              req.AutoGrade,
		RevealAnswersAfterQuiz: req.RevealAnswersAfterQuiz,
		ShuffleQuestions:       req.ShuffleQuestions,
		NumberOfQuestions:      req.NumberOfQuestions,
		Status:                 db.NullAssignmentStatus{AssignmentStatus: db.AssignmentStatus(req.Status), Valid: true},
		ResubmissionLimit:      req.ResubmissionLimit,
		Questions:              questions,
		Linear:                 req.Linear,
		MaxScore:               maxScore,
	})
	return err
}

func (s *Service) DeleteQuiz(ctx context.Context, teacherID, quizID uuid.UUID) error {
	quiz, err := s.store.GetQuizWithDetails(ctx, quizID)
	if err != nil {
		return ErrQuizNotFound
	}
	if quiz.TeacherID.Bytes != teacherID {
		return ErrUnauthorized
	}

	_, err = s.store.DeleteQuiz(ctx, quizID)
	return err
}

func (s *Service) GetStudentsForQuizGrading(ctx context.Context, quizID uuid.UUID) (*QuizGradingResponse, error) {
	// 1. Fetch Quiz Details
	quiz, err := s.GetQuizByID(ctx, quizID)
	if err != nil {
		return nil, err
	}

	// 2. Fetch Students/Submissions
	rows, err := s.store.ListStudentsForQuizGrading(ctx, quizID)
	if err != nil {
		return nil, err
	}

	submissions := make([]QuizSubmissionRecord, len(rows))
	for i, r := range rows {
		scores := []float64{}
		if r.Score != nil {
			scores = []float64{*r.Score}
		}

		feedback := ""
		if r.Feedback != nil {
			feedback = *r.Feedback
		}

		status := "not-submitted"
		if r.SubmissionStatus.Valid {
			status = string(r.SubmissionStatus.SubmissionStatus)
		}

		submittedAt := ""
		if r.SubmittedAt.Valid {
			submittedAt = r.SubmittedAt.Time.Format(time.RFC3339)
		}

		// If submission ID is nil, we still need a record for the student in the list?
		// But RecordItem implies a submission record. The DB query `ListStudentsForQuizGrading` returns students and LEFT JOINs submissions.
		// If submission_id is nil, we might generate a temporary one or handle it.
		// Frontend uses `submission.id` for keys. If no submission, what?
		// The query returns `submission_id`. If it's valid, use it. Else... maybe the student.ID?
		// Let's use submission_id if valid, else nil UUID or handle in UI.
		// Actually, if status is not-submitted, ID might not matter much for grading unless we create one.

		recID := uuid.Nil
		if r.SubmissionID.Valid {
			recID = r.SubmissionID.Bytes
		}

		studentIDStr := r.StudentID.String() // UUID to string

		submissions[i] = QuizSubmissionRecord{
			ID: recID,
			Student: StudentRecordInfo{
				Info: StudentSimpleInfo{
					ID:        studentIDStr,
					FirstName: r.FirstName,
					LastName:  r.LastName,
					// Email:     r.Email, // Email field not in row struct
					Email: "",
				},
			},
			Status:      status,
			SubmittedAt: submittedAt,
			Scores:      scores,
			Feedback:    feedback,
			SourceID:    quizID,
		}
	}

	return &QuizGradingResponse{
		Quiz:           *quiz,
		AllSubmissions: submissions,
	}, nil
}

// ==================== Resources ====================

func (s *Service) CreateResource(ctx context.Context, teacherID uuid.UUID, req CreateResourceRequest) (*db.Resource, error) {
	subjectID, err := uuid.Parse(req.SubjectID)
	if err != nil {
		return nil, err
	}

	classInstanceID, err := uuid.Parse(req.ClassInstanceID)
	if err != nil {
		return nil, err
	}

	tid := pgtype.UUID{Bytes: teacherID, Valid: true}

	var size *float64
	if req.Size > 0 {
		size = &req.Size
	}

	var thumbnail *string
	if req.Thumbnail != "" {
		thumbnail = &req.Thumbnail
	}

	resource, err := s.store.CreateResource(ctx, db.CreateResourceParams{
		Title:           req.Title,
		Description:     req.Description,
		Url:             req.URL,
		Type:            req.Type,
		Size:            size,
		Thumbnail:       thumbnail,
		SubjectID:       subjectID,
		ClassInstanceID: classInstanceID,
		TeacherID:       tid,
	})
	if err != nil {
		return nil, err
	}

	return &resource, nil
}

func (s *Service) GetClassResources(ctx context.Context, classInstanceID uuid.UUID) ([]db.ListResourcesWithDetailsByClassInstanceRow, error) {
	return s.store.ListResourcesWithDetailsByClassInstance(ctx, classInstanceID)
}

func (s *Service) GetResourceByID(ctx context.Context, resourceID uuid.UUID) (*db.GetResourceWithDetailsRow, error) {
	resource, err := s.store.GetResourceWithDetails(ctx, resourceID)
	if err != nil {
		return nil, ErrResourceNotFound
	}
	return &resource, nil
}

func (s *Service) UpdateResource(ctx context.Context, teacherID, resourceID uuid.UUID, req UpdateResourceRequest) error {
	resource, err := s.store.GetResourceByID(ctx, resourceID)
	if err != nil {
		return ErrResourceNotFound
	}
	if !resource.TeacherID.Valid || resource.TeacherID.Bytes != teacherID {
		return ErrUnauthorized
	}

	var size *float64
	if req.Size > 0 {
		size = &req.Size
	}

	var thumbnail *string
	if req.Thumbnail != "" {
		thumbnail = &req.Thumbnail
	}

	_, err = s.store.UpdateResource(ctx, db.UpdateResourceParams{
		ID:          resourceID,
		Title:       &req.Title,
		Description: &req.Description,
		Url:         &req.URL,
		Type:        db.NullResourceType{ResourceType: db.ResourceType(req.Type), Valid: true},
		Size:        size,
		Thumbnail:   thumbnail,
	})
	return err
}

func (s *Service) DeleteResource(ctx context.Context, teacherID, resourceID uuid.UUID) error {
	resource, err := s.store.GetResourceByID(ctx, resourceID)
	if err != nil {
		return ErrResourceNotFound
	}
	if !resource.TeacherID.Valid || resource.TeacherID.Bytes != teacherID {
		return ErrUnauthorized
	}

	_, err = s.store.DeleteResource(ctx, resourceID)
	return err
}

// ==================== Class & Subject ====================

func (s *Service) GetClassInfo(ctx context.Context, classID uuid.UUID) (map[string]interface{}, error) {
	classInstance, err := s.store.GetClassInstanceWithDetails(ctx, classID)
	if err != nil {
		return nil, err
	}

	students, _ := s.store.ListStudentsWithUsersByClassInstance(ctx, classID)
	subjects, _ := s.store.ListSubjectsWithDetailsByClassInstance(ctx, classID)

	var enrichedSubjects []ClassSubjectDetail
	for _, subj := range subjects {
		ac, _ := s.store.CountAssignmentsBySubject(ctx, subj.ID)
		qc, _ := s.store.CountQuizzesBySubject(ctx, subj.ID)
		enrichedSubjects = append(enrichedSubjects, ClassSubjectDetail{
			ID:          subj.ID,
			Name:        subj.Name,
			Assignments: ac,
			Quizzes:     qc,
		})
	}

	return map[string]interface{}{
		"id":          classInstance.ID,
		"custom_name": classInstance.CustomName,
		"code":        classInstance.ClassCode,
		"name":        classInstance.ClassName,
		"level":       classInstance.Level,
		"grade":       classInstance.Grade,
		"students":    len(students),
		"subjects":    enrichedSubjects,
	}, nil
}

func (s *Service) GetClassStudents(ctx context.Context, classID uuid.UUID) ([]db.ListStudentsWithUsersByClassInstanceRow, error) {
	return s.store.ListStudentsWithUsersByClassInstance(ctx, classID)
}

func (s *Service) GetSubjectInfo(ctx context.Context, subjectID uuid.UUID) (*SubjectManagementInfo, error) {
	subject, err := s.store.GetSubjectWithDetails(ctx, subjectID)
	if err != nil {
		return nil, ErrSubjectNotFound
	}

	// Fetch class details to get the class code
	classInstance, err := s.store.GetClassInstanceWithDetails(ctx, subject.ClassInstanceID)
	if err != nil {
		return nil, err
	}

	assignments, err := s.store.ListAssignmentsByClassAndSubject(ctx, db.ListAssignmentsByClassAndSubjectParams{
		ClassInstanceID: subject.ClassInstanceID,
		ID:              subjectID,
	})
	if err != nil {
		return nil, err
	}

	quizzes, err := s.store.ListQuizzesByClassAndSubject(ctx, db.ListQuizzesByClassAndSubjectParams{
		ClassInstanceID: subject.ClassInstanceID,
		ID:              subjectID,
	})
	if err != nil {
		return nil, err
	}

	resources, err := s.store.ListResourcesWithDetailsBySubject(ctx, subjectID)
	if err != nil {
		return nil, err
	}

	students, err := s.store.ListStudentsWithUsersByClassInstance(ctx, subject.ClassInstanceID)
	studentCount := int64(len(students))
	if err != nil {
		// If fetching students fails, we can just default to 0
		studentCount = 0
	}

	description := ""
	if subject.Description != nil {
		description = *subject.Description
	}

	// Map assignments
	assignmentItems := make([]SubjectAssignmentItem, len(assignments))
	for i, a := range assignments {
		assignmentItems[i] = SubjectAssignmentItem{
			ID:          a.ID,
			Title:       a.Title,
			DueDate:     a.DueDate.Time.Format(time.RFC3339),
			Submissions: a.SubmissionCount,
			MaxScore:    a.MaxScore,
		}
	}

	// Map quizzes
	quizItems := make([]SubjectQuizItem, len(quizzes))
	for i, q := range quizzes {
		quizItems[i] = SubjectQuizItem{
			ID:                q.ID,
			Title:             q.Title,
			EndTime:           q.EndTime.Time.Format(time.RFC3339),
			Submissions:       q.SubmissionCount,
			NumberOfQuestions: q.NumberOfQuestions,
		}
	}

	// Map resources
	// Map resources
	resourceItems := make([]SubjectMaterialItem, len(resources))
	for i, r := range resources {
		typeStr := r.Type
		if typeStr == "" {
			typeStr = "document"
		}

		resourceItems[i] = SubjectMaterialItem{
			ID:        r.ID,
			Title:     r.Title,
			Type:      typeStr,
			URL:       r.Url,
			CreatedAt: r.CreatedAt.Time.Format(time.RFC3339),
		}
	}

	return &SubjectManagementInfo{
		Subject: SubjectInfo{
			Name:        subject.Name,
			Students:    studentCount,
			Description: description,
			ClassCode:   classInstance.ClassCode,
		},
		Assignments: assignmentItems,
		Quizzes:     quizItems,
		Materials:   resourceItems,
	}, nil
}

// Helper functions

func parseTimestamp(ts string) (pgtype.Timestamptz, error) {
	var result pgtype.Timestamptz
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05.000Z",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}

	for _, format := range formats {
		t, err := time.Parse(format, ts)
		if err == nil {
			result.Time = t
			result.Valid = true
			return result, nil
		}
	}

	return result, errors.New("invalid timestamp format")
}

func (s *Service) calculateQuizMaxScore(questions interface{}) float64 {
	if questions == nil {
		return 0
	}

	qList, ok := questions.([]interface{})
	if !ok {
		return 0
	}

	var total float64
	for _, q := range qList {
		if qMap, ok := q.(map[string]interface{}); ok {
			// Check for both 'points' and 'marks'
			val, exists := qMap["points"]
			if !exists {
				val, exists = qMap["marks"]
			}

			if exists {
				if points, ok := val.(float64); ok {
					total += points
				} else if points, ok := val.(int); ok {
					total += float64(points)
				} else if points, ok := val.(int32); ok {
					total += float64(points)
				}
			}
		}
	}
	return total
}
