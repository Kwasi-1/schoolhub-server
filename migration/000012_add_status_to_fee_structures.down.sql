-- Remove status column from fee_structures
ALTER TABLE fee_structures DROP COLUMN IF EXISTS status;
