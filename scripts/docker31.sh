#!/bin/sh
set -eu
export COMPOSE_PROJECT_NAME="sentinel31check$$"
docker compose config --quiet
docker compose up -d --wait db
trap 'docker compose stop db' EXIT
docker compose exec -T db pg_isready -U sentinel
set -a
. ./.env.example
set +a
export SENTINEL_PRIVATE_CLUSTER=$(mktemp -d /tmp/sentinel31.XXXXXX)
make migrate seed policies process-smoke phase3-test
count(){ docker compose exec -T db psql -U sentinel -d sentinel -Atc 'select count(*) from journal'; }
n=$(count)
echo "before restart $n"
test "$n" = 60
docker compose restart db
docker compose up -d --wait db
test "$(count)" = "$n"
echo "after restart $(count)"
sed "s/-seed 284/-seed 285/" scripts/process-smoke.sh >"$SENTINEL_PRIVATE_CLUSTER/second.sh"
sh "$SENTINEL_PRIVATE_CLUSTER/second.sh"
test "$(count)" = 120
echo "after second smoke $(count)"
