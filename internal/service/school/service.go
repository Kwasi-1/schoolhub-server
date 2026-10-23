package school

import (
	"context"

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

func (s *Service) CreateSchool(ctx context.Context, req CreateSchoolRequest) (db.School, error) {
	arg := db.CreateSchoolParams{
		Name:     req.Name,
		Address:  &req.Address,
		Email:    &req.Email,
		Phone:    &req.Phone,
		Status:   db.NullStatusType{StatusType: db.StatusTypeActive, Valid: true},
		Currency: &req.Currency,
	}

	var addressPtr *string
	if req.Address != "" {
		addressPtr = &req.Address
	}

	var emailPtr *string
	if req.Email != "" {
		emailPtr = &req.Email
	}

	var phonePtr *string
	if req.Phone != "" {
		phonePtr = &req.Phone
	}

	arg.Address = addressPtr
	arg.Email = emailPtr
	arg.Phone = phonePtr

	return s.store.CreateSchool(ctx, arg)
}

func (s *Service) GetSchool(ctx context.Context, id uuid.UUID) (SchoolResponse, error) {
	school, err := s.store.GetSchool(ctx, id)
	if err != nil {
		return SchoolResponse{}, err
	}

	// 1. Get Active Subscription to derive status and modules
	sub, err := s.store.GetActiveSubscriptionBySchool(ctx, id)
	var activeModules []string = []string{}
	var subActive bool = false
	var managementActive bool = false

	if err == nil {
		subActive = true
		// Check Management status
		isMgmt, _ := s.store.IsManagementActiveForSchool(ctx, id)
		managementActive = isMgmt

		// Get active modules
		items, _ := s.store.GetSubscribedItems(ctx, sub.ID)
		for _, it := range items {
			activeModules = append(activeModules, it.ModuleName)
		}
	}

	// Handle nullable fields for response
	var addressStr *string
	if school.Address != nil {
		addressStr = school.Address
	}

	var emailStr *string
	if school.Email != nil {
		emailStr = school.Email
	}

	var phoneStr *string
	if school.Phone != nil {
		phoneStr = school.Phone
	}

	return SchoolResponse{
		ID:                 school.ID,
		Name:               school.Name,
		Address:            addressStr,
		Email:              emailStr,
		Phone:              phoneStr,
		Status:             string(school.Status.StatusType),
		SubscriptionActive: subActive,
		ManagementActive:   managementActive,
		CreatedAt:          school.CreatedAt.Time,
		UpdatedAt:          school.UpdatedAt.Time,
		ActiveModules:      activeModules,
	}, nil
}

func (s *Service) ListSchools(ctx context.Context, limit, offset int32, search *string) ([]SchoolResponse, error) {
	arg := db.ListSchoolsParams{
		Limit:  limit,
		Offset: offset,
		Search: search,
	}
	schools, err := s.store.ListSchools(ctx, arg)
	if err != nil {
		return nil, err
	}

	response := make([]SchoolResponse, len(schools))
	for i, school := range schools {
		sub, errSub := s.store.GetActiveSubscriptionBySchool(ctx, school.ID)
		var activeModules []string = []string{}
		var subActive bool = false
		var managementActive bool = false

		if errSub == nil {
			subActive = true
			isMgmt, _ := s.store.IsManagementActiveForSchool(ctx, school.ID)
			managementActive = isMgmt
			items, _ := s.store.GetSubscribedItems(ctx, sub.ID)
			for _, it := range items {
				activeModules = append(activeModules, it.ModuleName)
			}
		}

		var addressStr *string
		if school.Address != nil {
			addressStr = school.Address
		}

		var emailStr *string
		if school.Email != nil {
			emailStr = school.Email
		}

		var phoneStr *string
		if school.Phone != nil {
			phoneStr = school.Phone
		}

		// Fetch admins for the school
		schoolID := pgtype.UUID{Bytes: school.ID, Valid: true}
		admins, err := s.store.ListSchoolAdmins(ctx, schoolID)
		schoolAdmins := []SchoolAdmin{}
		if err == nil {
			schoolAdmins = make([]SchoolAdmin, len(admins))
			for j, admin := range admins {
				var email string
				if admin.Email != nil {
					email = *admin.Email
				}
				schoolAdmins[j] = SchoolAdmin{
					ID:        admin.ID,
					FirstName: admin.FirstName,
					LastName:  admin.LastName,
					Email:     email,
				}
			}
		}

		response[i] = SchoolResponse{
			ID:                 school.ID,
			Name:               school.Name,
			Address:            addressStr,
			Email:              emailStr,
			Phone:              phoneStr,
			Status:             string(school.Status.StatusType),
			SubscriptionActive: subActive,
			ManagementActive:   managementActive,
			CreatedAt:          school.CreatedAt.Time,
			UpdatedAt:          school.UpdatedAt.Time,
			ActiveModules:      activeModules,
			Admins:             schoolAdmins,
		}
	}

	return response, nil
}

func (s *Service) UpdateSchool(ctx context.Context, id uuid.UUID, req UpdateSchoolRequest) (db.School, error) {
	arg := db.UpdateSchoolParams{
		ID: id,
	}

	if req.Name != nil {
		arg.Name = req.Name
	}
	if req.Address != nil {
		arg.Address = req.Address
	}
	if req.Email != nil {
		arg.Email = req.Email
	}
	if req.Phone != nil {
		arg.Phone = req.Phone
	}
	if req.Status != nil {
		arg.Status = db.NullStatusType{StatusType: db.StatusType(*req.Status), Valid: true}
	}
	if req.Currency != nil {
		arg.Currency = req.Currency
	}

	return s.store.UpdateSchool(ctx, arg)
}
