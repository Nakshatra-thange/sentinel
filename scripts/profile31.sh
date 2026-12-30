#!/bin/sh
set -eu
export INFERENCE_KEY=$(openssl rand -hex 24)
export INFERENCE_MODE=local_model
export PROFILE31=1
.audioenv/bin/python -m uvicorn service:app --app-dir inference --host 127.0.0.1 --port 18082 --no-access-log >"docs/verification/p31/$1-service.jsonl" &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
curl -fsS --retry 18 --retry-delay 1 --retry-connrefused http://127.0.0.1:18082/ready
kill -0 "$pid"
echo
(while kill -0 "$pid" 2>/dev/null; do ps -p "$pid" -o %cpu=,rss= || break; sleep .5; done) >"docs/verification/p31/$1-resource.txt" &
sh scripts/native.sh make profile31
