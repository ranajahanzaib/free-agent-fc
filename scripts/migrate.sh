#!/bin/sh
set -eu
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 <<'SQL'
CREATE TABLE IF NOT EXISTS schema_migrations(version text PRIMARY KEY);
SQL
for file in db/migrations/*.sql; do
 version=$(basename "$file")
 if [ "$(psql "$DATABASE_URL" -At -c "SELECT count(*) FROM schema_migrations WHERE version='$version'")" = 0 ]; then
  { cat "$file"; echo "INSERT INTO schema_migrations VALUES ('$version');"; } | psql "$DATABASE_URL" -1 -v ON_ERROR_STOP=1
 fi
done
