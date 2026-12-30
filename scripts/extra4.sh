#!/bin/sh
set -eu
: "${SENTINEL_PRIVATE_CLUSTER:?}"
unset P31_LIVE P32_RESUME P32_AUDIO
export INFERENCE_MODE=local_model LOCAL_REUSE=1 INFERENCE_KEY=$(openssl rand -hex 24)
.audioenv/bin/python -m uvicorn service:app --app-dir inference --host 127.0.0.1 --port 18082 --no-access-log &
pid=$!
trap 'kill "$pid" 2>/dev/null || true;wait "$pid" || true' EXIT
curl -fsS --retry 30 --retry-delay 1 --retry-connrefused http://127.0.0.1:18082/ready
kill -0 "$pid"
make paced31
