-- name: CreateSchool :one
INSERT INTO schools (
  name,
  address,
  email,
  phone,
  status,
  subscription_active,
  currency
) VALUES (
  $1, $2, $3, $4, $5, $6, $7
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
  subscription_active = COALESCE(sqlc.narg(subscription_active), subscription_active),
  currency = COALESCE(sqlc.narg(currency), currency),
  updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteSchool :exec
DELETE FROM schools
WHERE id = $1;

-- name: CreateSchoolModule :one
INSERT INTO school_modules (
  school_id,
  module_name,
  is_enabled
) VALUES (
  $1, $2, $3
) ON CONFLICT (school_id, module_name) 
DO UPDATE SET 
  is_enabled = EXCLUDED.is_enabled,
  updated_at = now()
RETURNING *;

-- name: GetSchoolModules :many
SELECT * FROM school_modules
WHERE school_id = $1;

-- name: CreateSchoolFeature :one
INSERT INTO school_features (
  school_id,
  feature_name,
  is_enabled,
  config
) VALUES (
  $1, $2, $3, $4
) ON CONFLICT (school_id, feature_name) 
DO UPDATE SET 
  is_enabled = EXCLUDED.is_enabled,
  config = EXCLUDED.config,
  updated_at = now()
RETURNING *;

-- name: GetSchoolFeatures :many
SELECT * FROM school_features
WHERE school_id = $1;

-- name: CheckSchoolModuleAccess :one
SELECT exists (
  SELECT 1 FROM school_modules
  WHERE school_id = $1 AND module_name = $2 AND is_enabled = true
);

-- name: CheckSchoolFeatureAccess :one
SELECT exists (
  SELECT 1 FROM school_features
  WHERE school_id = $1 AND feature_name = $2 AND is_enabled = true
);
-- name: RevokeAllSchoolModules :exec
UPDATE school_modules
SET is_enabled = false, updated_at = now()
WHERE school_id = $1;

-- name: RevokeAllSchoolFeatures :exec
UPDATE school_features
SET is_enabled = false, updated_at = now()
WHERE school_id = $1;
