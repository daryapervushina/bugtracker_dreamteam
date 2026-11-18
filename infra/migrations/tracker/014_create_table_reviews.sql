CREATE TABLE reviews (
    attempt_id uuid PRIMARY KEY REFERENCES fix_attempts(id),
    result text NOT NULL CHECK(result IN('ACCEPTED', 'RETURNED')),
    reason text NOT NULL DEFAULT '',
    author_id uuid NOT NULL,
    recorded_at timestamptz NOT NULL,
    CHECK(result<>'RETURNED' OR btrim(reason)<>'')
);
