-- Add new types to fee_adjustment_type enum
ALTER TYPE fee_adjustment_type ADD VALUE IF NOT EXISTS 'scholarship';
ALTER TYPE fee_adjustment_type ADD VALUE IF NOT EXISTS 'correction';
ALTER TYPE fee_adjustment_type ADD VALUE IF NOT EXISTS 'other';
