#!/bin/sh
set -eu
: "${SENTINEL_PRIVATE_CLUSTER:?disposable DB required}"
export INFERENCE_KEY=$(openssl rand -hex 24)
export INFERENCE_MODE=targeted DETECTION=hybrid
dir="$SENTINEL_PRIVATE_CLUSTER"
(cd backend && go build -o "$dir/server" ./cmd/sentinel)
for cmd in migrate seed policies;do "$dir/server" "$cmd";done
pids=""
cleanup(){ for pid in $pids;do kill "$pid" 2>/dev/null || true;done; wait || true; }
trap cleanup EXIT
.audioenv/bin/python -m uvicorn service:app --app-dir inference --host 127.0.0.1 --port 18082 --no-access-log &
model=$!
pids="$model"
for cmd in api worker infer;do "$dir/server" "$cmd" & pids="$pids $!";done
for port in 18081 18082; do curl -fsS --retry 30 --retry-connrefused --retry-delay 1 http://127.0.0.1:$port/ready;echo;done
for pid in $pids;do kill -0 "$pid";done
.audioenv/bin/python inference/continuous32.py
