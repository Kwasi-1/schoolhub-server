package report_card

import (
	"context"

	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
	"github.com/mhilson/scholarhub-backend/internal/service/grading"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type Service struct {
	store          db.Querier
	gradingService *grading.Service
}

func NewService(store db.Querier, gradingService *grading.Service) *Service {
	return &Service{
		store:          store,
		gradingService: gradingService,
	}
}

func (s *Service) GenerateReportCards(ctx context.Context, req GenerateReportCardRequest) error {
	if req.ClassInstanceID != nil {
		return s.generateReportCardsForClass(ctx, *req.ClassInstanceID, req.TermID)
	}

	// Bulk generation for all classes in the term
	instances, err := s.store.ListClassInstancesByTerm(ctx, req.TermID)
	if err != nil {
		return err
	}

	for _, instance := range instances {
		if err := s.generateReportCardsForClass(ctx, instance.ID, req.TermID); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) generateReportCardsForClass(ctx context.Context, classInstanceID, termID uuid.UUID) error {
	// 1. Get all students in the class
	students, err := s.store.ListStudentsByClassInstance(ctx, classInstanceID)
	if err != nil {
		return err
	}

	// 2. Get all subjects in the class
	subjects, err := s.store.ListSubjectsByClassInstance(ctx, classInstanceID)
	if err != nil {
		return err
	}

	return s.store.(*db.Store).ExecTx(ctx, func(q *db.Queries) error {
		type studentScore struct {
			studentID    uuid.UUID
			average      float64
			overallGrade string
			daysPresent  int32
			totalDays    int32
		}
		studentScores := make([]studentScore, 0, len(students))

		for _, student := range students {
			var totalWeightedSum float64
			var subjectCount int

			for _, subject := range subjects {
				detail, err := s.gradingService.GetStudentGradeDetail(ctx, student.ID, subject.ID, classInstanceID)
				if err != nil {
					continue
				}

				grade := s.calculateGrade(detail.TotalWeightedScore)
				remark := s.getRemark(grade)

				// Store subject grade
				_, err = q.CreateSubjectGrade(ctx, db.CreateSubjectGradeParams{
					StudentID:  student.ID,
					SubjectID:  subject.ID,
					TermID:     termID,
					TotalScore: util.Float64ToNumeric(detail.TotalWeightedScore),
					Grade:      &grade,
					Remarks:    &remark,
				})
				if err != nil {
					return err
				}

				totalWeightedSum += detail.TotalWeightedScore
				subjectCount++
			}

			var overallAverage float64
			if subjectCount > 0 {
				overallAverage = totalWeightedSum / float64(subjectCount)
			}

			// Get attendance summary
			attSummary, err := q.GetStudentTermAttendanceSummary(ctx, db.GetStudentTermAttendanceSummaryParams{
				StudentID:       student.ID,
				ID:              termID, // term_id
				ClassInstanceID: classInstanceID,
			})
			if err != nil {
				// Log error but continue
				attSummary = db.GetStudentTermAttendanceSummaryRow{}
			}

			overallGrade := s.calculateGrade(overallAverage)

			// Create or update report card (initial rank and total_students will be updated later)
			_, err = q.CreateReportCard(ctx, db.CreateReportCardParams{
				StudentID:      student.ID,
				TermID:         termID,
				OverallAverage: util.Float64ToNumeric(overallAverage),
				OverallGrade:   &overallGrade,
				Status:         db.NullReportCardStatus{ReportCardStatus: db.ReportCardStatusDraft, Valid: true},
				DaysPresent:    &attSummary.DaysPresent,
				TotalDays:      &attSummary.TotalDays,
			})
			if err != nil {
				return err
			}

			studentScores = append(studentScores, studentScore{
				studentID:    student.ID,
				average:      overallAverage,
				overallGrade: overallGrade,
				daysPresent:  attSummary.DaysPresent,
				totalDays:    attSummary.TotalDays,
			})
		}

		// 3. Calculate Ranks
		sort.Slice(studentScores, func(i, j int) bool {
			return studentScores[i].average > studentScores[j].average
		})

		totalStudents := int32(len(students))
		for i, ss := range studentScores {
			rank := int32(i + 1)
			_, err := q.CreateReportCard(ctx, db.CreateReportCardParams{
				StudentID:      ss.studentID,
				TermID:         termID,
				OverallAverage: util.Float64ToNumeric(ss.average),
				OverallGrade:   &ss.overallGrade,
				Rank:           &rank,
				TotalStudents:  &totalStudents,
				DaysPresent:    &ss.daysPresent,
				TotalDays:      &ss.totalDays,
				Status:         db.NullReportCardStatus{ReportCardStatus: db.ReportCardStatusDraft, Valid: true},
			})
			if err != nil {
				return err
			}
		}

		return nil
	})
}

func (s *Service) PublishReportCards(ctx context.Context, req PublishReportCardsRequest) error {
	var classInstanceID pgtype.UUID
	if req.ClassInstanceID != nil {
		classInstanceID = pgtype.UUID{Bytes: *req.ClassInstanceID, Valid: true}
	}
	return s.store.PublishReportCards(ctx, db.PublishReportCardsParams{
		TermID:          req.TermID,
		ClassInstanceID: classInstanceID,
	})
}

func (s *Service) UpdateReportCardRemarks(ctx context.Context, id uuid.UUID, req UpdateReportCardRemarksRequest) error {
	_, err := s.store.UpdateReportCardRemarks(ctx, db.UpdateReportCardRemarksParams{
		ID:           id,
		AdminRemarks: req.AdminRemarks,
		HeadRemarks:  req.HeadRemarks,
	})
	return err
}

func (s *Service) UpdateSubjectRemarks(ctx context.Context, id uuid.UUID, req UpdateSubjectGradeRemarksRequest) error {
	_, err := s.store.UpdateSubjectGradeRemarks(ctx, db.UpdateSubjectGradeRemarksParams{
		ID:      id,
		Remarks: &req.Remarks,
	})
	return err
}

func (s *Service) GetStudentReportCard(ctx context.Context, studentID, termID uuid.UUID) (*ReportCardResponse, error) {
	rc, err := s.store.GetReportCard(ctx, db.GetReportCardParams{
		StudentID: studentID,
		TermID:    termID,
	})
	if err != nil {
		return nil, err
	}

	// Fetch enhanced subject grades
	sGrades, err := s.store.GetEnhancedSubjectGrades(ctx, db.GetEnhancedSubjectGradesParams{
		StudentID:       studentID,
		TermID:          termID,
		ClassInstanceID: rc.ClassInstanceID,
	})
	if err != nil {
		return nil, err
	}

	resSubjectGrades := make([]SubjectGradeResponse, len(sGrades))
	for i, sg := range sGrades {
		detail, _ := s.gradingService.GetStudentGradeDetail(ctx, studentID, sg.SubjectID, rc.ClassInstanceID)

		resSubjectGrades[i] = SubjectGradeResponse{
			SubjectID:       sg.SubjectID,
			SubjectName:     sg.SubjectName,
			TotalScore:      util.NumericToFloat64(sg.TotalScore),
			ClassAverage:    util.NumericToFloat64(sg.ClassAverage),
			SubjectPosition: int(sg.SubjectPosition),
			TeacherName:     sg.TeacherName,
			Detail:          detail,
		}
		if sg.Grade != nil {
			resSubjectGrades[i].Grade = *sg.Grade
		}
		if sg.Remarks != nil {
			resSubjectGrades[i].Remarks = *sg.Remarks
		}
	}

	resp := &ReportCardResponse{
		ID:             rc.ID,
		StudentID:      rc.StudentID,
		StudentName:    rc.FirstName + " " + rc.LastName,
		ClassID:        rc.ClassID,
		ClassName:      util.StringPtrValue(rc.ClassName),
		TermID:         rc.TermID,
		TermName:       rc.TermName,
		SubjectGrades:  resSubjectGrades,
		OverallAverage: util.NumericToFloat64(rc.OverallAverage),
		OverallGrade:   util.StringPtrValue(rc.OverallGrade),
		Rank:           int(util.Int32Value(rc.Rank)),
		TotalStudents:  int(util.Int32Value(rc.TotalStudents)),
		DaysPresent:    int(util.Int32Value(rc.DaysPresent)),
		TotalDays:      int(util.Int32Value(rc.TotalDays)),
		Status:         string(rc.Status.ReportCardStatus),
		AdminRemarks:   util.StringPtrValue(rc.AdminRemarks),
		HeadRemarks:    util.StringPtrValue(rc.HeadRemarks),
		CreatedAt:      rc.CreatedAt.Time,
		UpdatedAt:      rc.UpdatedAt.Time,
	}

	if rc.PublishedAt.Valid {
		resp.PublishedAt = &rc.PublishedAt.Time
	}

	return resp, nil
}

func (s *Service) ListReportCards(ctx context.Context, termID, classID uuid.UUID) ([]SummarizedReportCardResponse, error) {
	rows, err := s.store.ListReportCards(ctx, db.ListReportCardsParams{
		TermID:  termID,
		ClassID: classID,
	})
	if err != nil {
		return nil, err
	}

	res := make([]SummarizedReportCardResponse, len(rows))
	for i, row := range rows {
		res[i] = SummarizedReportCardResponse{
			ID:             row.ID,
			StudentID:      row.StudentID,
			StudentName:    row.FirstName + " " + row.LastName,
			ClassID:        row.ClassID,
			ClassName:      util.StringPtrValue(row.ClassName),
			TermID:         row.TermID,
			OverallAverage: util.NumericToFloat64(row.OverallAverage),
			OverallGrade:   util.StringPtrValue(row.OverallGrade),
			Rank:           int(util.Int32Value(row.Rank)),
			Status:         string(row.Status.ReportCardStatus),
			CreatedAt:      row.CreatedAt.Time,
			UpdatedAt:      row.UpdatedAt.Time,
		}
	}

	return res, nil
}

func (s *Service) calculateGrade(score float64) string {
	switch {
	case score >= 90:
		return "A1"
	case score >= 80:
		return "B2"
	case score >= 70:
		return "B3"
	case score >= 65:
		return "C4"
	case score >= 60:
		return "C5"
	case score >= 55:
		return "C6"
	case score >= 50:
		return "D7"
	case score >= 45:
		return "E8"
	default:
		return "F9"
	}
}

func (s *Service) getRemark(grade string) string {
	switch grade {
	case "A1":
		return "Excellent"
	case "B2":
		return "Very Good"
	case "B3":
		return "Good"
	case "C4", "C5", "C6":
		return "Credit"
	case "D7", "E8":
		return "Pass"
	default:
		return "Fail"
	}
}
