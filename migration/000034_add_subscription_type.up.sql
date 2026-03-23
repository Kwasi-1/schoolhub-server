-- Add subscription type to differentiate between base tier and maintenance
CREATE TYPE subscription_type AS ENUM ('base', 'maintenance');
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS type subscription_type DEFAULT 'base';

-- Update all existing to 'base'
UPDATE subscriptions SET type = 'base' WHERE type IS NULL;
