-- name: CreateExamType :one
INSERT INTO exam_types (
    name, description
) VALUES (
    $1, $2
) RETURNING *;

-- name: GetExamTypes :many
SELECT * FROM exam_types
WHERE is_active = true
ORDER BY name;

-- name: UpdateExamType :one
UPDATE exam_types
SET name = $2, description = $3, is_active = $4, updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteExamType :exec
UPDATE exam_types SET is_active = false WHERE id = $1;

-- name: CreatePastQuestionSubject :one
INSERT INTO past_question_subjects (
    name, exam_type_id
) VALUES (
    $1, $2
) RETURNING *;

-- name: GetPastQuestionSubjects :many
SELECT * FROM past_question_subjects
WHERE exam_type_id = $1 AND is_active = true
ORDER BY name;

-- name: UpdatePastQuestionSubject :one
UPDATE past_question_subjects
SET name = $2, is_active = $3
WHERE id = $1
RETURNING *;

-- name: DeletePastQuestionSubject :exec
UPDATE past_question_subjects SET is_active = false WHERE id = $1;

-- name: CreatePastQuestionTopic :one
INSERT INTO past_question_topics (
    name, subject_id
) VALUES (
    $1, $2
) RETURNING *;

-- name: GetPastQuestionTopics :many
SELECT * FROM past_question_topics
WHERE subject_id = $1
ORDER BY name;

-- name: UpdatePastQuestionTopic :one
UPDATE past_question_topics
SET name = $2
WHERE id = $1
RETURNING *;

-- name: DeletePastQuestionTopic :exec
DELETE FROM past_question_topics WHERE id = $1;

-- name: CreatePastQuestionYear :one
INSERT INTO past_question_years (
    year, exam_type_id
) VALUES (
    $1, $2
) RETURNING *;

-- name: GetPastQuestionYears :many
SELECT * FROM past_question_years
WHERE exam_type_id = $1 AND is_active = true
ORDER BY year DESC;

-- name: UpdatePastQuestionYear :one
UPDATE past_question_years
SET year = $2, is_active = $3
WHERE id = $1
RETURNING *;

-- name: GetPastQuestionYearByName :one
SELECT * FROM past_question_years
WHERE exam_type_id = $1 AND year = $2 LIMIT 1;

-- name: DeletePastQuestionYear :exec
UPDATE past_question_years SET is_active = false WHERE id = $1;

-- name: CreatePastQuestion :one
INSERT INTO past_questions (
    question_text,
    question_type,
    options,
    correct_options,
    points,
    image_url,
    explanation,
    topic_id,
    year_id,
    subject_id,
    exam_type_id,
    created_by,
    question_number,
    question_subpart
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
) RETURNING *;

-- name: GetPastQuestions :many
SELECT pq.* 
FROM past_questions pq
LEFT JOIN school_past_question_settings spqs ON pq.exam_type_id = spqs.exam_type_id AND spqs.school_id = sqlc.narg('school_id')
WHERE 
    pq.exam_type_id = $1 AND
    pq.subject_id = $2 AND
    (sqlc.narg('year_id')::uuid IS NULL OR pq.year_id = sqlc.narg('year_id')) AND
    (sqlc.narg('topic_id')::uuid IS NULL OR pq.topic_id = sqlc.narg('topic_id')) AND
    (sqlc.narg('year_ids')::uuid[] IS NULL OR pq.year_id = ANY(sqlc.narg('year_ids')::uuid[])) AND
    (sqlc.narg('topic_ids')::uuid[] IS NULL OR pq.topic_id = ANY(sqlc.narg('topic_ids')::uuid[])) AND
    (sqlc.narg('question_types')::text[] IS NULL OR pq.question_type::text = ANY(sqlc.narg('question_types')::text[])) AND
    (sqlc.narg('search')::text IS NULL OR pq.question_text ILIKE '%' || sqlc.narg('search') || '%') AND
    pq.is_active = true AND
    (sqlc.narg('school_id')::uuid IS NULL OR (spqs.is_active = true))
ORDER BY pq.created_at DESC;

-- name: GetPastQuestion :one
SELECT * FROM past_questions
WHERE id = $1 LIMIT 1;

-- name: UpdatePastQuestion :one
UPDATE past_questions
SET 
    question_text = COALESCE(sqlc.narg('question_text'), question_text),
    question_type = COALESCE(sqlc.narg('question_type'), question_type),
    options = COALESCE(sqlc.narg('options'), options),
    correct_options = COALESCE(sqlc.narg('correct_options'), correct_options),
    points = COALESCE(sqlc.narg('points'), points),
    image_url = COALESCE(sqlc.narg('image_url'), image_url),
    explanation = COALESCE(sqlc.narg('explanation'), explanation),
    topic_id = COALESCE(sqlc.narg('topic_id'), topic_id),
    year_id = COALESCE(sqlc.narg('year_id'), year_id),
    subject_id = COALESCE(sqlc.narg('subject_id'), subject_id),
    exam_type_id = COALESCE(sqlc.narg('exam_type_id'), exam_type_id),
    question_number = COALESCE(sqlc.narg('question_number'), question_number),
    question_subpart = COALESCE(sqlc.narg('question_subpart'), question_subpart),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeletePastQuestion :exec
