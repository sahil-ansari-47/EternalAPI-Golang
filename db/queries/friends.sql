-- name: AddFriend :exec
INSERT INTO friends (user_id, friend_id)
VALUES ($1, $2);

-- name: GetFriends :many
SELECT u.*
FROM friends f
JOIN users u ON u.id = f.friend_id
WHERE f.user_id = $1;
