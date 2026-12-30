#!/bin/sh
set -eu
export INFERENCE_MODE=gemini
export INFERENCE_KEY=$(openssl rand -hex 24)
.audioenv/bin/python -m uvicorn providers31:app --app-dir inference --host 127.0.0.1 --port 18085 --no-access-log &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
curl -fsS --retry 15 --retry-delay 1 --retry-connrefused http://127.0.0.1:18085/ready
kill -0 "$pid"
echo
sh scripts/native.sh make review31
