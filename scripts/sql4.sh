#!/bin/sh
set -eu
: "${SENTINEL_PRIVATE_CLUSTER:?}"
test "$PG_PROFILE4" = 1
export INTEGRATION=1 P4=1
out=${OUT4:-$(mktemp -d /tmp/sentinel4sql.XXXXXXXX)}
mkdir -p "$out"
echo "$out"
psql "$DATABASE_URL" -X -v ON_ERROR_STOP=1 -c 'create extension pg_stat_statements'
for tag in before final;do
 bin="$PWD/docs/verification/p4/$tag/probe"
 psql "$DATABASE_URL" -X -v ON_ERROR_STOP=1 -c 'select pg_stat_statements_reset()'
 (cd backend/internal/integration && "$bin" -test.v -test.run '^TestProfile4$') >"$out/$tag.log"
 psql "$DATABASE_URL" -X --csv -v ON_ERROR_STOP=1 -c "select calls, round(total_exec_time::numeric,3) total_ms, round(mean_exec_time::numeric,4) avg_ms, rows,shared_blks_hit,shared_blks_read,wal_bytes,left(regexp_replace(query,'[[:space:]]+',' ','g'),120) statement from pg_stat_statements where lower(query) ~ '^(insert|update|select|with|commit)' order by total_exec_time desc limit 60" >"$out/$tag.csv"
done
