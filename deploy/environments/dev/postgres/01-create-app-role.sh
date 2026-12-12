#!/bin/sh
set -eu

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" -v app_pw="$PG_APP_PASSWORD" <<-EOSQL
  SELECT CASE
    WHEN NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'simrs_app')
    THEN format('CREATE ROLE simrs_app WITH NOSUPERUSER NOBYPASSRLS NOCREATEDB LOGIN PASSWORD %L', :'app_pw')
  END AS stmt
  \gexec
EOSQL
