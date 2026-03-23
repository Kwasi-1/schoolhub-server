-- Create fee_adjustment_type enum
CREATE TYPE fee_adjustment_type AS ENUM ('discount', 'waiver', 'adjustment');

-- Create operation_status enum if not exists
CREATE TYPE operation_status AS ENUM ('pending', 'approved', 'rejected');

-- Fee Adjustment Requests Table
CREATE TABLE IF NOT EXISTS fee_adjustment_requests (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    fee_structure_id UUID NOT NULL REFERENCES fee_structures(id) ON DELETE CASCADE,
    requester_id UUID NOT NULL REFERENCES users(id), -- Accountant
    approver_id UUID REFERENCES users(id), -- Admin
    adjustment_type fee_adjustment_type NOT NULL,
    amount DECIMAL(10, 2) NOT NULL, -- The reduction amount or new absolute amount
    notes TEXT,
    status operation_status DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Index for performance
CREATE INDEX IF NOT EXISTS idx_fee_adjustments_school ON fee_adjustment_requests(school_id);
CREATE INDEX IF NOT EXISTS idx_fee_adjustments_student ON fee_adjustment_requests(student_id);
CREATE INDEX IF NOT EXISTS idx_fee_adjustments_status ON fee_adjustment_requests(status);
