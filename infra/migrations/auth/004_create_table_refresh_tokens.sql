CREATE TABLE refresh_tokens (
    hash text PRIMARY KEY,
    session_id uuid NOT NULL REFERENCES sessions(id),
    expires_at timestamptz NOT NULL,
    used_at timestamptz
);
