package past_questions

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

type Service struct {
	store *db.Store
}

func NewService(store *db.Store) *Service {
	return &Service{
		store: store,
	}
}

// ==================== Exam Types ====================
func (s *Service) CreateExamType(ctx context.Context, req CreateExamTypeRequest) (*ExamTypeResponse, error) {
	var desc *string
	if req.Description != "" {
		desc = &req.Description
	}
	et, err := s.store.CreateExamType(ctx, db.CreateExamTypeParams{
		Name:        req.Name,
		Description: desc,
	})
	if err != nil {
		return nil, err
	}
	description := ""
	if et.Description != nil {
		description = *et.Description
	}
	isActive := false
	if et.IsActive != nil {
		isActive = *et.IsActive
	}
	return &ExamTypeResponse{
		ID:          et.ID,
		Name:        et.Name,
		Description: description,
		IsActive:    isActive,
	}, nil
}

func (s *Service) UpdateExamType(ctx context.Context, id uuid.UUID, req CreateExamTypeRequest) (*ExamTypeResponse, error) {
	var desc *string
	if req.Description != "" {
		desc = &req.Description
	}
	isActive := true // Default
	et, err := s.store.UpdateExamType(ctx, db.UpdateExamTypeParams{
		ID:          id,
		Name:        req.Name,
		Description: desc,
		IsActive:    &isActive,
	})
	if err != nil {
		return nil, err
	}
	rActive := false
	if et.IsActive != nil {
		rActive = *et.IsActive
	}
	rDesc := ""
	if et.Description != nil {
		rDesc = *et.Description
	}
	return &ExamTypeResponse{
		ID:          et.ID,
		Name:        et.Name,
		Description: rDesc,
		IsActive:    rActive,
	}, nil
}

func (s *Service) DeleteExamType(ctx context.Context, id uuid.UUID) error {
	return s.store.DeleteExamType(ctx, id)
}

func (s *Service) GetExamTypes(ctx context.Context, schoolID uuid.NullUUID) ([]ExamTypeResponse, error) {
	var ets []db.ExamType
	var err error

	if schoolID.Valid {
		ets, err = s.store.GetSchoolExamTypes(ctx, schoolID.UUID)
	} else {
		ets, err = s.store.GetExamTypes(ctx)
	}

	if err != nil {
		return nil, err
	}
	res := make([]ExamTypeResponse, len(ets))
	for i, et := range ets {
		description := ""
		if et.Description != nil {
			description = *et.Description
		}
		isActive := false
		if et.IsActive != nil {
			isActive = *et.IsActive
		}
		res[i] = ExamTypeResponse{
			ID:          et.ID,
			Name:        et.Name,
			Description: description,
			IsActive:    isActive,
		}
	}
	return res, nil
}

// ==================== Subjects ====================
func (s *Service) CreateSubject(ctx context.Context, req CreateSubjectRequest) (*SubjectResponse, error) {
	etID, err := uuid.Parse(req.ExamTypeID)
	if err != nil {
		return nil, err
	}
	sub, err := s.store.CreatePastQuestionSubject(ctx, db.CreatePastQuestionSubjectParams{
		Name:       req.Name,
		ExamTypeID: etID,
	})
	if err != nil {
		return nil, err
	}
	return &SubjectResponse{
		ID:         sub.ID,
		Name:       sub.Name,
		ExamTypeID: sub.ExamTypeID,
	}, nil
}

func (s *Service) UpdateSubject(ctx context.Context, id uuid.UUID, req CreateSubjectRequest) (*SubjectResponse, error) {
	isActive := true
	sub, err := s.store.UpdatePastQuestionSubject(ctx, db.UpdatePastQuestionSubjectParams{
		ID:       id,
		Name:     req.Name,
		IsActive: &isActive,
	})
	if err != nil {
		return nil, err
	}
	return &SubjectResponse{
		ID:         sub.ID,
		Name:       sub.Name,
		ExamTypeID: sub.ExamTypeID,
	}, nil
}

