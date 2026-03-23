-- Drop currency column from schools table
ALTER TABLE schools DROP COLUMN IF NOT EXISTS currency;
