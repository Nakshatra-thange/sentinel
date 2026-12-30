#!/bin/sh
set -eu
: "${P32_RESUME:?No authorized Gemini run. Use inference/resume32.py for offline inventory.}"
test "$P32_RESUME" = approved
export P31_LIVE=gemini
P32_ONLY=$(.audioenv/bin/python inference/resume32.py)
test -n "$P32_ONLY" || exit 0
if test "${P32_PROBE:-yes}" = yes;then P32_ONLY=${P32_ONLY%%,*};fi
export P32_ONLY
log=$(mktemp docs/verification/p32/resume-XXXXXXXX)
echo "Writing $log.txt"
sh scripts/review31.sh >"$log.txt" 2>&1
