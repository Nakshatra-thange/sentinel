# Phase 3 verification report

**Overall status — PARTIAL — VERIFICATION BLOCKED.** Native infrastructure and mandatory local models ran successfully. The proposed loaded latency target failed. Detection quality is insufficient for unsupervised use. Live third-party services and Docker runtime are unverified. The full verification command exited 0. That exit code describes the automated checks only.

## Evidence and commands

|Run|Exit|Result|
|---|---:|---|
|sh scripts/native.sh make phase2-verify process-smoke phase2-demo before edits|0|[Contemporaneous baseline](PHASE_3_IMPLEMENTATION_PLAN.md). Temporary console log unavailable.|
|sh scripts/native.sh make phase2-verify process-smoke phase2-demo phase3-test|0|[Intermediate regressions](verification/p3-regression.txt)|
|sh scripts/native.sh make audio phase3-test|0|[Standalone recognition and replay](verification/p3-audio.txt)|
|sh scripts/real.sh|0|[Intermediate model run](verification/p3-model.txt)|
|.audioenv/bin/python inference/restart.py|0|[Process kill, disconnection and restart](verification/p3-restart.txt)|
|make phase3-verify|0|[Final transcript](verification/p3-final.txt), [service timings](verification/p3-service.jsonl)|
|.audioenv/bin/python inference/calibration.py|0|[Separate 16-row diagnostic](verification/p3-calibration.txt)|
|docker compose config --quiet|0|Configuration only|
|docker info --format '{{.ServerVersion}}'|1|Daemon unavailable|

The combined gate ran Ruff, formatting, five Python tests, Go format, vet, test, build, native integration, race, repeated acceptance, Phase 2 traces and recovery, process smoke, demo, Phase 3 fixtures, WAV replay and both real model tests. Integration took 19.429 s and race integration 23.285 s. The two local model tests were skipped during the ordinary database pass and executed later under REAL_NLI=1. The model suite itself ran without Go race instrumentation. A Starlette test-client dependency raised a deprecation warning.

Phase 1 exercised journal retries, ordering, contention, crash recovery and database outage. The matched workload completed 1000 events with 100 retries, no duplicate effects and 20 closed conversations. All 80 Phase 2 engineering scenarios passed in both executions. The Phase 2 workload retained 760 utterances, 880 revisions, 7040 evidence rows, 960 invalidations, 80 obligations, 110 alerts and 170 transitions. The dedicated repeat drained at 2186.4 events/s. This is a different workload from the matched run.

## Provider-free acceptance

TestPhase3Acceptance defines the manifest in test source. Two tenants, four event workers, four fixture consumers, two F2 versions, 40 calls, 25 events each and 100 identical retries. Each call has start, a customer utterance, an agent final, a correction to the customer context, 20 more customer finals and end. The test holds initial claims during correction, then returns obsolete synthetic matches. Current fixture matches are delayed 2 ms and submitted twice. Expected and asserted totals agree.

|Durable observation|Expected|Observed|
|---|---:|---:|
|Journal and completed processing|1000 each|1000 each|
|Superseded after claim and obsolete outputs|40 each|40 each|
|Replacement jobs accepted and winning outputs|40 each|40 each|
|Version 2 jobs|40|40|
|Invalidations|40|40|
|Confirmed alerts with two transitions|40|40|
|Transitions|80|80|
|Terminal processing or failed jobs|0|0|

Each conversation was checked for indeterminate then confirmed. A resumed cursor advanced. No preclaim cancellations in this run. Half the 80 synthetic attempts became obsolete. Their scores and delays are controlled inputs with no actual wasted model time measured. See [tests](../backend/internal/integration/phase3_test.go).

## Actual execution

The [model review](MODEL_SELECTION.md) lists MIT artifacts, hashes and alternatives. The final local service used mDeBERTa full ONNX @fp32-v2 and two CPU threads. 120 isolated classifier requests produced 120 validated, accepted responses, zero failed or stale, 23 matches, 84 negatives and 13 abstentions. A separate loaded run accepted 320 S1 jobs. The structured log has 440 requests. The [evaluation](SEMANTIC_EVALUATION.md) has per-language and per-policy results, failed v1 comparisons, raw output links and methodology. On 104 binary labels, rules, NLI and hybrid F1 were 0.338, 0.500 and 0.608. Hybrid missed 29 of 53 positives and produced two false positives. NLI missed all 12 Romanized Hindi positives. No production accuracy claim. The separate 16 development examples yielded raw entailment mean squared error 0.1732 against binary labels. Too few to calibrate thresholds or claim calibrated probabilities. No holdout data used.

The final local WAV pass decoded 3.4975 s of synthetic English speech after 230.5 ms model initialization, 82.3 ms WAV conversion and 634.1 ms recognition, real-time factor 0.181. The actual output was “Your returns are guaranteed. Please tell me your password.” The model returned one 0–4 s segment. Replay clipped its end to file length. The Go API confirmed I1 and F2 with null coverage, INCOMPLETE evidence and settlement false. Submission through reading the alerts took 59.7 ms for this one sample. This measurement starts after recognition. No microphone timing, partial event, automatic speaker labeling, native streaming or true audio-to-alert percentile was measured.

