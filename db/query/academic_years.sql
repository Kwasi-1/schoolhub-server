-- name: CreateAcademicYear :one
INSERT INTO academic_years (
    name,
    start_date,
    end_date,
    is_active
) VALUES (
    $1, $2, $3, $4
) RETURNING *;

-- name: GetAcademicYearByID :one
SELECT * FROM academic_years WHERE id = $1 LIMIT 1;

-- name: ListAcademicYears :many
SELECT * FROM academic_years ORDER BY start_date DESC;

-- name: GetActiveAcademicYear :one
SELECT * FROM academic_years WHERE is_active = true LIMIT 1;

-- name: UpdateAcademicYear :one
UPDATE academic_years SET
    name = COALESCE(sqlc.narg(name), name),
    start_date = COALESCE(sqlc.narg(start_date), start_date),
    end_date = COALESCE(sqlc.narg(end_date), end_date),
    is_active = COALESCE(sqlc.narg(is_active), is_active),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: SetActiveAcademicYear :exec
UPDATE academic_years SET is_active = false WHERE id != $1;

-- name: DeleteAcademicYear :one
DELETE FROM academic_years WHERE id = $1 RETURNING *;
