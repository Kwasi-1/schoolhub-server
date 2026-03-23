package grading

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

var (
	ErrGradingStructureNotFound = errors.New("grading structure not found")
	ErrGradingStructureLocked   = errors.New("grading structure is locked")
	ErrInvalidWeighting         = errors.New("total weighting must be 100%")
)

type Service struct {
	store db.Querier
}

func NewService(store db.Querier) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) CreateGradingStructure(ctx context.Context, req CreateGradingStructureRequest) (*GradingStructureResponse, error) {
	// Total weighting must be 100
	var totalWeight float64
	for _, c := range req.Components {
		totalWeight += c.Weighting
	}
	if totalWeight != 100.0 {
		return nil, ErrInvalidWeighting
	}

	var result *GradingStructureResponse

	err := s.store.(*db.Store).ExecTx(ctx, func(q *db.Queries) error {
		// Create structure
		structObj, err := q.CreateGradingStructure(ctx, db.CreateGradingStructureParams{
			ClassInstanceID: req.ClassInstanceID,
			SubjectID:       req.SubjectID,
		})
		if err != nil {
			return err
		}

		components := make([]GradingComponentResponse, len(req.Components))
		for i, c := range req.Components {
			comp, err := q.CreateGradingComponent(ctx, db.CreateGradingComponentParams{
				GradingStructureID: structObj.ID,
				ComponentName:      c.ComponentName,
				Type:               c.Type,
				Weighting:          util.Float64ToNumeric(c.Weighting),
				MaxScore:           util.Float64ToNumeric(c.MaxScore),
				IsManual:           c.IsManual,
			})
			if err != nil {
				return err
			}
			components[i] = GradingComponentResponse{
				ID:                 comp.ID,
				GradingStructureID: comp.GradingStructureID,
				ComponentName:      comp.ComponentName,
				Type:               comp.Type,
				Weighting:          fmt.Sprintf("%.2f", util.NumericToFloat64(comp.Weighting)),
				MaxScore:           fmt.Sprintf("%.2f", util.NumericToFloat64(comp.MaxScore)),
				IsManual:           comp.IsManual,
				CreatedAt:          comp.CreatedAt.Time,
				UpdatedAt:          comp.UpdatedAt.Time,
			}
		}

		result = &GradingStructureResponse{
			ID:              structObj.ID,
			ClassInstanceID: structObj.ClassInstanceID,
			SubjectID:       structObj.SubjectID,
			IsLocked:        structObj.IsLocked != nil && *structObj.IsLocked,
			Components:      components,
			CreatedAt:       structObj.CreatedAt.Time,
			UpdatedAt:       structObj.UpdatedAt.Time,
		}
		return nil
	})

	return result, err
}

func (s *Service) BatchCreateGradingStructure(ctx context.Context, req BatchCreateGradingStructureRequest) error {
	// Total weighting must be 100
	var totalWeight float64
	for _, c := range req.Components {
		totalWeight += c.Weighting
	}
	if totalWeight != 100.0 {
		return ErrInvalidWeighting
	}

	return s.store.(*db.Store).ExecTx(ctx, func(q *db.Queries) error {
		for _, classID := range req.ClassInstanceIDs {
			for _, subjectID := range req.SubjectIDs {
				// Create structure
				structObj, err := q.CreateGradingStructure(ctx, db.CreateGradingStructureParams{
					ClassInstanceID: classID,
					SubjectID:       subjectID,
				})
				if err != nil {
					return fmt.Errorf("failed to create structure for class %s and subject %s: %w", classID, subjectID, err)
				}

				for _, c := range req.Components {
					_, err := q.CreateGradingComponent(ctx, db.CreateGradingComponentParams{
						GradingStructureID: structObj.ID,
						ComponentName:      c.ComponentName,
						Type:               c.Type,
						Weighting:          util.Float64ToNumeric(c.Weighting),
						MaxScore:           util.Float64ToNumeric(c.MaxScore),
						IsManual:           c.IsManual,
					})
					if err != nil {
						return fmt.Errorf("failed to create component %s for structure %s: %w", c.ComponentName, structObj.ID, err)
					}
				}
			}
		}
		return nil
	})
}

func (s *Service) GetGradingStructure(ctx context.Context, classInstanceID, subjectID uuid.UUID) (*GradingStructureResponse, error) {
	structObj, err := s.store.GetGradingStructureBySubject(ctx, db.GetGradingStructureBySubjectParams{
		ClassInstanceID: classInstanceID,
		SubjectID:       subjectID,
	})
	if err != nil {
		return nil, ErrGradingStructureNotFound
	}

	components, err := s.store.ListGradingComponents(ctx, structObj.ID)
	if err != nil {
		return nil, err
	}

	resComponents := make([]GradingComponentResponse, len(components))
	for i, comp := range components {
		resComponents[i] = GradingComponentResponse{
			ID:                 comp.ID,
			GradingStructureID: comp.GradingStructureID,
			ComponentName:      comp.ComponentName,
			Type:               comp.Type,
			Weighting:          fmt.Sprintf("%.2f", util.NumericToFloat64(comp.Weighting)),
			MaxScore:           fmt.Sprintf("%.2f", util.NumericToFloat64(comp.MaxScore)),
			IsManual:           comp.IsManual,
			CreatedAt:          comp.CreatedAt.Time,
			UpdatedAt:          comp.UpdatedAt.Time,
		}
	}

	return &GradingStructureResponse{
		ID:              structObj.ID,
		ClassInstanceID: structObj.ClassInstanceID,
		SubjectID:       structObj.SubjectID,
		IsLocked:        structObj.IsLocked != nil && *structObj.IsLocked,
		Components:      resComponents,
		CreatedAt:       structObj.CreatedAt.Time,
		UpdatedAt:       structObj.UpdatedAt.Time,
	}, nil
}

