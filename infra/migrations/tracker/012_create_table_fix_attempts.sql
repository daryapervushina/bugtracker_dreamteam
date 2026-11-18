CREATE TABLE fix_attempts (
    id uuid PRIMARY KEY,
    team_id uuid NOT NULL,
    ticket_id uuid NOT NULL,
    cycle_id uuid NOT NULL,
    number integer NOT NULL,
    author_id uuid NOT NULL,
    submitted_at timestamptz NOT NULL,
    deadline_snapshot timestamptz,
    timing text NOT NULL CHECK(timing IN('FIRST_ON_TIME', 'FIRST_LATE', 'FIRST_WITHOUT_DEADLINE', 'NOT_APPLICABLE')),
    build text NOT NULL DEFAULT '',
    tag text NOT NULL DEFAULT '',
    comment text NOT NULL DEFAULT '',
    UNIQUE(ticket_id, number),
    UNIQUE(team_id, id),
    FOREIGN KEY(team_id, ticket_id, cycle_id) REFERENCES work_cycles(team_id, ticket_id, id)
);
