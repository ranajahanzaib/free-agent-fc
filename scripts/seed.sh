#!/bin/sh
set -eu
: "${DATABASE_URL:?Set DATABASE_URL}"
city=${CITY_NAME:-London}
{ echo "SELECT set_config('freeagent.city', :'city', false);"; cat db/seed.sql; } | psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -v city="$city" -1
