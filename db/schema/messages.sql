-- db/schema/messages.sql
CREATE TABLE messages (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  sender_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,

  to_user_id UUID REFERENCES users(id) ON DELETE CASCADE,
  room_id UUID REFERENCES rooms(id) ON DELETE CASCADE,

  text TEXT NOT NULL,

  chat_key TEXT NOT NULL,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  CHECK (
    (to_user_id IS NOT NULL AND room_id IS NULL)
    OR
    (to_user_id IS NULL AND room_id IS NOT NULL)
  )
);
