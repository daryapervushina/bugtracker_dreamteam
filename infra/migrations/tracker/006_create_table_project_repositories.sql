CREATE TABLE project_repositories (
    project_id uuid NOT NULL REFERENCES projects(id),
    position integer NOT NULL,
    name text NOT NULL,
    url text NOT NULL,
    PRIMARY KEY(project_id, position)
);
