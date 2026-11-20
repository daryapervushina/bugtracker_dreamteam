CREATE TABLE inbox (
    event_id uuid NOT NULL,
    user_id uuid NOT NULL,
    received_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(event_id, user_id)
);
