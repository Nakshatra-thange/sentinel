# Phase 5 command ledger

All commands start at repository root except explicitly grouped subshells. Streams were redirected to the named logs in this directory. Exit codes refer to completed runs. The complete nested commands and flags for the Go, Docker, Python and recorded audio suites are in [status](closure/status.txt) and [regression](closure/regression.txt). No paid targets.

|Command|Exit|Evidence|
|---|---:|---|
|VERIFY4_OUT=docs/verification/p5/baseline make verify4|0|baseline.log|
|.audioenv/bin/python research/freeze.py freeze|0|One-time operation, manifest already sealed. Do not repeat|
|python3 research/provenance.py|0|research/v1/provenance.json|
|PYTHONHASHSEED=1729 PYTHONPATH=inference .audioenv/bin/python research/score.py|0|model.exit, raw.jsonl|
|(cd backend && GOPROXY=off go run ./cmd/evaluate <../research/v1/raw.jsonl >../research/v1/predictions.jsonl)|0|evaluate.exit|
|python3 research/stats.py|0|results.json, schedules.json, Markdown and frontend copy|
|VERIFY4_OUT=docs/verification/p5/final make verify4|0|final.log|
|VERIFY4_OUT=docs/verification/p5/closure make verify4|0|closure.log|
|sh scripts/reproduce5.sh|0|reproduce.log|
|(cd .tmp/npm-check && npm ci --offline --ignore-scripts --no-audit --no-fund)|1|npm.log, scratch copy of frontend manifests|
|(cd .tmp/npm-check && npm install --offline --no-audit --no-fund --ignore-scripts)|0|install.log|
|(cd frontend && npm run build)|0|build.log|
|(cd frontend && npm test)|0|unit.log|
|sh scripts/native.sh make console5|0|demo-first.log|
|make demo5|0|demo.log|
|(cd frontend && npm run browser)|0, 1, 0|browser-first.log, browser-race.log, browser.log|
|make verify5 first attempt|2|combined-first.log|
|DENSE_IDLE_TEST=1 sh scripts/native.sh make dense4|0|idle.log|

The aggregate rerun writes combined.log and combined.exit. A successful wrapper runs make verify4, sh scripts/reproduce5.sh, npm test, npm run build, the private native demo, npm run browser and .audioenv/bin/python scripts/audit5.py in sequence. The demo exit trap stops only its own processes.

Skipped intentionally: external provider calls, independent human adjudication, real customer audio, new live streaming tests, hosted deployment, foreign-platform dependency installation, long soaks, accessibility certification and Mermaid rendering. Broad scale experiments are historical. Local checks cover diagram fences and balanced delimiters only.

Run python3 research/inventory.py to reproduce the supplementary language and historical overlap inventory (exit 0). The generic suite reported 18 conditional skips. Their individual names and any separate PASS entries are retained in [the skip reconciliation](skips.txt). Child-process fixtures also run as subprocesses without independent PASS lines. No missing PASS is treated as a new experimental result.

Final rerun with GOPROXY=off, make verify5 exited **0**. [Combined output](combined.log) • [Exit code](combined.exit) • [Stage results](aggregate/status.txt) • [Raw regression](aggregate/regression.txt) • [Private demo and shutdown](aggregate-demo.log). The forced idle test was separate. The local Python lint and manifest comparison also passed (analysis-check.log). The first scan identified a packed literal sequence in three historical Go binaries. Only that exact Mach-O probe sequence is excluded by digest from the pattern check. Exact local secret comparisons still cover every byte.
