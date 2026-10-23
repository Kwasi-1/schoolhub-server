package subscription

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
	return &Service{
		store: store,
	}
}

func (s *Service) CreateSubscription(ctx context.Context, req CreateSubscriptionRequest) (*SubscriptionResponse, error) {
	subType := db.SubscriptionTypeBase
	if req.Type == "maintenance" {
		subType = db.SubscriptionTypeMaintenance
	}

	// 1. Determine Tier based on module count
	tierName := "Standard"
	if subType == db.SubscriptionTypeMaintenance {
		tierName = "maintenance"
	} else {
		moduleCount := len(req.ModuleNames)
		if moduleCount > 7 {
			tierName = "Max"
		} else if moduleCount > 5 {
			tierName = "Pro"
		}
	}

	// 2. Get Tier/Maintenance Pricing
	pricing, err := s.store.GetModulePricing(ctx, db.GetModulePricingParams{
		ItemName: tierName,
		Interval: req.Interval,
	})
	if err != nil {
		return nil, fmt.Errorf("pricing not found for %s at interval %s", tierName, req.Interval)
	}

	baseAmount := util.NumericToFloat64(pricing.Amount)

	// 3. Handle Voucher
	var discountAmount float64
	var voucherID pgtype.UUID
	if req.VoucherCode != "" {
		voucher, err := s.store.GetVoucherByCode(ctx, req.VoucherCode)
		if err == nil {
			if voucher.DiscountPercentage.Valid {
				pct := util.NumericToFloat64(voucher.DiscountPercentage)
				discountAmount = baseAmount * (pct / 100.0)
			} else if voucher.DiscountAmount.Valid {
				amt := util.NumericToFloat64(voucher.DiscountAmount)
				discountAmount = amt
			}
			voucherID = pgtype.UUID{Bytes: voucher.ID, Valid: true}
		}
	}

	totalAmount := baseAmount - discountAmount
	if totalAmount < 0 {
		totalAmount = 0
	}

	// 4. Calculate Dates
	startDate := time.Now()
	expiryDate := calculateExpiryDate(startDate, req.Interval)

	// 5. Create Subscription
	sub, err := s.store.CreateSubscription(ctx, db.CreateSubscriptionParams{
		SchoolID:       req.SchoolID,
		Interval:       req.Interval,
		Status:         db.SubscriptionStatusActive,
		StartDate:      pgtype.Timestamptz{Time: startDate, Valid: true},
		ExpiryDate:     pgtype.Timestamptz{Time: expiryDate, Valid: true},
		BaseAmount:     util.Float64ToNumeric(baseAmount),
		DiscountAmount: util.Float64ToNumeric(discountAmount),
		TotalAmount:    util.Float64ToNumeric(totalAmount),
		VoucherID:      voucherID,
		Type:           db.NullSubscriptionType{SubscriptionType: subType, Valid: true},
		Tier:           tierName,
	})
	if err != nil {
		return nil, err
	}

	// 6. Create Subscribed Items
	for _, mName := range req.ModuleNames {
		// Ensure module exists in the global registry
		module, err := s.store.GetModuleByName(ctx, mName)
		if err != nil {
			// Auto-create module if not exists (logical convenience for development)
			module, err = s.store.CreateModule(ctx, db.CreateModuleParams{
				Name:     mName,
				IsActive: &[]bool{true}[0],
			})
			if err != nil {
				continue
			}
		}

		s.store.CreateSubscribedItem(ctx, db.CreateSubscribedItemParams{
			SubscriptionID: sub.ID,
			ModuleID:       module.ID,
		})

		// One-shot side effects
		if mName == "past_questions" {
			// Note: This logic might need to check if already initialized, but keeping consistent with previous logic
		}
	}

	if voucherID.Valid {
		s.store.IncrementVoucherUses(ctx, voucherID.Bytes)
	}

	// --- 7. Handle Automatic Maintenance Subscription for One-Time base tiers ---
	if req.Interval == db.SubscriptionIntervalOneTime && subType == db.SubscriptionTypeBase {
		go func() {
			s.CreateSubscription(context.Background(), CreateSubscriptionRequest{
				SchoolID:    req.SchoolID,
				Interval:    db.SubscriptionIntervalYearly,
				ModuleNames: []string{"maintenance"},
				Type:        "maintenance",
			})
		}()
	}

	return s.mapSubscriptionToResponse(ctx, sub)
}