func (s *Service) DeleteSubject(ctx context.Context, id uuid.UUID) error {
	return s.store.DeletePastQuestionSubject(ctx, id)
}

func (s *Service) GetSubjects(ctx context.Context, examTypeID uuid.UUID) ([]SubjectResponse, error) {
	subs, err := s.store.GetPastQuestionSubjects(ctx, examTypeID)
	if err != nil {
		return nil, err
	}
	res := make([]SubjectResponse, len(subs))
	for i, sub := range subs {
		res[i] = SubjectResponse{
			ID:         sub.ID,
			Name:       sub.Name,
			ExamTypeID: sub.ExamTypeID,
		}
	}
	return res, nil
}

// ==================== Topics ====================
func (s *Service) CreateTopic(ctx context.Context, req CreateTopicRequest) (*TopicResponse, error) {
	subID, err := uuid.Parse(req.SubjectID)
	if err != nil {
		return nil, err
	}
	topic, err := s.store.CreatePastQuestionTopic(ctx, db.CreatePastQuestionTopicParams{
		Name:      req.Name,
		SubjectID: subID,
	})
	if err != nil {
		return nil, err
	}
	return &TopicResponse{
		ID:        topic.ID,
		Name:      topic.Name,
		SubjectID: topic.SubjectID,
	}, nil
}

func (s *Service) GetTopics(ctx context.Context, subjectID uuid.UUID) ([]TopicResponse, error) {
	topics, err := s.store.GetPastQuestionTopics(ctx, subjectID)
	if err != nil {
		return nil, err
	}
	res := make([]TopicResponse, len(topics))
	for i, t := range topics {
		res[i] = TopicResponse{
			ID:        t.ID,
			Name:      t.Name,
			SubjectID: t.SubjectID,
		}
	}
	return res, nil
}

func (s *Service) UpdateTopic(ctx context.Context, id uuid.UUID, req CreateTopicRequest) (*TopicResponse, error) {
	t, err := s.store.UpdatePastQuestionTopic(ctx, db.UpdatePastQuestionTopicParams{
		ID:   id,
		Name: req.Name,
	})
	if err != nil {
		return nil, err
	}
	return &TopicResponse{
		ID:        t.ID,
		Name:      t.Name,
		SubjectID: t.SubjectID,
	}, nil
}

func (s *Service) DeleteTopic(ctx context.Context, id uuid.UUID) error {
	return s.store.DeletePastQuestionTopic(ctx, id)
}

// ==================== Years ====================
func (s *Service) CreateYear(ctx context.Context, req CreateYearRequest) (*YearResponse, error) {
	etID, err := uuid.Parse(req.ExamTypeID)
	if err != nil {
		return nil, err
	}
	y, err := s.store.CreatePastQuestionYear(ctx, db.CreatePastQuestionYearParams{
		Year:       req.Year,
		ExamTypeID: etID,
	})
	if err != nil {
		return nil, err
	}
	return &YearResponse{
		ID:         y.ID,
		Year:       y.Year,
		ExamTypeID: y.ExamTypeID,
	}, nil
}

func (s *Service) GetYears(ctx context.Context, examTypeID uuid.UUID) ([]YearResponse, error) {
	years, err := s.store.GetPastQuestionYears(ctx, examTypeID)
	if err != nil {
		return nil, err
	}
	res := make([]YearResponse, len(years))
	for i, y := range years {
		res[i] = YearResponse{
			ID:         y.ID,
			Year:       y.Year,
			ExamTypeID: y.ExamTypeID,
		}
	}
	return res, nil
}

func (s *Service) UpdateYear(ctx context.Context, id uuid.UUID, req CreateYearRequest) (*YearResponse, error) {
	isActive := true
	y, err := s.store.UpdatePastQuestionYear(ctx, db.UpdatePastQuestionYearParams{
		ID:       id,
		Year:     req.Year,
		IsActive: &isActive,
	})
	if err != nil {
		return nil, err
	}
	return &YearResponse{
		ID:         y.ID,
		Year:       y.Year,
		ExamTypeID: y.ExamTypeID,
	}, nil
}

