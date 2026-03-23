-- Note: PostgreSQL does not support dropping enum values easily.
-- This is a placeholder. To revert, one would typically need to drop and recreate the type,
-- but that depends on existing column usage which is risky in a down migration.
-- For safety, we often leave the enum expanded in dev/local.
SELECT 1;
