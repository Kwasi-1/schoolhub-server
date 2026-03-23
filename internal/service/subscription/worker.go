package subscription

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

type Worker struct {
	service *Service
	store   db.Querier
}

func NewWorker(service *Service, store db.Querier) *Worker {
	return &Worker{
		service: service,
		store:   store,
	}
}

func (w *Worker) Start(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.ProcessSubscribers(ctx)
		}
	}
}

func (w *Worker) ProcessSubscribers(ctx context.Context) {
	now := time.Now()
	expiring, err := w.store.GetExpiringSubscriptions(ctx, pgtype.Timestamptz{Time: now, Valid: true})
	if err != nil {
		log.Printf("Worker: failed to fetch expiring subscriptions: %v", err)
		return
	}

	for _, sub := range expiring {
		if *sub.CancelAtPeriodEnd {
			w.expireSubscription(ctx, sub)
		} else if sub.ScheduledDowngradeToInterval.Valid {
			w.downgradeSubscription(ctx, sub)
		}
	}

	w.processOverdueSubscriptions(ctx)
}

func (w *Worker) processOverdueSubscriptions(ctx context.Context) {
	overdue, err := w.store.GetPastDueSubscriptions(ctx)
	if err != nil {
		log.Printf("Worker: failed to fetch past_due subscriptions: %v", err)
		return
	}

	for _, sub := range overdue {
		// If in past_due for more than 5 days, expire it
		gracePeriodEnd := sub.ExpiryDate.Time.AddDate(0, 0, 5)
		if time.Now().After(gracePeriodEnd) {
			log.Printf("Worker: grace period exceeded for school %s, suspending subscription %s", sub.SchoolID, sub.ID)
			w.expireSubscription(ctx, sub)
		}
	}
}

func (w *Worker) expireSubscription(ctx context.Context, sub db.Subscription) {
	log.Printf("Worker: expiring subscription %s for school %s", sub.ID, sub.SchoolID)

	// 1. Mark status as expired
	w.store.UpdateSubscriptionStatus(ctx, db.UpdateSubscriptionStatusParams{
		ID:     sub.ID,
		Status: db.NullSubscriptionStatus{SubscriptionStatus: db.SubscriptionStatusExpired, Valid: true},
	})

	// 2. Revoke all access
	w.store.RevokeAllSchoolModules(ctx, sub.SchoolID)
	w.store.RevokeAllSchoolFeatures(ctx, sub.SchoolID)

	// 3. Update school status
	params := db.UpdateSchoolSubscriptionStatusParams{
		ID: sub.SchoolID,
	}
	if sub.Type.SubscriptionType == db.SubscriptionTypeMaintenance {
		params.ManagementActive = &[]bool{false}[0]
	} else {
		params.SubscriptionActive = &[]bool{false}[0]
	}
	w.store.UpdateSchoolSubscriptionStatus(ctx, params)
}

func (w *Worker) downgradeSubscription(ctx context.Context, sub db.Subscription) {
	log.Printf("Worker: downgrading subscription %s for school %s", sub.ID, sub.SchoolID)

	var moduleNames []string
	if err := json.Unmarshal(sub.ScheduledDowngradeItems, &moduleNames); err != nil {
		log.Printf("Worker: failed to unmarshal downgrade items: %v", err)
		return
	}

	// 1. Create new subscription with downgraded plan
	_, err := w.service.CreateSubscription(ctx, CreateSubscriptionRequest{
		SchoolID:    sub.SchoolID,
		Interval:    sub.ScheduledDowngradeToInterval.SubscriptionInterval,
		ModuleNames: moduleNames,
		Type:        "base",
	})
	if err != nil {
		log.Printf("Worker: failed to create downgraded subscription: %v", err)
		return
	}

	// 2. Mark old subscription as expired
	w.store.UpdateSubscriptionStatus(ctx, db.UpdateSubscriptionStatusParams{
		ID:     sub.ID,
		Status: db.NullSubscriptionStatus{SubscriptionStatus: db.SubscriptionStatusExpired, Valid: true},
	})
}
