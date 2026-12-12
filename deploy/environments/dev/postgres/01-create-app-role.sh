#!/bin/sh
set -eu

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
  DO \$\$
  BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'simrs_app') THEN
      EXECUTE format('CREATE ROLE simrs_app WITH NOSUPERUSER NOBYPASSRLS NOCREATEDB LOGIN PASSWORD %L', '${PG_APP_PASSWORD}');
    END IF;
  END
  \$\$;
EOSQL
