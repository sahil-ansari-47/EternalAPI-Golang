-- name: SendDM :one
INSERT INTO messages (sender_id, to_user_id, text, chat_key)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: SendRoomMessage :one
INSERT INTO messages (sender_id, room_id, text, chat_key)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetMessagesByChatKey :many
SELECT *
FROM messages
WHERE chat_key = $1
ORDER BY created_at ASC
LIMIT $2;
