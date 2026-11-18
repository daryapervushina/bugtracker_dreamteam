CREATE TABLE projects (
    id uuid PRIMARY KEY,
    team_id uuid NOT NULL REFERENCES teams(id),
    name text NOT NULL,
    description text NOT NULL,
    author_id uuid NOT NULL,
    revision bigint NOT NULL DEFAULT 0,
    next_ticket_number integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL,
    UNIQUE(team_id, id)
);
