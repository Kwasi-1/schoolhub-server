-- name: CreateClass :one
INSERT INTO classes (
    code,
    name,
    prefix,
    level,
    grade,
    school_id
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetClassByID :one
SELECT * FROM classes WHERE id = $1 LIMIT 1;

-- name: GetClassByCode :one
SELECT * FROM classes WHERE code = $1 LIMIT 1;

-- name: ListClasses :many
SELECT * FROM classes ORDER BY grade, name;

-- name: ListClassesBySchool :many
SELECT * FROM classes WHERE school_id = $1 ORDER BY grade, name;

-- name: UpdateClass :one
UPDATE classes SET
    code = COALESCE(sqlc.narg(code), code),
    name = COALESCE(sqlc.narg(name), name),
    prefix = COALESCE(sqlc.narg(prefix), prefix),
    level = COALESCE(sqlc.narg(level), level),
    grade = COALESCE(sqlc.narg(grade), grade),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteClass :one
DELETE FROM classes WHERE id = $1 RETURNING *;
