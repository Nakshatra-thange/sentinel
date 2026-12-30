#!/bin/sh
set -eu
: "${SENTINEL_PRIVATE_CLUSTER:?}"
export INTEGRATION=1 P4=1
case "${1:-}" in ""|*[!a-zA-Z0-9_-]*) echo "Use a new alphanumeric TAG"; exit 2;; esac
dir="$PWD/docs/verification/p4/$1"
test ! -e "$dir" || { echo "Choose a fresh TAG"; exit 2; }
mkdir -p "$dir"
cd backend
go test -c -o "$dir/probe" ./internal/integration
cd internal/integration
"$dir/probe" -test.v -test.run '^TestProfile4$' -test.count=5 >"$dir/runs.txt"
"$dir/probe" -test.v -test.run 'TestProfile4|TestCorrect4' -test.cpuprofile="$dir/cpu" -test.memprofile="$dir/heap" -test.blockprofile="$dir/block" -test.mutexprofile="$dir/mutex" -test.trace="$dir/trace" >"$dir/profile.txt"
for p in cpu heap block mutex;do go tool pprof -top -nodecount=20 "$dir/probe" "$dir/$p" >"$dir/$p.txt";done
go tool pprof -top -alloc_space "$dir/probe" "$dir/heap" >"$dir/alloc.txt"