func (s *Service) DeleteYear(ctx context.Context, id uuid.UUID) error {
	return s.store.DeletePastQuestionYear(ctx, id)
}

// ==================== Questions ====================
func (s *Service) CreateQuestion(ctx context.Context, creatorID uuid.UUID, req CreateQuestionRequest) (*QuestionResponse, error) {
	subjectID, err := uuid.Parse(req.SubjectID)
	if err != nil {
		return nil, err
	}
	examTypeID, err := uuid.Parse(req.ExamTypeID)
	if err != nil {
		return nil, err
	}

	var topicID pgtype.UUID
	if req.TopicID != "" {
		topicUUID, err := uuid.Parse(req.TopicID)
		if err != nil {
			return nil, err
		}
		topicID = pgtype.UUID{Bytes: topicUUID, Valid: true}
	}

	// Requirement: Year must be explicitly provided
	if req.Year == "" && req.YearID == "" {
		return nil, errors.New("year must be explicitly provided")
	}

	var yearID pgtype.UUID
	if req.YearID != "" {
		yearUUID, err := uuid.Parse(req.YearID)
		if err != nil {
			return nil, err
		}
		yearID = pgtype.UUID{Bytes: yearUUID, Valid: true}
	} else if req.Year != "" {
		yearInt, err := strconv.Atoi(req.Year)
		if err == nil {
			y, err := s.store.GetPastQuestionYearByName(ctx, db.GetPastQuestionYearByNameParams{
				ExamTypeID: examTypeID,
				Year:       int32(yearInt),
			})
			if err == nil {
				yearID = pgtype.UUID{Bytes: y.ID, Valid: true}
			} else {
				// Create the year if it doesn't exist
				ny, err := s.store.CreatePastQuestionYear(ctx, db.CreatePastQuestionYearParams{
					ExamTypeID: examTypeID,
					Year:       int32(yearInt),
				})
				if err == nil {
					yearID = pgtype.UUID{Bytes: ny.ID, Valid: true}
				}
			}
		}
	}

	optionsJSON, _ := json.Marshal(req.Options)
	correctOptionsJSON, _ := json.Marshal(req.CorrectOptions)

	var points *int32
	if req.Points != 0 {
		points = &req.Points
	}

	var imageUrl *string
	if req.ImageURL != "" {
		imageUrl = &req.ImageURL
	}

	var explanation *string
	if req.Explanation != "" {
		explanation = &req.Explanation
	}

	var qNum *int32
	if req.QuestionNumber != 0 {
		qNum = &req.QuestionNumber
	}
	var qSub *string
	if req.QuestionSubPart != "" {
		qSub = &req.QuestionSubPart
	}

	q, err := s.store.CreatePastQuestion(ctx, db.CreatePastQuestionParams{
		QuestionText:    req.QuestionText,
		QuestionType:    req.QuestionType,
		Options:         optionsJSON,
		CorrectOptions:  correctOptionsJSON,
		Points:          points,
		ImageUrl:        imageUrl,
		Explanation:     explanation,
		TopicID:         topicID,
		YearID:          yearID,
		SubjectID:       subjectID,
		ExamTypeID:      examTypeID,
		CreatedBy:       pgtype.UUID{Bytes: creatorID, Valid: true},
		QuestionNumber:  qNum,
		QuestionSubpart: qSub,
	})
	if err != nil {
		return nil, err
	}

	return s.mapQuestionToResponse(q), nil
}

