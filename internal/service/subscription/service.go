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

	// 2. Determine Tier based on module count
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

	// 3. Get Tier/Maintenance Pricing
	pricing, err := s.store.GetModulePricing(ctx, db.GetModulePricingParams{
		ItemName: tierName,
		Interval: req.Interval,
	})
	if err != nil {
		return nil, fmt.Errorf("pricing not found for %s at interval %s", tierName, req.Interval)
	}


	baseAmount := util.NumericToFloat64(pricing.Amount)
	items := make([]db.CreateSubscriptionItemParams, 0)

	// Add the tier itself as the primary item
	items = append(items, db.CreateSubscriptionItemParams{
		ItemName: tierName,
		Amount:   pricing.Amount,
	})

	// Add selected modules with 0 amount (as they are included in the tier)
	for _, mName := range req.ModuleNames {
		items = append(items, db.CreateSubscriptionItemParams{
			ItemName: mName,
			Amount:   util.Float64ToNumeric(0),
		})
	}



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
		SchoolID:           req.SchoolID,
		Interval:           req.Interval,
		Status:             db.NullSubscriptionStatus{SubscriptionStatus: db.SubscriptionStatusActive, Valid: true},
		StartDate:          pgtype.Timestamptz{Time: startDate, Valid: true},
		ExpiryDate:         pgtype.Timestamptz{Time: expiryDate, Valid: true},
		BaseAmount:         util.Float64ToNumeric(baseAmount),
		DiscountAmount:     util.Float64ToNumeric(discountAmount),
		TotalAmount:        util.Float64ToNumeric(totalAmount),
		VoucherID:          voucherID,
		Type:               db.NullSubscriptionType{SubscriptionType: subType, Valid: true},


	})
	if err != nil {
		return nil, err
	}

	// 6. Create Items and Update School Modules
	resItems := make([]SubscriptionItem, 0)
	for _, itemParam := range items {
		itemParam.SubscriptionID = sub.ID
		item, _ := s.store.CreateSubscriptionItem(ctx, itemParam)
		resItems = append(resItems, SubscriptionItem{
			ItemName: item.ItemName,
			Amount:   fmt.Sprintf("%.2f", util.NumericToFloat64(item.Amount)),
		})

		// Enable module if it's not the Tier name itself
		if item.ItemName != "Standard" && item.ItemName != "Pro" && item.ItemName != "Max" {
			s.store.CreateSchoolModule(ctx, db.CreateSchoolModuleParams{
				SchoolID:   req.SchoolID,
				ModuleName: item.ItemName,
				IsEnabled:  &[]bool{true}[0],
			})

			if item.ItemName == "past_questions" {
				s.store.InitializeSchoolPastQuestionSettings(ctx, req.SchoolID)
			}
		}
	}

	params := db.UpdateSchoolSubscriptionStatusParams{
		ID: req.SchoolID,
	}
	if subType == db.SubscriptionTypeMaintenance {
		params.ManagementActive = &[]bool{true}[0]
	} else {
		params.SubscriptionActive = &[]bool{true}[0]
	}
	s.store.UpdateSchoolSubscriptionStatus(ctx, params)


	if voucherID.Valid {
		s.store.IncrementVoucherUses(ctx, voucherID.Bytes)
	}

	// --- 8. Handle Automatic Maintenance Subscription for One-Time base tiers ---
	if req.Interval == db.SubscriptionIntervalOneTime && subType == db.SubscriptionTypeBase {
		// Automatically create a yearly maintenance subscription
		go func() {
			// Small delay or just run it. (context might be closed if it's long, but this is simple)
			s.CreateSubscription(context.Background(), CreateSubscriptionRequest{
				SchoolID:    req.SchoolID,
				Interval:    db.SubscriptionIntervalYearly,
				ModuleNames: []string{"maintenance"},
				VoucherCode: "", // No voucher for auto-created maintenance
				Type:        "maintenance",
			})

		}()
	}


	return s.mapSubscriptionToResponse(ctx, sub)
}



