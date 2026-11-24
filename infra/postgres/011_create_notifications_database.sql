SELECT 'CREATE DATABASE notifications OWNER notifications' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'notifications')
\gexec
