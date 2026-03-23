-- name: CreateSchoolEvent :one
INSERT INTO school_events (
    school_id,
    title,
    description,
    start_time,
    end_time,
    category,
    is_holiday,
    created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
) RETURNING *;

-- name: GetSchoolEvent :one
SELECT * FROM school_events
WHERE id = $1 LIMIT 1;

-- name: ListSchoolEvents :many
SELECT * FROM school_events
WHERE school_id = $1
AND (start_time >= sqlc.arg(start_date) OR end_time >= sqlc.arg(start_date))
AND (start_time <= sqlc.arg(end_date) OR end_time <= sqlc.arg(end_date))
ORDER BY start_time ASC;

-- name: UpdateSchoolEvent :one
UPDATE school_events
SET 
  title = COALESCE(sqlc.narg(title), title),
  description = COALESCE(sqlc.narg(description), description),
  start_time = COALESCE(sqlc.narg(start_time), start_time),
  end_time = COALESCE(sqlc.narg(end_time), end_time),
  category = COALESCE(sqlc.narg(category), category),
  is_holiday = COALESCE(sqlc.narg(is_holiday), is_holiday),
  updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteSchoolEvent :exec
DELETE FROM school_events
WHERE id = $1;
