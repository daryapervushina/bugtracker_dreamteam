CREATE TABLE change_links (
    attempt_id uuid NOT NULL REFERENCES fix_attempts(id),
    position integer NOT NULL,
    kind text NOT NULL CHECK(kind IN('COMMIT', 'MR_PR')),
    url text NOT NULL,
    PRIMARY KEY(attempt_id, position)
);
