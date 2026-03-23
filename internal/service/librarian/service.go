package librarian

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

var (
	ErrResourceNotFound    = errors.New("resource not found")
	ErrResourceUnavailable = errors.New("resource is not available for borrowing")
	ErrBorrowingNotFound   = errors.New("borrowing record not found")
	ErrDuplicateBorrowing  = errors.New("user already has this resource borrowed")
)

type Service struct {
	store *db.Store
}

func NewService(store *db.Store) *Service {
	return &Service{
		store: store,
	}
}

// Helper to convert pgtype.Timestamptz to *time.Time
func toTimePtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

// Helper to convert uuid.UUID to pgtype.UUID
func toPgUUID(u *uuid.UUID) pgtype.UUID {
	if u == nil {
		return pgtype.UUID{Valid: false}
	}
	return pgtype.UUID{Bytes: *u, Valid: true}
}

// Helper to convert pgtype.UUID to *uuid.UUID
func fromPgUUID(p pgtype.UUID) *uuid.UUID {
	if !p.Valid {
		return nil
	}
	u := uuid.UUID(p.Bytes)
	return &u
}

// Category Operations
func (s *Service) CreateCategory(ctx context.Context, schoolID uuid.UUID, req CreateCategoryRequest) (CategoryResponse, error) {
	category, err := s.store.CreateLibraryCategory(ctx, db.CreateLibraryCategoryParams{
		SchoolID:    schoolID,
		Name:        req.Name,
		Description: &req.Description,
	})
	if err != nil {
		return CategoryResponse{}, err
	}

	return CategoryResponse{
		ID:          category.ID,
		Name:        category.Name,
		Description: category.Description,
		CreatedAt:   category.CreatedAt.Time,
		UpdatedAt:   category.UpdatedAt.Time,
	}, nil
}

