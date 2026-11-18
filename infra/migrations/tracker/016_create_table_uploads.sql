CREATE TABLE uploads (
    id uuid PRIMARY KEY,
    team_id uuid NOT NULL,
    project_id uuid NOT NULL,
    uploader_id uuid NOT NULL,
    file_name text NOT NULL,
    media_type text NOT NULL,
    size bigint NOT NULL CHECK(size BETWEEN 0 AND 20971520),
    storage_key text NOT NULL UNIQUE,
    status text NOT NULL CHECK(status IN('UPLOADING', 'READY', 'ATTACHED', 'DELETING', 'DELETED')),
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    UNIQUE(team_id, id),
    FOREIGN KEY(team_id, project_id) REFERENCES projects(team_id, id)
);
