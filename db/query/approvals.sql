-- name: CreateDataAccessRequest :one
INSERT INTO data_access_requests (
    requester_id,
    school_id,
    request_type,
    details,
    status
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetDataAccessRequest :one
SELECT * FROM data_access_requests WHERE id = $1 LIMIT 1;

-- name: ListDataAccessRequestsBySchool :many
SELECT 
    dr.*,
    u.first_name as requester_first_name,
    u.last_name as requester_last_name,
    au.first_name as approver_first_name,
    au.last_name as approver_last_name
FROM data_access_requests dr
JOIN users u ON dr.requester_id = u.id
LEFT JOIN users au ON dr.approver_id = au.id
WHERE dr.school_id = $1
ORDER BY dr.created_at DESC;

-- name: UpdateDataAccessRequestStatus :one
UPDATE data_access_requests SET
    status = $2,
    approver_id = COALESCE(sqlc.narg(approver_id), approver_id),
    reviewed_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;
