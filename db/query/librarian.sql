-- name: CreateLibraryCategory :one
INSERT INTO library_categories (
    school_id,
    name,
    description
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: GetLibraryCategory :one
SELECT * FROM library_categories
WHERE id = $1 LIMIT 1;

-- name: ListLibraryCategories :many
SELECT * FROM library_categories
WHERE school_id = $1
ORDER BY name;

-- name: UpdateLibraryCategory :one
UPDATE library_categories
SET
    name = COALESCE(sqlc.narg('name'), name),
    description = COALESCE(sqlc.narg('description'), description),
    updated_at = CURRENT_TIMESTAMP
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteLibraryCategory :exec
DELETE FROM library_categories
WHERE id = $1;

-- name: CreateLibraryResource :one
INSERT INTO library_resources (
    school_id,
    title,
    author,
    isbn,
    description,
    category_id,
    type,
    status,
    quantity,
    available_quantity,
    url,
    cover_image
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
) RETURNING *;

-- name: GetLibraryResource :one
SELECT r.*, c.name as category_name
FROM library_resources r
LEFT JOIN library_categories c ON r.category_id = c.id
WHERE r.id = $1 LIMIT 1;

-- name: ListLibraryResources :many
SELECT r.*, c.name as category_name
FROM library_resources r
LEFT JOIN library_categories c ON r.category_id = c.id
WHERE r.school_id = $1
AND (sqlc.narg('category_id')::uuid IS NULL OR r.category_id = sqlc.narg('category_id'))
AND (sqlc.narg('type')::varchar IS NULL OR r.type = sqlc.narg('type')::library_resource_type)
AND (sqlc.narg('status')::varchar IS NULL OR r.status = sqlc.narg('status')::library_resource_status)
AND (sqlc.narg('query')::text IS NULL OR r.title ILIKE '%' || sqlc.narg('query')::text || '%' OR r.author ILIKE '%' || sqlc.narg('query')::text || '%' OR r.isbn ILIKE '%' || sqlc.narg('query')::text || '%')
ORDER BY r.title;

-- name: UpdateLibraryResource :one
UPDATE library_resources
SET
    title = COALESCE(sqlc.narg('title'), title),
    author = COALESCE(sqlc.narg('author'), author),
    isbn = COALESCE(sqlc.narg('isbn'), isbn),
    description = COALESCE(sqlc.narg('description'), description),
    category_id = COALESCE(sqlc.narg('category_id'), category_id),
    type = COALESCE(sqlc.narg('type'), type),
    status = COALESCE(sqlc.narg('status'), status),
    quantity = COALESCE(sqlc.narg('quantity'), quantity),
    available_quantity = COALESCE(sqlc.narg('available_quantity'), available_quantity),
    url = COALESCE(sqlc.narg('url'), url),
    cover_image = COALESCE(sqlc.narg('cover_image'), cover_image),
    updated_at = CURRENT_TIMESTAMP
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteLibraryResource :exec
DELETE FROM library_resources
WHERE id = $1;

-- name: CreateLibraryBorrowing :one
INSERT INTO library_borrowings (
    school_id,
    resource_id,
    user_id,
    due_date,
    status,
    notes
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetLibraryBorrowing :one
SELECT b.*, r.title as resource_title, u.first_name, u.last_name, u.email
FROM library_borrowings b
JOIN library_resources r ON b.resource_id = r.id
JOIN users u ON b.user_id = u.id
WHERE b.id = $1 LIMIT 1;

-- name: ListLibraryBorrowings :many
SELECT b.*, r.title as resource_title, u.first_name, u.last_name, u.email
FROM library_borrowings b
JOIN library_resources r ON b.resource_id = r.id
JOIN users u ON b.user_id = u.id
WHERE b.school_id = $1
AND (sqlc.narg('user_id')::uuid IS NULL OR b.user_id = sqlc.narg('user_id'))
AND (sqlc.narg('status')::borrowing_status IS NULL OR b.status = sqlc.narg('status'))
ORDER BY b.borrowed_at DESC;

-- name: ListBorrowingsByUserID :many
SELECT b.id, b.school_id, b.resource_id, b.user_id, b.borrowed_at, b.due_date, b.returned_at, b.status, b.notes, b.created_at, b.updated_at, r.title as resource_title, u.first_name, u.last_name, u.email
FROM library_borrowings b
JOIN library_resources r ON b.resource_id = r.id
JOIN users u ON b.user_id = u.id
WHERE b.user_id = $1
AND (sqlc.narg('status')::borrowing_status IS NULL OR b.status = sqlc.narg('status'))
ORDER BY b.borrowed_at DESC;

-- name: UpdateLibraryBorrowing :one
UPDATE library_borrowings
SET
    returned_at = COALESCE(sqlc.narg('returned_at'), returned_at),
    status = COALESCE(sqlc.narg('status'), status),
    notes = COALESCE(sqlc.narg('notes'), notes),
    updated_at = CURRENT_TIMESTAMP
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: CreateLibraryAuditLog :one
INSERT INTO library_audit_logs (
    school_id,
    librarian_id,
    action,
    resource_id,
    details
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: ListLibraryAuditLogs :many
SELECT l.*, u.first_name as librarian_first_name, u.last_name as librarian_last_name, r.title as resource_title
FROM library_audit_logs l
JOIN users u ON l.librarian_id = u.id
LEFT JOIN library_resources r ON l.resource_id = r.id
WHERE l.school_id = $1
ORDER BY l.created_at DESC;

-- name: GetLibraryInventoryReport :many
SELECT 
    c.name as category_name,
    COUNT(r.id) as total_items,
    SUM(r.quantity) as total_quantity,
    SUM(r.available_quantity) as available_quantity
FROM library_resources r
LEFT JOIN library_categories c ON r.category_id = c.id
WHERE r.school_id = $1
GROUP BY c.name;

-- name: GetOverdueBorrowings :many
SELECT b.*, r.title as resource_title, u.first_name, u.last_name, u.email
FROM library_borrowings b
JOIN library_resources r ON b.resource_id = r.id
JOIN users u ON b.user_id = u.id
WHERE b.school_id = $1
AND b.status = 'active'
AND b.due_date < CURRENT_TIMESTAMP
ORDER BY b.due_date ASC;

-- name: CheckActiveBorrowing :one
SELECT COUNT(*) FROM library_borrowings
WHERE user_id = $1 AND resource_id = $2 AND status = 'active';
