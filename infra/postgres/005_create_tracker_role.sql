SELECT 'CREATE ROLE tracker LOGIN' WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'tracker')
\gexec