func (s *Service) ListCategories(ctx context.Context, schoolID uuid.UUID) ([]CategoryResponse, error) {
	categories, err := s.store.ListLibraryCategories(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	res := make([]CategoryResponse, len(categories))
	for i, c := range categories {
		res[i] = CategoryResponse{
			ID:          c.ID,
			Name:        c.Name,
			Description: c.Description,
			CreatedAt:   c.CreatedAt.Time,
			UpdatedAt:   c.UpdatedAt.Time,
		}
	}
	return res, nil
}

func (s *Service) UpdateCategory(ctx context.Context, id uuid.UUID, req UpdateCategoryRequest) (CategoryResponse, error) {
	category, err := s.store.UpdateLibraryCategory(ctx, db.UpdateLibraryCategoryParams{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return CategoryResponse{}, err
	}

	return CategoryResponse{
		ID:          category.ID,
		Name:        category.Name,
		Description: category.Description,
		CreatedAt:   category.CreatedAt.Time,
		UpdatedAt:   category.UpdatedAt.Time,
	}, nil
}

func (s *Service) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	return s.store.DeleteLibraryCategory(ctx, id)
}

// Resource Operations
func (s *Service) CreateResource(ctx context.Context, schoolID uuid.UUID, librarianID uuid.UUID, req CreateResourceRequest) (ResourceResponse, error) {
	resource, err := s.store.CreateLibraryResource(ctx, db.CreateLibraryResourceParams{
		SchoolID:          schoolID,
		Title:             req.Title,
		Author:            &req.Author,
		Isbn:              &req.ISBN,
		Description:       &req.Description,
		CategoryID:        toPgUUID(req.CategoryID),
		Type:              req.Type,
		Status:            req.Status,
		Quantity:          req.Quantity,
		AvailableQuantity: req.AvailableQuantity,
		Url:               &req.URL,
		CoverImage:        &req.CoverImage,
	})
	if err != nil {
		return ResourceResponse{}, err
	}

	// Audit Log
	details := resource.Title
	rid := resource.ID
	_, _ = s.store.CreateLibraryAuditLog(ctx, db.CreateLibraryAuditLogParams{
		SchoolID:    schoolID,
		LibrarianID: librarianID,
		Action:      "add_resource",
		ResourceID:  toPgUUID(&rid),
		Details:     &details,
	})

	return ResourceResponse{
		ID:                resource.ID,
		Title:             resource.Title,
		Author:            resource.Author,
		ISBN:              resource.Isbn,
		Description:       resource.Description,
		CategoryID:        fromPgUUID(resource.CategoryID),
		Type:              resource.Type,
		Status:            resource.Status,
		Quantity:          resource.Quantity,
		AvailableQuantity: resource.AvailableQuantity,
		URL:               resource.Url,
		CoverImage:        resource.CoverImage,
		CreatedAt:         resource.CreatedAt.Time,
		UpdatedAt:         resource.UpdatedAt.Time,
	}, nil
}

func (s *Service) ListResources(ctx context.Context, schoolID uuid.UUID, categoryID *uuid.UUID, rType *string, status *string, query *string) ([]ResourceResponse, error) {
	resources, err := s.store.ListLibraryResources(ctx, db.ListLibraryResourcesParams{
		SchoolID:   schoolID,
		CategoryID: toPgUUID(categoryID),
		Type:       rType,
		Status:     status,
		Query:      query,
	})
	if err != nil {
		return nil, err
	}

	res := make([]ResourceResponse, len(resources))
	for i, r := range resources {
		res[i] = ResourceResponse{
			ID:                r.ID,
			Title:             r.Title,
			Author:            r.Author,
			ISBN:              r.Isbn,
			Description:       r.Description,
			CategoryID:        fromPgUUID(r.CategoryID),
			CategoryName:      r.CategoryName,
			Type:              r.Type,
			Status:            r.Status,
			Quantity:          r.Quantity,
			AvailableQuantity: r.AvailableQuantity,
			URL:               r.Url,
			CoverImage:        r.CoverImage,
			CreatedAt:         r.CreatedAt.Time,
			UpdatedAt:         r.UpdatedAt.Time,
		}
	}
	return res, nil
}

func (s *Service) GetResource(ctx context.Context, id uuid.UUID) (ResourceResponse, error) {
	r, err := s.store.GetLibraryResource(ctx, id)
	if err != nil {
		return ResourceResponse{}, err
	}

	return ResourceResponse{
		ID:                r.ID,
		Title:             r.Title,
		Author:            r.Author,
		ISBN:              r.Isbn,
		Description:       r.Description,
		CategoryID:        fromPgUUID(r.CategoryID),
		CategoryName:      r.CategoryName,
		Type:              r.Type,
		Status:            r.Status,
		Quantity:          r.Quantity,
		AvailableQuantity: r.AvailableQuantity,
		URL:               r.Url,
		CoverImage:        r.CoverImage,
		CreatedAt:         r.CreatedAt.Time,
		UpdatedAt:         r.UpdatedAt.Time,
	}, nil
}

func (s *Service) UpdateResource(ctx context.Context, id uuid.UUID, librarianID uuid.UUID, schoolID uuid.UUID, req UpdateResourceRequest) (ResourceResponse, error) {
	var statusIntf interface{}
	if req.Status != nil {
		statusIntf = *req.Status
	}
	var rTypeIntf interface{}
	if req.Type != nil {
		rTypeIntf = *req.Type
	}

	resource, err := s.store.UpdateLibraryResource(ctx, db.UpdateLibraryResourceParams{
		ID:                id,
		Title:             req.Title,
		Author:            req.Author,
		Isbn:              req.ISBN,
		Description:       req.Description,
		CategoryID:        toPgUUID(req.CategoryID),
		Type:              rTypeIntf,
		Status:            statusIntf,
		Quantity:          req.Quantity,
		AvailableQuantity: req.AvailableQuantity,
		Url:               req.URL,
		CoverImage:        req.CoverImage,
	})
	if err != nil {
		return ResourceResponse{}, err
	}

	// Audit Log
	details := resource.Title
	rid := resource.ID
	_, _ = s.store.CreateLibraryAuditLog(ctx, db.CreateLibraryAuditLogParams{
		SchoolID:    schoolID,
		LibrarianID: librarianID,
		Action:      "update_resource",
		ResourceID:  toPgUUID(&rid),
		Details:     &details,
	})

	return ResourceResponse{
		ID:                resource.ID,
		Title:             resource.Title,
		Author:            resource.Author,
		ISBN:              resource.Isbn,
		Description:       resource.Description,
		CategoryID:        fromPgUUID(resource.CategoryID),
		Type:              resource.Type,
		Status:            resource.Status,
		Quantity:          resource.Quantity,
		AvailableQuantity: resource.AvailableQuantity,
		URL:               resource.Url,
		CoverImage:        resource.CoverImage,
		CreatedAt:         resource.CreatedAt.Time,
		UpdatedAt:         resource.UpdatedAt.Time,
	}, nil
}

func (s *Service) DeleteResource(ctx context.Context, id uuid.UUID, librarianID uuid.UUID, schoolID uuid.UUID) error {
	err := s.store.DeleteLibraryResource(ctx, id)
	if err != nil {
		return err
	}

	// Audit Log
	details := id.String()
	_, _ = s.store.CreateLibraryAuditLog(ctx, db.CreateLibraryAuditLogParams{
		SchoolID:    schoolID,
		LibrarianID: librarianID,
		Action:      "delete_resource",
		ResourceID:  toPgUUID(nil),
		Details:     &details,
	})

	return nil
}

// Borrowing Operations
func (s *Service) BorrowResource(ctx context.Context, schoolID uuid.UUID, librarianID uuid.UUID, req CreateBorrowingRequest) (BorrowingResponse, error) {
	// 1. Check if resource is available
	resource, err := s.store.GetLibraryResource(ctx, req.ResourceID)
	if err != nil {
		return BorrowingResponse{}, ErrResourceNotFound
	}

	if resource.Status != "available" || resource.AvailableQuantity <= 0 {
		return BorrowingResponse{}, ErrResourceUnavailable
	}

	// Check if user already has this resource borrowed
	activeCount, err := s.store.CheckActiveBorrowing(ctx, db.CheckActiveBorrowingParams{
		UserID:     req.UserID,
		ResourceID: req.ResourceID,
	})
	if err != nil {
		return BorrowingResponse{}, err
	}
	if activeCount > 0 {
		return BorrowingResponse{}, ErrDuplicateBorrowing
	}

	// 2. Create Borrowing Record
	borrowing, err := s.store.CreateLibraryBorrowing(ctx, db.CreateLibraryBorrowingParams{
		SchoolID:   schoolID,
		ResourceID: req.ResourceID,
		UserID:     req.UserID,
		DueDate:    pgtype.Timestamptz{Time: req.DueDate, Valid: true},
		Status:     "active",
		Notes:      &req.Notes,
	})
	if err != nil {
		return BorrowingResponse{}, err
	}

	// 3. Update Resource Availability
	newStatus := "available"
	if resource.AvailableQuantity-1 == 0 {
		newStatus = "borrowed"
	}

	availQty := resource.AvailableQuantity - 1
	_, _ = s.store.UpdateLibraryResource(ctx, db.UpdateLibraryResourceParams{
		ID:                resource.ID,
		AvailableQuantity: &availQty,
		Status:            newStatus,
	})

	// 4. Audit Log
	details := borrowing.ID.String()
	rid := resource.ID
	_, _ = s.store.CreateLibraryAuditLog(ctx, db.CreateLibraryAuditLogParams{
		SchoolID:    schoolID,
		LibrarianID: librarianID,
		Action:      "borrow_item",
		ResourceID:  toPgUUID(&rid),
		Details:     &details,
	})

	// Get full record for response
	full, _ := s.store.GetLibraryBorrowing(ctx, borrowing.ID)

	return BorrowingResponse{
		ID:            full.ID,
		ResourceID:    full.ResourceID,
		ResourceTitle: full.ResourceTitle,
		UserID:        full.UserID,
		UserName:      full.FirstName + " " + full.LastName,
		UserEmail:     full.Email,
		BorrowedAt:    full.BorrowedAt.Time,
		DueDate:       full.DueDate.Time,
		Status:        full.Status,
		Notes:         full.Notes,
		CreatedAt:     full.CreatedAt.Time,
		UpdatedAt:     full.UpdatedAt.Time,
	}, nil
}

func (s *Service) ReturnResource(ctx context.Context, id uuid.UUID, librarianID uuid.UUID, schoolID uuid.UUID, notes string) (BorrowingResponse, error) {
	// 1. Get borrowing record
	borrowing, err := s.store.GetLibraryBorrowing(ctx, id)
	if err != nil {
		return BorrowingResponse{}, ErrBorrowingNotFound
	}

	if borrowing.Status == "returned" {
		return BorrowingResponse{}, errors.New("item already returned")
	}

	// 2. Update Borrowing Record
	now := time.Now()
	res, err := s.store.UpdateLibraryBorrowing(ctx, db.UpdateLibraryBorrowingParams{
		ID:         id,
		ReturnedAt: pgtype.Timestamptz{Time: now, Valid: true},
		Status:     "returned",
		Notes:      &notes,
	})
	if err != nil {
		return BorrowingResponse{}, err
	}

	// 3. Update Resource Availability
	resource, _ := s.store.GetLibraryResource(ctx, borrowing.ResourceID)
	availQty := resource.AvailableQuantity + 1
	_, _ = s.store.UpdateLibraryResource(ctx, db.UpdateLibraryResourceParams{
		ID:                resource.ID,
		AvailableQuantity: &availQty,
		Status:            "available",
	})

	// 4. Audit Log
	details := id.String()
	rid := resource.ID
	_, _ = s.store.CreateLibraryAuditLog(ctx, db.CreateLibraryAuditLogParams{
		SchoolID:    schoolID,
		LibrarianID: librarianID,
		Action:      "return_item",
		ResourceID:  toPgUUID(&rid),
		Details:     &details,
	})

	return BorrowingResponse{
		ID:            res.ID,
		ResourceID:    res.ResourceID,
		ResourceTitle: borrowing.ResourceTitle,
		UserID:        res.UserID,
		UserName:      borrowing.FirstName + " " + borrowing.LastName,
		UserEmail:     borrowing.Email,
		BorrowedAt:    res.BorrowedAt.Time,
		DueDate:       res.DueDate.Time,
		ReturnedAt:    toTimePtr(res.ReturnedAt),
		Status:        res.Status,
		Notes:         res.Notes,
		CreatedAt:     res.CreatedAt.Time,
		UpdatedAt:     res.UpdatedAt.Time,
	}, nil
}

func (s *Service) ListBorrowings(ctx context.Context, schoolID uuid.UUID, userID *uuid.UUID, status *string) ([]BorrowingResponse, error) {
	var statusIntf interface{}
	if status != nil {
		statusIntf = *status
	}

	if userID != nil {
		borrowings, err := s.store.ListBorrowingsByUserID(ctx, db.ListBorrowingsByUserIDParams{
			UserID: *userID,
			Status: statusIntf,
		})
		if err != nil {
			return nil, err
		}

		res := make([]BorrowingResponse, len(borrowings))
		for i, b := range borrowings {
			res[i] = BorrowingResponse{
				ID:            b.ID,
				ResourceID:    b.ResourceID,
				ResourceTitle: b.ResourceTitle,
				UserID:        b.UserID,
				UserName:      b.FirstName + " " + b.LastName,
				UserEmail:     b.Email,
				BorrowedAt:    b.BorrowedAt.Time,
				DueDate:       b.DueDate.Time,
				ReturnedAt:    toTimePtr(b.ReturnedAt),
				Status:        b.Status,
				Notes:         b.Notes,
				CreatedAt:     b.CreatedAt.Time,
				UpdatedAt:     b.UpdatedAt.Time,
			}
		}
		return res, nil
	}

	borrowings, err := s.store.ListLibraryBorrowings(ctx, db.ListLibraryBorrowingsParams{
		SchoolID: schoolID,
		UserID:   toPgUUID(userID),
		Status:   statusIntf,
	})
	if err != nil {
		return nil, err
	}

	res := make([]BorrowingResponse, len(borrowings))
	for i, b := range borrowings {
		res[i] = BorrowingResponse{
			ID:            b.ID,
			ResourceID:    b.ResourceID,
			ResourceTitle: b.ResourceTitle,
			UserID:        b.UserID,
			UserName:      b.FirstName + " " + b.LastName,
			UserEmail:     b.Email,
			BorrowedAt:    b.BorrowedAt.Time,
			DueDate:       b.DueDate.Time,
			ReturnedAt:    toTimePtr(b.ReturnedAt),
			Status:        b.Status,
			Notes:         b.Notes,
			CreatedAt:     b.CreatedAt.Time,
			UpdatedAt:     b.UpdatedAt.Time,
		}
	}
	return res, nil
}

func (s *Service) GetOverdueResources(ctx context.Context, schoolID uuid.UUID) ([]BorrowingResponse, error) {
	overdue, err := s.store.GetOverdueBorrowings(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	res := make([]BorrowingResponse, len(overdue))
	for i, b := range overdue {
		res[i] = BorrowingResponse{
			ID:            b.ID,
			ResourceID:    b.ResourceID,
			ResourceTitle: b.ResourceTitle,
			UserID:        b.UserID,
			UserName:      b.FirstName + " " + b.LastName,
			UserEmail:     b.Email,
			BorrowedAt:    b.BorrowedAt.Time,
			DueDate:       b.DueDate.Time,
			Status:        b.Status,
			Notes:         b.Notes,
			CreatedAt:     b.CreatedAt.Time,
			UpdatedAt:     b.UpdatedAt.Time,
		}
	}
	return res, nil
}

func (s *Service) GetInventoryReport(ctx context.Context, schoolID uuid.UUID) ([]InventoryReportResponse, error) {
	report, err := s.store.GetLibraryInventoryReport(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	res := make([]InventoryReportResponse, len(report))
	for i, r := range report {
		res[i] = InventoryReportResponse{
			CategoryName:      r.CategoryName,
			TotalItems:        r.TotalItems,
			TotalQuantity:     r.TotalQuantity,
			AvailableQuantity: r.AvailableQuantity,
		}
	}
	return res, nil
}

func (s *Service) GetUser(ctx context.Context, id uuid.UUID) (db.User, error) {
	return s.store.GetUserByID(ctx, id)
}

func (s *Service) SearchUsers(ctx context.Context, schoolID uuid.UUID, query string, role string) ([]UserSearchResponse, error) {
	users, err := s.store.SearchSchoolUsers(ctx, db.SearchSchoolUsersParams{
		SchoolID: toPgUUID(&schoolID),
		Query:    query,
		Role:     role,
	})
	if err != nil {
		return nil, err
	}

	res := make([]UserSearchResponse, len(users))
	for i, u := range users {
		email := ""
		if u.Email != nil {
			email = *u.Email
		}
		res[i] = UserSearchResponse{
			ID:        u.ID,
			FirstName: u.FirstName,
			LastName:  u.LastName,
			Email:     email,
			Role:      u.Role,
		}
	}
	return res, nil
}

func (s *Service) ListAuditLogs(ctx context.Context, schoolID uuid.UUID) ([]AuditLogResponse, error) {
	logs, err := s.store.ListLibraryAuditLogs(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	res := make([]AuditLogResponse, len(logs))
	for i, l := range logs {
		rid := fromPgUUID(l.ResourceID)
		res[i] = AuditLogResponse{
			ID:            l.ID,
			LibrarianID:   l.LibrarianID,
			LibrarianName: l.LibrarianFirstName + " " + l.LibrarianLastName,
			Action:        l.Action,
			ResourceID:    rid,
			ResourceTitle: l.ResourceTitle,
			Details:       l.Details,
			CreatedAt:     l.CreatedAt.Time,
		}
	}
	return res, nil
}
