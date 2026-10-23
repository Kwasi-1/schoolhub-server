package subscription

import (
	"time"

	"github.com/google/uuid"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

type ModulePricingResponse struct {
	ID       uuid.UUID               `json:"id"`
	ItemName string                  `json:"item_name"`
	Interval db.SubscriptionInterval `json:"interval"`
	Amount   string                  `json:"amount"`
}

type CreateSubscriptionRequest struct {
	SchoolID    uuid.UUID               `json:"school_id"`
	Interval    db.SubscriptionInterval `json:"interval" binding:"required"`
	ModuleNames []string                `json:"module_names" binding:"required"`
	VoucherCode string                  `json:"voucher_code"`
	Type        string                  `json:"type"` // "base" or "maintenance"
}

type SubscriptionResponse struct {
	ID                      uuid.UUID               `json:"id"`
	SchoolID                uuid.UUID               `json:"school_id"`
	Interval                db.SubscriptionInterval `json:"interval"`
	Status                  db.SubscriptionStatus   `json:"status"`
	StartDate               time.Time               `json:"start_date"`
	ExpiryDate              time.Time               `json:"expiry_date"`
	BaseAmount              string                  `json:"base_amount"`
	DiscountAmount          string                  `json:"discount_amount"`
	TotalAmount             string                  `json:"total_amount"`
	VoucherCode             *string                 `json:"voucher_code,omitempty"`
	CancelAtPeriodEnd       bool                    `json:"cancel_at_period_end"`
	ScheduledDowngradeTo    *string                 `json:"scheduled_downgrade_to,omitempty"`
	ScheduledDowngradeItems []string                `json:"scheduled_downgrade_items,omitempty"`
	IsPastDue               bool                    `json:"is_past_due"`
	TierName                string                  `json:"tier_name"`
	Items                   []SubscriptionItem      `json:"items"`
}

type UpgradeSubscriptionRequest struct {
	SchoolID    uuid.UUID                `json:"school_id"`
	ModuleNames []string                 `json:"module_names"`
	NewInterval *db.SubscriptionInterval `json:"new_interval,omitempty"`
}

type DowngradeSubscriptionRequest struct {
	SchoolID    uuid.UUID               `json:"school_id"`
	Interval    db.SubscriptionInterval `json:"interval" binding:"required"`
	ModuleNames []string                `json:"module_names" binding:"required"`
}

type SubscriptionItem struct {
	ItemName string `json:"item_name"`
}

type UpdatePricingRequest struct {
	ItemName string                  `json:"item_name" binding:"required"`
	Interval db.SubscriptionInterval `json:"interval" binding:"required"`
	Amount   float64                 `json:"amount" binding:"required"`
}

type CreateVoucherRequest struct {
	Code               string     `json:"code" binding:"required"`
	DiscountPercentage *float64   `json:"discount_percentage"`
	DiscountAmount     *float64   `json:"discount_amount"`
	MaxUses            *int32     `json:"max_uses"`
	ExpiresAt          *time.Time `json:"expires_at"`
}
