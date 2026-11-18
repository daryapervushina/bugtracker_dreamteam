CREATE TABLE work_cycles (
    id uuid PRIMARY KEY,
    team_id uuid NOT NULL,
    ticket_id uuid NOT NULL,
    number integer NOT NULL,
    is_current boolean NOT NULL,
    opened_by uuid NOT NULL,
    opened_at timestamptz NOT NULL,
    reason text NOT NULL DEFAULT '',
    planning_reason text NOT NULL DEFAULT '',
    deadline timestamptz,
    first_submitted_at timestamptz,
    closed_at timestamptz,
    UNIQUE(ticket_id, number),
    UNIQUE(team_id, ticket_id, id),
    FOREIGN KEY(team_id, ticket_id) REFERENCES tickets(team_id, id)
);
