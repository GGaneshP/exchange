#!/bin/sh
# Local development Postgres only; passwords come from container environment.
set -eu
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<'SQL'
\getenv health_password QBIT_DB_HEALTH_PASSWORD
create role qbit_health login password :'health_password';
grant connect on database qbit to qbit_health;
SQL
