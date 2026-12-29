#!/bin/sh
set -eu

if [ -z "${DATABASE_URL:-}" ]; then
  PGDATA="${PGDATA:-/var/lib/cal-postgres}"
  LOCAL_PGPORT="${LOCAL_PGPORT:-55432}"

  if [ ! -s "$PGDATA/PG_VERSION" ]; then
    mkdir -p "$PGDATA"
    initdb -D "$PGDATA" -U postgres --auth=trust --encoding=UTF8 --locale=C
  fi

  pg_ctl -D "$PGDATA" \
    -l /tmp/cal-postgres.log \
    -o "-c listen_addresses=127.0.0.1 -p $LOCAL_PGPORT -k /tmp" \
    -w start

  DATABASE_URL="postgres://postgres@127.0.0.1:${LOCAL_PGPORT}/postgres?sslmode=disable"
  export DATABASE_URL

  cleanup() {
    pg_ctl -D "$PGDATA" -m fast stop >/dev/null 2>&1 || true
  }
  trap cleanup EXIT INT TERM

  /app/app "$@" &
  app_pid=$!
  wait "$app_pid"
  exit $?
fi

exec /app/app "$@"
