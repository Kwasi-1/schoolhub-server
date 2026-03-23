-- Drop librarian related tables and types
DROP TABLE IF EXISTS library_audit_logs;
DROP TABLE IF EXISTS library_borrowings;
DROP TABLE IF EXISTS library_resources;
DROP TABLE IF EXISTS library_categories;

DROP TYPE IF EXISTS borrowing_status;
DROP TYPE IF EXISTS library_resource_status;
DROP TYPE IF EXISTS library_resource_type;

-- Note: user_role 'librarian' cannot be easily removed from enum without complex migration.
-- Most systems keep the enum value as it doesn't hurt.
