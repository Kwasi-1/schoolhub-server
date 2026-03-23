-- name: CreateQuizSubmission :one
INSERT INTO quiz_submissions (
    quiz_id,
    student_id,
    answers,
    score,
    status
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetQuizSubmissionByID :one
SELECT * FROM quiz_submissions WHERE id = $1 LIMIT 1;

-- name: GetQuizSubmissionByQuizAndStudent :one
SELECT * FROM quiz_submissions
WHERE quiz_id = $1 AND student_id = $2 LIMIT 1;

-- name: ListQuizSubmissions :many
SELECT * FROM quiz_submissions ORDER BY submitted_at DESC;

-- name: ListQuizSubmissionsByQuiz :many
SELECT * FROM quiz_submissions WHERE quiz_id = $1 ORDER BY submitted_at DESC;

-- name: ListQuizSubmissionsByStudent :many
SELECT * FROM quiz_submissions WHERE student_id = $1 ORDER BY submitted_at DESC;

-- name: GetQuizSubmissionWithStudentDetails :one
SELECT
    qs.*,
    u.first_name,
    u.last_name,
    u.email,
    u.custom_id
FROM quiz_submissions qs
JOIN students s ON qs.student_id = s.id
JOIN users u ON s.user_id = u.id
WHERE qs.id = $1;

-- name: ListSubmissionsWithStudentsByQuiz :many
SELECT
    qs.*,
    u.first_name,
    u.last_name,
    u.email,
    u.custom_id
FROM quiz_submissions qs
JOIN students s ON qs.student_id = s.id
JOIN users u ON s.user_id = u.id
WHERE qs.quiz_id = $1
ORDER BY u.first_name, u.last_name;

-- name: ListStudentsForQuizGrading :many
SELECT
    s.id as student_id,
    u.first_name,
    u.last_name,
    u.custom_id,
    qs.id as submission_id,
    qs.score,
    qs.status as submission_status,
    qs.submitted_at,
    qs.feedback,
    qs.graded_at,
    qs.answers
FROM students s
JOIN users u ON s.user_id = u.id
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN subjects sub ON ci.id = sub.class_instance_id
JOIN quizzes q ON sub.id = q.subject_id
LEFT JOIN quiz_submissions qs ON s.id = qs.student_id AND q.id = qs.quiz_id
WHERE q.id = $1
ORDER BY u.first_name, u.last_name;

-- name: UpdateQuizSubmission :one
UPDATE quiz_submissions SET
    answers = COALESCE(sqlc.narg(answers), answers),
    status = COALESCE(sqlc.narg(status), status),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: GradeQuizSubmission :one
UPDATE quiz_submissions SET
    score = $2,
    feedback = $3,
    status = 'graded',
    graded_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: AutoGradeQuizSubmission :one
UPDATE quiz_submissions SET
    score = $2,
    status = 'graded',
    graded_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteQuizSubmission :one
DELETE FROM quiz_submissions WHERE id = $1 RETURNING *;

-- name: CountQuizSubmissions :one
SELECT COUNT(*) FROM quiz_submissions;

-- name: CountQuizSubmissionsByQuiz :one
SELECT COUNT(*) FROM quiz_submissions WHERE quiz_id = $1;

-- name: CountGradedSubmissionsByQuiz :one
SELECT COUNT(*) FROM quiz_submissions WHERE quiz_id = $1 AND status = 'graded';
