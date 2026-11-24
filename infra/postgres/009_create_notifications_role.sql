SELECT 'CREATE ROLE notifications LOGIN' WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'notifications')
\gexec
