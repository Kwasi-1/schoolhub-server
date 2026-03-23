-- Add new status to subscription_status enum
ALTER TYPE subscription_status ADD VALUE IF NOT EXISTS 'trialing';
ALTER TYPE subscription_status ADD VALUE IF NOT EXISTS 'past_due';
ALTER TYPE subscription_status ADD VALUE IF NOT EXISTS 'canceling';
ALTER TYPE subscription_status ADD VALUE IF NOT EXISTS 'paused';

-- Add scheduling and cancellation columns to subscriptions table
ALTER TABLE subscriptions 
ADD COLUMN IF NOT EXISTS cancel_at_period_end BOOLEAN DEFAULT false,
ADD COLUMN IF NOT EXISTS scheduled_downgrade_to_interval subscription_interval,
ADD COLUMN IF NOT EXISTS scheduled_downgrade_items JSONB;

-- Add index for background worker efficiency
CREATE INDEX IF NOT EXISTS idx_subscriptions_expiry_status ON subscriptions(expiry_date, status);
