-- Re-add due_date to fee_structures
ALTER TABLE fee_structures ADD COLUMN due_date DATE;

-- Re-add status to student_fees
ALTER TABLE student_fees ADD COLUMN status payment_status_type DEFAULT 'pending';
