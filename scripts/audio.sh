#!/bin/sh
set -eu
: "${SENTINEL_PRIVATE_CLUSTER:?run via scripts/native.sh}"
dir="$SENTINEL_PRIVATE_CLUSTER"
(cd backend && go build -o "$dir/sentinel" ./cmd/sentinel)
"$dir/sentinel" migrate
"$dir/sentinel" seed
"$dir/sentinel" policies
"$dir/sentinel" api &
api=$!
trap 'kill "$api" 2>/dev/null || true' EXIT
base="http://$HTTP_ADDR"
curl -fsS --retry 8 --retry-delay 1 --retry-connrefused "$base/ready"
kill -0 "$api"
"$dir/sentinel" worker &
worker=$!
trap 'kill "$api" "$worker" 2>/dev/null || true' EXIT
.audioenv/bin/python inference/asr.py datasets/audio/example.wav > "$dir/result.json"
cat "$dir/result.json"
.audioenv/bin/python inference/replay.py < "$dir/result.json"
kill -TERM "$worker" "$api"
wait "$worker"
wait "$api"
trap - EXIT
