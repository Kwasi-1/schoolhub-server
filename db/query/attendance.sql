-- name: CreateAttendanceSession :one
INSERT INTO attendance_sessions (
    school_id,
    class_instance_id,
    subject_id,
    date,
    instructor_id
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetAttendanceSession :one
SELECT * FROM attendance_sessions WHERE id = $1 LIMIT 1;

-- name: GetAttendanceSessionByParams :one
SELECT * FROM attendance_sessions 
WHERE class_instance_id = $1 AND subject_id IS NOT DISTINCT FROM $2 AND date = $3 
LIMIT 1;

-- name: ListAttendanceSessionsByClass :many
SELECT * FROM attendance_sessions 
WHERE class_instance_id = $1 
ORDER BY date DESC;

-- name: ListAttendanceSessionsBySchool :many
SELECT * FROM attendance_sessions 
WHERE school_id = $1 
ORDER BY date DESC;

-- name: FinalizeAttendanceSession :one
UPDATE attendance_sessions 
SET is_finalized = true, updated_at = CURRENT_TIMESTAMP 
WHERE id = $1 
RETURNING *;

-- name: UpsertAttendanceRecord :one
INSERT INTO attendance_records (
    session_id,
    student_id,
    status,
    remarks
) VALUES (
    $1, $2, $3, $4
) ON CONFLICT (session_id, student_id) DO UPDATE SET
    status = EXCLUDED.status,
    remarks = EXCLUDED.remarks,
    updated_at = CURRENT_TIMESTAMP
RETURNING *;

-- name: GetAttendanceRecordsBySession :many
SELECT 
    ar.*,
    u.first_name as student_first_name,
    u.last_name as student_last_name,
    u.email as student_email
FROM attendance_records ar
JOIN students s ON ar.student_id = s.id
JOIN users u ON s.user_id = u.id
WHERE ar.session_id = $1
ORDER BY u.last_name, u.first_name;

-- name: GetStudentAttendanceHistory :many
SELECT 
    ar.*,
    asess.date,
    asess.subject_id,
    sub.name as subject_name
FROM attendance_records ar
JOIN attendance_sessions asess ON ar.session_id = asess.id
LEFT JOIN subjects sub ON asess.subject_id = sub.id
WHERE ar.student_id = $1
ORDER BY asess.date DESC;

-- name: CreateAttendanceAuditLog :one
INSERT INTO attendance_audit_logs (
    attendance_record_id,
    changed_by,
    old_status,
    new_status
) VALUES (
    $1, $2, $3, $4
) RETURNING *;

-- name: GetAttendanceStatsByClass :many
SELECT 
    status,
    COUNT(*) as count
FROM attendance_records ar
JOIN attendance_sessions asess ON ar.session_id = asess.id
WHERE asess.school_id = sqlc.arg(school_id)::uuid 
  AND (sqlc.arg(class_instance_id)::uuid = '00000000-0000-0000-0000-000000000000'::uuid OR asess.class_instance_id = sqlc.arg(class_instance_id)::uuid)
  AND asess.date BETWEEN sqlc.arg(start_date) AND sqlc.arg(end_date)
GROUP BY status;

-- name: GetAttendanceStatsByStudent :many
SELECT 
    status,
    COUNT(*) as count
FROM attendance_records ar
JOIN attendance_sessions asess ON ar.session_id = asess.id
WHERE ar.student_id = sqlc.arg(student_id)::uuid
GROUP BY status;

-- name: GetStudentAttendanceStatsByClass :many
SELECT 
    s.id as student_id,
    u.first_name,
    u.last_name,
    ci.custom_name as class_custom_name,
    c.name as class_name,
    c.code as class_code,
    COUNT(CASE WHEN filtered_ar.status = 'present' THEN 1 END) as present_count,
    COUNT(CASE WHEN filtered_ar.status = 'absent' THEN 1 END) as absent_count,
    COUNT(CASE WHEN filtered_ar.status = 'late' THEN 1 END) as late_count,
    COUNT(CASE WHEN filtered_ar.status = 'excused' THEN 1 END) as excused_count,
    (SELECT COUNT(*) FROM attendance_sessions as2 
     WHERE as2.class_instance_id = s.class_instance_id 
     AND as2.date BETWEEN sqlc.arg(start_date) AND sqlc.arg(end_date)) as student_total_sessions
FROM students s
JOIN users u ON s.user_id = u.id
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
LEFT JOIN (
    SELECT ar.id, ar.session_id, ar.student_id, ar.status, ar.remarks, ar.created_at, ar.updated_at 
    FROM attendance_records ar
    JOIN attendance_sessions asess ON ar.session_id = asess.id
    WHERE asess.date BETWEEN sqlc.arg(start_date) AND sqlc.arg(end_date)
) filtered_ar ON s.id = filtered_ar.student_id
WHERE c.school_id = sqlc.arg(school_id)::uuid 
  AND (sqlc.arg(class_instance_id)::uuid = '00000000-0000-0000-0000-000000000000'::uuid OR s.class_instance_id = sqlc.arg(class_instance_id)::uuid)
GROUP BY s.id, u.first_name, u.last_name, s.class_instance_id, ci.custom_name, c.name, c.code
ORDER BY u.last_name, u.first_name;

-- name: CountAttendanceSessionsByClass :one
SELECT COUNT(*) FROM attendance_sessions 
WHERE school_id = sqlc.arg(school_id)::uuid 
  AND (sqlc.arg(class_instance_id)::uuid = '00000000-0000-0000-0000-000000000000'::uuid OR class_instance_id = sqlc.arg(class_instance_id)::uuid)
  AND date BETWEEN sqlc.arg(start_date) AND sqlc.arg(end_date);

-- name: GetStudentSubjectAttendance :one
SELECT 
    CASE 
        WHEN COUNT(asess.id) = 0 THEN 0.0
        ELSE (COUNT(CASE WHEN ar.status IN ('present', 'late') THEN 1 END)::FLOAT / COUNT(asess.id)::FLOAT) * 100.0
    END as attendance_percentage
FROM attendance_sessions asess
LEFT JOIN attendance_records ar ON asess.id = ar.session_id AND ar.student_id = $1
WHERE asess.subject_id = $2 AND asess.class_instance_id = $3;

-- name: GetStudentTermAttendanceSummary :one
SELECT 
    COUNT(DISTINCT asess.id)::int as total_days,
    COUNT(ar.id)::int as days_present
FROM attendance_sessions asess
JOIN terms t ON asess.date BETWEEN t.start_date AND t.end_date
LEFT JOIN attendance_records ar ON asess.id = ar.session_id AND ar.student_id = $1 AND ar.status IN ('present', 'late')
WHERE t.id = $2 AND asess.class_instance_id = $3;
