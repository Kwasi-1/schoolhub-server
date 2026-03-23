-- name: CreateSubject :one
INSERT INTO subjects (
    name,
    description,
    teacher_id,
    class_instance_id
) VALUES (
    $1, $2, $3, $4
) RETURNING *;

-- name: GetSubjectByID :one
SELECT * FROM subjects WHERE id = $1 LIMIT 1;

-- name: ListSubjects :many
SELECT * FROM subjects ORDER BY name;

-- name: ListSubjectsWithDetails :many
SELECT
    s.id,
    s.name,
    s.description,
    c.name as class_name,
    c.prefix as class_prefix
FROM subjects s
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
ORDER BY s.name;

-- name: ListSubjectsByClassInstance :many
SELECT * FROM subjects WHERE class_instance_id = $1 ORDER BY name;

-- name: ListSubjectsByTeacher :many
SELECT * FROM subjects WHERE teacher_id = $1 ORDER BY name;

-- name: GetSubjectWithDetails :one
SELECT
    s.id,
    s.name,
    s.description,
    s.teacher_id,
    s.class_instance_id,
    s.created_at,
    t.user_id as teacher_user_id,
    u.first_name as teacher_first_name,
    u.last_name as teacher_last_name,
    u.email as teacher_email,
    c.name as class_name,
    c.grade,
    ci.custom_name as class_custom_name,
    tm.name as term_name,
    ay.name as academic_year_name
FROM subjects s
LEFT JOIN teachers t ON s.teacher_id = t.id
LEFT JOIN users u ON t.user_id = u.id
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
JOIN terms tm ON ci.term_id = tm.id
JOIN academic_years ay ON tm.academic_year_id = ay.id
WHERE s.id = $1;

-- name: ListSubjectsWithDetailsByClassInstance :many
SELECT
    s.id,
    s.name,
    s.description,
    s.teacher_id,
    s.class_instance_id,
    s.created_at,
    t.user_id as teacher_user_id,
    u.first_name as teacher_first_name,
    u.last_name as teacher_last_name
FROM subjects s
LEFT JOIN teachers t ON s.teacher_id = t.id
LEFT JOIN users u ON t.user_id = u.id
WHERE s.class_instance_id = $1
ORDER BY s.name;

-- name: ListSubjectsWithDetailsByTeacher :many
SELECT
    s.id,
    s.name,
    s.description,
    s.teacher_id,
    s.class_instance_id,
    s.created_at,
    c.name as class_name,
    c.grade,
    ci.custom_name as class_custom_name,
    tm.name as term_name,
    (SELECT COUNT(*) FROM assignments a WHERE a.subject_id = s.id) as assignment_count,
    (SELECT COUNT(*) FROM quizzes q WHERE q.subject_id = s.id) as quiz_count
FROM subjects s
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
JOIN terms tm ON ci.term_id = tm.id
WHERE s.teacher_id = $1
ORDER BY s.name;

-- name: UpdateSubject :one
UPDATE subjects SET
    name = COALESCE(sqlc.narg(name), name),
    description = COALESCE(sqlc.narg(description), description),
    teacher_id = COALESCE(sqlc.narg(teacher_id), teacher_id),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: AssignTeacherToSubject :one
UPDATE subjects SET
    teacher_id = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteSubject :one
DELETE FROM subjects WHERE id = $1 RETURNING *;

-- name: CountSubjects :one
SELECT COUNT(*) FROM subjects;

-- name: CountSubjectsByTeacher :one
SELECT COUNT(*) FROM subjects WHERE teacher_id = $1;

-- name: CountSubjectsByClassInstance :one
SELECT COUNT(*) FROM subjects WHERE class_instance_id = $1;
