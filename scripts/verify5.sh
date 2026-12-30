#!/bin/sh
set -eu
d=$(mktemp -d /tmp/sentinel-check.XXXXXXXX)
echo "Verification directory $d"
export GOPROXY=off VERIFY4_OUT="$d/backend"
make verify4
sh scripts/reproduce5.sh
(cd frontend && npm test && npm run build)
sh scripts/native.sh make console5 >"$d/demo.log" 2>&1 &
pid=$!
for i in $(seq 1 120); do
 if grep -q '^Ready at' "$d/demo.log"; then break; fi
 kill -0 "$pid"
 sleep 1
done
if ! grep -q '^Ready at' "$d/demo.log"; then echo "Startup failed, see $d/demo.log"; exit 1; fi
root=$(cat .tmp/console5)
trap 'touch "$root/stop"; wait "$pid"' EXIT
(cd frontend && npm run browser)
.audioenv/bin/python scripts/audit5.py
