SELECT 'CREATE DATABASE tracker OWNER tracker' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'tracker')
\gexec
