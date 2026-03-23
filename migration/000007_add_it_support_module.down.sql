DROP TABLE IF EXISTS data_access_requests;
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS it_support_staff;

ALTER TABLE users DROP COLUMN IF EXISTS locked_until;
ALTER TABLE users DROP COLUMN IF EXISTS failed_login_attempts;
