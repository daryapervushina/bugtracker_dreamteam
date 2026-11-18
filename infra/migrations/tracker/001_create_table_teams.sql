CREATE TABLE teams (
    id uuid PRIMARY KEY,
    name text NOT NULL CHECK(char_length(name) BETWEEN 1 AND 200),
    time_zone text NOT NULL,
    archived boolean NOT NULL DEFAULT false,
    revision bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL
);
