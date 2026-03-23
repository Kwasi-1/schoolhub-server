-- name: CreateActivity :one
INSERT INTO activities (
    title,
    description,
    person_id
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: GetActivityByID :one
SELECT * FROM activities WHERE id = $1 LIMIT 1;

-- name: ListActivities :many
SELECT * FROM activities ORDER BY created_at DESC;

-- name: ListActivitiesByPerson :many
SELECT * FROM activities WHERE person_id = $1 ORDER BY created_at DESC;

-- name: GetActivityWithPerson :one
SELECT
    a.*,
    u.first_name,
    u.last_name,
    u.email,
    u.role
FROM activities a
JOIN users u ON a.person_id = u.id
WHERE a.id = $1;

-- name: ListActivitiesWithPerson :many
SELECT
    a.*,
    u.first_name,
    u.last_name,
    u.email,
    u.role
FROM activities a
JOIN users u ON a.person_id = u.id
ORDER BY a.created_at DESC
LIMIT $1;

-- name: ListRecentActivities :many
SELECT
    a.*,
    u.first_name,
    u.last_name,
    u.email,
    u.role
FROM activities a
JOIN users u ON a.person_id = u.id
ORDER BY a.created_at DESC
LIMIT $1;

-- name: DeleteActivity :one
DELETE FROM activities WHERE id = $1 RETURNING *;

-- name: CountActivities :one
SELECT COUNT(*) FROM activities;
