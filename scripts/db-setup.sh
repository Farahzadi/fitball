#!/bin/sh
set -eu

# Same settings as the server. The password is not URL-escaped here, so if it has
# special characters, set DATABASE_URL and TEST_DATABASE_URL instead.
SERVER_URL=postgres://${POSTGRES_USER:-postgres}:${POSTGRES_PASSWORD:-postgres}@${POSTGRES_HOST:-localhost}:${POSTGRES_PORT:-5432}
DEFAULT_DEV_URL=$SERVER_URL/fitball?sslmode=${POSTGRES_SSLMODE:-disable}
DEFAULT_TEST_URL=$SERVER_URL/fitball_test?sslmode=${POSTGRES_SSLMODE:-disable}
DATABASE_URL=${DATABASE_URL:-$DEFAULT_DEV_URL}
TEST_DATABASE_URL=${TEST_DATABASE_URL:-$DEFAULT_TEST_URL}

if ! command -v psql >/dev/null 2>&1; then
  echo 'db-setup: psql is required; install PostgreSQL client tools.' >&2
  exit 1
fi

validate_url() {
  url=$1
  expected_name=$2
  case $url in
    postgres://*/*|postgresql://*/*) ;;
    *) echo "db-setup: invalid PostgreSQL URL for $expected_name" >&2; return 1 ;;
  esac

  without_scheme=${url#*://}
  authority=${without_scheme%%/*}
  database_with_query=${without_scheme#*/}
  database_name=${database_with_query%%\?*}
  host_port=${authority##*@}

  [ "$database_name" = "$expected_name" ] || {
    echo "db-setup: only local fitball and fitball_test databases are supported" >&2
    return 1
  }
  case $host_port in
    localhost|localhost:*|127.0.0.1|127.0.0.1:*|'[::1]'|'[::1]':*) ;;
    *) echo 'db-setup: refusing non-local database host' >&2; return 1 ;;
  esac
}

admin_url() {
  url=$1
  database_name=$2
  base=${url%%/"$database_name"*}
  if [ "$base" = "$url" ]; then
    echo 'db-setup: could not derive administration connection' >&2
    return 1
  fi
  result=$base/postgres
  case $url in
    *\?*) result=$result'?'"${url#*\?}" ;;
  esac
  printf '%s\n' "$result"
}

create_database() {
  url=$1
  name=$2
  admin=$(admin_url "$url" "$name")
  echo "db-setup: ensuring local database $name exists"
  psql "$admin" -v ON_ERROR_STOP=1 -v db_name="$name" <<'SQL'
SELECT format('CREATE DATABASE %I', :'db_name')
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = :'db_name') \gexec
SQL
  psql "$url" -v ON_ERROR_STOP=1 -c 'GRANT ALL ON SCHEMA public TO CURRENT_USER;'
}

validate_url "$DATABASE_URL" fitball
validate_url "$TEST_DATABASE_URL" fitball_test
create_database "$DATABASE_URL" fitball
create_database "$TEST_DATABASE_URL" fitball_test
