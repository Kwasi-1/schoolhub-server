-- Schools Management Logic

-- name: CreateSchool :one
INSERT INTO schools (
  name,
  address,
  email,
  phone,
  status,
  currency
) VALUES (
  $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetSchool :one
SELECT * FROM schools
WHERE id = $1 LIMIT 1;

-- name: ListSchools :many
SELECT * FROM schools
WHERE (sqlc.narg('search')::text IS NULL OR name ILIKE '%' || sqlc.narg('search')::text || '%')
ORDER BY name
LIMIT $1 OFFSET $2;

-- name: CountSchools :one
SELECT count(*) FROM schools;

-- name: UpdateSchool :one
UPDATE schools
SET 
  name = COALESCE(sqlc.narg(name), name),
  address = COALESCE(sqlc.narg(address), address),
  email = COALESCE(sqlc.narg(email), email),
  phone = COALESCE(sqlc.narg(phone), phone),
  status = COALESCE(sqlc.narg(status), status),
  currency = COALESCE(sqlc.narg(currency), currency),
  updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteSchool :exec
DELETE FROM schools
WHERE id = $1;
