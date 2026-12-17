-- Run once per cluster as a superuser:
--   psql -d postgres -v password="'<generated password>'" -f create-backup-role.sql
-- Then record the password in the PGPASSFILE of the backup user.
-- BYPASSRLS is needed for complete dumps of tables with row-level security.
CREATE ROLE superso_backup LOGIN BYPASSRLS NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD :password;
GRANT pg_read_all_data TO superso_backup;
