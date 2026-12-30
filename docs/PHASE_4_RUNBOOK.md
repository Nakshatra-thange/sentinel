# Phase 4 operator runbook

Run from repository root. Use the [Phase 3 setup](PHASE_3_RUNBOOK.md) with locally provisioned weights, .audioenv, the synthetic clips and saved provider observations. Use Go, Python, PostgreSQL 17 tools, Docker Compose with its image already local and free loopback ports 18081 and 18082. No external keys are required. Do not run billable provider targets. Native tests create private socket-only clusters. The fault suite stops and restarts its own cluster. Do not run the suite against a shared database.

## Verification

```sh
unset P31_LIVE P32_AUDIO P32_RESUME SERVICE4 FAULT4 INFERENCE_MODE DETECTION
make verify4
sh scripts/native.sh make replay4
sh scripts/native.sh make accept4
sh scripts/native.sh make dense4
TRACE4=1 sh scripts/native.sh make timing4
TRACE4=1 sh scripts/native.sh make faults4
TRACE4=1 sh scripts/native.sh make service4
sh scripts/native.sh sh scripts/extra4.sh
make quality32
sh scripts/docker31.sh
```

Run serially. The first command group covers the full regression, including Docker, plus the new tests. The remaining commands demonstrate individual gates and the older paced experiment. [Archived suite statuses](verification/p4/closure/status.txt) and [additional commands](verification/p4/status4.txt) identify executed steps. verify4 prints a fresh evidence location. The fixture service failure was also run separately. The scripts stop private servers, retaining their temporary directories for diagnosis. Check free space between suites. Docker verification uses a separate project and stops the container.

## Performance and scaling

```sh
tag=trial_$(date +%s)
sh scripts/native.sh make profile4 TAG="$tag"
trial=$(mktemp -d)
PG_PROFILE4=1 OUT4="$trial/sql" sh scripts/native.sh make sql4
LONG32=1 OUT32="$trial/inference" sh scripts/bench32.sh repeated mixed unique 10 15 20
OUT4="$trial/scale" sh scripts/scale4.sh deterministic recorded fixture local_model
SOAK4=1 OUT4="$trial/soak" sh scripts/scale4.sh local_model fixture deterministic
python3 scripts/report4.py profile
python3 scripts/report4.py bench
python3 scripts/report4.py scale
python3 scripts/audit4.py
```

TAG must be new. profile4 stores its binary, CPU, heap, mutex, blocking and runtime trace files in docs/verification/p4/TAG. sql4 deliberately runs the archived before and final macOS arm64 probes with pg_stat_statements in a disposable cluster. Only run trusted binaries. On another architecture build a native profile and adapt probe paths. The historical source tree is not reconstructed. Report commands summarize the fixed archive. Read new trial logs directly or point the report script's D at a separate copy matching that directory layout.

## Replay and diagnostics

With the API running, set BASE to the loopback origin, CID to a tenant-owned conversation UUID and KEY privately to its local bearer. Use a recorded Phase 4 conversation. Substitute an actually published S1 version for 2. Threshold replay needs compatible scores. The executable replay4 tests create the required synthetic conditions automatically.

```sh
BASE=http://127.0.0.1:18081
sentinel_read4(){ curl -fsS -H "Authorization: Bearer $KEY" "$BASE/v1/$1"; }
sentinel_replay4(){ curl -sS -H "Authorization: Bearer $KEY" -H 'Content-Type: application/json' -d "$1" "$BASE/v1/conversations/$CID/replays"; }
sentinel_replay4 '{"mode":"recorded"}'
sentinel_replay4 '{"mode":"deterministic","code":"F2"}'
sentinel_replay4 '{"mode":"policy","code":"S1","version":2}'
sentinel_replay4 '{"mode":"threshold","code":"F2","threshold":0.8}'
sentinel_replay4 '{"mode":"earlier_hybrid","code":"I4"}'
sentinel_read4 metrics
sentinel_read4 diagnostics
sentinel_read4 "conversations/$CID/compliance"
grep '"span"' docs/verification/p4/verify/timing.txt | head
grep '"link"' docs/verification/p4/verify/pipeline.txt | head
grep 'validation_obsolete' docs/verification/p4/verify/failures.txt | head
```

Inspect queue_age_seconds, queued, saturated, expired, blocked, gaps, oldest_pending_seconds, failed, overdue, deadline_failures and replay_failed_total. Check live job configuration and service readiness before restarting a matching worker. Let leases expire naturally and preserve the original event ID for transport retries. Do not reset job generations, delete evidence, rewrite pins or mark failed reviews compliant. Use [diagnostic semantics](OBSERVABILITY.md) to distinguish available endpoints from healthy processing. The original native, Docker migration and worker commands remain in the prior runbooks.
