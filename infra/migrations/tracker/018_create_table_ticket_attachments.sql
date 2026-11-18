CREATE TABLE ticket_attachments (
    team_id uuid NOT NULL,
    ticket_id uuid NOT NULL,
    upload_id uuid NOT NULL UNIQUE,
    active boolean NOT NULL DEFAULT true,
    PRIMARY KEY(ticket_id, upload_id),
    FOREIGN KEY(team_id, ticket_id) REFERENCES tickets(team_id, id),
    FOREIGN KEY(team_id, upload_id) REFERENCES uploads(team_id, id)
);
