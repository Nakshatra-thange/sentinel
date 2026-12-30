#!/bin/sh
set -eu
export INFERENCE_MODE=local_model
export INFERENCE_KEY=$(openssl rand -hex 24)
.audioenv/bin/python -m uvicorn service:app --app-dir inference --host 127.0.0.1 --port 18082 --no-access-log >"${SERVICE_TIMINGS:-/tmp/sentinel-service-$$.jsonl}" &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
curl -fsS --retry 15 --retry-delay 1 --retry-connrefused http://127.0.0.1:18082/ready
kill -0 "$pid"
echo
sh scripts/native.sh make phase3-test real
