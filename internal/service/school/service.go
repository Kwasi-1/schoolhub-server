package school

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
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

func (s *Service) CreateSchool(ctx context.Context, req CreateSchoolRequest) (db.School, error) {
	arg := db.CreateSchoolParams{
		Name:               req.Name,
		Address:            &req.Address,
		Email:              &req.Email,
		Phone:              &req.Phone,
		Status:             db.NullStatusType{StatusType: db.StatusTypeActive, Valid: true},
		SubscriptionActive: &req.SubscriptionActive,
	}

	// Fix nullable handling: CreateSchoolParams takes *string directly for nullable fields based on sqlc.yaml overrides?
	// Wait, let's check generated code again.
	// CreateSchoolParams:
	// Address *string `json:"address"`
	// So passing &req.Address is correct if req.Address is string.
	// But req.Address is string, so &req.Address points to the string.
	// However, if req.Address is empty string "", do we want NULL?
	// The previous code used sql.NullString.
	// The generated code uses *string.
	// If we want NULL, we should pass nil.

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

	// Actually the arg construction needs to be correct.
	// Let's rewrite strictly.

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

	modules, err := s.store.GetSchoolModules(ctx, id)
	if err != nil {
		return SchoolResponse{}, err
	}

	// Get active subscription to filter enabled modules
	var filteredModules []db.SchoolModule = []db.SchoolModule{}
	sub, err := s.store.GetActiveSubscriptionBySchool(ctx, id)
	if err == nil {
		items, _ := s.store.GetSubscriptionItems(ctx, sub.ID)
		filteredModules = util.FilterModulesBySubscription(modules, items)
	}

	features, err := s.store.GetSchoolFeatures(ctx, id)
	if err != nil {
		return SchoolResponse{}, err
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

	var subActive bool
	if school.SubscriptionActive != nil {
		subActive = *school.SubscriptionActive
	}

	return SchoolResponse{
		ID:                 school.ID,
		Name:               school.Name,
		Address:            addressStr,
		Email:              emailStr,
		Phone:              phoneStr,
		Status:             string(school.Status.StatusType),
		SubscriptionActive: subActive,
		CreatedAt:          school.CreatedAt.Time,
		UpdatedAt:          school.UpdatedAt.Time,
		Modules:            filteredModules,
		Features:           features,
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
		var filteredModules []db.SchoolModule = []db.SchoolModule{}
		modules, err := s.store.GetSchoolModules(ctx, school.ID)
		if err == nil {
			// Filter modules by active subscription
			sub, errSub := s.store.GetActiveSubscriptionBySchool(ctx, school.ID)
			if errSub == nil {
				items, _ := s.store.GetSubscriptionItems(ctx, sub.ID)
				filteredModules = util.FilterModulesBySubscription(modules, items)
			}
		}

		features, err := s.store.GetSchoolFeatures(ctx, school.ID)
		if err != nil {
			features = []db.SchoolFeature{}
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

		var subActive bool
		if school.SubscriptionActive != nil {
			subActive = *school.SubscriptionActive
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
			CreatedAt:          school.CreatedAt.Time,
			UpdatedAt:          school.UpdatedAt.Time,
			Modules:            filteredModules,
			Features:           features,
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
	if req.SubscriptionActive != nil {
		arg.SubscriptionActive = req.SubscriptionActive
	}

	return s.store.UpdateSchool(ctx, arg)
}

func (s *Service) UpdateModule(ctx context.Context, schoolID uuid.UUID, req UpdateModuleRequest) (db.SchoolModule, error) {
	arg := db.CreateSchoolModuleParams{
		SchoolID:   schoolID,
		ModuleName: req.ModuleName,
		IsEnabled:  &req.IsEnabled,
	}
	return s.store.CreateSchoolModule(ctx, arg)
}

func (s *Service) UpdateFeature(ctx context.Context, schoolID uuid.UUID, req UpdateFeatureRequest) (db.SchoolFeature, error) {
	arg := db.CreateSchoolFeatureParams{
		SchoolID:    schoolID,
		FeatureName: req.FeatureName,
		IsEnabled:   &req.IsEnabled,
		Config:      req.Config,
	}
	return s.store.CreateSchoolFeature(ctx, arg)
}
