-- name: CreateGradingStructure :one
INSERT INTO grading_structures (
    class_instance_id,
    subject_id
) VALUES (
    $1, $2
) RETURNING *;

-- name: GetGradingStructureBySubject :one
SELECT * FROM grading_structures 
WHERE class_instance_id = $1 AND subject_id = $2;

-- name: LockGradingStructure :one
UPDATE grading_structures 
SET is_locked = true, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 RETURNING *;

-- name: UnlockGradingStructure :one
UPDATE grading_structures 
SET is_locked = false, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 RETURNING *;

-- name: CreateGradingComponent :one
INSERT INTO grading_components (
    grading_structure_id,
    component_name,
    type,
    weighting,
    max_score,
    is_manual
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: ListGradingComponents :many
SELECT * FROM grading_components 
WHERE grading_structure_id = $1
ORDER BY created_at ASC;

-- name: UpdateGradingComponent :one
UPDATE grading_components SET
    component_name = COALESCE(sqlc.narg(component_name), component_name),
    weighting = COALESCE(sqlc.narg(weighting), weighting),
    max_score = COALESCE(sqlc.narg(max_score), max_score),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 RETURNING *;

-- name: UpsertManualGrade :one
INSERT INTO manual_grades (
    grading_component_id,
    student_id,
    score,
    teacher_id
) VALUES (
    $1, $2, $3, $4
) ON CONFLICT (grading_component_id, student_id) DO UPDATE SET
    score = EXCLUDED.score,
    teacher_id = EXCLUDED.teacher_id,
    updated_at = CURRENT_TIMESTAMP
RETURNING *;

-- name: GetManualGradesByComponent :many
SELECT mg.*, u.first_name, u.last_name, u.custom_id as student_custom_id
FROM manual_grades mg
JOIN students s ON mg.student_id = s.id
JOIN users u ON s.user_id = u.id
WHERE mg.grading_component_id = $1;

-- name: CreateSubjectGrade :one
INSERT INTO subject_grades (
    student_id,
    subject_id,
    term_id,
    total_score,
    grade,
    remarks
) VALUES (
    $1, $2, $3, $4, $5, $6
) ON CONFLICT (student_id, subject_id, term_id) DO UPDATE SET
    total_score = EXCLUDED.total_score,
    grade = EXCLUDED.grade,
    remarks = EXCLUDED.remarks,
    updated_at = CURRENT_TIMESTAMP
RETURNING *;

-- name: ListSubjectGradesByStudent :many
SELECT sg.*, sub.name as subject_name
FROM subject_grades sg
JOIN subjects sub ON sg.subject_id = sub.id
WHERE sg.student_id = $1 AND sg.term_id = $2;

-- name: GetEnhancedSubjectGrades :many
WITH stats AS (
    SELECT 
        sg.subject_id,
        AVG(sg.total_score) as avg_score
    FROM subject_grades sg
    JOIN students s ON sg.student_id = s.id
    WHERE sg.term_id = $2 AND s.class_instance_id = $3
    GROUP BY sg.subject_id
),
ranked AS (
    SELECT 
        sg.id,
        RANK() OVER (PARTITION BY sg.subject_id ORDER BY sg.total_score DESC) as position
    FROM subject_grades sg
    JOIN students s ON sg.student_id = s.id
    WHERE sg.term_id = $2 AND s.class_instance_id = $3
)
SELECT 
    sg.*,
    sub.name as subject_name,
    COALESCE(u.first_name || ' ' || u.last_name, '')::text as teacher_name,
    s.avg_score::numeric as class_average,
    r.position::bigint as subject_position
FROM subject_grades sg
JOIN subjects sub ON sg.subject_id = sub.id
LEFT JOIN teachers t ON sub.teacher_id = t.id
LEFT JOIN users u ON t.user_id = u.id
JOIN stats s ON sg.subject_id = s.subject_id
JOIN ranked r ON sg.id = r.id
JOIN students stu ON sg.student_id = stu.id
WHERE sg.student_id = $1 AND sg.term_id = $2 AND stu.class_instance_id = $3;

-- name: CreateReportCard :one
INSERT INTO report_cards (
    student_id,
    term_id,
    overall_average,
    overall_grade,
    status,
    rank,
    total_students,
    days_present,
    total_days,
    admin_remarks,
    head_remarks
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
) ON CONFLICT (student_id, term_id) DO UPDATE SET
    overall_average = EXCLUDED.overall_average,
    overall_grade = EXCLUDED.overall_grade,
    rank = EXCLUDED.rank,
    total_students = EXCLUDED.total_students,
    days_present = EXCLUDED.days_present,
    total_days = EXCLUDED.total_days,
    admin_remarks = EXCLUDED.admin_remarks,
    head_remarks = EXCLUDED.head_remarks,
    updated_at = CURRENT_TIMESTAMP
RETURNING *;

-- name: UpdateReportCardRemarks :one
UPDATE report_cards SET
    admin_remarks = COALESCE(sqlc.narg(admin_remarks), admin_remarks),
    head_remarks = COALESCE(sqlc.narg(head_remarks), head_remarks),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 RETURNING *;

-- name: UpdateSubjectGradeRemarks :one
UPDATE subject_grades SET
    remarks = $1,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $2 RETURNING *;

-- name: PublishReportCards :exec
UPDATE report_cards 
SET status = 'published', published_at = CURRENT_TIMESTAMP
WHERE term_id = $1
AND (sqlc.narg(class_instance_id)::uuid IS NULL OR student_id IN (
    SELECT id FROM students WHERE class_instance_id = sqlc.narg(class_instance_id)::uuid
));

-- name: GetReportCard :one
SELECT rc.*, u.first_name, u.last_name, s.class_instance_id, ci.class_id, c.name as class_name, t.name as term_name
FROM report_cards rc
JOIN students s ON rc.student_id = s.id
JOIN users u ON s.user_id = u.id
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
JOIN terms t ON rc.term_id = t.id
WHERE rc.student_id = $1 AND rc.term_id = $2;

-- name: ListReportCards :many
SELECT rc.*, u.first_name, u.last_name, ci.class_id, c.name as class_name
FROM report_cards rc
JOIN students s ON rc.student_id = s.id
JOIN users u ON s.user_id = u.id
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
WHERE rc.term_id = $1 
AND (sqlc.arg(class_id)::uuid = '00000000-0000-0000-0000-000000000000'::uuid OR ci.id = sqlc.arg(class_id)::uuid)
ORDER BY u.last_name, u.first_name;

-- name: GetStudentAssignmentAverage :one
SELECT 
    CASE 
        WHEN SUM(a.max_score) > 0 THEN (SUM(asub.score) / SUM(a.max_score) * 100)
        ELSE 0 
    END::float as average_score
FROM assignment_submissions asub
JOIN assignments a ON asub.assignment_id = a.id
WHERE asub.student_id = $1 AND a.subject_id = $2 AND asub.status = 'graded';

-- name: GetStudentQuizAverage :one
SELECT 
    CASE 
        WHEN SUM(q.max_score) > 0 THEN (SUM(qs.score) / SUM(q.max_score) * 100)
        ELSE 0 
    END::float as average_score
FROM quiz_submissions qs
JOIN quizzes q ON qs.quiz_id = q.id
WHERE qs.student_id = $1 AND q.subject_id = $2 AND qs.status = 'graded';

-- name: GetGradingStructureByID :one
SELECT * FROM grading_structures WHERE id = $1 LIMIT 1;

-- name: GetGradingComponentByID :one
SELECT * FROM grading_components WHERE id = $1 LIMIT 1;

-- name: GetManualGrade :one
SELECT * FROM manual_grades WHERE grading_component_id = $1 AND student_id = $2;
