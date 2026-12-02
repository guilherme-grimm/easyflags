-- name: CreateFlag :execrows
-- 0 rows affected means the name already exists.
INSERT INTO flags (name, state, default_state, ttl_unix_ns, default_ttl_ns)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT (name) DO NOTHING;

-- name: GetFlag :one
SELECT name, state, default_state, ttl_unix_ns, default_ttl_ns
FROM flags
WHERE name = ?;

-- name: UpdateFlag :execrows
UPDATE flags
SET state = ?, default_state = ?, ttl_unix_ns = ?, default_ttl_ns = ?
WHERE name = ?;

-- name: DeleteFlag :execrows
DELETE FROM flags
WHERE name = ?;

-- name: ListFlags :many
SELECT name, state, default_state, ttl_unix_ns, default_ttl_ns
FROM flags
ORDER BY name;
