CREATE INDEX outbox_pending ON outbox(sequence) WHERE delivered_at IS NULL;
