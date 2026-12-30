#!/bin/sh
set -eu
export GOPROXY=off PYTHONHASHSEED=1729 PYTHONPATH=inference
.audioenv/bin/python research/freeze.py
(cd research/v1 && shasum -a 256 -c cases.sha256 && shasum -a 256 -c outputs.sha256)
d=$(mktemp -d /tmp/sentinel-eval.XXXXXXXX)
mkdir -p "$d/research/v1" "$d/docs" "$d/frontend/public"
cp research/v1/cases.psv research/v1/provenance.json research/v1/manifest.sha256 "$d/research/v1/"
cp research/score.py "$d/research/"
ln -s "$PWD/docs/verification" "$d/docs/verification"
.audioenv/bin/python "$d/research/score.py"
(cd backend && go run ./cmd/evaluate <"$d/research/v1/raw.jsonl" >"$d/research/v1/predictions.jsonl")
cmp "$d/research/v1/predictions.jsonl" research/v1/predictions.jsonl
base=$PWD
(cd "$d" && "$base/.audioenv/bin/python" "$base/research/stats.py")
for file in research/v1/results.json research/v1/schedules.json frontend/public/results-v1.json docs/FINAL_EVALUATION_RESULTS.md; do cmp "$d/$file" "$file"; done
echo "Predictions, schedules, analysis, dashboard and report match. Fresh timings in $d"
