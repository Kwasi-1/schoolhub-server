-- name: CreateTeacher :one
INSERT INTO teachers (user_id) VALUES ($1) RETURNING *;

-- name: GetTeacherByID :one
SELECT * FROM teachers WHERE id = $1 LIMIT 1;

-- name: GetTeacherByUserID :one
SELECT * FROM teachers WHERE user_id = $1 LIMIT 1;

-- name: ListTeachers :many
SELECT * FROM teachers ORDER BY created_at DESC;

-- name: GetTeacherWithUser :one
SELECT
    t.id as teacher_id,
    t.user_id,
    t.created_at as teacher_created_at,
    u.first_name,
    u.last_name,
    u.email,
    u.gender,
    u.status,
    u.phone,
    u.custom_id
FROM teachers t
JOIN users u ON t.user_id = u.id
WHERE t.id = $1;

-- name: ListTeachersWithUsers :many
SELECT
    t.id as teacher_id,
    t.user_id,
    t.created_at as teacher_created_at,
    u.first_name,
    u.last_name,
    u.email,
    u.gender,
    u.status,
    u.phone,
    u.custom_id
FROM teachers t
JOIN users u ON t.user_id = u.id
ORDER BY u.first_name, u.last_name;

-- name: DeleteTeacher :one
DELETE FROM teachers WHERE id = $1 RETURNING *;

-- name: CountTeachers :one
SELECT COUNT(*) FROM teachers;
