-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create Enums (Postgres Types)
CREATE TYPE user_role AS ENUM ('admin', 'teacher', 'student', 'parent', 'super_admin', 'secretary', 'it_support', 'accountant', 'librarian');
CREATE TYPE status_type AS ENUM ('active', 'blocked', 'pending', 'approved', 'rejected');
CREATE TYPE gender_type AS ENUM ('male', 'female');
CREATE TYPE assignment_status AS ENUM ('published', 'draft', 'graded');
CREATE TYPE question_type AS ENUM ('multiple_choice', 'true_false', 'multiple_answers', 'essay');
CREATE TYPE submission_status AS ENUM ('submitted', 'graded', 'not_submitted', 'draft', 'late');
CREATE TYPE resource_type AS ENUM ('video', 'document', 'link');
CREATE TYPE operation_status AS ENUM ('pending', 'approved', 'rejected');
CREATE TYPE subscription_interval AS ENUM ('monthly', '3_months', '5_months', '6_months', 'yearly', '2_years', '3_years', '5_years', '10_years', 'one_time');
CREATE TYPE subscription_status AS ENUM ('active', 'expired', 'cancelled', 'pending', 'trialing', 'past_due', 'canceling', 'paused');
CREATE TYPE subscription_type AS ENUM ('base', 'maintenance');
CREATE TYPE payment_method_type AS ENUM ('cash', 'bank_transfer', 'mobile_money', 'online', 'check', 'scholarship');
CREATE TYPE payment_status_type AS ENUM ('pending', 'completed', 'failed', 'refunded');
CREATE TYPE fee_structure_type AS ENUM ('tuition', 'exam', 'transport', 'activity', 'other');
CREATE TYPE fee_adjustment_type AS ENUM ('discount', 'waiver', 'adjustment', 'exemption', 'scholarship', 'correction');
CREATE TYPE grading_component_type AS ENUM ('examination', 'class_work', 'assignments', 'quizzes', 'in_app_assignments', 'in_app_quizzes', 'attendance', 'mid_term', 'project', 'attendance_in_app', 'attendance_manual', 'other');
CREATE TYPE report_card_status AS ENUM ('draft', 'published');
CREATE TYPE attendance_status AS ENUM ('present', 'absent', 'late', 'excused');

-- Schools Table
CREATE TABLE IF NOT EXISTS schools (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    address TEXT,
    email VARCHAR(255),
    phone VARCHAR(50),
    status status_type DEFAULT 'active',
    currency VARCHAR(10) DEFAULT 'GHS',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Global Modules Registry
CREATE TABLE IF NOT EXISTS modules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(50) UNIQUE NOT NULL, -- e.g., 'grading', 'attendance', 'fees'
    description TEXT,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Users Table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    school_id UUID REFERENCES schools(id) ON DELETE CASCADE,
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE,
    gender gender_type NOT NULL,
    role user_role NOT NULL,
    password VARCHAR(255) NOT NULL,
    status status_type DEFAULT 'pending',
    phone TEXT[] NOT NULL,
    custom_id VARCHAR(50),
    locked_until TIMESTAMP WITH TIME ZONE,
    failed_login_attempts INT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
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
    tier VARCHAR(50) NOT NULL DEFAULT 'standard',
    interval subscription_interval NOT NULL,
    status subscription_status NOT NULL,
    type subscription_type DEFAULT 'base',
    base_amount DECIMAL(10, 2) NOT NULL DEFAULT 0,
    discount_amount DECIMAL(10, 2) NOT NULL DEFAULT 0,
    total_amount DECIMAL(10, 2) NOT NULL DEFAULT 0,
    currency VARCHAR(10) DEFAULT 'GHS',
    start_date TIMESTAMP WITH TIME ZONE,
    expiry_date TIMESTAMP WITH TIME ZONE,
    cancel_at_period_end BOOLEAN DEFAULT false,
    canceled_at TIMESTAMP WITH TIME ZONE,
    voucher_id UUID REFERENCES vouchers(id),
    scheduled_downgrade_to_interval subscription_interval,
    scheduled_downgrade_items JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Subscribed Items Table (Linking Subscriptions to Modules)
CREATE TABLE IF NOT EXISTS subscribed_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    subscription_id UUID NOT NULL REFERENCES subscriptions(id) ON DELETE CASCADE,
    module_id UUID NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(subscription_id, module_id)
);

-- Module Pricing Table
CREATE TABLE IF NOT EXISTS module_pricing (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    item_name VARCHAR(100) NOT NULL,
    interval subscription_interval NOT NULL,
    amount DECIMAL(10, 2) NOT NULL,
    max_modules INT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(item_name, interval)
);

-- Global Audit Logs
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    actor_id UUID NOT NULL REFERENCES users(id),
    target_id UUID,
    action VARCHAR(255) NOT NULL,
    entity_type VARCHAR(255) NOT NULL,
    entity_id UUID,
    old_value JSONB,
    new_value JSONB,
    reason TEXT,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Data Access Requests
CREATE TABLE IF NOT EXISTS data_access_requests (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    requester_id UUID NOT NULL REFERENCES users(id),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    request_type VARCHAR(50) NOT NULL, -- "import", "export"
    details JSONB NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    approver_id UUID REFERENCES users(id),
    reviewed_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Base Indexes
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_custom_id ON users(custom_id);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
CREATE INDEX IF NOT EXISTS idx_users_school ON users(school_id);
CREATE INDEX IF NOT EXISTS idx_subscriptions_school ON subscriptions(school_id);
CREATE INDEX IF NOT EXISTS idx_subscribed_items_sub ON subscribed_items(subscription_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_actor_id ON audit_logs(actor_id);
CREATE INDEX IF NOT EXISTS idx_data_requests_school_id ON data_access_requests(school_id);
CREATE INDEX IF NOT EXISTS idx_modules_name ON modules(name);
