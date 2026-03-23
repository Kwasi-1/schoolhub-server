-- name: CreateGuardian :one
INSERT INTO guardians (user_id) VALUES ($1) RETURNING *;

-- name: GetGuardianByID :one
SELECT * FROM guardians WHERE id = $1 LIMIT 1;

-- name: GetGuardianByUserID :one
SELECT * FROM guardians WHERE user_id = $1 LIMIT 1;

-- name: ListGuardians :many
SELECT * FROM guardians ORDER BY created_at DESC;

-- name: GetGuardianWithUser :one
SELECT
    g.id as guardian_id,
    g.user_id,
    g.created_at as guardian_created_at,
    u.first_name,
    u.last_name,
    u.email,
    u.gender,
    u.status,
    u.phone
FROM guardians g
JOIN users u ON g.user_id = u.id
WHERE g.id = $1;

-- name: ListGuardiansWithUsers :many
SELECT
    g.id as guardian_id,
    g.user_id,
    g.created_at as guardian_created_at,
    u.first_name,
    u.last_name,
    u.email,
    u.gender,
    u.status,
    u.phone
FROM guardians g
JOIN users u ON g.user_id = u.id
ORDER BY u.first_name, u.last_name;

-- name: DeleteGuardian :one
DELETE FROM guardians WHERE id = $1 RETURNING *;

-- Guardian-Student relationships
-- name: LinkGuardianStudent :exec
INSERT INTO guardian_students (guardian_id, student_id, relationship)
VALUES ($1, $2, $3)
ON CONFLICT (guardian_id, student_id) DO UPDATE SET relationship = EXCLUDED.relationship;

-- name: UnlinkGuardianStudent :exec
DELETE FROM guardian_students WHERE guardian_id = $1 AND student_id = $2;

-- name: ListStudentsByGuardian :many
SELECT
    s.id as student_id,
    s.user_id,
    s.class_instance_id,
    u.first_name,
    u.last_name,
    u.email,
    u.gender,
    u.custom_id,
    c.name as class_name,
    c.grade,
    gs.relationship
FROM guardian_students gs
JOIN students s ON gs.student_id = s.id
JOIN users u ON s.user_id = u.id
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
WHERE gs.guardian_id = $1
ORDER BY u.first_name, u.last_name;

-- name: ListGuardiansByStudent :many
SELECT
    g.id as guardian_id,
    g.user_id,
    u.first_name,
    u.last_name,
    u.email,
    u.phone
FROM guardian_students gs
JOIN guardians g ON gs.guardian_id = g.id
JOIN users u ON g.user_id = u.id
WHERE gs.student_id = $1
ORDER BY u.first_name, u.last_name;

-- name: CountGuardians :one
SELECT COUNT(*) FROM guardians;