func (s *Service) ListModules(ctx context.Context) ([]db.Module, error) {
	return s.store.ListModules(ctx)
}

func (s *Service) GetSchoolModules(ctx context.Context, schoolID uuid.UUID) ([]string, error) {
	sub, err := s.store.GetActiveSubscriptionBySchool(ctx, schoolID)
	if err != nil {
		return []string{}, nil
	}
	items, err := s.store.GetSubscribedItems(ctx, sub.ID)
	if err != nil {
		return []string{}, nil
	}
	res := make([]string, len(items))
	for i, it := range items {
		res[i] = it.ModuleName
	}
	return res, nil
}

func (s *Service) GetActiveSubscription(ctx context.Context, schoolID uuid.UUID) (*SubscriptionResponse, error) {
	allSubs, err := s.store.ListSubscriptionsBySchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	var activeBaseSub *db.Subscription
	now := time.Now()

	for _, sub := range allSubs {
		if sub.Status == db.SubscriptionStatusActive && sub.ExpiryDate.Time.After(now) {
			if sub.Type.SubscriptionType == db.SubscriptionTypeBase {
				copySub := sub
				activeBaseSub = &copySub
				break
			}
		}
	}

	if activeBaseSub == nil {
		// Try maintenance subscription if no base sub
		for _, sub := range allSubs {
			if sub.Status == db.SubscriptionStatusActive && sub.ExpiryDate.Time.After(now) {
				copySub := sub
				activeBaseSub = &copySub
				break
			}
		}
	}

	if activeBaseSub == nil {
		return nil, fmt.Errorf("no active subscription found")
	}

	return s.mapSubscriptionToResponse(ctx, *activeBaseSub)
}

func (s *Service) mapSubscriptionToResponse(ctx context.Context, sub db.Subscription) (*SubscriptionResponse, error) {
	items, _ := s.store.GetSubscribedItems(ctx, sub.ID)
	resItems := make([]SubscriptionItem, 0, len(items))
	for _, it := range items {
		resItems = append(resItems, SubscriptionItem{
			ItemName: it.ModuleName,
		})
	}

	var scheduledTo *string
	if sub.ScheduledDowngradeToInterval.Valid {
		str := string(sub.ScheduledDowngradeToInterval.SubscriptionInterval)
		scheduledTo = &str
	}

	var scheduledItems []string
	if len(sub.ScheduledDowngradeItems) > 0 {
		util.UnmarshalJSONB(sub.ScheduledDowngradeItems, &scheduledItems)
	}

	isPastDue := sub.Status == db.SubscriptionStatusPastDue
	if sub.Status == db.SubscriptionStatusActive &&
		time.Now().After(sub.ExpiryDate.Time) &&
		time.Now().Before(sub.ExpiryDate.Time.AddDate(0, 0, 5)) {
		isPastDue = true
	}

	cancelAtEnd := false
	if sub.CancelAtPeriodEnd != nil {
		cancelAtEnd = *sub.CancelAtPeriodEnd
	}

	return &SubscriptionResponse{
		ID:                      sub.ID,
		SchoolID:                sub.SchoolID,
		Interval:                sub.Interval,
		Status:                  sub.Status,
		StartDate:               sub.StartDate.Time,
		ExpiryDate:              sub.ExpiryDate.Time,
		BaseAmount:              fmt.Sprintf("%.2f", util.NumericToFloat64(sub.BaseAmount)),
		DiscountAmount:          fmt.Sprintf("%.2f", util.NumericToFloat64(sub.DiscountAmount)),
		TotalAmount:             fmt.Sprintf("%.2f", util.NumericToFloat64(sub.TotalAmount)),
		CancelAtPeriodEnd:       cancelAtEnd,
		ScheduledDowngradeTo:    scheduledTo,
		ScheduledDowngradeItems: scheduledItems,
		IsPastDue:               isPastDue,
		TierName:                sub.Tier,
		Items:                   resItems,
	}, nil
}

