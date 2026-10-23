-- Subscription Management Logic

-- name: CreateModulePricing :one
INSERT INTO module_pricing (
    item_name,
    interval,
    amount
) VALUES (
    $1, $2, $3
) ON CONFLICT (item_name, interval) 
DO UPDATE SET 
    amount = EXCLUDED.amount,
    updated_at = now()
RETURNING *;

-- name: GetModulePricing :one
SELECT * FROM module_pricing
WHERE item_name = $1 AND interval = $2 LIMIT 1;

-- name: ListModulePricing :many
SELECT * FROM module_pricing
ORDER BY item_name, interval;

-- name: CreateModule :one
INSERT INTO modules (
    name,
    description,
    is_active
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: ListModules :many
SELECT * FROM modules
ORDER BY name;

-- name: GetModuleByName :one
SELECT * FROM modules
WHERE name = $1 LIMIT 1;

-- name: CreateVoucher :one
INSERT INTO vouchers (
    code,
    discount_percentage,
    discount_amount,
    max_uses,
    expires_at,
    is_active
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetVoucherByCode :one
SELECT * FROM vouchers
WHERE code = $1 AND is_active = true AND (expires_at IS NULL OR expires_at > now()) LIMIT 1;

-- name: IncrementVoucherUses :one
UPDATE vouchers
SET used_count = used_count + 1
WHERE id = $1
RETURNING *;

-- name: ListVouchers :many
SELECT * FROM vouchers
ORDER BY created_at DESC;

-- name: CreateSubscription :one
INSERT INTO subscriptions (
    school_id,
    interval,
    status,
    start_date,
    expiry_date,
    base_amount,
    discount_amount,
    total_amount,
    voucher_id,
    type,
    tier
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
) RETURNING *;

-- name: GetSubscription :one
SELECT * FROM subscriptions
WHERE id = $1 LIMIT 1;

-- name: GetActiveSubscriptionBySchool :one
SELECT * FROM subscriptions
WHERE school_id = $1 AND status = 'active' AND expiry_date > now()
ORDER BY expiry_date DESC LIMIT 1;

-- name: UpdateSubscriptionStatus :one
UPDATE subscriptions
SET status = $2, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: CreateSubscribedItem :one
INSERT INTO subscribed_items (
    subscription_id,
    module_id
) VALUES (
    $1, $2
) RETURNING *;

-- name: GetSubscribedItems :many
SELECT si.*, m.name as module_name, m.description as module_description 
FROM subscribed_items si
JOIN modules m ON si.module_id = m.id
WHERE si.subscription_id = $1;

-- name: DeleteSubscribedItemsBySubscription :exec
DELETE FROM subscribed_items
WHERE subscription_id = $1;

-- name: CancelSubscriptionAtPeriodEnd :one
UPDATE subscriptions
SET cancel_at_period_end = true, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ScheduleSubscriptionDowngrade :one
UPDATE subscriptions
SET 
    scheduled_downgrade_to_interval = $2,
    scheduled_downgrade_items = $3,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: GetExpiringSubscriptions :many
SELECT * FROM subscriptions
WHERE status = 'active' 
AND expiry_date <= $1 
AND (cancel_at_period_end = true OR scheduled_downgrade_to_interval IS NOT NULL);

-- name: GetActiveSubscriptionBySchoolForUpdate :one
SELECT * FROM subscriptions
WHERE school_id = $1 AND status = 'active' AND expiry_date > now()
ORDER BY expiry_date DESC LIMIT 1
FOR UPDATE;

-- name: GetPastDueSubscriptions :many
SELECT * FROM subscriptions
WHERE status = 'past_due';

-- name: UpdateSubscriptionAmounts :one
UPDATE subscriptions
SET 
    base_amount = $2,
    total_amount = $3,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: UpdateSubscription :one
UPDATE subscriptions
SET 
    interval = $2,
    start_date = $3,
    expiry_date = $4,
    base_amount = $5,
    total_amount = $6,
    status = $7,
    tier = $8,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListSubscriptionsBySchool :many
SELECT * FROM subscriptions
WHERE school_id = $1
ORDER BY created_at DESC;

-- name: ReactivateSubscription :one
UPDATE subscriptions
SET 
    cancel_at_period_end = false,
    scheduled_downgrade_to_interval = NULL,
    scheduled_downgrade_items = NULL,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: CheckSchoolModuleAccess :one
SELECT exists (
    SELECT 1 FROM subscriptions s
    JOIN subscribed_items si ON s.id = si.subscription_id
    JOIN modules m ON si.module_id = m.id
    WHERE s.school_id = $1 
    AND (s.status = 'active' OR s.status = 'trialing') 
    AND s.expiry_date > now()
    AND m.name = $2
);

-- name: IsManagementActiveForSchool :one
-- Check if school has an active maintenance subscription OR a non-one-time base subscription
SELECT exists (
    SELECT 1 FROM subscriptions s
    WHERE s.school_id = $1 
    AND (s.status = 'active' OR s.status = 'trialing') 
    AND s.expiry_date > now()
    AND (
        s.type = 'maintenance' 
        OR (s.type = 'base' AND s.interval != 'one_time')
    )
);
