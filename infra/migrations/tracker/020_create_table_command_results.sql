CREATE TABLE command_results (
    user_id uuid NOT NULL,
    key text NOT NULL,
    fingerprint text NOT NULL,
    team_id uuid REFERENCES teams(id),
    result json,
    created_at timestamptz NOT NULL,
    PRIMARY KEY(user_id, key)
);
