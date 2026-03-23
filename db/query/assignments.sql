-- name: CreateAssignment :one
INSERT INTO assignments (
    title,
    max_score,
    due_date,
    status,
    description,
    allow_late_submission,
    visible_to_students,
    resubmission_limit,
    attachments,
    subject_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) RETURNING *;

-- name: GetAssignmentByID :one
SELECT * FROM assignments WHERE id = $1 LIMIT 1;

-- name: ListAssignments :many
SELECT * FROM assignments ORDER BY due_date DESC;

-- name: ListAssignmentsBySubject :many
SELECT * FROM assignments WHERE subject_id = $1 ORDER BY due_date DESC;

-- name: GetAssignmentWithDetails :one
SELECT
    a.*,
    s.name as subject_name,
        s.teacher_id,
    c.name as class_name,
    c.code as class_code,
    ci.id as class_instance_id,
    c.grade,
    ci.custom_name as class_custom_name
FROM assignments a
JOIN subjects s ON a.subject_id = s.id
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
WHERE a.id = $1;

-- name: ListAssignmentsByTeacher :many
SELECT
    a.*,
    s.name as subject_name,
        c.name as class_name,
    c.code as class_code,
    ci.id as class_instance_id,
    c.grade,
    (SELECT COUNT(*) FROM assignment_submissions asub WHERE asub.assignment_id = a.id) as submission_count
FROM assignments a
JOIN subjects s ON a.subject_id = s.id
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
WHERE s.teacher_id = $1
ORDER BY a.due_date DESC;

-- name: ListAssignmentsByClassAndSubject :many
SELECT
    a.*,
    s.name as subject_name,
    (SELECT COUNT(*) FROM assignment_submissions asub WHERE asub.assignment_id = a.id) as submission_count
FROM assignments a
JOIN subjects s ON a.subject_id = s.id
WHERE s.class_instance_id = $1 AND s.id = $2
ORDER BY a.due_date DESC;

-- name: ListVisibleAssignmentsForStudent :many
SELECT
    a.*,
    s.name as subject_name,
        asub.id as submission_id,
    asub.score as submission_score,
    asub.status as submission_status,
    asub.submitted_at
FROM assignments a
JOIN subjects s ON a.subject_id = s.id
LEFT JOIN assignment_submissions asub ON a.id = asub.assignment_id AND asub.student_id = $2
WHERE s.class_instance_id = $1 AND a.visible_to_students = true
ORDER BY a.due_date DESC;

-- name: ListAssignmentsBySubjectForStudent :many
SELECT
    a.*,
    asub.id as submission_id,
    asub.score as submission_score,
    asub.status as submission_status,
    asub.submitted_at
FROM assignments a
LEFT JOIN assignment_submissions asub ON a.id = asub.assignment_id AND asub.student_id = $2
WHERE a.subject_id = $1 AND a.visible_to_students = true
ORDER BY a.due_date DESC;

-- name: UpdateAssignment :one
UPDATE assignments SET
    title = COALESCE(sqlc.narg(title), title),
    max_score = COALESCE(sqlc.narg(max_score), max_score),
    due_date = COALESCE(sqlc.narg(due_date), due_date),
    status = COALESCE(sqlc.narg(status), status),
    description = COALESCE(sqlc.narg(description), description),
    allow_late_submission = COALESCE(sqlc.narg(allow_late_submission), allow_late_submission),
    visible_to_students = COALESCE(sqlc.narg(visible_to_students), visible_to_students),
    resubmission_limit = COALESCE(sqlc.narg(resubmission_limit), resubmission_limit),
    attachments = COALESCE(sqlc.narg(attachments), attachments),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteAssignment :one
DELETE FROM assignments WHERE id = $1 RETURNING *;

-- name: CountAssignments :one
SELECT COUNT(*) FROM assignments;

-- name: CountAssignmentsByTeacher :one
SELECT COUNT(*) FROM assignments a
JOIN subjects s ON a.subject_id = s.id
WHERE s.teacher_id = $1;

-- name: CountAssignmentsBySubject :one
SELECT COUNT(*) FROM assignments WHERE subject_id = $1;
