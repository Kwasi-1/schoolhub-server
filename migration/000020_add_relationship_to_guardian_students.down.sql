-- Remove relationship column from guardian_students
ALTER TABLE guardian_students DROP COLUMN IF EXISTS relationship;
