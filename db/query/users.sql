-- name: CreateUser :one
INSERT INTO users (
    first_name,
    last_name,
    email,
    gender,
    role,
    password,
    status,
    phone,
    custom_id,
    school_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1 LIMIT 1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1 LIMIT 1;

-- name: GetUserByCustomID :one
SELECT * FROM users WHERE custom_id = $1 LIMIT 1;

-- name: ListUsers :many
SELECT * FROM users ORDER BY created_at DESC;

-- name: ListUsersBySchool :many
SELECT * FROM users WHERE school_id = $1 ORDER BY created_at DESC;

-- name: ListUsersByRole :many
SELECT * FROM users WHERE role = $1 ORDER BY created_at DESC;

-- name: UpdateUser :one
UPDATE users SET
    first_name = COALESCE(sqlc.narg(first_name), first_name),
    last_name = COALESCE(sqlc.narg(last_name), last_name),
    email = COALESCE(sqlc.narg(email), email),
    gender = COALESCE(sqlc.narg(gender), gender),
    status = COALESCE(sqlc.narg(status), status),
    phone = COALESCE(sqlc.narg(phone), phone),
    custom_id = COALESCE(sqlc.narg(custom_id), custom_id),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND role != 'super_admin'
RETURNING *;

-- name: UpdateUserPassword :one
UPDATE users SET
    password = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND role != 'super_admin'
RETURNING *;

-- name: DeleteUser :one
DELETE FROM users WHERE id = $1 RETURNING *;

-- name: CountUsers :one
SELECT COUNT(*) FROM users;

-- name: CountUsersByRole :one
SELECT COUNT(*) FROM users WHERE role = $1;

-- name: GetRecentUsers :many
SELECT * FROM users ORDER BY created_at DESC LIMIT $1;

-- name: ListSchoolAdmins :many
SELECT id, first_name, last_name, email, role, school_id 
FROM users 
WHERE school_id = $1 AND role = 'admin'
ORDER BY created_at DESC;

-- name: ListUsersByRoleAndSchool :many
SELECT * FROM users WHERE role = $1 AND school_id = $2 ORDER BY created_at DESC;

-- name: UpdateUserLoginAttempts :one
UPDATE users SET
    failed_login_attempts = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: LockUser :one
UPDATE users SET
    status = 'blocked',
    locked_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND role != 'super_admin'
RETURNING *;

-- name: UnlockUser :one
UPDATE users SET
    status = 'active',
    failed_attempts = 0,
    locked_at = NULL,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: SearchSchoolUsers :many
SELECT id, first_name, last_name, email, role, status
FROM users
WHERE school_id = $1
AND (
    sqlc.arg('query')::text = '' OR
    first_name ILIKE '%' || sqlc.arg('query') || '%' OR
    last_name ILIKE '%' || sqlc.arg('query') || '%' OR
    email ILIKE '%' || sqlc.arg('query') || '%'
)
AND (
    (sqlc.arg('role')::text = '' AND role IN ('student', 'teacher')) OR 
    (sqlc.arg('role')::text != '' AND role::text = sqlc.arg('role'))
)
ORDER BY first_name ASC
LIMIT 20;
