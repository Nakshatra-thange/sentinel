#!/bin/sh
set -eu
export INFERENCE_KEY=$(openssl rand -hex 24)
dir=${OUT4:-$(mktemp -d /tmp/sentinel4scale.XXXXXXXX)}
echo "Scale output $dir"
mkdir -p "$dir"
for mode in "$@";do
 (
 export SCALE4=$mode INFERENCE_MODE=$mode LOCAL_REUSE=0
 case "$mode" in
 fixture|local_model)
 .audioenv/bin/python -m uvicorn service:app --app-dir inference --host 127.0.0.1 --port 18082 --no-access-log >"$dir/$mode.jsonl" &
 pid=$!
 trap 'kill "$pid" 2>/dev/null || true;wait "$pid" || true' EXIT
 curl -fsS --retry 30 --retry-connrefused --retry-delay 1 http://127.0.0.1:18082/ready
 kill -0 "$pid";;
 esac
 sh scripts/native.sh make scale4 >"$dir/$mode.txt" 2>&1
 )
done
