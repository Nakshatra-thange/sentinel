# Phase 4 • Reliability and replay

**Decision: the local prototype passed the tested engineering gates. Recommend Phase 5 only after separate approval.** No current user-side prerequisite. Production capacity and generalization remain unverified. No final dashboard or Phase 5 work was started.

## Baseline and implementation

[Preflight](verification/p4/preflight.txt) established the local environment. [Initial make verify32](verification/p4/baseline.txt) exited 0. The [plan](PHASE_4_IMPLEMENTATION_PLAN.md) preserves historical accuracy, capacity and audio references. The baseline regression was running during the early instrumentation work, so the independent [before profile](verification/p4/before/runs.txt) is the reference for the SQL changes. [Architecture and file inventory](PHASE_4_IMPLEMENTATION.md) describe the new migration, read-only replay, rotation, metrics and tests.

|Question|Conclusion and evidence|
|---|---|
|RQ1 • Backend costs|Parent locking, synchronous persistence and JSON allocations matter. Traced operations fell from 27.48 to 25.48 per event. Five-run median completed throughput rose from 1,978 to 2,329 events/s. Host variability limits attribution. [Go](PERFORMANCE_PROFILING.md) and [SQL](POSTGRESQL_OPTIMIZATION.md).|
|RQ2 • Sustainable capacity|Each class processed 100 scheduled events/s over 40 s. Single-view model p95 met 500 ms at 15 unique jobs/s in this run. Keep 10/s for planning given earlier variance. [Rates](verification/p4/bench.md).|
|RQ3 • Overload|Rotation, durable pending work, explicit capacity failures, bounded retries, revision checks and visible unsettled work passed targeted tests. Terminal capacity failure requires intervention. [Scheduling](BACKPRESSURE_AND_SCHEDULING.md).|
|RQ4 • Historical reconstruction|Row-change playback matched independently queried PostgreSQL projections. Repeated runs and a fresh process agreed. Pre-migration origins remain unavailable. [Recorded execution](verification/p4/closure/replay.txt).|
|RQ5 • Alternative policies|Synthetic S1 terms removed a violation, I2's shorter window changed satisfied to violated, .72 became uncertain at .80, and earlier hybrid fusion produced an additional I4. No live state changed. [Scope](REPLAY_ARCHITECTURE.md).|
|RQ6 • Recovery|Actual worker and database interruptions recovered in 9.98 s including lease recovery. Separate Python fixture restart took 314 ms during traffic. [Fault evidence](FAULT_INJECTION.md).|
|RQ7 • Scale|1,000 simultaneous simulated conversations completed four scheduled waves. Local inference accumulated 189 jobs at the last sample. No claim of 1,000 audio streams. [Workload details](SCALABILITY_REPORT.md).|

## Acceptance workload and verification

The oracle uses 40 calls on two tenants, F2 version change halfway, one agent turn per call and a previous-customer correction. One explicit coverage marker per call permits an I2 absence decision. Expected histories were F2 indeterminate then confirmed and I2 confirmed. Forty concurrent producers submit 1,000 unique events and 100 exact retries. Four workers process events, and four fixture completion loops retry each replacement. Forty stale completions are separately injected. The [race-enabled workload](verification/p4/closure/acceptance.txt) verified 1,000 processing effects, 840 authoritative heads, 40 invalidations, 80 invalidated evidence rows, 40 obsolete and 40 accepted inference outputs, 40 violated windows and 120 transitions. SSE resumed from a committed cursor. All 80 recorded runs matched. Under the race detector, recorded replay p50/p95/p99 was 41.749/46.590/70.286 ms. [Audit results](verification/p4/audit.txt) also link all eight Python calls to Go spans. Forty deterministic alternatives altered the local result without writing live state.

[Final gate](verification/p4/closure/status.txt) includes formatting, vet, Go build, replay, delivery timing, dense edits, acceptance, failures, verify32, recorded audio and exact comparison. [Regression log](verification/p4/closure/regression.txt) covers the earlier gates including race, both 80-scenario passes, 15 Python tests with one dependency warning, native and Docker PostgreSQL, local model scoring and service recovery. Docker kept 60 journal rows across restart and reached 120 after repeat smoke. The [supplemental race run](verification/p4/supplemental-race.txt) passed dense corrections and an active Python restart. The [standalone service test](verification/p4/service-final.txt) was added to the verification script after running the equivalent step separately. [Additional statuses](verification/p4/status4.txt) and the [runbook](PHASE_4_RUNBOOK.md) cover opt-in commands. Explicit conditional skips in the aggregate suite are not counted as passes. Load, profile, worker subprocesses, service recovery and [80-job pacing](verification/p4/paced31.txt) ran through their dedicated paths. Live provider tests stayed disabled.

## Classification and timing

All 168 archived quality rows matched exactly including original, contrast and validation decisions. Development precision/recall/F1 remain 95.7%/84.9%/0.900 and separate validation F1 0.800. Romanized positives remain 11/12. This is a regression check using saved scores, supplemented with real local inference and recorded transcript playback. Gemini coverage remains 49/120. Prior live audio times are individual demonstrations, with no native partial or phrase-level alignment claim.

[First client timing run](verification/p4/verify/timing.txt) and [closure timings](verification/p4/closure/timing.txt) measured submit-to-confirmed-SSE p95 of 162.261 and 109.798 ms respectively across 100 alerts each. The [tracing guide](OBSERVABILITY.md) explains commit, model and delivery boundaries. No new external adjudication latency was measured.

## Acceptance matrix

|Gate|Result|
|---|---|
|Earlier suites, migration and tenant isolation|Pass for tested paths|
|Profiling and matched optimization|Pass with variability and extra WAL disclosed|
|Backpressure, claims and context fencing|Pass within configured process and tenant bounds|
|Recorded replay, restart, failure isolation|Pass for complete histories within row and byte limits|
|Counterfactuals|Pass for implemented final-head, window and compatible score alternatives. Arbitrary model reruns and sequential policy changes unsupported|
|Observability and traces|Local pass. No central collector, independent worker heartbeat or long-term retention|
|Fault recovery|Pass for tested interruptions. No universal exactly-once claim|
|Scalability|Measured. Short high-concurrency trials do not establish continuous service|
|500 ms burst p95|Miss for repeated, mixed and unique at 710/3869/7720 ms|
|Classification protection|Pass for unchanged development and validation decisions|
|Security and privacy|Local controls tested. [Remaining production risks](SECURITY.md) include duplicate sensitive storage, shared host signals and trusted local roles|
|Research and authorization boundaries|No external API calls, cost, holdout access, label manipulation, Git operations or Phase 5|

## Failed trials and remaining work

The first [acceptance fixture](verification/p4/accept1.txt) omitted coverage and therefore could not establish a missing disclosure. Replacing one neutral turn with an explicit progress event preserved the 1,000-event budget and the intended oracle. The first scale commands omitted .sh and exited 127 before execution. Corrected runs passed. The [dense failure](verification/p4/dense2.txt) exposed a 20,000-change limit. Raising it to 32,768 retained the byte caps and passed both the 30,016-change case and [over-limit rejection](verification/p4/closure/replay.txt). High-density correction cost remains significant. No results were discarded to turn a missed performance target into a pass.

No critical correctness defect was identified in the executed gates. Before production use, address retention and WAL capacity, durable operations for terminal job recovery, longer mixed-tenant soaks, worker heartbeats and validation under the intended multilingual load. No external requests, no unauthorized expenditure, no final research holdout access and no ground-truth changes occurred. No Git initialization, staging, commits, pushes, pull requests, history changes or identity changes occurred. Phase 4 stops here.
