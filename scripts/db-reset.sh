#!/bin/sh
set -eu

# Same settings as the server. The password is not URL-escaped here, so if it has
# special characters, set DATABASE_URL and TEST_DATABASE_URL instead.
SERVER_URL=postgres://${POSTGRES_USER:-postgres}:${POSTGRES_PASSWORD:-postgres}@${POSTGRES_HOST:-localhost}:${POSTGRES_PORT:-5432}
DEFAULT_DEV_URL=$SERVER_URL/fitball?sslmode=${POSTGRES_SSLMODE:-disable}
DEFAULT_TEST_URL=$SERVER_URL/fitball_test?sslmode=${POSTGRES_SSLMODE:-disable}
TARGET=${1:-fitball}

if [ "$#" -gt 1 ]; then
  echo 'usage: db-reset.sh [fitball|fitball_test]' >&2
  exit 1
fi

case $TARGET in
  fitball) DATABASE_URL=${DATABASE_URL:-$DEFAULT_DEV_URL} ;;
  fitball_test) DATABASE_URL=${TEST_DATABASE_URL:-$DEFAULT_TEST_URL} ;;
  *) echo 'db-reset: refusing unrecognized target; use fitball or fitball_test' >&2; exit 1 ;;
esac

if ! command -v psql >/dev/null 2>&1; then
  echo 'db-reset: psql is required; install PostgreSQL client tools.' >&2
  exit 1
fi

case $DATABASE_URL in
  postgres://*/*|postgresql://*/*) ;;
  *) echo 'db-reset: invalid PostgreSQL URL' >&2; exit 1 ;;
esac
without_scheme=${DATABASE_URL#*://}
authority=${without_scheme%%/*}
database_with_query=${without_scheme#*/}
database_name=${database_with_query%%\?*}
host_port=${authority##*@}

[ "$database_name" = "$TARGET" ] || {
  echo "db-reset: URL database must exactly match $TARGET" >&2
  exit 1
}
case $host_port in
  localhost|localhost:*|127.0.0.1|127.0.0.1:*|'[::1]'|'[::1]':*) ;;
  *) echo 'db-reset: refusing non-local database host' >&2; exit 1 ;;
esac

base=${DATABASE_URL%%/"$database_name"*}
[ "$base" != "$DATABASE_URL" ] || {
  echo 'db-reset: could not derive administration connection' >&2
  exit 1
}
ADMIN_URL=$base/postgres
case $DATABASE_URL in
  *\?*) ADMIN_URL=$ADMIN_URL'?'"${DATABASE_URL#*\?}" ;;
esac

echo "db-reset: recreating local database $database_name"
psql "$ADMIN_URL" -v ON_ERROR_STOP=1 -v db_name="$database_name" <<'SQL'
SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = :'db_name' AND pid <> pg_backend_pid();
SQL
psql "$ADMIN_URL" -v ON_ERROR_STOP=1 -v db_name="$database_name" <<'SQL'
SELECT format('DROP DATABASE IF EXISTS %I', :'db_name') \gexec
SELECT format('CREATE DATABASE %I', :'db_name') \gexec
SQL
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -c 'GRANT ALL ON SCHEMA public TO CURRENT_USER;'