DELETE FROM past_questions
WHERE id = $1;

-- name: CreatePracticeSession :one
INSERT INTO student_practice_sessions (
    student_id,
    exam_type_id,
    subject_id,
    total_questions,
    timer_limit,
    start_time
) VALUES (
    $1, $2, $3, $4, $5, CURRENT_TIMESTAMP
) RETURNING *;

-- name: UpdatePracticeSession :one
UPDATE student_practice_sessions
SET 
    end_time = $2,
    score = $3,
    status = $4
WHERE id = $1
RETURNING *;

-- name: GetPracticeSession :one
SELECT * FROM student_practice_sessions
WHERE id = $1 LIMIT 1;

-- name: CreatePracticeAnswer :one
INSERT INTO student_practice_answers (
    session_id,
    question_id,
    student_answer,
    is_correct,
    score_awarded
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetStudentPracticeHistory :many
SELECT ps.*, s.name as subject_name, et.name as exam_type_name
FROM student_practice_sessions ps
JOIN past_question_subjects s ON ps.subject_id = s.id
JOIN exam_types et ON ps.exam_type_id = et.id
WHERE ps.student_id = $1
ORDER BY ps.created_at DESC;

-- name: UpsertSchoolPastQuestionSetting :one
INSERT INTO school_past_question_settings (
    school_id, exam_type_id, is_active, is_default
) VALUES (
    $1, $2, $3, $4
)
ON CONFLICT (school_id, exam_type_id) 
DO UPDATE SET 
    is_active = EXCLUDED.is_active,
    is_default = EXCLUDED.is_default,
    updated_at = CURRENT_TIMESTAMP
RETURNING *;

-- name: ClearDefaultExamType :exec
UPDATE school_past_question_settings 
SET is_default = false 
WHERE school_id = $1 AND exam_type_id != $2;

-- name: GetDefaultExamType :one
SELECT et.* FROM exam_types et
JOIN school_past_question_settings spqs ON et.id = spqs.exam_type_id
WHERE spqs.school_id = $1 AND spqs.is_default = true LIMIT 1;

-- name: GetSchoolPastQuestionSettings :many
SELECT 
    et.id as exam_type_id, 
    et.name as exam_type_name,
    COALESCE(s.school_id, $1)::uuid as school_id,
    COALESCE(s.is_active, false)::boolean as is_active,
    COALESCE(s.is_default, false)::boolean as is_default
FROM exam_types et
LEFT JOIN school_past_question_settings s ON et.id = s.exam_type_id AND s.school_id = $1
WHERE et.is_active = true
ORDER BY et.name;

-- name: GetSchoolExamTypes :many
SELECT et.* 
FROM exam_types et
JOIN school_past_question_settings spqs ON et.id = spqs.exam_type_id
WHERE spqs.school_id = $1 AND spqs.is_active = true AND et.is_active = true
ORDER BY et.name;

-- name: GetRandomQuestions :many
SELECT pq.* 
FROM past_questions pq
LEFT JOIN school_past_question_settings spqs ON pq.exam_type_id = spqs.exam_type_id AND spqs.school_id = sqlc.narg('school_id')
WHERE 
    pq.exam_type_id = $1 AND
    pq.subject_id = $2 AND
    (sqlc.narg('year_id')::uuid IS NULL OR pq.year_id = sqlc.narg('year_id')) AND
    (sqlc.narg('topic_id')::uuid IS NULL OR pq.topic_id = sqlc.narg('topic_id')) AND
    (sqlc.narg('year_ids')::uuid[] IS NULL OR pq.year_id = ANY(sqlc.narg('year_ids')::uuid[])) AND
    (sqlc.narg('topic_ids')::uuid[] IS NULL OR pq.topic_id = ANY(sqlc.narg('topic_ids')::uuid[])) AND
    (sqlc.narg('question_types')::text[] IS NULL OR pq.question_type::text = ANY(sqlc.narg('question_types')::text[])) AND
    pq.is_active = true AND
    (sqlc.narg('school_id')::uuid IS NULL OR (spqs.is_active = true))
ORDER BY RANDOM()
LIMIT $3;

-- name: UpdateStudentPracticeAnswer :one
UPDATE student_practice_answers
SET 
    student_answer = $3,
    is_correct = $4,
    score_awarded = $5
WHERE session_id = $1 AND question_id = $2
RETURNING *;

-- name: GetSessionAnswers :many
SELECT * FROM student_practice_answers
WHERE session_id = $1;

-- name: InitializeSchoolPastQuestionSettings :exec
INSERT INTO school_past_question_settings (school_id, exam_type_id, is_active)
SELECT $1, id, true
FROM exam_types
WHERE is_active = true
ON CONFLICT (school_id, exam_type_id) DO UPDATE SET is_active = true, updated_at = CURRENT_TIMESTAMP;
