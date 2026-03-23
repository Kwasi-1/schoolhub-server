-- name: CreateStudent :one
INSERT INTO students (user_id, class_instance_id) VALUES ($1, $2) RETURNING *;

-- name: GetStudentByID :one
SELECT * FROM students WHERE id = $1 LIMIT 1;

-- name: GetStudentByUserID :one
SELECT * FROM students WHERE user_id = $1 LIMIT 1;

-- name: ListStudents :many
SELECT * FROM students ORDER BY created_at DESC;

-- name: ListStudentsByClassInstance :many
SELECT * FROM students WHERE class_instance_id = $1 ORDER BY created_at;

-- name: GetStudentWithUser :one
SELECT
    s.id as student_id,
    s.user_id,
    s.class_instance_id,
    s.created_at as student_created_at,
    u.first_name,
    u.last_name,
    u.email,
    u.gender,
    u.status,
    u.phone,
    u.custom_id
FROM students s
JOIN users u ON s.user_id = u.id
WHERE s.id = $1;

-- name: ListStudentsWithUsersByClassInstance :many
SELECT
    s.id as student_id,
    s.user_id,
    s.class_instance_id,
    s.created_at as student_created_at,
    u.first_name,
    u.last_name,
    u.email,
    u.gender,
    u.status,
    u.phone,
    u.custom_id
FROM students s
JOIN users u ON s.user_id = u.id
WHERE s.class_instance_id = $1
ORDER BY u.first_name, u.last_name;

-- name: GetStudentWithClassDetails :one
SELECT
    s.id as student_id,
    s.user_id,
    s.class_instance_id,
    u.first_name,
    u.last_name,
    u.email,
    u.gender,
    u.status,
    u.phone,
    u.custom_id,
    ci.custom_name as class_custom_name,
    c.code as class_code,
    c.name as class_name,
    c.grade,
    t.name as term_name,
    ay.name as academic_year_name
FROM students s
JOIN users u ON s.user_id = u.id
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
JOIN terms t ON ci.term_id = t.id
JOIN academic_years ay ON t.academic_year_id = ay.id
WHERE s.id = $1;

-- name: UpdateStudentClassInstance :one
UPDATE students SET
    class_instance_id = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteStudent :one
DELETE FROM students WHERE id = $1 RETURNING *;

-- name: CountStudents :one
SELECT COUNT(*) FROM students;

-- name: CountStudentsByClassInstance :one
SELECT COUNT(*) FROM students WHERE class_instance_id = $1;
