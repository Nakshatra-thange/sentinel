#!/bin/sh
set -eu
: "${SENTINEL_PRIVATE_CLUSTER:?use scripts/native.sh}"
dir="$SENTINEL_PRIVATE_CLUSTER"
(cd backend && go build -o "$dir/service" ./cmd/sentinel && go build -o "$dir/eventgen" ./cmd/eventgen)
"$dir/service" migrate
"$dir/service" seed
"$dir/service" api &
api=$!
trap 'kill "$api" 2>/dev/null || true' EXIT
curl --silent --fail --retry 10 --retry-connrefused --retry-delay 1 "http://$HTTP_ADDR/ready"
kill -0 "$api"
"$dir/service" worker &
worker=$!
trap 'kill "$api" "$worker" 2>/dev/null || true' EXIT
"$dir/eventgen" -mode concurrent -events 60 -conversations 6 -retries 12 -seed 284
kill -TERM "$worker" "$api"
wait "$worker"
wait "$api"
trap - EXIT
echo 'API and worker exited cleanly'
