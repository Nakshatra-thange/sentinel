#!/bin/sh
set -eu
unset P31_LIVE INFERENCE_MODE LOCAL_REUSE DETECTION
export SERVICE_TIMINGS=$(mktemp /tmp/sentinel-verify31.XXXXXXXX)
echo "Temporary inference timings $SERVICE_TIMINGS"
make phase3-verify
