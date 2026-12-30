#!/bin/sh
set -eu
umask 077
d=${SENTINEL_PRIVATE_CLUSTER:?private database required}
export GOPROXY=off DETECTION=hybrid INFERENCE_MODE=targeted HTTP_ADDR=127.0.0.1:18081
export LOCAL_KEYS="$(openssl rand -hex 24),$(openssl rand -hex 24)" INFERENCE_KEY="$(openssl rand -hex 24)"
mkdir -p .tmp
(cd backend && go build -o "$d/" ./cmd/sentinel ./cmd/console ./cmd/hold5)
for task in migrate seed policies; do "$d/sentinel" "$task"; done
pids=""
cleanup(){ for pid in $pids; do kill -CONT "$pid" 2>/dev/null || :; kill "$pid" 2>/dev/null || :; done; wait || :; }
trap cleanup EXIT
trap 'exit 0' INT TERM
.audioenv/bin/python -m uvicorn service:app --app-dir inference --host 127.0.0.1 --port 18082 --no-access-log >"$d/model.log" 2>&1 &
model=$!; pids="$model"
"$d/console" &
pids="$! $pids"
"$d/sentinel" worker >"$d/worker.log" 2>&1 &
pids="$! $pids"
for port in 18082 18081; do curl --noproxy '*' --retry 20 --retry-connrefused --retry-delay 1 -fs "http://127.0.0.1:$port/ready" >/dev/null; done
for pid in $pids; do kill -0 "$pid"; done
"$d/hold5" &
hold=$!; pids="$hold $pids"
.audioenv/bin/python -u scripts/demo5.py stale
wait "$hold"
"$d/sentinel" infer >"$d/infer.log" 2>&1 &
pids="$! $pids"
.audioenv/bin/python -u scripts/demo5.py seed
printf '%s\n' "$LOCAL_KEYS" > "$d/keys"
printf '%s\n' "$d" >.tmp/console5
echo 'Ready at http://127.0.0.1:18081'
while ! test -e "$d/stop"; do
 if test -e "$d/pause"; then kill -STOP "$model"; while test -e "$d/pause" && ! test -e "$d/stop"; do sleep .2; done; kill -CONT "$model"; fi
 sleep .2
done
