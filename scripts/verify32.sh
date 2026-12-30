#!/bin/sh
set -eu
unset P32_AUDIO P32_RESUME P31_LIVE INFERENCE_MODE LOCAL_REUSE DETECTION
sh scripts/regression31.sh
sh scripts/restart31.sh
AUDIO31=local,sarvam2 sh scripts/native.sh make audio31
(cd backend && COMPARE31=1 go test -count=1 -v ./internal/integration -run '^TestCompare31$')
sh scripts/native.sh make repair32 audio32
make quality32
sh scripts/docker31.sh