func (s *Service) LockGradingStructure(ctx context.Context, structureID uuid.UUID) error {
	_, err := s.store.LockGradingStructure(ctx, structureID)
	return err
}

func (s *Service) UnlockGradingStructure(ctx context.Context, structureID uuid.UUID) error {
	_, err := s.store.UnlockGradingStructure(ctx, structureID)
	return err
}

func (s *Service) SubmitBatchManualGrades(ctx context.Context, teacherID uuid.UUID, req BatchManualGradeRequest) error {
	// Check if structure is locked
	comp, err := s.store.GetGradingComponentByID(ctx, req.GradingComponentID)
	if err != nil {
		return err
	}

	structObj, err := s.store.GetGradingStructureByID(ctx, comp.GradingStructureID)
	if err != nil {
		return err
	}

	if structObj.IsLocked != nil && *structObj.IsLocked {
		return ErrGradingStructureLocked
	}

	return s.store.(*db.Store).ExecTx(ctx, func(q *db.Queries) error {
		for _, g := range req.Grades {
			_, err := q.UpsertManualGrade(ctx, db.UpsertManualGradeParams{
				GradingComponentID: req.GradingComponentID,
				StudentID:          g.StudentID,
				Score:              util.Float64ToNumeric(g.Score),
				TeacherID:          teacherID,
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) GetStudentGradeDetail(ctx context.Context, studentID, subjectID uuid.UUID, classInstanceID uuid.UUID) (*StudentGradeDetail, error) {
	structObj, err := s.store.GetGradingStructureBySubject(ctx, db.GetGradingStructureBySubjectParams{
		ClassInstanceID: classInstanceID,
		SubjectID:       subjectID,
	})
	if err != nil {
		return nil, ErrGradingStructureNotFound
	}

	components, err := s.store.ListGradingComponents(ctx, structObj.ID)
	if err != nil {
		return nil, err
	}

	student, err := s.store.GetStudentByID(ctx, studentID)
	if err != nil {
		return nil, err
	}
	user, _ := s.store.GetUserByID(ctx, student.UserID)

	detail := &StudentGradeDetail{
		StudentID:       studentID,
		StudentName:     user.FirstName + " " + user.LastName,
		StudentCustomID: util.TextToString(pgtype.Text{String: *user.CustomID, Valid: user.CustomID != nil}),
		ComponentScores: make([]ComponentScore, 0),
	}

	var totalWeightedScore float64

	for _, comp := range components {
		var rawScore float64
		maxScore := util.NumericToFloat64(comp.MaxScore)
		if maxScore == 0 {
			maxScore = 100.0
		}

		if comp.IsManual {
			// From manual_grades
			mg, err := s.store.GetManualGrade(ctx, db.GetManualGradeParams{
				GradingComponentID: comp.ID,
				StudentID:          studentID,
			})
			if err == nil {
				rawScore = util.NumericToFloat64(mg.Score)
			}
		} else {
			// From in-app activities
			switch comp.Type {
			case db.GradingComponentTypeInAppAssignments:
				avg, err := s.store.GetStudentAssignmentAverage(ctx, db.GetStudentAssignmentAverageParams{
					StudentID: studentID,
					SubjectID: subjectID,
				})
				if err == nil {
					rawScore = avg
				}
			case db.GradingComponentTypeInAppQuizzes:
				avg, err := s.store.GetStudentQuizAverage(ctx, db.GetStudentQuizAverageParams{
					StudentID: studentID,
					SubjectID: subjectID,
				})
				if err == nil {
					rawScore = avg
				}
			case db.GradingComponentTypeAttendanceInApp:
				// Fetch attendance percentage for the student in this subject/class
				percentage, err := s.store.GetStudentSubjectAttendance(ctx, db.GetStudentSubjectAttendanceParams{
					StudentID:       studentID,
					SubjectID:       util.UUIDToPgUUID(subjectID),
					ClassInstanceID: classInstanceID,
				})
				if err == nil && percentage != nil {
					if p, ok := percentage.(float64); ok {
						rawScore = p
					}
				}
			}
		}

		weight := util.NumericToFloat64(comp.Weighting)
		weightedScore := (rawScore / maxScore) * weight
		totalWeightedScore += weightedScore

		if comp.Type == db.GradingComponentTypeExamination {
			detail.ExamScore += weightedScore
		} else {
			detail.ClassScore += weightedScore
		}

		detail.ComponentScores = append(detail.ComponentScores, ComponentScore{
			ComponentName: comp.ComponentName,
			Type:          string(comp.Type),
			RawScore:      rawScore,
			MaxScore:      maxScore,
			Weighting:     weight,
			WeightedScore: weightedScore,
		})
	}

	detail.TotalWeightedScore = totalWeightedScore
	return detail, nil
}

func (s *Service) GetManualGradesByComponent(ctx context.Context, componentID uuid.UUID) ([]ManualGradeResponse, error) {
	grades, err := s.store.GetManualGradesByComponent(ctx, componentID)
	if err != nil {
		return nil, err
	}

	res := make([]ManualGradeResponse, len(grades))
	for i, g := range grades {
		res[i] = ManualGradeResponse{
			GradingComponentID: g.GradingComponentID,
			StudentID:          g.StudentID,
			StudentName:        g.FirstName + " " + g.LastName,
			StudentCustomID:    util.StringPtrValue(g.StudentCustomID),
			Score:              util.NumericToFloat64(g.Score),
			UpdatedAt:          g.UpdatedAt.Time,
		}
	}

	return res, nil
}
