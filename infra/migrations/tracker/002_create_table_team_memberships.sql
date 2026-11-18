CREATE TABLE team_memberships (
    team_id uuid NOT NULL REFERENCES teams(id),
    user_id uuid NOT NULL,
    tester boolean NOT NULL,
    developer boolean NOT NULL,
    owner boolean NOT NULL DEFAULT false,
    active boolean NOT NULL DEFAULT true,
    PRIMARY KEY(team_id, user_id),
    CHECK(tester OR developer)
);
