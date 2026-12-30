# Phase 3.1 engineering report

**PARTIAL — TARGETS NOT MET.** The revised local path improved development recall substantially. Burst latency, false positives and new-group recall remain material failures. External speech worked. Gemini stopped at a rate limit and the model comparison is incomplete. Further use as an unattended compliance system is unwarranted. Phase 4 readiness is deferred.

## Architecture and changes

~~~mermaid
flowchart LR
    WAV --> Whisper
    WAV --> Sarvam
    Whisper --> Saved
    Sarvam --> Saved
    Saved --> Go
    Go --> PostgreSQL
    PostgreSQL --> Claim
    Claim --> Local
    Claim --> Allowlist
    Allowlist --> Ledger --> Gemini
    Local --> Validation
    Gemini --> Validation
    Validation --> Fence
    Fence --> PostgreSQL
    PostgreSQL --> SSE
    SavedScores --> RoutingStudy
~~~

The live classifier, multi-view NLI and saved routing comparison are distinct modes. PostgreSQL controls the accepted decision. No ASR progress markers are inferred. No queue, model or response schema migration was needed. Existing JSON outputs retain model metadata. The only network providers used were the explicitly authorized synthetic tests. Stored external evidence is synthetic.

Changes cover backend/internal/store/jobs.go, compliance.go and worker.go, engine/review.go, integration and unit tests, inference request contracts, service, provider adapter, audio and comparison scripts, the Makefile, configuration examples and documentation. The [preflight plan](PHASE_3_AMENDMENT_01_PLAN.md), [historical report](PHASE_3_REPORT.md) and [pre-change gate](verification/p31/baseline.txt) establish the starting point. The original service timing file was restored and future runs write to a separate temporary file.

## Acceptance

|Dimension|Status|Result|
|---|---|---|
|Preflight|PASS|Go 1.26.1, native PostgreSQL 17.5, Docker reachable, 8 GiB RAM, 37 GiB free at inspection. Both keys PRESENT. Python dependencies checked. Added websockets 15.0.1.|
|Previous regression|PASS|Original suite passed before and after edits. Two executions of all 80 traces, actual 320-job workload, 120 semantic rows, native outage, crash windows and race.|
|Sarvam|PASS|24 real streams and one forced interruption. No partial or diarization claim.|
|Gemini|PARTIAL — EXTERNAL VERIFICATION BLOCKED|49 validated decisions, 16 failed attempts returning adapter 503 and a final HTTP 429.|
|Multilingual evaluation|PASS|Matched local study across all 120, restricted comparison on 42 common binary rows.|
|Romanized positives|PASS|0/12 to 11/12 detected locally, with two false positives.|
|Detection targets|PARTIAL — TARGETS NOT MET|Local hybrid precision .833, recall .849 and F1 .841. Precision missed .85. New local classifier groups scored .700 F1. Research objective .90 unestablished.|
|Queue diagnosis and repair|PASS|Five bursts per condition. Only 32 physical requests per burst with reuse, 320 committed results.|
|Loaded objective|FAIL|Pooled creation-to-commit p95 1073.48 ms. Distinct 10/s probe p95 296 ms.|
|Audio|PASS|24 files per recognizer. Timings by stage. Continuous microphone-to-alert latency unverified.|
|Stale review and failures|PASS|Fault-injected invalid quote, stale correction, timeout exhaustion and real local service restart.|
|Docker|PASS|Configured PostgreSQL service ran, restarted, preserved 60 rows and reached 120. Native application processes.|
|Security|PASS|Both local key values excluded from evidence scan. Owner-only .env, ignored by configuration. No production security certification.|
|Git, holdout and phase boundary|PASS|No Git operations, no final research holdout access and no Phase 4 or 5 work.|

## Reading the experiments

