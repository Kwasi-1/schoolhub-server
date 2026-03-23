-- Add relationship column to guardian_students
ALTER TABLE guardian_students ADD COLUMN IF NOT EXISTS relationship VARCHAR(50);