func (s *Service) UpgradeSubscription(ctx context.Context, req UpgradeSubscriptionRequest) (*SubscriptionResponse, error) {
	activeSub, err := s.store.GetActiveSubscriptionBySchoolForUpdate(ctx, req.SchoolID)
	if err != nil {
		return nil, fmt.Errorf("no active subscription found: %w", err)
	}

	now := time.Now()
	
	// Consolidation of existing modules and new ones
	items, _ := s.store.GetSubscribedItems(ctx, activeSub.ID)
	moduleNames := make(map[string]bool)
	for _, it := range items {
		moduleNames[it.ModuleName] = true
	}
	for _, mName := range req.ModuleNames {
		moduleNames[mName] = true
	}

	// 1. Determine new Tier
	moduleCount := len(moduleNames)
	tierName := "Standard"
	if moduleCount > 7 {
		tierName = "Max"
	} else if moduleCount > 5 {
		tierName = "Pro"
	}

	interval := activeSub.Interval
	if req.NewInterval != nil {
		interval = *req.NewInterval
	}

	// 2. Get Tier Pricing
	pricing, err := s.store.GetModulePricing(ctx, db.GetModulePricingParams{
		ItemName: tierName,
		Interval: interval,
	})
	if err != nil {
		return nil, fmt.Errorf("pricing not found for tier %s", tierName)
	}

	newBaseAmount := util.NumericToFloat64(pricing.Amount)

	// Update Subscription
	newExpiry := activeSub.ExpiryDate.Time
	if req.NewInterval != nil {
		newExpiry = calculateExpiryDate(now, *req.NewInterval)
	}

	s.store.UpdateSubscription(ctx, db.UpdateSubscriptionParams{
		ID:          activeSub.ID,
		Interval:    interval,
		StartDate:   pgtype.Timestamptz{Time: now, Valid: true},
		ExpiryDate:  pgtype.Timestamptz{Time: newExpiry, Valid: true},
		BaseAmount:  util.Float64ToNumeric(newBaseAmount),
		TotalAmount: util.Float64ToNumeric(newBaseAmount),
		Status:      db.SubscriptionStatusActive,
		Tier:        tierName,
	})

	// 3. Update Subscribed Items
	s.store.DeleteSubscribedItemsBySubscription(ctx, activeSub.ID)
	for mName := range moduleNames {
		module, err := s.store.GetModuleByName(ctx, mName)
		if err != nil {
			module, _ = s.store.CreateModule(ctx, db.CreateModuleParams{
				Name:     mName,
				IsActive: &[]bool{true}[0],
			})
		}
		s.store.CreateSubscribedItem(ctx, db.CreateSubscribedItemParams{
			SubscriptionID: activeSub.ID,
			ModuleID:       module.ID,
		})
	}

	return s.mapSubscriptionToResponse(ctx, activeSub)
}

func (s *Service) DowngradeSubscription(ctx context.Context, req DowngradeSubscriptionRequest) error {
	activeSub, err := s.store.GetActiveSubscriptionBySchool(ctx, req.SchoolID)
	if err != nil {
		return err
	}

	itemsBytes, _ := util.MarshalJSONB(req.ModuleNames)
	_, err = s.store.ScheduleSubscriptionDowngrade(ctx, db.ScheduleSubscriptionDowngradeParams{
		ID: activeSub.ID,
		ScheduledDowngradeToInterval: db.NullSubscriptionInterval{
			SubscriptionInterval: req.Interval,
			Valid:                true,
		},
		ScheduledDowngradeItems: itemsBytes,
	})
	return err
}

func (s *Service) CancelSubscription(ctx context.Context, schoolID uuid.UUID) error {
	activeSub, err := s.store.GetActiveSubscriptionBySchool(ctx, schoolID)
	if err != nil {
		return err
	}
	_, err = s.store.CancelSubscriptionAtPeriodEnd(ctx, activeSub.ID)
	return err
}

func (s *Service) ImmediateCancelSubscription(ctx context.Context, schoolID uuid.UUID) error {
	activeSub, err := s.store.GetActiveSubscriptionBySchool(ctx, schoolID)
	if err != nil {
		return err
	}

	s.store.UpdateSubscriptionStatus(ctx, db.UpdateSubscriptionStatusParams{
		ID:     activeSub.ID,
		Status: db.SubscriptionStatusCancelled,
	})

	return nil
}

