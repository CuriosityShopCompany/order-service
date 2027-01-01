#!/bin/sh
set -eu
create_db() {
  psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" \
    --dbname "$POSTGRES_DB" \
    -v db="$1" -v role="$2" -v pass="$3" <<'SQL'
SELECT format('CREATE ROLE %I LOGIN PASSWORD %L',
              :'role', :'pass')
WHERE NOT EXISTS (SELECT 1 FROM pg_roles
                  WHERE rolname = :'role') \gexec
SELECT format('CREATE DATABASE %I OWNER %I',
              :'db', :'role')
WHERE NOT EXISTS (SELECT 1 FROM pg_database
                  WHERE datname = :'db') \gexec
SQL
}
create_db "$ORDER_DB_NAME" "$ORDER_DB_USER" "$ORDER_DB_PASSWORD"
