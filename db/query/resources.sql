-- name: CreateResource :one
INSERT INTO resources (
    title,
    description,
    url,
    type,
    size,
    thumbnail,
    subject_id,
    class_instance_id,
    teacher_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
) RETURNING *;

-- name: GetResourceByID :one
SELECT * FROM resources WHERE id = $1 LIMIT 1;

-- name: ListResources :many
SELECT * FROM resources ORDER BY created_at DESC;

-- name: ListResourcesBySubject :many
SELECT * FROM resources WHERE subject_id = $1 ORDER BY created_at DESC;

-- name: ListResourcesByClassInstance :many
SELECT * FROM resources WHERE class_instance_id = $1 ORDER BY created_at DESC;

-- name: ListResourcesByTeacher :many
SELECT * FROM resources WHERE teacher_id = $1 ORDER BY created_at DESC;

-- name: GetResourceWithDetails :one
SELECT
    r.*,
    s.name as subject_name,
        c.name as class_name,
    c.grade,
    u.first_name as teacher_first_name,
    u.last_name as teacher_last_name
FROM resources r
JOIN subjects s ON r.subject_id = s.id
JOIN class_instances ci ON r.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
LEFT JOIN teachers t ON r.teacher_id = t.id
LEFT JOIN users u ON t.user_id = u.id
WHERE r.id = $1;

-- name: ListResourcesWithDetailsByClassInstance :many
SELECT
    r.*,
    s.name as subject_name,
        u.first_name as teacher_first_name,
    u.last_name as teacher_last_name
FROM resources r
JOIN subjects s ON r.subject_id = s.id
LEFT JOIN teachers t ON r.teacher_id = t.id
LEFT JOIN users u ON t.user_id = u.id
WHERE r.class_instance_id = $1
ORDER BY r.created_at DESC;

-- name: ListResourcesWithDetailsBySubject :many
SELECT
    r.*,
    u.first_name as teacher_first_name,
    u.last_name as teacher_last_name
FROM resources r
LEFT JOIN teachers t ON r.teacher_id = t.id
LEFT JOIN users u ON t.user_id = u.id
WHERE r.subject_id = $1
ORDER BY r.created_at DESC;

-- name: UpdateResource :one
UPDATE resources SET
    title = COALESCE(sqlc.narg(title), title),
    description = COALESCE(sqlc.narg(description), description),
    url = COALESCE(sqlc.narg(url), url),
    type = COALESCE(sqlc.narg(type), type),
    size = COALESCE(sqlc.narg(size), size),
    thumbnail = COALESCE(sqlc.narg(thumbnail), thumbnail),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteResource :one
DELETE FROM resources WHERE id = $1 RETURNING *;

-- name: CountResources :one
SELECT COUNT(*) FROM resources;

-- name: CountResourcesBySubject :one
SELECT COUNT(*) FROM resources WHERE subject_id = $1;

-- name: CountResourcesByClassInstance :one
SELECT COUNT(*) FROM resources WHERE class_instance_id = $1;
