-- name: SendFriendRequest :one
INSERT INTO friend_requests (sender_id, receiver_id)
VALUES ($1, $2)
RETURNING *;

-- name: GetIncomingRequests :many
SELECT fr.*, u.username AS sender_name
FROM friend_requests fr
JOIN users u ON fr.sender_id = u.id
WHERE receiver_id = $1
AND status = 'pending';

-- name: AcceptRequest :exec
UPDATE friend_requests
SET status = 'accepted'
WHERE id = $1;