func (s *Service) UpdateQuestion(ctx context.Context, id uuid.UUID, req CreateQuestionRequest) (*QuestionResponse, error) {
	var topicID pgtype.UUID
	if req.TopicID != "" {
		topicUUID, err := uuid.Parse(req.TopicID)
		if err == nil {
			topicID = pgtype.UUID{Bytes: topicUUID, Valid: true}
		}
	}

	var yearID pgtype.UUID
	if req.YearID != "" {
		yearUUID, err := uuid.Parse(req.YearID)
		if err == nil {
			yearID = pgtype.UUID{Bytes: yearUUID, Valid: true}
		}
	}

	optionsJSON, _ := json.Marshal(req.Options)
	correctOptionsJSON, _ := json.Marshal(req.CorrectOptions)

	var questionText *string
	if req.QuestionText != "" {
		questionText = &req.QuestionText
	}

	var subID pgtype.UUID
	if req.SubjectID != "" {
		subUUID, err := uuid.Parse(req.SubjectID)
		if err == nil {
			subID = pgtype.UUID{Bytes: subUUID, Valid: true}
		}
	}

	var etID pgtype.UUID
	if req.ExamTypeID != "" {
		etUUID, err := uuid.Parse(req.ExamTypeID)
		if err == nil {
			etID = pgtype.UUID{Bytes: etUUID, Valid: true}
		}
	}

	var qNum *int32
	if req.QuestionNumber != 0 {
		qNum = &req.QuestionNumber
	}
	var qSub *string
	if req.QuestionSubPart != "" {
		qSub = &req.QuestionSubPart
	}

	q, err := s.store.UpdatePastQuestion(ctx, db.UpdatePastQuestionParams{
		ID:              id,
		QuestionText:    questionText,
		QuestionType:    db.NullQuestionType{QuestionType: db.QuestionType(req.QuestionType), Valid: req.QuestionType != ""},
		Options:         optionsJSON,
		CorrectOptions:  correctOptionsJSON,
		Points:          &req.Points,
		ImageUrl:        &req.ImageURL,
		Explanation:     &req.Explanation,
		TopicID:         topicID,
		YearID:          yearID,
		SubjectID:       subID,
		ExamTypeID:      etID,
		QuestionNumber:  qNum,
		QuestionSubpart: qSub,
	})
	if err != nil {
		return nil, err
	}

	return s.mapQuestionToResponse(q), nil
}

func (s *Service) DeleteQuestion(ctx context.Context, id uuid.UUID) error {
	return s.store.DeletePastQuestion(ctx, id)
}

func (s *Service) GetQuestions(ctx context.Context, filter QuestionFilter, schoolID uuid.NullUUID) ([]QuestionResponse, error) {
	etID, err := uuid.Parse(filter.ExamTypeID)
	if err != nil {
		return nil, err
	}
	subID, err := uuid.Parse(filter.SubjectID)
	if err != nil {
		return nil, err
	}

	var yearID pgtype.UUID
	if filter.YearID != "" {
		uid, _ := uuid.Parse(filter.YearID)
		yearID = pgtype.UUID{Bytes: uid, Valid: true}
	}
	var topicID pgtype.UUID
	if filter.TopicID != "" {
		uid, _ := uuid.Parse(filter.TopicID)
		topicID = pgtype.UUID{Bytes: uid, Valid: true}
	}

	var yearIDs []uuid.UUID
	for _, id := range filter.YearIDs {
		if uid, err := uuid.Parse(id); err == nil {
			yearIDs = append(yearIDs, uid)
		}
	}

	var topicIDs []uuid.UUID
	for _, id := range filter.TopicIDs {
		if uid, err := uuid.Parse(id); err == nil {
			topicIDs = append(topicIDs, uid)
		}
	}

	var searchPtr *string
	if filter.Search != "" {
		searchPtr = &filter.Search
	}

	questions, err := s.store.GetPastQuestions(ctx, db.GetPastQuestionsParams{
		ExamTypeID:    etID,
		SubjectID:     subID,
		YearID:        yearID,
		TopicID:       topicID,
		YearIds:       yearIDs,
		TopicIds:      topicIDs,
		QuestionTypes: filter.QuestionTypes,
		Search:        searchPtr,
		SchoolID:      pgtype.UUID{Bytes: schoolID.UUID, Valid: schoolID.Valid},
	})
	if err != nil {
		return nil, err
	}

	res := make([]QuestionResponse, len(questions))
	for i, q := range questions {
		res[i] = *s.mapQuestionToResponse(q)
	}
	return res, nil
}

