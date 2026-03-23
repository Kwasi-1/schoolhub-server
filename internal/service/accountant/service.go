package accountant

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type Service struct {
	store db.Querier
}

func NewService(store db.Querier) *Service {
	return &Service{store: store}
}

func (s *Service) CreateFeeStructure(ctx context.Context, schoolID uuid.UUID, req CreateFeeStructureRequest) ([]db.FeeStructure, error) {

	academicYearID, err := uuid.Parse(req.AcademicYearID)
	if err != nil {
		return nil, err
	}

	termID, err := uuid.Parse(req.TermID)
	if err != nil {
		return nil, err
	}

	var created []db.FeeStructure

	// If no ClassIDs provided, create one for "all school" (ClassID=NULL)
	if len(req.ClassIDs) == 0 {
		arg := db.CreateFeeStructureParams{
			SchoolID:       schoolID,
			Name:           req.Name,
			Amount:         util.Float64ToNumeric(req.Amount),
			Description:    util.StringPtr(req.Description),
			Type:           db.FeeStructureType(req.Type),
			AcademicYearID: academicYearID,
			TermID:         termID,
			Status:         db.NullOperationStatus{OperationStatus: db.OperationStatusPending, Valid: true},
			ClassID:        pgtype.UUID{Valid: false},
		}
		fs, err := s.store.CreateFeeStructure(ctx, arg)
		if err != nil {
			return nil, err
		}
		created = append(created, fs)
	} else {
		for _, cidStr := range req.ClassIDs {
			cid, err := uuid.Parse(cidStr)
			if err != nil {
				return created, err
			}

			arg := db.CreateFeeStructureParams{
				SchoolID:       schoolID,
				Name:           req.Name,
				Amount:         util.Float64ToNumeric(req.Amount),
				Description:    util.StringPtr(req.Description),
				Type:           db.FeeStructureType(req.Type),
				AcademicYearID: academicYearID,
				TermID:         termID,
				Status:         db.NullOperationStatus{OperationStatus: db.OperationStatusPending, Valid: true},
				ClassID:        pgtype.UUID{Bytes: cid, Valid: true},
			}
			fs, err := s.store.CreateFeeStructure(ctx, arg)
			if err != nil {
				return created, err
			}
			created = append(created, fs)
		}
	}

	return created, nil
}

