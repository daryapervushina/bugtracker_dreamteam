CREATE TABLE release_records (
    cycle_id uuid PRIMARY KEY REFERENCES work_cycles(id),
    version text NOT NULL,
    published_date date NOT NULL,
    url text NOT NULL DEFAULT '',
    recorded_by uuid NOT NULL,
    recorded_at timestamptz NOT NULL
);