func (s *Service) ReactivateSubscription(ctx context.Context, schoolID uuid.UUID) error {
	activeSub, err := s.store.GetActiveSubscriptionBySchool(ctx, schoolID)
	if err != nil {
		return err
	}

	_, err = s.store.ReactivateSubscription(ctx, activeSub.ID)
	return err
}

func (s *Service) HandleFailedPayment(ctx context.Context, schoolID uuid.UUID) error {
	activeSub, err := s.store.GetActiveSubscriptionBySchool(ctx, schoolID)
	if err != nil {
		return err
	}

	_, err = s.store.UpdateSubscriptionStatus(ctx, db.UpdateSubscriptionStatusParams{
		ID:     activeSub.ID,
		Status: db.SubscriptionStatusPastDue,
	})
	return err
}

func (s *Service) CreateVoucher(ctx context.Context, req CreateVoucherRequest) (*db.Voucher, error) {
	var maxUses pgtype.Int4
	if req.MaxUses != nil {
		maxUses = pgtype.Int4{Int32: *req.MaxUses, Valid: true}
	}

	var discPct, discAmt pgtype.Numeric
	if req.DiscountPercentage != nil {
		discPct = util.Float64ToNumeric(*req.DiscountPercentage)
	}
	if req.DiscountAmount != nil {
		discAmt = util.Float64ToNumeric(*req.DiscountAmount)
	}

	var expiresAt pgtype.Timestamptz
	if req.ExpiresAt != nil {
		expiresAt = pgtype.Timestamptz{Time: *req.ExpiresAt, Valid: true}
	}

	v, err := s.store.CreateVoucher(ctx, db.CreateVoucherParams{
		Code:               req.Code,
		DiscountPercentage: discPct,
		DiscountAmount:     discAmt,
		MaxUses:            &maxUses.Int32,
		ExpiresAt:          expiresAt,
		IsActive:           &[]bool{true}[0],
	})
	return &v, err
}

func (s *Service) ListPricing(ctx context.Context) ([]db.ModulePricing, error) {
	return s.store.ListModulePricing(ctx)
}

func (s *Service) ListVouchers(ctx context.Context) ([]db.Voucher, error) {
	return s.store.ListVouchers(ctx)
}

func (s *Service) UpdateModulePricing(ctx context.Context, req UpdatePricingRequest) (*db.ModulePricing, error) {
	p, err := s.store.CreateModulePricing(ctx, db.CreateModulePricingParams{
		ItemName: req.ItemName,
		Interval: req.Interval,
		Amount:   util.Float64ToNumeric(req.Amount),
	})
	return &p, err
}

func (s *Service) GetSubscriptionHistory(ctx context.Context, schoolID uuid.UUID) ([]*SubscriptionResponse, error) {
	subs, err := s.store.ListSubscriptionsBySchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	res := make([]*SubscriptionResponse, 0, len(subs))
	for _, sub := range subs {
		mapped, err := s.mapSubscriptionToResponse(ctx, sub)
		if err == nil {
			res = append(res, mapped)
		}
	}

	return res, nil
}

func calculateExpiryDate(start time.Time, interval db.SubscriptionInterval) time.Time {
	switch interval {
	case db.SubscriptionIntervalMonthly:
		return start.AddDate(0, 1, 0)
	case db.SubscriptionInterval3Months:
		return start.AddDate(0, 3, 0)
	case db.SubscriptionInterval5Months:
		return start.AddDate(0, 5, 0)
	case db.SubscriptionInterval6Months:
		return start.AddDate(0, 6, 0)
	case db.SubscriptionIntervalYearly:
		return start.AddDate(1, 0, 0)
	case db.SubscriptionInterval2Years:
		return start.AddDate(2, 0, 0)
	case db.SubscriptionInterval3Years:
		return start.AddDate(3, 0, 0)
	case db.SubscriptionInterval5Years:
		return start.AddDate(5, 0, 0)
	case db.SubscriptionInterval10Years:
		return start.AddDate(10, 0, 0)
	case db.SubscriptionIntervalOneTime:
		return start.AddDate(100, 0, 0)
	default:
		return start.AddDate(0, 1, 0)
	}
}
