#!/bin/sh
# Run from repository root. Never operate on an existing cluster.
set -eu
export PATH="/Library/PostgreSQL/17/bin:$PATH"
dir=$(mktemp -d /tmp/sentinel.XXXXXXXX)
echo "Private cluster: $dir"
initdb -D "$dir/db" -U sentinel --auth-local=trust --auth-host=reject --encoding=UTF8 --locale=C >/dev/null
printf "track_commit_timestamp = on\nlisten_addresses = ''\nunix_socket_directories = '%s'\n" "$dir" >> "$dir/db/postgresql.conf"
if test "${PG_PROFILE4:-0}" = 1; then
 printf "shared_preload_libraries = 'pg_stat_statements'\npg_stat_statements.track = 'all'\n" >> "$dir/db/postgresql.conf"
fi
pg_ctl -D "$dir/db" -l "$dir/server.log" -o "-k $dir -h ''" -w start
trap 'pg_ctl -D "$dir/db" -m fast -w stop || true' EXIT
export SENTINEL_PRIVATE_CLUSTER="$dir"
export DATABASE_URL="postgres://sentinel@/postgres?host=$dir&sslmode=disable"
"$@"
