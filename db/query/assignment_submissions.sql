-- name: CreateAssignmentSubmission :one
INSERT INTO assignment_submissions (
    assignment_id,
    student_id,
    submission_content,
    attachments,
    status
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetAssignmentSubmissionByID :one
SELECT * FROM assignment_submissions WHERE id = $1 LIMIT 1;

-- name: GetAssignmentSubmissionByAssignmentAndStudent :one
SELECT * FROM assignment_submissions
WHERE assignment_id = $1 AND student_id = $2 LIMIT 1;

-- name: ListAssignmentSubmissions :many
SELECT * FROM assignment_submissions ORDER BY submitted_at DESC;

-- name: ListAssignmentSubmissionsByAssignment :many
SELECT * FROM assignment_submissions WHERE assignment_id = $1 ORDER BY submitted_at DESC;

-- name: ListAssignmentSubmissionsByStudent :many
SELECT * FROM assignment_submissions WHERE student_id = $1 ORDER BY submitted_at DESC;

-- name: GetSubmissionWithStudentDetails :one
SELECT
    asub.*,
    u.first_name,
    u.last_name,
    u.email,
    u.custom_id
FROM assignment_submissions asub
JOIN students s ON asub.student_id = s.id
JOIN users u ON s.user_id = u.id
WHERE asub.id = $1;

-- name: ListSubmissionsWithStudentsByAssignment :many
SELECT
    asub.*,
    u.first_name,
    u.last_name,
    u.email,
    u.custom_id
FROM assignment_submissions asub
JOIN students s ON asub.student_id = s.id
JOIN users u ON s.user_id = u.id
WHERE asub.assignment_id = $1
ORDER BY u.first_name, u.last_name;

-- name: ListStudentsForAssignmentGrading :many
SELECT
    s.id as student_id,
    u.first_name,
    u.last_name,
    u.custom_id,
    asub.id as submission_id,
    asub.score,
    asub.status as submission_status,
    asub.submitted_at,
    asub.feedback,
    asub.graded_at,
    asub.submission_content,
    asub.attachments
FROM students s
JOIN users u ON s.user_id = u.id
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN subjects sub ON ci.id = sub.class_instance_id
JOIN assignments a ON sub.id = a.subject_id
LEFT JOIN assignment_submissions asub ON s.id = asub.student_id AND a.id = asub.assignment_id
WHERE a.id = $1
ORDER BY u.first_name, u.last_name;

-- name: UpdateAssignmentSubmission :one
UPDATE assignment_submissions SET
    submission_content = COALESCE(sqlc.narg(submission_content), submission_content),
    attachments = COALESCE(sqlc.narg(attachments), attachments),
    status = COALESCE(sqlc.narg(status), status),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: GradeAssignmentSubmission :one
UPDATE assignment_submissions SET
    score = $2,
    feedback = $3,
    status = 'graded',
    graded_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteAssignmentSubmission :one
DELETE FROM assignment_submissions WHERE id = $1 RETURNING *;

-- name: CountAssignmentSubmissions :one
SELECT COUNT(*) FROM assignment_submissions;

-- name: CountAssignmentSubmissionsByAssignment :one
SELECT COUNT(*) FROM assignment_submissions WHERE assignment_id = $1;

-- name: CountGradedSubmissionsByAssignment :one
SELECT COUNT(*) FROM assignment_submissions WHERE assignment_id = $1 AND status = 'graded';
