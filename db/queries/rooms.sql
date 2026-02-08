-- name: CreateRoom :one
INSERT INTO rooms (room_id, name)
VALUES ($1, $2)
RETURNING *;

-- name: AddParticipant :exec
INSERT INTO room_participants (room_id, user_id)
VALUES ($1, $2);

-- name: GetRoomParticipants :many
SELECT u.*
FROM room_participants rp
JOIN users u ON u.id = rp.user_id
WHERE rp.room_id = $1;
