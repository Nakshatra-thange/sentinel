# Run SENTINEL locally

## Prerequisites

Work from the project root. The verified machine has macOS on Apple silicon, 8 GiB RAM, Go 1.26.1, Python 3.12.10, PostgreSQL 17.5 tools, Node 24.10, npm, Chrome, Make, curl, OpenSSL, FFmpeg, Docker 28.3.2 with Compose and local model files. Allow several GB of disk for the model caches, database directories and verification. Stop other copies on ports 18081–18085. Keep Docker's configured PostgreSQL port free. Use synthetic data. No provider account, cloud access or new keys are needed.

For a fresh machine, first provision the pinned Go and Python dependencies, ONNX model, tokenizer, Whisper weights and synthetic clips as in the [voice setup](PHASE_3_RUNBOOK.md) and [model notes](MODEL_SELECTION.md). Dependency and weight downloads require separately available network access or local caches. The frozen manifest compares the exact environment including pip and Go versions. Do not replace it to suppress a difference. The native script prepends /Library/PostgreSQL/17/bin and otherwise uses PATH.

~~~sh
unset P31_LIVE P32_AUDIO P32_RESUME SERVICE4 FAULT4 DETECTION INFERENCE_MODE
export GOPROXY=off
(cd backend && go mod verify)
.audioenv/bin/python -m pip check
(cd frontend && npm install --offline --no-audit --no-fund --ignore-scripts)
make demo5
~~~

On this Mac offline npm install succeeded from cache. The lock has host-specific optional binaries. Offline npm ci failed resolving omitted foreign-platform optional packages. On an uncached platform provision dependencies and the correct native Rollup and esbuild packages before offline execution. No global Vite server is required.

## Open the console

Wait for the Ready message. Visit http://127.0.0.1:18081 in Chrome. In another local terminal from the repository root, run the following on macOS. The first line copies the temporary demo key without printing it. Paste into the key field and sign in. The second line clears the clipboard after pasting.

~~~sh
cut -d, -f1 "$(cat .tmp/console5)/keys" | pbcopy
printf '' | pbcopy
~~~

Use field 2 after signing out for the empty tenant. Avoid shared clipboards. Public example keys are replaced for this demo. The private cluster directory and key file stay outside the web root. Treat retained temporary directories as sensitive. The runner creates fresh data each time, with a socket-only database. It builds Go executables, runs migrate, seed and policies, starts Python inference on 18082, the HTTP console and conversation/deadline loops, deliberately holds one real job during correction, then starts ordinary inference. Recorded and alternative replay run on demand in the API. There is no extra replay daemon. Go serves the built frontend. All components run on the host.

## Operate and recover

Follow the [demo](DEMO_SCRIPT.md). In the monitor, New correction demo appends a fresh call and pauses at the partial. Wait for PROVISIONAL, then finalize. Disconnect SSE pauses observation. Reconnect refreshes and resumes from the cursor. Switching pages closes the stream. History can recover a selection. A closed call with uncertain classifications can remain unsettled.

For the private runner only, create the pause file to suspend its own Python service. Wait through one diagnostics refresh. Move it away to resume. Use the last command to stop the entire disposable session. Ctrl-C also exits the runner.

~~~sh
d=$(cat .tmp/console5)
touch "$d/pause"
mv "$d/pause" "$d/resumed"
touch "$d/stop"
~~~

Test sign-in failures with a wrong key. For startup failures check the private model.log, worker.log and infer.log, free ports, native tools, disk space and model integrity. A paused or overloaded model may leave failed jobs after retry exhaustion. Inspect Infrastructure and compliance status. Do not mark jobs complete manually or replay them against different metadata. A blocked replay requires original history. Rerunning the demo gives a fresh cluster and credentials. No ordinary conversations are deleted.

## Verification

Run browser tests only against this private demo, while it is running. They append one synthetic example, switch tenants and briefly pause the model. Set CHROME to the local Chromium executable if the macOS Chrome path differs.

~~~sh
(cd frontend && npm run browser)
~~~

Stop the demo before running the complete serial wrapper. It starts a separate private demo and tests it. It also refreshes verification screenshots. Preserve archived screenshots separately before rerunning if needed.

~~~sh
make verify5
~~~

Individual steps follow. The offline research reproduction writes fresh raw outputs under a new temporary path and compares decisions, tables and dashboard data. Model durations vary. Never overwrite the sealed v1 files.

~~~sh
make verify4
sh scripts/reproduce5.sh
(cd frontend && npm test && npm run build)
.audioenv/bin/python scripts/audit5.py
~~~

The standard regression already includes the Docker path. For a separate Docker database restart and persistence check use the command below. Only PostgreSQL runs in Compose. API, workers and tests stay on the host. Native and Docker paths must run serially. See [backend operations](PHASE_4_RUNBOOK.md) for persistent setup and recovery. The seeded interactive demo deliberately targets only a new native database.

~~~sh
sh scripts/docker31.sh
~~~
