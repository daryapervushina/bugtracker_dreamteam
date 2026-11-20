CREATE INDEX notifications_unread ON notifications(team_id,user_id) WHERE read_at IS NULL;
