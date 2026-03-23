-- Drop tables (reverse order)
DROP TABLE IF EXISTS payments;
DROP TABLE IF EXISTS student_fees;
DROP TABLE IF EXISTS fee_structures;
DROP TABLE IF EXISTS accountants;

-- Drop Enums
DROP TYPE IF EXISTS fee_structure_type;
DROP TYPE IF EXISTS payment_status_type;
DROP TYPE IF EXISTS payment_method_type;

-- Note: Cannot drop value 'accountant' from user_role enum in Postgres easily.
