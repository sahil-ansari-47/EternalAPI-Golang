-- db/queries/users.sql
-- name: GetUserByID :one
SELECT *
FROM users
WHERE id = $1
LIMIT 1;

-- name: GetUserByUsername :one
SELECT *
FROM users
WHERE username = $1;

-- name: UpsertUser :one
INSERT INTO users (
  id,
  username,
  avatar,
  github_avatar_etag
)
VALUES ($1, $2, $3, $4)
ON CONFLICT (id)
DO UPDATE SET
  username = EXCLUDED.username,
  avatar = EXCLUDED.avatar,
  github_avatar_etag = EXCLUDED.github_avatar_etag,
  updated_at = now()
RETURNING *;
