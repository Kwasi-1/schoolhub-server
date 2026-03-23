-- name: CreateQuiz :one
INSERT INTO quizzes (
    title,
    duration,
    type,
    start_time,
    end_time,
    allow_retake,
    auto_grade,
    reveal_answers_after_quiz,
    shuffle_questions,
    number_of_questions,
    status,
    resubmission_limit,
    questions,
    subject_id,
    linear,
    max_score
) VALUES (
    $1, $2, $3::text[]::question_type[], $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16
) RETURNING *;

-- name: GetQuizByID :one
SELECT * FROM quizzes WHERE id = $1 LIMIT 1;

-- name: ListQuizzes :many
SELECT * FROM quizzes ORDER BY start_time DESC;

-- name: ListQuizzesBySubject :many
SELECT * FROM quizzes WHERE subject_id = $1 ORDER BY start_time DESC;

-- name: GetQuizWithDetails :one
SELECT
    q.*,
    s.name as subject_name,
        s.teacher_id,
    c.name as class_name,
    c.code as class_code,
    ci.id as class_instance_id,
    c.grade,
    ci.custom_name as class_custom_name
FROM quizzes q
JOIN subjects s ON q.subject_id = s.id
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
WHERE q.id = $1;

-- name: ListQuizzesByTeacher :many
SELECT
    q.*,
    s.name as subject_name,
        c.name as class_name,
    c.code as class_code,
    ci.id as class_instance_id,
    c.grade,
    (SELECT COUNT(*) FROM quiz_submissions qs WHERE qs.quiz_id = q.id) as submission_count
FROM quizzes q
JOIN subjects s ON q.subject_id = s.id
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
WHERE s.teacher_id = $1
ORDER BY q.start_time DESC;

-- name: ListQuizzesByClassAndSubject :many
SELECT
    q.*,
    s.name as subject_name,
    (SELECT COUNT(*) FROM quiz_submissions qs WHERE qs.quiz_id = q.id) as submission_count
FROM quizzes q
JOIN subjects s ON q.subject_id = s.id
WHERE s.class_instance_id = $1 AND s.id = $2
ORDER BY q.start_time DESC;

-- name: ListVisibleQuizzesForStudent :many
SELECT
    q.*,
    s.name as subject_name,
        qs.id as submission_id,
    qs.score as submission_score,
    qs.status as submission_status,
    qs.submitted_at
FROM quizzes q
JOIN subjects s ON q.subject_id = s.id
LEFT JOIN quiz_submissions qs ON q.id = qs.quiz_id AND qs.student_id = $2
WHERE s.class_instance_id = $1 AND q.status = 'published'
ORDER BY q.start_time DESC;

-- name: ListQuizzesBySubjectForStudent :many
SELECT
    q.*,
    qs.id as submission_id,
    qs.score as submission_score,
    qs.status as submission_status,
    qs.submitted_at
FROM quizzes q
LEFT JOIN quiz_submissions qs ON q.id = qs.quiz_id AND qs.student_id = $2
WHERE q.subject_id = $1 AND q.status = 'published'
ORDER BY q.start_time DESC;

-- name: UpdateQuiz :one
UPDATE quizzes SET
    title = COALESCE(sqlc.narg(title), title),
    duration = COALESCE(sqlc.narg(duration), duration),
    type = COALESCE(sqlc.narg(type)::text[]::question_type[], type),
    start_time = COALESCE(sqlc.narg(start_time), start_time),
    end_time = COALESCE(sqlc.narg(end_time), end_time),
    allow_retake = COALESCE(sqlc.narg(allow_retake), allow_retake),
    auto_grade = COALESCE(sqlc.narg(auto_grade), auto_grade),
    reveal_answers_after_quiz = COALESCE(sqlc.narg(reveal_answers_after_quiz), reveal_answers_after_quiz),
    shuffle_questions = COALESCE(sqlc.narg(shuffle_questions), shuffle_questions),
    number_of_questions = COALESCE(sqlc.narg(number_of_questions), number_of_questions),
    status = COALESCE(sqlc.narg(status), status),
    resubmission_limit = COALESCE(sqlc.narg(resubmission_limit), resubmission_limit),
    questions = COALESCE(sqlc.narg(questions), questions),
    linear = COALESCE(sqlc.narg(linear), linear),
    max_score = COALESCE(sqlc.narg(max_score), max_score),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteQuiz :one
DELETE FROM quizzes WHERE id = $1 RETURNING *;

-- name: CountQuizzes :one
SELECT COUNT(*) FROM quizzes;

-- name: CountQuizzesByTeacher :one
SELECT COUNT(*) FROM quizzes q
JOIN subjects s ON q.subject_id = s.id
WHERE s.teacher_id = $1;

-- name: CountQuizzesBySubject :one
SELECT COUNT(*) FROM quizzes WHERE subject_id = $1;
