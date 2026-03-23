-- name: CreateSecretary :one
INSERT INTO secretaries (
    user_id
) VALUES (
    $1
) RETURNING *;

-- name: GetSecretaryByUserID :one
SELECT * FROM secretaries WHERE user_id = $1 LIMIT 1;
