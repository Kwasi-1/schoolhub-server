-- name: CreateFeeStructure :one
INSERT INTO fee_structures (
    school_id,
    class_id,
    name,
    amount,
    description,
    type,
    academic_year_id,
    term_id,
    status
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
) RETURNING *;

-- name: GetFeeStructure :one
SELECT * FROM fee_structures WHERE id = $1 LIMIT 1;

-- name: ListFeeStructures :many
SELECT 
    fs.*,
    c.name as class_name,
    c.code as class_code,
    ay.name as academic_year_name,
    t.name as term_name
FROM fee_structures fs
LEFT JOIN classes c ON fs.class_id = c.id
JOIN academic_years ay ON fs.academic_year_id = ay.id
JOIN terms t ON fs.term_id = t.id
WHERE fs.school_id = $1
ORDER BY fs.created_at DESC;

-- name: UpdateFeeStructureStatus :one
UPDATE fee_structures SET
    status = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND school_id = $3
RETURNING *;

-- name: UpdateFeeStructure :one
UPDATE fee_structures SET
    name = COALESCE(sqlc.narg(name), name),
    amount = COALESCE(sqlc.narg(amount), amount),
    description = COALESCE(sqlc.narg(description), description),
    type = COALESCE(sqlc.narg(type), type),
    class_id = COALESCE(sqlc.narg(class_id), class_id),
    term_id = COALESCE(sqlc.narg(term_id), term_id),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND school_id = $2
RETURNING *;

-- name: DeleteFeeStructure :exec
DELETE FROM fee_structures WHERE id = $1 AND school_id = $2;