func (s *Service) GetActiveSubscription(ctx context.Context, schoolID uuid.UUID) (*SubscriptionResponse, error) {
	// 1. Get List of All Subscriptions
	allSubs, err := s.store.ListSubscriptionsBySchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	// 2. Identify active ones
	var baseSub *db.Subscription
	var otherActive []db.Subscription
	now := time.Now()

	for _, sub := range allSubs {
		if sub.Status.SubscriptionStatus == db.SubscriptionStatusActive && sub.ExpiryDate.Time.After(now) {
			if sub.Type.SubscriptionType == db.SubscriptionTypeBase && baseSub == nil {
				// Pick the latest base sub
				copySub := sub
				baseSub = &copySub
			} else {
				otherActive = append(otherActive, sub)
			}
		}
	}

	if baseSub == nil {
		if len(otherActive) > 0 {
			// If no base sub but other active (like maintenance), use the first one
			baseSub = &otherActive[0]
			otherActive = otherActive[1:]
		} else {
			return nil, fmt.Errorf("no active subscription found")
		}
	}

	// 3. Map the primary sub
	res, err := s.mapSubscriptionToResponse(ctx, *baseSub)
	if err != nil {
		return nil, err
	}

	// 4. Merge items from others
	for _, other := range otherActive {
		items, _ := s.store.GetSubscriptionItems(ctx, other.ID)
		for _, it := range items {
			res.Items = append(res.Items, SubscriptionItem{
				ItemName: it.ItemName,
				Amount:   fmt.Sprintf("%.2f", util.NumericToFloat64(it.Amount)),
			})
		}
	}

	return res, nil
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

func (s *Service) ReactivateSubscription(ctx context.Context, schoolID uuid.UUID) error {
	activeSub, err := s.store.GetActiveSubscriptionBySchool(ctx, schoolID)
	if err != nil {
		return err
	}

	_, err = s.store.ReactivateSubscription(ctx, activeSub.ID)
	return err
}

func (s *Service) mapSubscriptionToResponse(ctx context.Context, sub db.Subscription) (*SubscriptionResponse, error) {
	items, _ := s.store.GetSubscriptionItems(ctx, sub.ID)
	resItems := make([]SubscriptionItem, 0)
	for _, it := range items {
		resItems = append(resItems, SubscriptionItem{
			ItemName: it.ItemName,
			Amount:   fmt.Sprintf("%.2f", util.NumericToFloat64(it.Amount)),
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

	isPastDue := sub.Status.SubscriptionStatus == db.SubscriptionStatusPastDue
	// Grace period: if active but expired within 5 days
	if sub.Status.SubscriptionStatus == db.SubscriptionStatusActive &&
		time.Now().After(sub.ExpiryDate.Time) &&
		time.Now().Before(sub.ExpiryDate.Time.AddDate(0, 0, 5)) {
		isPastDue = true
	}

	return &SubscriptionResponse{
		ID:                      sub.ID,
		SchoolID:                sub.SchoolID,
		Interval:                sub.Interval,
		Status:                  sub.Status.SubscriptionStatus,
		StartDate:               sub.StartDate.Time,
		ExpiryDate:              sub.ExpiryDate.Time,
		BaseAmount:              fmt.Sprintf("%.2f", util.NumericToFloat64(sub.BaseAmount)),
		DiscountAmount:          fmt.Sprintf("%.2f", util.NumericToFloat64(sub.DiscountAmount)),
		TotalAmount:             fmt.Sprintf("%.2f", util.NumericToFloat64(sub.TotalAmount)),
		CancelAtPeriodEnd:       *sub.CancelAtPeriodEnd,
		ScheduledDowngradeTo:    scheduledTo,
		ScheduledDowngradeItems: scheduledItems,
		IsPastDue:               isPastDue,
		Items:                   resItems,
	}, nil
}

func (s *Service) UpgradeSubscription(ctx context.Context, req UpgradeSubscriptionRequest) (*SubscriptionResponse, error) {
	activeSub, err := s.store.GetActiveSubscriptionBySchoolForUpdate(ctx, req.SchoolID)
	if err != nil {
		return nil, fmt.Errorf("no active subscription found: %w", err)
	}

	now := time.Now()
	totalDuration := activeSub.ExpiryDate.Time.Sub(activeSub.StartDate.Time)
	remainingDuration := activeSub.ExpiryDate.Time.Sub(now)
	if remainingDuration < 0 {
		remainingDuration = 0
	}
	remainingFraction := remainingDuration.Seconds() / totalDuration.Seconds()

	// Case 1: Interval Change (Immediate Reset Upgrade)
	if req.NewInterval != nil && *req.NewInterval != activeSub.Interval {
		currentTotalValue := util.NumericToFloat64(activeSub.TotalAmount)
		_ = currentTotalValue * remainingFraction // unusedCredit: calculated for future payment integration

		items, _ := s.store.GetSubscriptionItems(ctx, activeSub.ID)
		moduleNames := make(map[string]bool)
		for _, it := range items {
			// Skip tier names
			if it.ItemName != "Standard" && it.ItemName != "Pro" && it.ItemName != "Max" {
				moduleNames[it.ItemName] = true
			}
		}
		for _, mName := range req.ModuleNames {
			moduleNames[mName] = true
		}

		// Determine new Tier
		moduleCount := len(moduleNames)
		tierName := "Standard"
		if moduleCount > 7 {
			tierName = "Max"
		} else if moduleCount > 5 {
			tierName = "Pro"
		}

		// Get Tier Pricing
		pricing, err := s.store.GetModulePricing(ctx, db.GetModulePricingParams{
			ItemName: tierName,
			Interval: *req.NewInterval,
		})
		if err != nil {
			return nil, fmt.Errorf("pricing not found for tier %s at interval %s", tierName, *req.NewInterval)
		}

		newBaseAmount := util.NumericToFloat64(pricing.Amount)
		newItems := make([]db.CreateSubscriptionItemParams, 0)
		
		// Add tier
		newItems = append(newItems, db.CreateSubscriptionItemParams{
			SubscriptionID: activeSub.ID,
			ItemName:       tierName,
			Amount:         pricing.Amount,
		})

		// Add modules
		for mName := range moduleNames {
			newItems = append(newItems, db.CreateSubscriptionItemParams{
				SubscriptionID: activeSub.ID,
				ItemName:       mName,
				Amount:         util.Float64ToNumeric(0),
			})
		}

		newExpiry := calculateExpiryDate(now, *req.NewInterval)
		s.store.UpdateSubscription(ctx, db.UpdateSubscriptionParams{
			ID:          activeSub.ID,
			Interval:    *req.NewInterval,
			StartDate:   pgtype.Timestamptz{Time: now, Valid: true},
			ExpiryDate:  pgtype.Timestamptz{Time: newExpiry, Valid: true},
			BaseAmount:  util.Float64ToNumeric(newBaseAmount),
			TotalAmount: util.Float64ToNumeric(newBaseAmount),
			Status:      db.NullSubscriptionStatus{SubscriptionStatus: db.SubscriptionStatusActive, Valid: true},
		})

		s.store.DeleteSubscriptionItems(ctx, activeSub.ID)
		for _, item := range newItems {
			s.store.CreateSubscriptionItem(ctx, item)
			
			if item.ItemName != "Standard" && item.ItemName != "Pro" && item.ItemName != "Max" {
				s.store.CreateSchoolModule(ctx, db.CreateSchoolModuleParams{
					SchoolID:   req.SchoolID,
					ModuleName: item.ItemName,
					IsEnabled:  &[]bool{true}[0],
				})

				if item.ItemName == "past_questions" {
					s.store.InitializeSchoolPastQuestionSettings(ctx, req.SchoolID)
				}
			}
		}
		return s.GetActiveSubscription(ctx, req.SchoolID)
	}


	// Case 2: Co-terminating Module Upgrade
	items, _ := s.store.GetSubscriptionItems(ctx, activeSub.ID)
	moduleNames := make(map[string]bool)
	for _, it := range items {
		if it.ItemName != "Standard" && it.ItemName != "Pro" && it.ItemName != "Max" {
			moduleNames[it.ItemName] = true
		}
	}
	for _, mName := range req.ModuleNames {
		moduleNames[mName] = true
	}

	// Determine new Tier
	moduleCount := len(moduleNames)
	tierName := "Standard"
	if moduleCount > 7 {
		tierName = "Max"
	} else if moduleCount > 5 {
		tierName = "Pro"
	}

	// Get new Tier Pricing
	pricing, err := s.store.GetModulePricing(ctx, db.GetModulePricingParams{
		ItemName: tierName,
		Interval: activeSub.Interval,
	})
	if err != nil {
		return nil, fmt.Errorf("pricing not found for tier %s", tierName)
	}

	newTierBase := util.NumericToFloat64(pricing.Amount)
	// additionalCharge := (newTierBase - util.NumericToFloat64(activeSub.BaseAmount)) * remainingFraction

	s.store.UpdateSubscriptionAmounts(ctx, db.UpdateSubscriptionAmountsParams{
		ID:          activeSub.ID,
		BaseAmount:  util.Float64ToNumeric(newTierBase),
		TotalAmount: util.Float64ToNumeric(newTierBase),
	})

	// Refresh items: Clear and Re-add with Tier
	s.store.DeleteSubscriptionItems(ctx, activeSub.ID)
	
	// Add new Tier item
	s.store.CreateSubscriptionItem(ctx, db.CreateSubscriptionItemParams{
		SubscriptionID: activeSub.ID,
		ItemName:       tierName,
		Amount:         pricing.Amount,
	})

	// Add modules
	for mName := range moduleNames {
		s.store.CreateSubscriptionItem(ctx, db.CreateSubscriptionItemParams{
			SubscriptionID: activeSub.ID,
			ItemName:       mName,
			Amount:         util.Float64ToNumeric(0),
		})
		s.store.CreateSchoolModule(ctx, db.CreateSchoolModuleParams{
			SchoolID:   req.SchoolID,
			ModuleName: mName,
			IsEnabled:  &[]bool{true}[0],
		})

		if mName == "past_questions" {
			s.store.InitializeSchoolPastQuestionSettings(ctx, req.SchoolID)
		}
	}

	return s.GetActiveSubscription(ctx, req.SchoolID)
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
		Status: db.NullSubscriptionStatus{SubscriptionStatus: db.SubscriptionStatusCancelled, Valid: true},
	})

	s.store.RevokeAllSchoolModules(ctx, schoolID)
	s.store.RevokeAllSchoolFeatures(ctx, schoolID)
	s.store.UpdateSchoolSubscriptionStatus(ctx, db.UpdateSchoolSubscriptionStatusParams{
		ID:                 schoolID,
		SubscriptionActive: &[]bool{false}[0],
		ManagementActive:   &[]bool{false}[0],
	})

	return nil
}

func (s *Service) HandleFailedPayment(ctx context.Context, schoolID uuid.UUID) error {
	activeSub, err := s.store.GetActiveSubscriptionBySchool(ctx, schoolID)
	if err != nil {
		return err
	}

	_, err = s.store.UpdateSubscriptionStatus(ctx, db.UpdateSubscriptionStatusParams{
		ID:     activeSub.ID,
		Status: db.NullSubscriptionStatus{SubscriptionStatus: db.SubscriptionStatusPastDue, Valid: true},
	})
	return err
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
