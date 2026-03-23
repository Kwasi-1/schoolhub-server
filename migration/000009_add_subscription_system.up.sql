-- Create Enums for Subscription Intervals and Status
CREATE TYPE subscription_interval AS ENUM (
    'monthly', 
    '3_months', 
    '6_months', 
    'yearly', 
    '3_years', 
    '5_years', 
    '10_years', 
    'one_time'
);

CREATE TYPE subscription_status AS ENUM (
    'active', 
    'expired', 
    'cancelled', 
    'pending'
);

-- Table to define pricing for each module/feature based on interval
CREATE TABLE IF NOT EXISTS module_pricing (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    item_name VARCHAR(50) NOT NULL, -- e.g., 'admin', 'teacher', 'attendance', 'management_service'
    interval subscription_interval NOT NULL,
    amount DECIMAL(12, 2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(item_name, interval)
);

-- Vouchers for discounts
CREATE TABLE IF NOT EXISTS vouchers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) UNIQUE NOT NULL,
    discount_percentage DECIMAL(5, 2), -- e.g., 10.00 for 10%
    discount_amount DECIMAL(12, 2),    -- Fixed amount discount
    max_uses INTEGER,
    used_count INTEGER DEFAULT 0,
    expires_at TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Subscriptions Table
CREATE TABLE IF NOT EXISTS subscriptions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    interval subscription_interval NOT NULL,
    status subscription_status DEFAULT 'pending',
    start_date TIMESTAMP WITH TIME ZONE NOT NULL,
    expiry_date TIMESTAMP WITH TIME ZONE NOT NULL,
    base_amount DECIMAL(12, 2) NOT NULL,
    discount_amount DECIMAL(12, 2) DEFAULT 0,
    total_amount DECIMAL(12, 2) NOT NULL,
    voucher_id UUID REFERENCES vouchers(id),
    management_included BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Breakdown of modules/features in a subscription
CREATE TABLE IF NOT EXISTS subscription_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    subscription_id UUID NOT NULL REFERENCES subscriptions(id) ON DELETE CASCADE,
    item_name VARCHAR(50) NOT NULL,
    amount DECIMAL(12, 2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Update schools table to track management status
ALTER TABLE schools 
ADD COLUMN IF NOT EXISTS management_active BOOLEAN DEFAULT false;

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_subscriptions_school ON subscriptions(school_id);
CREATE INDEX IF NOT EXISTS idx_subscriptions_status ON subscriptions(status);
CREATE INDEX IF NOT EXISTS idx_subscriptions_expiry ON subscriptions(expiry_date);
CREATE INDEX IF NOT EXISTS idx_subscription_items_sub ON subscription_items(subscription_id);
CREATE INDEX IF NOT EXISTS idx_module_pricing_item ON module_pricing(item_name);
