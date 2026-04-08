-- name: RevokeToken :exec
INSERT INTO revoked_tokens (token)
VALUES ($1);

-- name: IsTokenRevoked :one
SELECT EXISTS (
  SELECT 1 FROM revoked_tokens WHERE token = $1
);
