-- db/queries/users.sql
-- name: GetUserByUID :one
SELECT *
FROM users
WHERE uid = $1
LIMIT 1;


-- name: UpsertUser :one
INSERT INTO users (
  uid,
  username,
  avatar,
  github_avatar_etag
)
VALUES ($1, $2, $3, $4)
ON CONFLICT (uid)
DO UPDATE SET
  username = EXCLUDED.username,
  avatar = EXCLUDED.avatar,
  github_avatar_etag = EXCLUDED.github_avatar_etag,
  updated_at = now()
RETURNING *;
