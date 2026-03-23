-- Add currency column to schools table
ALTER TABLE schools ADD COLUMN IF NOT EXISTS currency VARCHAR(10) DEFAULT 'GHS';
