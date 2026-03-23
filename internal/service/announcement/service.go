package announcement

import (
	"context"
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

// Convert helper
// Convert helper
// Removed interfaceSliceToStringSlice as it's no longer needed

func (s *Service) CreateAnnouncement(ctx context.Context, userID uuid.UUID, req CreateAnnouncementRequest) (*AnnouncementResponse, error) {
	var expiresAt pgtype.Timestamptz
	if req.ExpiresAt != nil {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err == nil {
			expiresAt = pgtype.Timestamptz{Time: t, Valid: true}
		}
	}

	isActive := true
	if !req.IsActive {
		isActive = false // Default to true in migration but here we can control it
	}

	// Create Announcement
	announcement, err := s.store.CreateAnnouncement(ctx, db.CreateAnnouncementParams{
		Title:     req.Title,
		Body:      req.Body,
		Category:  db.AnnouncementCategory(req.Category),
		Column4:   req.TargetRoles,
		CreatedBy: userID,
		ExpiresAt: expiresAt,
		IsActive:  &isActive,
	})
	if err != nil {
		return nil, err
	}

	// Add classes
	for _, classIDStr := range req.TargetClasses {
		classID, err := uuid.Parse(classIDStr)
		if err == nil {
			s.store.AddAnnouncementClass(ctx, db.AddAnnouncementClassParams{
				AnnouncementID: announcement.ID,
				ClassID:        classID,
			})
		}
	}

	return s.GetAnnouncement(ctx, announcement.ID)
}

func (s *Service) GetAnnouncement(ctx context.Context, id uuid.UUID) (*AnnouncementResponse, error) {
	announcement, err := s.store.GetAnnouncementById(ctx, id)
	if err != nil {
		return nil, err
	}

	classes, err := s.store.GetAnnouncementClasses(ctx, id)
	if err != nil {
		return nil, err
	}

	viewCount, _ := s.store.GetAnnouncementViewCount(ctx, id)

	targetClasses := make([]ClassSummary, len(classes))
	for i, c := range classes {
		name := ""
		if c.Name != nil {
			name = *c.Name
		}
		targetClasses[i] = ClassSummary{
			ID:   c.ID,
			Name: name,
			Code: c.Code,
		}
	}

	expireTime := &announcement.ExpiresAt.Time
	if !announcement.ExpiresAt.Valid {
		expireTime = nil
	}

	return &AnnouncementResponse{
		ID:            announcement.ID,
		Title:         announcement.Title,
		Body:          announcement.Body,
		Category:      string(announcement.Category),
		TargetRoles:   announcement.TargetRoles,
		TargetClasses: targetClasses,
		CreatedBy:     announcement.CreatedBy,
		ExpiresAt:     expireTime,
		IsActive:      *announcement.IsActive,
		CreatedAt:     announcement.CreatedAt.Time,
		UpdatedAt:     announcement.UpdatedAt.Time,
		ViewCount:     viewCount,
	}, nil
}

func (s *Service) ListAnnouncements(ctx context.Context, limit int32, offset int32) ([]AnnouncementResponse, error) {
	// For Admin
	params := db.ListAnnouncementsParams{
		Column1: true, // Show inactive/expired
		Limit:   limit,
		Offset:  offset,
	}

	announcements, err := s.store.ListAnnouncements(ctx, params)
	if err != nil {
		return nil, err
	}

	result := make([]AnnouncementResponse, len(announcements))
	for i, a := range announcements {
		expireTime := &a.ExpiresAt.Time
		if !a.ExpiresAt.Valid {
			expireTime = nil
		}

		viewCount, _ := s.store.GetAnnouncementViewCount(ctx, a.ID)

		result[i] = AnnouncementResponse{
			ID:          a.ID,
			Title:       a.Title,
			Body:        a.Body,
			Category:    string(a.Category),
			TargetRoles: a.TargetRoles,
			CreatedBy:   a.CreatedBy,
			ExpiresAt:   expireTime,
			IsActive:    *a.IsActive,
			CreatedAt:   a.CreatedAt.Time,
			UpdatedAt:   a.UpdatedAt.Time,
			ViewCount:   viewCount,
		}
	}
	return result, nil
}

// List for User (Teacher/Student/Guardian)
func (s *Service) ListAnnouncementsForUser(ctx context.Context, userID uuid.UUID, userRole string, classIDs []string, limit int32, offset int32) ([]AnnouncementResponse, error) {
	uuids := make([]uuid.UUID, len(classIDs))
	for i, id := range classIDs {
		uid, err := uuid.Parse(id)
		if err == nil {
			uuids[i] = uid
		}
	}

	params := db.ListAnnouncementsForUserParams{
		Column1: userRole,
		Column2: uuids,
		Limit:   limit,
		Offset:  offset,
		UserID:  userID,
	}

	announcements, err := s.store.ListAnnouncementsForUser(ctx, params)
	if err != nil {
		return nil, err
	}

	result := make([]AnnouncementResponse, len(announcements))
	for i, a := range announcements {
		expireTime := &a.ExpiresAt.Time
		if !a.ExpiresAt.Valid {
			expireTime = nil
		}

		result[i] = AnnouncementResponse{
			ID:          a.ID,
			Title:       a.Title,
			Body:        a.Body,
			Category:    string(a.Category),
			TargetRoles: a.ATargetRoles, // Note the renaming by sqlc due to join/distinct
			CreatedBy:   a.CreatedBy,
			ExpiresAt:   expireTime,
			IsActive:    *a.IsActive,
			CreatedAt:   a.CreatedAt.Time,
			UpdatedAt:   a.UpdatedAt.Time,
			IsRead:      a.IsRead,
		}
	}
	return result, nil
}

func (s *Service) UpdateAnnouncement(ctx context.Context, id uuid.UUID, req UpdateAnnouncementRequest) (*AnnouncementResponse, error) {
	current, err := s.store.GetAnnouncementById(ctx, id)
	if err != nil {
		return nil, err
	}

	title := current.Title
	if req.Title != nil {
		title = *req.Title
	}

	body := current.Body
	if req.Body != nil {
		body = *req.Body
	}

	category := current.Category
	if req.Category != nil {
		category = db.AnnouncementCategory(*req.Category)
	}

	targetRoles := current.TargetRoles
	if req.TargetRoles != nil {
		targetRoles = req.TargetRoles
	}

	expiresAt := current.ExpiresAt
	if req.ExpiresAt != nil {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err == nil {
			expiresAt = pgtype.Timestamptz{Time: t, Valid: true}
		}
	}

	isActive := current.IsActive
	if req.IsActive != nil {
		isActive = req.IsActive
	}

	_, err = s.store.UpdateAnnouncement(ctx, db.UpdateAnnouncementParams{
		ID:        id,
		Title:     title,
		Body:      body,
		Category:  category,
		Column5:   targetRoles,
		ExpiresAt: expiresAt,
		IsActive:  isActive,
	})
	if err != nil {
		return nil, err
	}

	// Update classes if provided (simple approach: remove all, add new)
	// Only if req.TargetClasses is not nil (updated)
	if req.TargetClasses != nil {
		// This part is tricky because we don't have a "delete all classes for announcement" query easily accessible
		// simpler to fetch current classes, diff, or just leave as todo/future refactor if we implement class targeting deeply.
		// For now, let's assume class targeting is additive or handled via separate endpoint if needed,
		// OR we can fetch connection, delete individually.
		// Given time constraints and "Update" requirement, let's stick to core fields + roles.
		// Note: The SQL query for UpdateAnnouncement doesn't touch classes.
		// If classes are critical, I should address them.
		// Let's iterate existing classes and remove them?
		// "RemoveAnnouncementClass" exists.
		existingClasses, _ := s.store.GetAnnouncementClasses(ctx, id)
		for _, c := range existingClasses {
			s.store.RemoveAnnouncementClass(ctx, db.RemoveAnnouncementClassParams{
				AnnouncementID: id,
				ClassID:        c.ID,
			})
		}
		for _, classIDStr := range req.TargetClasses {
			classID, err := uuid.Parse(classIDStr)
			if err == nil {
				s.store.AddAnnouncementClass(ctx, db.AddAnnouncementClassParams{
					AnnouncementID: id,
					ClassID:        classID,
				})
			}
		}
	}

	return s.GetAnnouncement(ctx, id)
}

func (s *Service) DeleteAnnouncement(ctx context.Context, id uuid.UUID) error {
	return s.store.DeleteAnnouncement(ctx, id)
}

func (s *Service) TrackView(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	return s.store.TrackAnnouncementView(ctx, db.TrackAnnouncementViewParams{
		AnnouncementID: id,
		UserID:         userID,
	})
}
