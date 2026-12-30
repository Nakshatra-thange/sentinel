#!/bin/sh
set -eu
export INFERENCE_KEY=$(openssl rand -hex 24)
export INFERENCE_MODE=local_model
export RECOVERY31=$(mktemp -d /tmp/sentinel-recovery.XXXXXXXX)
launch(){
 .audioenv/bin/python -m uvicorn service:app --app-dir inference --host 127.0.0.1 --port 18082 --no-access-log &
 pid=$!
 trap 'kill "$pid" 2>/dev/null || true' EXIT
 curl -fsS --retry 25 --retry-delay 1 --retry-connrefused http://127.0.0.1:18082/ready
 kill -0 "$pid"
}
await_file(){
 n=0
 while ! test -e "$RECOVERY31/$1"; do
   n=$((n+1))
   test "$n" -lt 300 || exit 1
   sleep .1
 done
}
launch
sh scripts/native.sh make recovery31 &
gate=$!
await_file claimed
kill -TERM "$pid"
wait "$pid" || test "$?" = 143
trap - EXIT
touch "$RECOVERY31/offline"
await_file retry
launch
touch "$RECOVERY31/online"
wait "$gate"
