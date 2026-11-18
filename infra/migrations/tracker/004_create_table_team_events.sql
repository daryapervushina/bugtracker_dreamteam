CREATE TABLE team_events (
    id uuid PRIMARY KEY,
    team_id uuid NOT NULL REFERENCES teams(id),
    actor_id uuid NOT NULL,
    kind text NOT NULL,
    data jsonb NOT NULL,
    recorded_at timestamptz NOT NULL
);