## Performance

Matched 20 conversations × 50 events, 100 retries, seed 1729, eight submitters, four event workers. Rates measure start of submission through event drain. Commit gaps use PostgreSQL commit timestamps. The two disabled results show significant local run variation. Historical numbers are preserved as previously reported.

|Condition|Events/s|Commit gap p95 ms|HTTP p95 ms|
|---|---:|---:|---:|
|Phase 1 historical|4515.37|117.071|—|
|Phase 2 historical|2135.33|286.834|—|
|Pre-edit local|2170.18|304.011|3.868|
|Final disabled integration|2263.58|292.553|3.780|
|Final disabled dedicated repeat|3428.33|172.030|2.478|
|Final hybrid with S1|1914.44|371.036|2.983|

The enabled workload adds one policy, scheduling and a single inference worker. It completed event processing at 522 ms and all 320 jobs by 7.627 s, including a closure wait. The remaining count of 103 was sampled after closure. The first 1000 events produced 0.32 jobs per event. There were 39196 traced database queries including setup and polling. The parent lock query includes database round trip. Scheduling includes invalidation, neighbor bookkeeping, queue capacity and inserts. These costs and transactional feed writes warrant investigation. Run variance and changed policy work preclude attributing the whole difference to one component.

|Boundary in final logs|N|p50 ms|p95 ms|p99 ms|
|---|---:|---:|---:|---:|
|Enabled HTTP submission|1000|0.974|2.983|5.533|
|Journal commit to processed commit|1000|222.173|371.036|403.573|
|Worker transaction|1000|1.684|3.130|5.992|
|Rule evaluation|960|0.003|0.013|0.031|
|Schedule path|960|0.324|0.951|1.541|
|Creation to claim in PostgreSQL|320|3617|6747|7017|
|Completion parent lock query|320|0.047|0.135|0.202|
|Isolated warm prediction|120|28.335|36.449|40.962|
|Isolated Go HTTP including validation|120|29.377|37.450|42.094|
|Isolated completion including commit|120|0.649|0.999|1.886|
|Phase 2 repeat revision repair|40|0.607|1.666|3.090|

Queue wait alone exceeds the proposed 500 ms semantic p95. No summing percentiles or mixing machine clocks. SSE claim to live confirmation was 101.25 ms in one test, including completion and polling. Two process starts took 3.22 and 3.14 s through readiness with post-call RSS samples 760688 and 801456 KiB. These are process samples, not peak model allocation. Standalone validation, CPU utilization, strict commit-to-client latency, audio-to-confirmation and correction-to-retraction distributions remain unmeasured.

## Acceptance matrix and demonstrations

|Dimension|Status|Evidence or limit|
|---|---|---|
|Phase 1 and Phase 2|PASS|Original suites, outage recovery, race and engineering traces|
|Migration and history|PASS|Fresh, repeated, 001 receipt, 002 receipt and pin, constraints and cross-tenant rejection|
|Python startup and real local inference|PASS|120 labeled rows plus 320 loaded requests, no fallback|
|Durable jobs and claim fencing|PASS|G and H, seven subprocess exits and forced lease expiry|
|Transcript and context validity|PASS|D and E, TestFences and TestContextFence|
|Routing, disagreement and multilingual execution|PASS|A–C and N, rows 1–3 and 28, TestPhase3Fusion. A and C missed positives|
|Loaded latency target|FAIL|Queue p95 6747 ms|
|Local speech and evidence completeness|PASS|I, J and M, WAV, TestLateFinalAndCoverage, TestPhase3Disconnect, no inferred coverage|
|Timeout and service recovery|PASS|F, injected deadline errors, three attempts, separate real process kill and restart|
|SSE commit, reconnect, slow client and tenant scope|PASS|K and L, TestPhase3Stream, transaction trigger, cursor advancement and blocked writer|
|Timer reliability|PASS|O, savepoint rollback and three forced failures with terminal visibility|
|Provider-free workload and race detection|PASS|Database totals above, Go race suite|
|External ASR and LLM|PARTIAL — VERIFICATION BLOCKED|Offline protocol and structured fixtures only, no credentials or paid authorization|
|Docker runtime|PARTIAL — VERIFICATION BLOCKED|Daemon unavailable|
|Documentation and phase boundary|PASS|Local runbook, seven ADRs, ten Mermaid sources, no Phase 4 work|

Subprocess exits cover before and after event commit, after claim, after a synthetic response, after output insertion, after transition and after result commit. Recovery tests advance database eligibility explicitly. The Python service kill interrupted a real HTTP request. These are separate experiments. No combined production worker and remote provider crash test. Queue saturation was seeded in SQL. Timer failures use injected errors. Native service concurrency uses a blocking test double. No end-to-end guarantee for live providers, physical inference cancellation or multi-source sequencing.

See [runbook](PHASE_3_RUNBOOK.md), [implementation](PHASE_3_IMPLEMENTATION.md), [security](SECURITY.md) and [limitations](ASR_ADAPTERS.md). No Git initialization, staging, commits, pushes, pull requests, history or author changes. Phase 4 has not begun. Review the quality gaps and queue delay before further use.
