-- name: CreateTerm :one
INSERT INTO terms (
    name,
    academic_year_id,
    start_date,
    end_date,
    is_active
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetTermByID :one
SELECT * FROM terms WHERE id = $1 LIMIT 1;

-- name: ListTerms :many
SELECT * FROM terms ORDER BY start_date DESC;

-- name: ListTermsByAcademicYear :many
SELECT * FROM terms WHERE academic_year_id = $1 ORDER BY start_date;

-- name: GetActiveTerm :one
SELECT * FROM terms WHERE is_active = true LIMIT 1;

-- name: GetTermWithAcademicYear :one
SELECT
    t.*,
    ay.name as academic_year_name,
    ay.start_date as ay_start_date,
    ay.end_date as ay_end_date
FROM terms t
JOIN academic_years ay ON t.academic_year_id = ay.id
WHERE t.id = $1;

-- name: UpdateTerm :one
UPDATE terms SET
    name = COALESCE(sqlc.narg(name), name),
    start_date = COALESCE(sqlc.narg(start_date), start_date),
    end_date = COALESCE(sqlc.narg(end_date), end_date),
    is_active = COALESCE(sqlc.narg(is_active), is_active),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: SetActiveTerm :exec
UPDATE terms SET is_active = false WHERE id != $1;

-- name: DeleteTerm :one
DELETE FROM terms WHERE id = $1 RETURNING *;
