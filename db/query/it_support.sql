-- name: CreateITSupportStaff :one
INSERT INTO it_support_staff (
    user_id
) VALUES (
    $1
) RETURNING *;

-- name: GetITSupportStaffByUserID :one
SELECT * FROM it_support_staff WHERE user_id = $1 LIMIT 1;

-- name: CreateAuditLog :one
INSERT INTO audit_logs (
    actor_id,
    target_id,
    action,
    entity_type,
    entity_id,
    old_value,
    new_value,
    reason,
    ip_address,
    user_agent
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) RETURNING *;

-- name: ListAuditLogsByActor :many
SELECT 
    l.*,
    u.first_name as actor_first_name,
    u.last_name as actor_last_name
FROM audit_logs l
JOIN users u ON l.actor_id = u.id
WHERE l.actor_id = $1
ORDER BY l.created_at DESC;

-- name: ListAuditLogsByTarget :many
SELECT * FROM audit_logs WHERE target_id = $1 ORDER BY created_at DESC;

-- name: ListAuditLogsBySchool :many
SELECT 
    l.*,
    u.first_name as actor_first_name,
    u.last_name as actor_last_name
FROM audit_logs l
JOIN users u ON l.actor_id = u.id
WHERE u.school_id = $1
ORDER BY l.created_at DESC;
