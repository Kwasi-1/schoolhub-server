-- Remove indexes
DROP INDEX IF EXISTS idx_school_features_school;
DROP INDEX IF EXISTS idx_school_modules_school;
DROP INDEX IF EXISTS idx_classes_school;
DROP INDEX IF EXISTS idx_terms_school;
DROP INDEX IF EXISTS idx_academic_years_school;
DROP INDEX IF EXISTS idx_users_school;

-- Remove columns
ALTER TABLE classes DROP COLUMN IF EXISTS school_id;
ALTER TABLE terms DROP COLUMN IF EXISTS school_id;
ALTER TABLE academic_years DROP COLUMN IF EXISTS school_id;
ALTER TABLE users DROP COLUMN IF EXISTS school_id;

-- Drop tables
DROP TABLE IF EXISTS school_features;
DROP TABLE IF EXISTS school_modules;
DROP TABLE IF EXISTS schools;

-- Note: Cannot easily remove enum values in Postgres
