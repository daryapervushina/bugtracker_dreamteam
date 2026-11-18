CREATE TABLE history_events (
    id uuid PRIMARY KEY,
    team_id uuid NOT NULL,
    ticket_id uuid NOT NULL,
    revision bigint NOT NULL,
    actor_id uuid NOT NULL,
    kind text NOT NULL,
    changes jsonb NOT NULL,
    recorded_at timestamptz NOT NULL,
    UNIQUE(ticket_id, revision),
    FOREIGN KEY(team_id, ticket_id) REFERENCES tickets(team_id, id)
);
