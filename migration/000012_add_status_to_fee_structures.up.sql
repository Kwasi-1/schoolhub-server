-- Add status column to fee_structures table
-- Default to 'pending' if operation_status enum exists; otherwise 'active' for legacy data.
-- Since 000011 already created operation_status, we use it.

ALTER TABLE fee_structures ADD COLUMN IF NOT EXISTS status operation_status DEFAULT 'pending';

-- Update all existing fee structures to 'approved' to avoid breaking existing setups
UPDATE fee_structures SET status = 'approved' WHERE status IS NULL OR status = 'pending';

-- Re-set default to 'pending' for new entries
ALTER TABLE fee_structures ALTER COLUMN status SET DEFAULT 'pending';