func (s *Service) StartPracticeSession(ctx context.Context, studentID uuid.UUID, schoolID uuid.NullUUID, req CreatePracticeSessionRequest) (*PracticeSessionResponse, error) {
	etID, err := uuid.Parse(req.ExamTypeID)
	if err != nil {
		return nil, err
	}
	subID, err := uuid.Parse(req.SubjectID)
	if err != nil {
		return nil, err
	}

	var yearIDs []uuid.UUID
	for _, id := range req.YearIDs {
		if uid, err := uuid.Parse(id); err == nil {
			yearIDs = append(yearIDs, uid)
		}
	}

	var topicIDs []uuid.UUID
	for _, id := range req.TopicIDs {
		if uid, err := uuid.Parse(id); err == nil {
			topicIDs = append(topicIDs, uid)
		}
	}

	// Fetch random questions
	questions, err := s.store.GetRandomQuestions(ctx, db.GetRandomQuestionsParams{
		ExamTypeID:    etID,
		SubjectID:     subID,
		Limit:         req.QuestionCount,
		YearIds:       yearIDs,
		TopicIds:      topicIDs,
		QuestionTypes: req.QuestionTypes,
		SchoolID:      pgtype.UUID{Bytes: schoolID.UUID, Valid: schoolID.Valid},
	})
	if err != nil {
		return nil, err
	}

	if len(questions) == 0 {
		return nil, errors.New("no questions found matching criteria")
	}

	// Create Session
	session, err := s.store.CreatePracticeSession(ctx, db.CreatePracticeSessionParams{
		StudentID:      studentID,
		ExamTypeID:     etID,
		SubjectID:      subID,
		TotalQuestions: int32(len(questions)),
		TimerLimit:     &req.TimerLimit,
	})
	if err != nil {
		return nil, err
	}

	// Create placeholder answers
	var questionResponses []QuestionResponse
	for _, q := range questions {
		_, err := s.store.CreatePracticeAnswer(ctx, db.CreatePracticeAnswerParams{
			SessionID:     session.ID,
			QuestionID:    q.ID,
			StudentAnswer: []byte("[]"), // Empty JSON array
			// IsCorrect defaults null
			// ScoreAwarded defaults null
		})
		if err != nil {
			return nil, err
		}
		questionResponses = append(questionResponses, *s.mapQuestionToResponse(q))
	}

	// Mapped response
	return &PracticeSessionResponse{
		ID:             session.ID,
		ExamTypeID:     session.ExamTypeID,
		SubjectID:      session.SubjectID,
		StartTime:      session.StartTime.Time.Format("2006-01-02T15:04:05Z07:00"),
		TotalQuestions: session.TotalQuestions,
		Status:         string(session.Status.SubmissionStatus), // 'submitted' by default
		Questions:      questionResponses,
		TimerLimit:     *session.TimerLimit,
	}, nil
}