- [Multilingual error analysis](MULTILINGUAL_REMEDIATION.md) and [complete comparison](verification/p31/metrics.md) include fixed thresholds, the 12 Romanized misses, per-language, per-policy and ambiguous results. The original local hybrid scored .608 F1. A higher development score after changing hypotheses is insufficient evidence of generalization.
- [External provider setup, budget and verification](EXTERNAL_PROVIDER_VERIFICATION.md) gives official references, live attempt counts and usage estimates. [Review protocol](LLM_ADJUDICATION.md) describes conditional routing and exceptions. A 429 ended the bounded Gemini test. The online development trial did not cover S1. No live three-tier deployment was claimed.
- [Latency](INFERENCE_LATENCY_REPAIR.md) covers the original 6747 ms queue p95, reproduced 6744 ms, repeated comparison and a short paced workload. With reuse disabled the separate [regression run](verification/p31/final.txt) still reached 9317 ms queue p95. Do not project repeated-input savings onto unique real calls.
- [Speech study](ACTUAL_AUDIO_EVALUATION.md) records voice provenance, transcript WER and committed outcomes. [Docker](DOCKER_VERIFICATION.md) covers container isolation and the failed repeated-seed experiment.

## Demonstration index

|Demo|Reproduction and outcome|
|---|---|
|A–D|[Actual Sarvam transcripts through multi-view inference](verification/p31/audio-model.txt). English guarantee and Hindi guarantee confirmed. Hinglish produced the correct guarantee and an incorrect coverage alert. Negation stayed clear.|
|E|[Gemini row 3](verification/p31/gemini2.txt) caught an indirect mixed-language promise missed by Phase 3.|
|F–G|TestFences, TestContextFence and TestReviewFence delay synthetic responses past target or context repair. No late winner.|
|H|[Real connection closed before flush](verification/p31/disconnect.json) and separately TestPhase3Disconnect with database assertions.|
|I|TestReviewTimeout31 injects deadline errors then verifies subsequent deterministic confirmation.|
|J|TestPhase3Stream resumes and receives a live confirmation with a blocked peer.|
|K|[Restart](verification/p31/restart2.txt) stops the actual service after claim, observes persistent retry, starts a fresh process and commits one result on generation two. The first harness mistook the expected termination status for script failure.|

## Reproduction from project root

Use native arm64 Python 3.12 on this host, Go, PostgreSQL 17, ffmpeg, Make and the existing model cache. Use eSpeak NG only to regenerate speech. Keep the archived logs intact. Model fetch downloads public artifacts. No live external calls occur in the default verification path.

~~~sh
make voice-install
make voice-fetch
make verify31
sh scripts/docker31.sh
sh scripts/profile31.sh control-new
LOCAL_REUSE=1 sh scripts/profile31.sh repaired-new
sh scripts/pace31.sh paced-new
AUDIO31=sarvam2 sh scripts/voice31.sh voice-new
.audioenv/bin/python inference/views31.py > /tmp/sentinel-views31.jsonl
.audioenv/bin/python inference/groups31.py > /tmp/sentinel-groups31.jsonl
.audioenv/bin/python inference/audio31.py local > /tmp/sentinel-local31.jsonl
make compare31
~~~

The comparison uses archived local, historical, live and calibration outputs. It regenerates the derived comparison tables only. TestLiveReview, TestRecognized31, TestPaced31, TestCompare31, TestServiceRecovery31, TestEnabledModel and TestLocalModel require explicit modes and skip during ordinary integration. They were exercised separately with the external limitation recorded above. Ruff, pytest and race results are in [verification](verification/p31/verify31.txt) and [race repeat](verification/p31/race-final.txt). The Starlette dependency emits a deprecation warning.

For provenance, external invocations were P31_LIVE=sarvam .audioenv/bin/python inference/audio31.py sarvam, the disconnect mode of that command, and P31_LIVE=gemini sh scripts/review31.sh with P31_START unset, 2 and 11. Do not rerun the full live collection on the old allowance. Check [project limits](https://aistudio.google.com/rate-limit) before considering further work. The Gemini adapter is restricted to the curated version-1 input pairs. No additional credentials are requested.

No Git initialization, staging, commits, pushes, pull requests, history or identity modifications occurred. The final research holdout was not used. Stop at Phase 3.1.
