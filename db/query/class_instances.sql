-- name: CreateClassInstance :one
INSERT INTO class_instances (
    class_id,
    term_id,
    instructor_id,
    custom_name
) VALUES (
    $1, $2, $3, $4
) RETURNING *;

-- name: GetClassInstanceByID :one
SELECT * FROM class_instances WHERE id = $1 LIMIT 1;

-- name: GetClassInstanceByClassAndTerm :one
SELECT * FROM class_instances WHERE class_id = $1 AND term_id = $2 LIMIT 1;

-- name: ListClassInstances :many
SELECT * FROM class_instances ORDER BY created_at DESC;

-- name: ListClassInstancesByTerm :many
SELECT * FROM class_instances WHERE term_id = $1 ORDER BY created_at DESC;

-- name: GetClassInstanceWithDetails :one
SELECT
    ci.id,
    ci.class_id,
    ci.term_id,
    ci.instructor_id,
    ci.custom_name,
    ci.created_at,
    c.code as class_code,
    c.name as class_name,
    c.prefix,
    c.level,
    c.grade,
    t.name as term_name,
    ay.name as academic_year_name
FROM class_instances ci
JOIN classes c ON ci.class_id = c.id
JOIN terms t ON ci.term_id = t.id
JOIN academic_years ay ON t.academic_year_id = ay.id
WHERE ci.id = $1;

-- name: ListClassInstancesWithDetails :many
SELECT
    ci.id,
    ci.class_id,
    ci.term_id,
    ci.instructor_id,
    ci.custom_name,
    ci.created_at,
    c.code as class_code,
    c.name as class_name,
    c.prefix,
    c.level,
    c.grade,
    t.name as term_name,
    ay.name as academic_year_name,
    (SELECT COUNT(*) FROM students s WHERE s.class_instance_id = ci.id) as student_count,
    (SELECT COUNT(*) FROM subjects sb WHERE sb.class_instance_id = ci.id) as subject_count
FROM class_instances ci
JOIN classes c ON ci.class_id = c.id
JOIN terms t ON ci.term_id = t.id
JOIN academic_years ay ON t.academic_year_id = ay.id
ORDER BY ay.start_date DESC, t.start_date, c.grade, c.name;

-- name: ListClassInstancesBySchool :many
SELECT
    ci.id,
    ci.class_id,
    ci.term_id,
    ci.instructor_id,
    ci.custom_name,
    ci.created_at,
    c.code as class_code,
    c.name as class_name,
    c.prefix,
    c.level,
    c.grade,
    t.name as term_name,
    ay.name as academic_year_name,
    (SELECT COUNT(*) FROM students s WHERE s.class_instance_id = ci.id) as student_count,
    (SELECT COUNT(*) FROM subjects sb WHERE sb.class_instance_id = ci.id) as subject_count
FROM class_instances ci
JOIN classes c ON ci.class_id = c.id
JOIN terms t ON ci.term_id = t.id
JOIN academic_years ay ON t.academic_year_id = ay.id
WHERE c.school_id = $1
ORDER BY ay.start_date DESC, t.start_date, c.grade, c.name;

-- name: ListClassInstancesByInstructor :many
SELECT
    ci.id,
    ci.class_id,
    ci.term_id,
    ci.instructor_id,
    ci.custom_name,
    ci.created_at,
    c.code as class_code,
    c.name as class_name,
    c.prefix,
    c.level,
    c.grade,
    t.name as term_name,
    (SELECT COUNT(*) FROM students s WHERE s.class_instance_id = ci.id) as student_count
FROM class_instances ci
JOIN classes c ON ci.class_id = c.id
JOIN terms t ON ci.term_id = t.id
ORDER BY t.start_date DESC;

-- name: ListTeacherClassesWithStats :many
SELECT
    ci.id,
    ci.class_id,
    ci.term_id,
    ci.instructor_id,
    ci.custom_name,
    ci.created_at,
    c.code as class_code,
    c.name as class_name,
    c.prefix,
    c.level,
    c.grade,
    t.name as term_name,
    ay.name as academic_year,
    (SELECT COUNT(*) FROM students s WHERE s.class_instance_id = ci.id) as student_count,
    (SELECT DISTINCT COUNT(a.id) FROM assignments a 
     JOIN subjects s ON a.subject_id = s.id 
     WHERE s.class_instance_id = ci.id AND s.teacher_id = $1) as assignment_count,
    (SELECT DISTINCT COUNT(q.id) FROM quizzes q 
     JOIN subjects s ON q.subject_id = s.id 
     WHERE s.class_instance_id = ci.id AND s.teacher_id = $1) as quiz_count
FROM class_instances ci
JOIN classes c ON ci.class_id = c.id
JOIN terms t ON ci.term_id = t.id
JOIN academic_years ay ON t.academic_year_id = ay.id
LEFT JOIN subjects sub ON sub.class_instance_id = ci.id
WHERE ci.instructor_id = $1 OR sub.teacher_id = $1
GROUP BY ci.id, c.id, t.id, ay.id
ORDER BY t.start_date DESC;

-- name: UpdateClassInstance :one
UPDATE class_instances SET
    instructor_id = COALESCE(sqlc.narg(instructor_id), instructor_id),
    custom_name = COALESCE(sqlc.narg(custom_name), custom_name),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: AssignInstructorToClassInstance :one
UPDATE class_instances SET
    instructor_id = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteClassInstance :one
DELETE FROM class_instances WHERE id = $1 RETURNING *;

-- name: CountClassInstances :one
SELECT COUNT(*) FROM class_instances;
