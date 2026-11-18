CREATE TABLE reproduction_steps (
    ticket_id uuid NOT NULL REFERENCES tickets(id),
    position integer NOT NULL CHECK(position BETWEEN 1 AND 50),
    text text NOT NULL CHECK(char_length(text) BETWEEN 1 AND 1000),
    PRIMARY KEY(ticket_id, position)
);
