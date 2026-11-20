CREATE TABLE notification_sequences (
    team_id uuid NOT NULL,
    user_id uuid NOT NULL,
    value bigint NOT NULL,
    PRIMARY KEY(team_id, user_id)
);
