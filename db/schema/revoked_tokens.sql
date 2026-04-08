CREATE TABLE revoked_tokens (
  token TEXT PRIMARY KEY,
  revoked_at TIMESTAMPTZ DEFAULT now()
);
