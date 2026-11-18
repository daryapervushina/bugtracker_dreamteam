CREATE INDEX uploads_cleanup ON uploads(expires_at) WHERE status IN('UPLOADING','READY','DELETING');
