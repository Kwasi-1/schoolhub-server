-- Remove due_date from fee_structures
ALTER TABLE fee_structures DROP COLUMN IF EXISTS due_date;

-- Remove status from student_fees
ALTER TABLE student_fees DROP COLUMN IF EXISTS status;
