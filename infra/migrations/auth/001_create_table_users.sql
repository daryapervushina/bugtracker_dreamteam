CREATE TABLE users (
    id uuid PRIMARY KEY,
    name text NOT NULL CHECK(char_length(name) BETWEEN 1 AND 200),
    email text NOT NULL UNIQUE CHECK(email=lower(btrim(email))),
    password_hash text NOT NULL,
    created_at timestamptz NOT NULL
);
