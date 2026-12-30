#!/bin/sh
set -eu
unset SERVICE4 P32_AUDIO P31_LIVE P32_RESUME P32_ONLY DETECTION INFERENCE_MODE SCALE4 SOAK4 REAL_NLI RATE32 P4 FAULT4 LOCAL_REUSE
d=${VERIFY4_OUT:-$(mktemp -d /tmp/sentinel4verify.XXXXXXXX)}
mkdir -p "$d"
echo "Verification output $d"
run(){
 name=$1;shift
 result=0
 "$@" >"$d/$name.txt" 2>&1 || result=$?
 printf '%s exit=%d\n' "$*" "$result" | tee -a "$d/status.txt"
 if [ "$result" -ne 0 ];then tail -12 "$d/$name.txt" |cut -c1-200; exit "$result";fi
}
run static sh -c 'cd backend && test -z "$(gofmt -l cmd internal)" && go vet ./... && go build ./...'
run replay sh scripts/native.sh make replay4
run timing env TRACE4=1 sh scripts/native.sh make timing4
run dense sh scripts/native.sh make dense4
run acceptance sh scripts/native.sh make accept4
run failures env TRACE4=1 sh scripts/native.sh make faults4
run service env TRACE4=1 sh scripts/native.sh make service4
run regression make verify32
run pipeline env TRACE4=1 sh scripts/native.sh make audio32
run quality make quality32
run comparison sh -c 'grep "^QUALITY|" "$1" >"$2/rows";grep "^QUALITY|" docs/verification/p32/quality.txt >"$2/expected";cmp "$2/rows" "$2/expected"' sh "$d/quality.txt" "$d"