-- name: AssignFeeToStudent :one
INSERT INTO student_fees (
    student_id,
    fee_structure_id,
    amount_due
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: GetStudentFee :one
SELECT * FROM student_fees WHERE student_id = $1 AND fee_structure_id = $2 LIMIT 1;

-- name: ListStudentFees :many
SELECT 
    sf.id,
    st.id as student_id,
    fs.id as fee_structure_id,
    COALESCE(sf.amount_due, fs.amount) as amount_due,
    fs.name as fee_name,
    fs.amount as fee_amount,
    fs.type as fee_type,
    fs.description,
    c.code as class_code,
    sc.currency as school_currency
FROM fee_structures fs
CROSS JOIN students st
JOIN class_instances ci ON st.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
JOIN schools sc ON c.school_id = sc.id
LEFT JOIN student_fees sf ON sf.student_id = st.id AND sf.fee_structure_id = fs.id
WHERE st.id = $1
  AND fs.status = 'approved'
  AND (fs.class_id = c.id OR fs.class_id IS NULL)
  AND fs.school_id = c.school_id
ORDER BY fs.created_at DESC;

-- name: RecordPayment :one
INSERT INTO payments (
    student_id,
    amount,
    method,
    reference,
    status,
    recorded_by,
    notes,
    transaction_date
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
) RETURNING *;

-- name: GetPayment :one
SELECT * FROM payments WHERE id = $1 LIMIT 1;

-- name: ListPayments :many
SELECT 
    p.*,
    u.first_name as student_first_name,
    u.last_name as student_last_name,
    u.custom_id as student_custom_id,
    c.code as class_code,
    c.name as class_name
FROM payments p
JOIN students s ON p.student_id = s.id
JOIN users u ON s.user_id = u.id
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
WHERE c.school_id = $1
ORDER BY p.transaction_date DESC;

-- name: ListUnpaidStudents :many
SELECT 
    s.id as student_id,
    u.first_name,
    u.last_name,
    u.custom_id as student_custom_id,
    c.code as class_code,
    (
        (SELECT COALESCE(SUM(COALESCE(sf.amount_due, fs.amount)), 0)::DECIMAL(10,2)
         FROM fee_structures fs
         LEFT JOIN student_fees sf ON sf.student_id = s.id AND sf.fee_structure_id = fs.id
         WHERE fs.school_id = $1
           AND fs.status = 'approved'
           AND (fs.class_id = c.id OR fs.class_id IS NULL)
        ) - 
        (SELECT COALESCE(SUM(p.amount), 0)::DECIMAL(10,2)
         FROM payments p
         WHERE p.student_id = s.id AND p.status = 'completed')
    )::FLOAT as total_unpaid
FROM students s
JOIN users u ON s.user_id = u.id
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
WHERE c.school_id = $1
GROUP BY s.id, u.first_name, u.last_name, u.custom_id, c.code, c.id
HAVING (
    (SELECT COALESCE(SUM(COALESCE(sf.amount_due, fs.amount)), 0)::DECIMAL(10,2)
     FROM fee_structures fs
     LEFT JOIN student_fees sf ON sf.student_id = s.id AND sf.fee_structure_id = fs.id
     WHERE fs.school_id = $1
       AND fs.status = 'approved'
       AND (fs.class_id = c.id OR fs.class_id IS NULL)
    ) - 
    (SELECT COALESCE(SUM(p.amount), 0)::DECIMAL(10,2)
     FROM payments p
     WHERE p.student_id = s.id AND p.status = 'completed')
) > 0
ORDER BY total_unpaid DESC;

-- name: GetStudentUnpaidBalance :one
SELECT 
    (
        (SELECT COALESCE(SUM(COALESCE(sf.amount_due, fs.amount)), 0)::DECIMAL(10,2)
         FROM fee_structures fs
         LEFT JOIN student_fees sf ON sf.student_id = s.id AND sf.fee_structure_id = fs.id
         WHERE fs.school_id = $1
           AND fs.status = 'approved'
           AND (fs.class_id = c.id OR fs.class_id IS NULL)
        ) - 
        (SELECT COALESCE(SUM(p.amount), 0)::DECIMAL(10,2)
         FROM payments p
         WHERE p.student_id = s.id AND p.status = 'completed')
    )::FLOAT as total_unpaid
FROM students s
JOIN class_instances ci ON s.class_instance_id = ci.id
JOIN classes c ON ci.class_id = c.id
WHERE s.id = $2;

-- name: GetFinancialSummary :many
SELECT 
    fs.type as fee_type,
    COALESCE(SUM(sf.amount_due), 0)::FLOAT as total_amount
FROM student_fees sf
JOIN fee_structures fs ON sf.fee_structure_id = fs.id
WHERE fs.school_id = $1
GROUP BY fs.type;

-- name: CreateFeeAdjustmentRequest :one
INSERT INTO fee_adjustment_requests (
    school_id,
    student_id,
    fee_structure_id,
    requester_id,
    adjustment_type,
    amount,
    notes
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
) RETURNING *;

-- name: ListFeeAdjustmentRequests :many
SELECT 
    far.*,
    u.first_name as student_first_name,
    u.last_name as student_last_name,
    u.custom_id as student_custom_id,
    ru.first_name as requester_first_name,
    ru.last_name as requester_last_name,
    au.first_name as approver_first_name,
    au.last_name as approver_last_name,
    fs.name as fee_name
FROM fee_adjustment_requests far
JOIN students s ON far.student_id = s.id
JOIN users u ON s.user_id = u.id
JOIN users ru ON far.requester_id = ru.id
LEFT JOIN users au ON far.approver_id = au.id
JOIN fee_structures fs ON far.fee_structure_id = fs.id
WHERE far.school_id = $1
ORDER BY far.created_at DESC;

-- name: GetFeeAdjustmentRequest :one
SELECT * FROM fee_adjustment_requests WHERE id = $1 LIMIT 1;

-- name: UpdateFeeAdjustmentStatus :one
UPDATE fee_adjustment_requests SET
    status = $2,
    approver_id = $3,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: UpdateStudentFeeAmount :exec
UPDATE student_fees SET
    amount_due = $1,
    updated_at = CURRENT_TIMESTAMP
WHERE student_id = $2 AND fee_structure_id = $3;

-- name: GetDashboardStats :one
SELECT
    (SELECT COALESCE(SUM(amount), 0)::FLOAT FROM payments p 
     JOIN students s ON p.student_id = s.id 
     JOIN class_instances ci ON s.class_instance_id = ci.id
     JOIN classes c ON ci.class_id = c.id
     WHERE c.school_id = $1 AND p.status = 'completed') as total_collected,
     
    GREATEST(
        (SELECT COALESCE(SUM(COALESCE(sf.amount_due, fs.amount)), 0)::FLOAT
         FROM students s
         JOIN class_instances ci ON s.class_instance_id = ci.id
         JOIN classes c ON ci.class_id = c.id
         CROSS JOIN fee_structures fs
         LEFT JOIN student_fees sf ON sf.student_id = s.id AND sf.fee_structure_id = fs.id
         WHERE c.school_id = $1 
           AND fs.school_id = $1
           AND fs.status = 'approved'
           AND (fs.class_id = c.id OR fs.class_id IS NULL)
        ) - 
        (SELECT COALESCE(SUM(amount), 0)::FLOAT FROM payments p 
         JOIN students s ON p.student_id = s.id
         JOIN class_instances ci ON s.class_instance_id = ci.id
         JOIN classes c ON ci.class_id = c.id
         WHERE c.school_id = $1 AND p.status = 'completed'
        ), 0
    ) as total_pending;
     
-- name: CreateAccountant :one
INSERT INTO accountants (
    user_id
) VALUES (
    $1
) RETURNING *;

-- name: GetAccountantByUserID :one
SELECT * FROM accountants WHERE user_id = $1 LIMIT 1;

-- name: ListPaymentsByStudent :many
SELECT * FROM payments
WHERE student_id = $1
ORDER BY transaction_date DESC;

-- name: ListAdjustmentsByStudent :many
SELECT 
    far.*,
    fs.name as fee_name
FROM fee_adjustment_requests far
JOIN fee_structures fs ON far.fee_structure_id = fs.id
WHERE far.student_id = $1
ORDER BY far.created_at DESC;
