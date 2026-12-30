#!/bin/sh
set -eu
export INFERENCE_KEY=$(openssl rand -hex 24)
export INFERENCE_MODE=local_model LOCAL_REUSE=1 PROFILE31=1
dir=${OUT32:-docs/verification/p32}
mkdir -p "$dir"
.audioenv/bin/python -m uvicorn service:app --app-dir inference --host 127.0.0.1 --port 18082 --no-access-log >"$dir/service.jsonl" &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
curl -fsS --retry 30 --retry-delay 1 --retry-connrefused http://127.0.0.1:18082/ready
kill -0 "$pid"
for run in "${@}";do
 export RATE32=$run DIVERSITY32=$run
 (while kill -0 "$pid" 2>/dev/null;do ps -p "$pid" -o %cpu=,rss= || break;sleep .5;done) >"$dir/$run-resource.txt" &
 mon=$!
 case "$run" in
  repeated|mixed|unique) target=burst32;;
  *) target=rate32;;
 esac
 sh scripts/native.sh make "$target" >"$dir/$run.txt" 2>&1
 kill "$mon" || true
 echo "$run passed"
done