func (s *Service) ListFeeStructures(ctx context.Context, schoolID uuid.UUID) ([]FeeStructureResponse, error) {
	rows, err := s.store.ListFeeStructures(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	res := make([]FeeStructureResponse, 0, len(rows))
	for _, row := range rows {
		fs := FeeStructureResponse{
			ID:               row.ID,
			Name:             row.Name,
			Amount:           util.NumericToFloat64(row.Amount),
			Description:      row.Description,
			Type:             string(row.Type),
			AcademicYearID:   row.AcademicYearID,
			AcademicYearName: row.AcademicYearName,
			TermID:           row.TermID,
			TermName:         row.TermName,
			Status:           "pending", // Default
		}

		if row.ClassID.Valid {
			cid := uuid.UUID(row.ClassID.Bytes)
			fs.ClassID = &cid
		}
		fs.ClassName = row.ClassName
		fs.ClassCode = row.ClassCode

		if row.Status.Valid {
			fs.Status = string(row.Status.OperationStatus)
		}

		res = append(res, fs)
	}

	return res, nil
}

func (s *Service) AssignFeeToStudent(ctx context.Context, req AssignFeeRequest) (db.StudentFee, error) {
	studentID, err := uuid.Parse(req.StudentID)
	if err != nil {
		return db.StudentFee{}, err
	}

	feeStructureID, err := uuid.Parse(req.FeeStructureID)
	if err != nil {
		return db.StudentFee{}, err
	}

	// Fetch fee structure to check status and default amount
	fs, err := s.store.GetFeeStructure(ctx, feeStructureID)
	if err != nil {
		return db.StudentFee{}, err
	}

	if !fs.Status.Valid || fs.Status.OperationStatus != db.OperationStatusApproved {
		return db.StudentFee{}, fmt.Errorf("fee structure must be approved by an admin before assignment")
	}

	amount := req.AmountDue
	if amount == 0 {
		amount = util.NumericToFloat64(fs.Amount)
	}

	arg := db.AssignFeeToStudentParams{
		StudentID:      studentID,
		FeeStructureID: feeStructureID,
		AmountDue:      util.Float64ToNumeric(amount),
	}

	return s.store.AssignFeeToStudent(ctx, arg)
}

func (s *Service) ListStudentFees(ctx context.Context, studentID uuid.UUID) ([]db.ListStudentFeesRow, error) {
	return s.store.ListStudentFees(ctx, studentID)
}

func (s *Service) RecordPayment(ctx context.Context, accountantID uuid.UUID, req RecordPaymentRequest) (db.Payment, error) {
	studentID, err := uuid.Parse(req.StudentID)
	if err != nil {
		return db.Payment{}, err
	}

	arg := db.RecordPaymentParams{
		StudentID:       studentID,
		Amount:          util.Float64ToNumeric(req.Amount),
		Method:          db.PaymentMethodType(req.Method),
		Reference:       util.StringPtr(req.Reference),
		Status:          db.NullPaymentStatusType{PaymentStatusType: db.PaymentStatusTypeCompleted, Valid: true}, // Default to completed for now
		RecordedBy:      pgtype.UUID{Bytes: accountantID, Valid: true},
		Notes:           util.StringPtr(req.Notes),
		TransactionDate: pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	return s.store.RecordPayment(ctx, arg)
}

func (s *Service) ListPayments(ctx context.Context, schoolID uuid.UUID) ([]PaymentResponse, error) {
	rows, err := s.store.ListPayments(ctx, pgtype.UUID{Bytes: schoolID, Valid: true})
	if err != nil {
		return nil, err
	}

	res := make([]PaymentResponse, 0, len(rows))
	for _, row := range rows {
		p := PaymentResponse{
			ID:              row.ID,
			StudentID:       row.StudentID,
			StudentName:     fmt.Sprintf("%s %s", row.StudentFirstName, row.StudentLastName),
			StudentCustomID: row.StudentCustomID,
			ClassCode:       row.ClassCode,
			Amount:          util.NumericToFloat64(row.Amount),
			Method:          string(row.Method),
			Status:          "pending", // Default
			TransactionDate: util.FormatTimestamp(row.TransactionDate),
			Notes:           row.Notes,
		}

		if row.Reference != nil {
			p.Reference = row.Reference
		}

		if row.Status.Valid {
			p.Status = string(row.Status.PaymentStatusType)
		}

		res = append(res, p)
	}

	return res, nil
}

func (s *Service) GetDashboardStats(ctx context.Context, schoolID uuid.UUID) (db.GetDashboardStatsRow, error) {
	return s.store.GetDashboardStats(ctx, pgtype.UUID{Bytes: schoolID, Valid: true})
}

func (s *Service) ListClasses(ctx context.Context, schoolID uuid.UUID) ([]db.ListClassInstancesBySchoolRow, error) {
	return s.store.ListClassInstancesBySchool(ctx, pgtype.UUID{Bytes: schoolID, Valid: true})
}

func (s *Service) ListClassDefinitions(ctx context.Context, schoolID uuid.UUID) ([]db.Class, error) {
	return s.store.ListClassesBySchool(ctx, pgtype.UUID{Bytes: schoolID, Valid: true})
}

func (s *Service) ListAcademicYears(ctx context.Context) ([]db.AcademicYear, error) {
	return s.store.ListAcademicYears(ctx)
}

func (s *Service) ListTerms(ctx context.Context) ([]db.Term, error) {
	return s.store.ListTerms(ctx)
}

func (s *Service) GetClassStudents(ctx context.Context, classID uuid.UUID) ([]db.ListStudentsWithUsersByClassInstanceRow, error) {
	return s.store.ListStudentsWithUsersByClassInstance(ctx, classID)
}

func (s *Service) ListUnpaidStudents(ctx context.Context, schoolID uuid.UUID) ([]UnpaidStudentResponse, error) {
	rows, err := s.store.ListUnpaidStudents(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	res := make([]UnpaidStudentResponse, 0, len(rows))
	for _, row := range rows {
		res = append(res, UnpaidStudentResponse{
			StudentID:       row.StudentID,
			FirstName:       row.FirstName,
			LastName:        row.LastName,
			StudentCustomID: row.StudentCustomID,
			ClassCode:       row.ClassCode,
			TotalUnpaid:     row.TotalUnpaid,
		})
	}
	return res, nil
}

func (s *Service) GetFinancialSummary(ctx context.Context, schoolID uuid.UUID) ([]db.GetFinancialSummaryRow, error) {
	return s.store.GetFinancialSummary(ctx, schoolID)
}

func (s *Service) CreateFeeAdjustmentRequest(ctx context.Context, schoolID uuid.UUID, requesterID uuid.UUID, req CreateFeeAdjustmentRequest) ([]db.FeeAdjustmentRequest, error) {
	feeStructureID, err := uuid.Parse(req.FeeStructureID)
	if err != nil {
		return nil, err
	}

	var created []db.FeeAdjustmentRequest

	for _, sidStr := range req.StudentIDs {
		studentID, err := uuid.Parse(sidStr)
		if err != nil {
			return created, err
		}

		arg := db.CreateFeeAdjustmentRequestParams{
			SchoolID:       schoolID,
			StudentID:      studentID,
			FeeStructureID: feeStructureID,
			RequesterID:    requesterID,
			AdjustmentType: db.FeeAdjustmentType(req.AdjustmentType),
			Amount:         util.Float64ToNumeric(req.Amount),
			Notes:          util.StringPtr(req.Notes),
		}

		adj, err := s.store.CreateFeeAdjustmentRequest(ctx, arg)
		if err != nil {
			return created, err
		}
		created = append(created, adj)
	}

	return created, nil
}

func (s *Service) ListFeeAdjustmentRequests(ctx context.Context, schoolID uuid.UUID) ([]FeeAdjustmentRequestResponse, error) {
	rows, err := s.store.ListFeeAdjustmentRequests(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	res := make([]FeeAdjustmentRequestResponse, 0, len(rows))
	for _, row := range rows {
		adj := FeeAdjustmentRequestResponse{
			ID:                 row.ID,
			StudentID:          row.StudentID,
			StudentFirstName:   row.StudentFirstName,
			StudentLastName:    row.StudentLastName,
			StudentCustomID:    row.StudentCustomID,
			FeeStructureID:     row.FeeStructureID,
			RequesterID:        row.RequesterID,
			RequesterFirstName: row.RequesterFirstName,
			RequesterLastName:  row.RequesterLastName,
			AdjustmentType:     string(row.AdjustmentType),
			Amount:             util.NumericToFloat64(row.Amount),
			Notes:              row.Notes,
			Status:             "pending", // Default
			CreatedAt:          util.FormatTimestamp(row.CreatedAt),
		}

		if row.ApproverID.Valid {
			aid := uuid.UUID(row.ApproverID.Bytes)
			adj.ApproverID = &aid
		}
		adj.ApproverFirstName = row.ApproverFirstName
		adj.ApproverLastName = row.ApproverLastName

		if row.Status.Valid {
			adj.Status = string(row.Status.OperationStatus)
		}

		res = append(res, adj)
	}

	return res, nil
}
func (s *Service) GetStudentUnpaidBalance(ctx context.Context, schoolID uuid.UUID, studentID uuid.UUID) (float64, error) {
	balance, err := s.store.GetStudentUnpaidBalance(ctx, db.GetStudentUnpaidBalanceParams{
		SchoolID: schoolID,
		ID:       studentID,
	})
	if err != nil {
		return 0, err
	}
	return balance, nil
}