func (s *Service) SubmitPracticeAnswers(ctx context.Context, sessionID uuid.UUID, req SubmitPracticeRequest) (*PracticeSessionResponse, error) {
	// 1. Get Session
	_, err := s.store.GetPracticeSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// 2. Process answers
	var totalScore float64

	for _, ans := range req.Answers {
		qID, err := uuid.Parse(ans.QuestionID)
		if err != nil {
			continue
		}

		q, err := s.store.GetPastQuestion(ctx, qID)
		if err != nil {
			continue
		}

		var correctOpts []string
		if len(q.CorrectOptions) > 0 {
			_ = json.Unmarshal(q.CorrectOptions, &correctOpts)
		}

		isCorrect := false
		score := 0.0

		// Simple comparison (assuming sorted or single choice)
		// For strict correctness, we should sort both arrays before comparing.
		if slicesEqual(ans.Answer, correctOpts) {
			isCorrect = true
			if q.Points != nil {
				score = float64(*q.Points)
			}
		}

		// Handle Essay: score 0, not auto-graded yet
		if string(q.QuestionType) == "essay" {
			isCorrect = false
			score = 0
		}

		totalScore += score

		ansJSON, _ := json.Marshal(ans.Answer)

		_, err = s.store.UpdateStudentPracticeAnswer(ctx, db.UpdateStudentPracticeAnswerParams{
			SessionID:     sessionID,
			QuestionID:    qID,
			StudentAnswer: ansJSON,
			IsCorrect:     &isCorrect,
			ScoreAwarded:  &score,
		})
		if err != nil {
			return nil, err
		}
	}

	// 3. Update Session
	now := time.Now()
	updatedSession, err := s.store.UpdatePracticeSession(ctx, db.UpdatePracticeSessionParams{
		ID:      sessionID,
		EndTime: pgtype.Timestamptz{Time: now, Valid: true},
		Score:   &totalScore,
		Status:  db.NullSubmissionStatus{SubmissionStatus: "graded", Valid: true},
	})
	if err != nil {
		return nil, err
	}

	// 4. Return result
	answers, err := s.store.GetSessionAnswers(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	ansRes := make([]PracticeAnswerResponse, len(answers))
	for i, a := range answers {
		var studentAns []string
		_ = json.Unmarshal(a.StudentAnswer, &studentAns)

		isCorr := false
		if a.IsCorrect != nil {
			isCorr = *a.IsCorrect
		}

		sc := 0.0
		if a.ScoreAwarded != nil {
			sc = *a.ScoreAwarded
		}

		ansRes[i] = PracticeAnswerResponse{
			QuestionID:    a.QuestionID,
			StudentAnswer: studentAns,
			IsCorrect:     isCorr,
			ScoreAwarded:  sc,
		}
	}

	return &PracticeSessionResponse{
		ID:             updatedSession.ID,
		ExamTypeID:     updatedSession.ExamTypeID,
		SubjectID:      updatedSession.SubjectID,
		StartTime:      updatedSession.StartTime.Time.Format("2006-01-02T15:04:05Z07:00"),
		EndTime:        updatedSession.EndTime.Time.Format("2006-01-02T15:04:05Z07:00"),
		TotalQuestions: updatedSession.TotalQuestions,
		Score:          totalScore,
		Status:         string(updatedSession.Status.SubmissionStatus),
		Answers:        ansRes,
	}, nil
}

func (s *Service) GetPracticeHistory(ctx context.Context, studentID uuid.UUID) ([]PracticeSessionResponse, error) {
	rows, err := s.store.GetStudentPracticeHistory(ctx, studentID)
	if err != nil {
		return nil, err
	}

	res := make([]PracticeSessionResponse, len(rows))
	for i, r := range rows {
		score := 0.0
		if r.Score != nil {
			score = *r.Score
		}

		status := ""
		if r.Status.Valid {
			status = string(r.Status.SubmissionStatus)
		}

		res[i] = PracticeSessionResponse{
			ID:             r.ID,
			ExamTypeID:     r.ExamTypeID,
			SubjectID:      r.SubjectID,
			ExamTypeName:   r.ExamTypeName,
			SubjectName:    r.SubjectName,
			StartTime:      r.StartTime.Time.Format("2006-01-02T15:04:05Z07:00"),
			TotalQuestions: r.TotalQuestions,
			Score:          score,
			Status:         status,
			// Answers/Questions omitted for list view
		}
	}
	return res, nil
}

func (s *Service) GetSession(ctx context.Context, sessionID uuid.UUID, studentID uuid.UUID) (*PracticeSessionResponse, error) {
	session, err := s.store.GetPracticeSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	if session.StudentID != studentID {
		return nil, errors.New("unauthorized access to session")
	}

	// Fetch answers/questions
	answers, err := s.store.GetSessionAnswers(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	var questionResponses []QuestionResponse
	var answerResponses []PracticeAnswerResponse

	isGraded := session.Status.SubmissionStatus == "graded"

	for _, ans := range answers {
		// We need question details.
		// GetSessionAnswers only gives us answer table.
		// We should fetch Question by ID.
		// Optimization: GetQuestionsByIDs? Or simpler loop for now.
		q, err := s.store.GetPastQuestion(ctx, ans.QuestionID)
		if err != nil {
			continue
		}

		qRes := *s.mapQuestionToResponse(q)

		// Hide correct answers if not graded
		if !isGraded {
			qRes.CorrectOptions = nil
			qRes.Explanation = ""
		}

		questionResponses = append(questionResponses, qRes)

		// Map answer
		var studentAns []string
		_ = json.Unmarshal(ans.StudentAnswer, &studentAns)

		// Helper to check if answered (for restoring state)

		answerResponses = append(answerResponses, PracticeAnswerResponse{
			QuestionID:    ans.QuestionID,
			StudentAnswer: studentAns,
			IsCorrect:     ans.IsCorrect != nil && *ans.IsCorrect,
			ScoreAwarded:  0, // Fill if needed
		})
	}

	score := 0.0
	if session.Score != nil {
		score = *session.Score
	}

	return &PracticeSessionResponse{
		ID:         session.ID,
		ExamTypeID: session.ExamTypeID,
		SubjectID:  session.SubjectID,
		StartTime:  session.StartTime.Time.Format("2006-01-02T15:04:05Z07:00"),
		// EndTime handling ...
		TotalQuestions: session.TotalQuestions,
		Score:          score,
		Status:         string(session.Status.SubmissionStatus),
		Questions:      questionResponses,
		Answers:        answerResponses,
		TimerLimit:     *session.TimerLimit,
	}, nil
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	counts := make(map[string]int)
	for _, x := range a {
		counts[x]++
	}
	for _, x := range b {
		counts[x]--
		if counts[x] < 0 {
			return false
		}
	}
	return true
}

// ==================== School Settings ====================
type UpsertSchoolSettingRequest struct {
	SchoolID   string `json:"school_id" binding:"required"`
	ExamTypeID string `json:"exam_type_id" binding:"required"`
	IsActive   bool   `json:"is_active"`
	IsDefault  bool   `json:"is_default"`
}

type SchoolSettingResponse struct {
	SchoolID     uuid.UUID `json:"school_id"`
	ExamTypeID   uuid.UUID `json:"exam_type_id"`
	ExamTypeName string    `json:"exam_type_name"`
	IsActive     bool      `json:"is_active"`
	IsDefault    bool      `json:"is_default"`
}

func (s *Service) UpsertSchoolSetting(ctx context.Context, req UpsertSchoolSettingRequest) (*SchoolSettingResponse, error) {
	schoolID, err := uuid.Parse(req.SchoolID)
	if err != nil {
		return nil, err
	}
	etID, err := uuid.Parse(req.ExamTypeID)
	if err != nil {
		return nil, err
	}

	// 1. If setting as default, clear other defaults for this school
	if req.IsDefault {
		err = s.store.ClearDefaultExamType(ctx, db.ClearDefaultExamTypeParams{
			SchoolID:   schoolID,
			ExamTypeID: etID,
		})
		if err != nil {
			return nil, err
		}
	}

	// 2. Upsert the setting
	setting, err := s.store.UpsertSchoolPastQuestionSetting(ctx, db.UpsertSchoolPastQuestionSettingParams{
		SchoolID:   schoolID,
		ExamTypeID: etID,
		IsActive:   &req.IsActive,
		IsDefault:  &req.IsDefault,
	})
	if err != nil {
		return nil, err
	}

	return &SchoolSettingResponse{
		SchoolID:   setting.SchoolID,
		ExamTypeID: setting.ExamTypeID,
		IsActive:   *setting.IsActive,
		IsDefault:  *setting.IsDefault,
	}, nil
}

func (s *Service) GetDefaultExamType(ctx context.Context, schoolID uuid.UUID) (*ExamTypeResponse, error) {
	et, err := s.store.GetDefaultExamType(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	description := ""
	if et.Description != nil {
		description = *et.Description
	}
	isActive := false
	if et.IsActive != nil {
		isActive = *et.IsActive
	}

	return &ExamTypeResponse{
		ID:          et.ID,
		Name:        et.Name,
		Description: description,
		IsActive:    isActive,
	}, nil
}

func (s *Service) GetRandomQuestions(ctx context.Context, filter QuestionFilter, limit int32, schoolID uuid.NullUUID) ([]QuestionResponse, error) {
	etID, err := uuid.Parse(filter.ExamTypeID)
	if err != nil {
		return nil, err
	}
	subID, err := uuid.Parse(filter.SubjectID)
	if err != nil {
		return nil, err
	}

	var yearIDs []uuid.UUID
	for _, id := range filter.YearIDs {
		if uid, err := uuid.Parse(id); err == nil {
			yearIDs = append(yearIDs, uid)
		}
	}

	var topicIDs []uuid.UUID
	for _, id := range filter.TopicIDs {
		if uid, err := uuid.Parse(id); err == nil {
			topicIDs = append(topicIDs, uid)
		}
	}

	questions, err := s.store.GetRandomQuestions(ctx, db.GetRandomQuestionsParams{
		ExamTypeID:    etID,
		SubjectID:     subID,
		YearIds:       yearIDs,
		TopicIds:      topicIDs,
		QuestionTypes: filter.QuestionTypes,
		SchoolID:      pgtype.UUID{Bytes: schoolID.UUID, Valid: schoolID.Valid},
		Limit:         limit,
	})
	if err != nil {
		return nil, err
	}

	res := make([]QuestionResponse, len(questions))
	for i, q := range questions {
		res[i] = *s.mapQuestionToResponse(q)
	}
	return res, nil
}

func (s *Service) GetSchoolSettings(ctx context.Context, schoolID uuid.UUID) ([]SchoolSettingResponse, error) {
	settings, err := s.store.GetSchoolPastQuestionSettings(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	res := make([]SchoolSettingResponse, len(settings))
	for i, set := range settings {
		res[i] = SchoolSettingResponse{
			SchoolID:     set.SchoolID,
			ExamTypeID:   set.ExamTypeID,
			ExamTypeName: set.ExamTypeName,
			IsActive:     set.IsActive,
			IsDefault:    set.IsDefault,
		}
	}
	return res, nil
}

func (s *Service) mapQuestionToResponse(q db.PastQuestion) *QuestionResponse {
	var options []string
	if len(q.Options) > 0 {
		_ = json.Unmarshal(q.Options, &options)
	}
	var correctOptions []string
	if len(q.CorrectOptions) > 0 {
		_ = json.Unmarshal(q.CorrectOptions, &correctOptions)
	}

	points := int32(0)
	if q.Points != nil {
		points = *q.Points
	}

	imageUrl := ""
	if q.ImageUrl != nil {
		imageUrl = *q.ImageUrl
	}

	explanation := ""
	if q.Explanation != nil {
		explanation = *q.Explanation
	}

	isActive := false
	if q.IsActive != nil {
		isActive = *q.IsActive
	}

	// Handle pgtype.UUID for TopicID and YearID
	var topicID uuid.UUID
	if q.TopicID.Valid {
		topicID = uuid.UUID(q.TopicID.Bytes)
	}

	var yearID uuid.UUID
	if q.YearID.Valid {
		yearID = uuid.UUID(q.YearID.Bytes)
	}

	qNum := int32(0)
	if q.QuestionNumber != nil {
		qNum = *q.QuestionNumber
	}
	qSub := ""
	if q.QuestionSubpart != nil {
		qSub = *q.QuestionSubpart
	}

	return &QuestionResponse{
		ID:              q.ID,
		QuestionText:    q.QuestionText,
		QuestionType:    string(q.QuestionType),
		Options:         options,
		CorrectOptions:  correctOptions,
		Points:          points,
		ImageURL:        imageUrl,
		Explanation:     explanation,
		TopicID:         topicID,
		YearID:          yearID,
		SubjectID:       q.SubjectID,
		ExamTypeID:      q.ExamTypeID,
		IsActive:        isActive,
		QuestionNumber:  qNum,
		QuestionSubPart: qSub,
	}
}
