# Local reproduction

Run from the repository root. Use Go and the PostgreSQL 17 binaries described in [Phase 2](PHASE_2_RUNBOOK.md), Python 3.12 native arm64 on this host, curl, OpenSSL, Make and ffmpeg. Ensure ports 18081–18083 are free. Avoid mixing Rosetta and arm64 native OpenMP dependencies. Use synthetic inputs only. Model downloads require network access to public repositories. See [sizes and licensing](MODEL_SELECTION.md) first.

~~~sh
make voice-install
make voice-fetch
make voice-check
sh scripts/native.sh make phase3-test
sh scripts/native.sh make phase2-verify process-smoke phase2-demo
.audioenv/bin/python inference/asr.py datasets/audio/example.wav
sh scripts/native.sh make audio
sh scripts/real.sh
.audioenv/bin/python inference/restart.py
.audioenv/bin/python inference/calibration.py
~~~

The full gate runs Python checks, native database regressions, fixtures, audio and real experiments. Preserve original verification logs. The service log path used by real.sh is overwritten on a rerun. The evaluation script reads the archived final, quantized and initial full-precision transcripts.

~~~sh
make phase3-verify > /tmp/sentinel-phase3-run.txt 2>&1
.audioenv/bin/python inference/evaluate.py
~~~

The native wrapper creates a private disposable socket-only cluster per invocation and stops it on exit. It leaves local temporary files. For interactive use supply a dedicated local DATABASE_URL through the established .env path. Run migrations and seed on that development database only. Use a shared random secret in all model and infer terminals. Keep it out of history, logs and source. DETECTION is read by the API at creation. Set INFERENCE_MODE consistently for all processes. Restart with a new session when changing configuration.

~~~sh
make migrate seed policies
DETECTION=deterministic make api
# Separate terminal
make worker
~~~

For local NLI, replace the API command. Launch the four processes in separate terminals inheriting the same environment. Use DETECTION=semantic for the supported semantic-only path. For the synthetic adapter replace local_model with fixture in all terminals. The fixture service matches the F2 suffix "read that code" and abstains otherwise. The automated infrastructure suite injects recorded Go struct responses directly.

~~~sh
export INFERENCE_KEY="$(openssl rand -hex 24)"
export INFERENCE_MODE=local_model
DETECTION=hybrid make api
make worker
make model
make infer
~~~

Use the Phase 2 API example to obtain a conversation id. Read the configured tenant key into LOCAL_KEY and the authorized id into CALL_ID. On reconnect set LAST_ID to the most recent applied decimal position.

~~~sh
curl -N -H "Authorization: Bearer $LOCAL_KEY" -H "Last-Event-ID: ${LAST_ID:-0}" "http://127.0.0.1:18081/v1/conversations/$CALL_ID/stream"
make inspect-inference
psql "$DATABASE_URL" -c 'select tenant,conversation,id,generation,ready,claimed,state,failure from jobs order by created desc limit 20'
psql "$DATABASE_URL" -c 'select id,generation,accepted,disposition,at from outputs order by at desc limit 20'
psql "$DATABASE_URL" -c 'select tenant,conversation,code,failures,eligible,terminal from obligations where failures>0'
~~~

If jobs stall, inspect pinned model revision against /ready, queue depth, terminal causes and worker health. Restore the matching process. Let expired claims recover normally. Avoid rewriting evidence or replaying a terminal timer blindly. No automatic redrive operation is implemented. Optional provider checks run offline with .audioenv/bin/python -m pytest inference/test_voice.py -k 'protocol or recorded'. Select Sarvam(session) for synthetic frames or review(request, recorded_adapter) for adjudication. No live external credentials or provider transport are configured.

## Phase 3.2 reproduction

Run from repository root after the existing Go, PostgreSQL, Docker, Python, pinned weights and audio setup. Keep ports 18081, 18082, 18085 and the compose DB port free. Run serially. Use a fresh evidence directory for repeat trials. Archived baseline files are inputs. No external generation is needed for these commands.

```sh
unset P31_LIVE P32_AUDIO P32_RESUME P32_ONLY INFERENCE_MODE DETECTION LOCAL_REUSE
.audioenv/bin/python inference/resume32.py
make verify32
sh scripts/native.sh make repair32
sh scripts/native.sh make audio32
.audioenv/bin/python inference/audio_report32.py
trial=$(mktemp -d)
.audioenv/bin/python inference/target32.py > "$trial/extra.jsonl"
make quality32 > "$trial/quality.txt"
.audioenv/bin/python inference/metrics32.py
OUT32="$trial" sh scripts/bench32.sh repeated mixed unique
OUT32="$trial" sh scripts/bench32.sh 5 10 15 20
LONG32=1 OUT32="$trial/extended" sh scripts/bench32.sh 10 15 20
.audioenv/bin/python inference/concurrency32.py
.audioenv/bin/python inference/metrics32.py bench
.audioenv/bin/python inference/metrics32.py bench extended
```

The report commands read archived p32 evidence. Machine-dependent timing fields can differ on regeneration. Quality32 replays archived scores through Go. To evaluate newly generated scores without changing the archive, use an isolated workspace copy with the new extra.jsonl and quality.txt in docs/verification/p32. verify32 covers earlier suites, comparison, recovery, race checks, recorded audio and Docker. audio32 defaults to recorded provider text. The live trace can be inspected in [live.txt](verification/p32/live.txt).

### External commands for a future authorized session only

Gemini was declined. The first command below would send the first missing scenario. Only after reviewing success and remaining authorization could the second send the rest. Stop on quota, authorization or retry guidance. Never run the old full generation target to resume. The third command streams four synthetic WAVs. Current Sarvam reservations cannot accommodate a second batch. It fails before streaming. Preserve the ledger and establish a separately authorized budget before another live run.

```sh
P32_RESUME=approved P32_PROBE=yes sh scripts/resume32.sh
P32_RESUME=approved P32_PROBE=no sh scripts/resume32.sh
P32_AUDIO=approved sh scripts/native.sh make audio32
```

The external adapter permits only the approved synthetic evaluation rows with empty context. Do not route general calls to it. Inspect pending and failed review counts before interpreting local alerts. Keep secrets in the private .env file.

With the local credentials present, run `python3 scripts/audit32.py` to check exact provider secret matches and local report links.
