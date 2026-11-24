SELECT format('ALTER ROLE auth PASSWORD %L', :'auth_password')
\gexec
