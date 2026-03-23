-- name: CreateAnnouncement :one
INSERT INTO announcements (
    title,
    body,
    category,
    target_roles,
    created_by,
    expires_at,
    is_active
) VALUES (
    $1, $2, $3, $4::text[]::user_role[], $5, $6, $7
) RETURNING id, title, body, category, target_roles::text[], created_by, expires_at, is_active, created_at, updated_at;

-- name: GetAnnouncementById :one
SELECT id, title, body, category, target_roles::text[], created_by, expires_at, is_active, created_at, updated_at FROM announcements
WHERE id = $1 LIMIT 1;

-- name: ListAnnouncements :many
SELECT id, title, body, category, target_roles::text[], created_by, expires_at, is_active, created_at, updated_at FROM announcements
WHERE 
    (is_active = true OR $1 = true) -- $1 is show_inactive (for admin)
    AND (expires_at IS NULL OR expires_at > NOW() OR $1 = true)
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListAnnouncementsForUser :many
-- This query is complex because we need to filter by role AND potentially class
SELECT DISTINCT 
    a.id, a.title, a.body, a.category, a.target_roles::text[], a.created_by, a.expires_at, a.is_active, a.created_at, a.updated_at,
    EXISTS (
        SELECT 1 
        FROM announcement_views av 
        WHERE av.announcement_id = a.id AND av.user_id = $5
    ) AS is_read
FROM announcements a
LEFT JOIN announcement_classes ac ON a.id = ac.announcement_id
WHERE 
    a.is_active = true 
    AND (a.expires_at IS NULL OR a.expires_at > NOW())
    AND (
        -- Match by role
        $1::user_role = ANY(a.target_roles)
        OR
        -- OR match by specific class if the user is in that class
        ($2::uuid[] IS NOT NULL AND ac.class_id = ANY($2::uuid[]))
    )
ORDER BY a.created_at DESC
LIMIT $3 OFFSET $4;


-- name: UpdateAnnouncement :one
UPDATE announcements
SET 
    title = COALESCE($2, title),
    body = COALESCE($3, body),
    category = COALESCE($4, category),
    target_roles = COALESCE($5::text[]::user_role[], target_roles),
    expires_at = COALESCE($6, expires_at),
    is_active = COALESCE($7, is_active),
    updated_at = NOW()
WHERE id = $1
RETURNING id, title, body, category, target_roles::text[], created_by, expires_at, is_active, created_at, updated_at;

-- name: DeleteAnnouncement :exec
DELETE FROM announcements
WHERE id = $1;

-- name: AddAnnouncementClass :exec
INSERT INTO announcement_classes (announcement_id, class_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemoveAnnouncementClass :exec
DELETE FROM announcement_classes
WHERE announcement_id = $1 AND class_id = $2;

-- name: GetAnnouncementClasses :many
SELECT c.id, c.name, c.code
FROM classes c
JOIN announcement_classes ac ON c.id = ac.class_id
WHERE ac.announcement_id = $1;

-- name: TrackAnnouncementView :exec
INSERT INTO announcement_views (announcement_id, user_id)
VALUES ($1, $2)
ON CONFLICT (announcement_id, user_id) DO UPDATE 
SET viewed_at = NOW();

-- name: GetAnnouncementViewCount :one
SELECT COUNT(*) FROM announcement_views
WHERE announcement_id = $1;

-- name: HasUserViewedAnnouncement :one
SELECT EXISTS (
    SELECT 1 FROM announcement_views
    WHERE announcement_id = $1 AND user_id = $2
);
