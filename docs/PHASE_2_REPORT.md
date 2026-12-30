# Phase 2 acceptance report

**PASS for the synthetic deterministic scope on native PostgreSQL.** Docker container startup remains unverified after the Phase 1 daemon blocker. No Phase 3 work or paid inference. No certification or held-out accuracy claim.

## Execution record

Before core edits, `sh scripts/native.sh make verify process-smoke` exited 0. Existing integration suite 14.292 s, race integration 16.983 s. Native restart, actual subprocess failures and standalone shutdown passed. Dedicated baseline of 1,000 plus 100 retries produced 20 closed sessions, no failures and no duplicate effects.

After implementation, `sh scripts/native.sh make phase2-verify process-smoke phase2-demo` exited 0. Also ran `sh scripts/native.sh make migrate seed policies phase2-integration phase2-recovery`, exit 0. The latter ran the targeted integration and recovery selections, including tests for blocked obligations. The initial acceptance query incorrectly expected 80 superseded evidence links when counting all decisions. Corrected the test to separately require 120 decision links including unchanged verdicts and 80 historical transition links. No reduction of the transition or workload expectations.

Commands run by the final combined invocation from backend unless noted | Exit | Evidence
---|---|---
go fmt ./... | 0 | formatted sources
go vet ./... | 0 | no diagnostics
go test -count=1 ./... | 0 | units, database cases gated in this invocation
go build ./... | 0 | application and generator
INTEGRATION=1 go test -count=1 -v ./internal/integration | 0 | 16.961 s including native outage, original and new fault suites
INTEGRATION=1 go test -count=1 -race ./... | 0 | integration 23.347 s, api 1.533 s, core 2.023 s, engine 2.467 s, no race reported
INTEGRATION=1 go test -count=1 -v ./internal/integration -run '^TestAcceptance$' | 0 | original acceptance 20/20 closed, 1,000 processed once
go test -count=1 -v ./internal/engine | 0 | validation, offsets, intervals and simulated streaming comparison
INTEGRATION=1 go test -count=1 -v ./internal/integration -run '^TestEngineering$' | 0 | 80/80
INTEGRATION=1 go test -count=1 -v ./internal/integration -run '^TestPhase2Acceptance$' | 0 | dedicated rerun 0.991 s including setup and checks
sh scripts/process-smoke.sh from root | 0 | 60 unique, 12 retries, zero pending, clean process exit
sh scripts/phase2-demo.sh from root | 0 | I1 v2 active, ordinal 1 provisional then 2 confirmed, I2 pending, coverage null and settlement false

[Baseline output](verification/phase1-baseline.txt) · [Final output](verification/phase2-suite.txt) · [Targeted output](verification/phase2-targeted.txt). Generated identifiers and timings will differ.

## Independent workload manifest and outcomes

[Workload source](../backend/internal/integration/phase2_test.go) declares four expected histories before starting producers. Each cohort contains ten sessions. The first twenty sessions pin I1 v1 and the next twenty pin v2. All eight policies are active. Twenty-five events per call include start, explicit progress, four snapshots for a guarantee, 18 other finalized utterances and end. A later verification follows the account action in every cohort. Cohort 3 reports progress through only one second. Synthetic timestamps use a fixed epoch. Force eligibility after all 1,000 inputs have been folded.

Cohort | I1 | F1 | I2 | S2
---|---|---|---|---
0 | PR | silent | satisfied | satisfied
1 | PRC | C | violated | violated
2 | PRC | silent | satisfied | violated
3 | PR | I | indeterminate | indeterminate

P provisional, R retracted, C confirmed, I indeterminate. Actual histories and final states matched all sessions. For each call, position 6 must be final revision 4 and positions 7–24 final revision 1. Each session must have checkpoint and processed prefix 25. Logical duplicate checks combine these invariants with unique constraints, exact receipt comparisons and expected per-anchor state and history. No intentionally blocked input is included in this run.

Measure | Expected | Actual
---|---:|---:
Tenants / calls | 2 / 40 | 2 / 40
Accepted unique / retries | 1000 / 100 | 1000 / 100
Processed once / blocked | 1000 / 0 | 1000 / 0
Inputs per tenant | 500 | 500
Utterances / authoritative heads | 760 / 760 | 760 / 760
Revision rows / invalidated revisions | 880 / 120 | 880 / 120
Detector evidence / invalidated facts | 7040 / 960 | 7040 / 960
Obligations fired | 80 | 80
Satisfied / violated / indeterminate windows | 30 / 30 / 20 | 30 / 30 / 20
Logical alerts / transitions | 110 / 170 | 110 / 170
Confirmed / retracted / indeterminate / provisional | 60 / 20 / 30 / 0 | 60 / 20 / 30 / 0
Unexpected failures / duplicate logical effects / observed tenant contamination | 0 / 0 / 0 | 0 / 0 / 0

Separate TestDeadlineGap held one later event with prefix two and produced I then R after repair. TestBlockedDeadline retained one terminal event, parent blocked at two and indeterminate obligation. TestCoverageRepair exercised C→I→R. No positive or negative correctness inference is made from an unprocessed gap.

## Development fixtures and experiments

[80 authored cases](../datasets/fixtures/engineering.psv), 10 per policy, all passed. Language tags gave English 38/38, Hindi 21/21, Hinglish 21/21. These are distinct engineering checks, with related patterns across languages, not statistically independent research samples. No incorrectly confirmed or missed expected fixture outcomes were observed. Ambiguities such as uncertain returns, overlap and partial disclosure can yield I. See [policy limitations](POLICY_ENGINE.md). No valid held-out precision, recall or F1 estimate follows.

A–C are the first three guarantee scripts. D–E exercise silence and delayed evidence. F–G test order and invalidation. H is TestPolicyAPI and TestPhase2Races, I–J are TestComplianceCrashes, K is TestDeadlineGap and L is TestIndependentAlerts.

### Controlled streaming comparison

Six identical three-snapshot traces across all arms. Three final positives. Simulated times 0, 200 and 500 ms. Observation stops at 1,000 ms. Lists give the times for traces with an alert in input order. Sticky treats first match as immediately confirmed and never revises. False early counts include those immediate warnings. All figures are scripted transcript times.

Arm | First ms | Confirm ms | False early | Wrong final | Retractions | Stale after contradiction ms | Misses
---|---|---|---:|---:|---:|---|---:
Sticky | 0,0,0,200,500 | 0,0,0,200,500 | 2 | 2 | 0 | 800,500 censored | 0
Final only | 500,500,500 | 500,500,500 | 0 | 0 | 0 | none | 0
Revision aware | 0,0,0,200,500 | 500,500,500 | 2 | 0 | 2 | 0,0 | 0

Revision awareness preserved early warnings and removed the two incorrect final outcomes on these scripts. Zero simulated staleness means correction at the same logical tick. No audio or network delay was modeled.

### Measured burst sample

Apple M2, eight logical CPUs, 8 GiB RAM, macOS 26.2, Go 1.26.1 arm64, native x86_64 PostgreSQL 17.5, pgx 5.11.0, synchronous commit and commit tracking, local Unix socket. HTTP loopback, one shared 12-connection pool, eight producers, four worker goroutines, 20 ms idle poll. No deliberate warm-up. Database already running. Fixed corpus shape, fresh IDs. Dedicated final rerun numbers follow. Instrumentation includes callback and contention overhead.

Boundary | n | p50 ms | p95 ms | p99 ms
---|---:|---:|---:|---:
First POST encode through decoded receipt | 1000 | 1.154 | 2.476 | 6.246
Worker post-claim through projection update before final metadata write | 1000 | 1.190 | 3.852 | 5.242
Step entry through processing transaction return, including claim | 1000 | 1.547 | 4.556 | 5.911
Detector invocation | 7040 | 0.003250 | 0.008625 | 0.023500
Correction worker fold | 40 | 1.954 | 4.515 | 5.007
Alert state and transition writes excluding decision and commit | 170 | 0.164 | 0.793 | 1.637
Forced eligibility to database firing | 80 | 82.024 | 90.125 | 90.726
Receipt to finished timestamps inside transactions | 1000 | 216.932 | 366.539 | 393.594
Journal commit to processing commit | 1000 | 216.724 | 366.325 | 393.290

1,000 unique events plus retry traffic submitted in 196.807 ms. 827 pending at final response. All applied in 522.708 ms from launch, 1,913.1/s through drain before forced timer evaluation. Nearest ranks, small n tails especially unstable. No per-query count instrumentation. Queueing dominated this burst. No sustained capacity or live-call claim.

Matched legacy workload, no pins, 20 conversations × 50 events plus 100 retries. Before edits HTTP p95 1.835 ms, commit gap p95 117.071 ms, 4,515.37/s through drain. After edits HTTP p95 5.706 ms, commit gap p95 286.834 ms, 2,135.33/s. This is an observed regression on the matched workload. Additional timer polling, head persistence and SQL calls are plausible contributors, not isolated causes. One run per build is insufficient to attribute a stable slowdown. The 40-call compliance workload is a different experiment. Neither run satisfies a 50 ms end-to-end p95 aspiration.

## Gate and audit

Requirement | Status | Evidence
---|---|---
Phase 1 regression | PASS | unchanged suites before and after, performance caveat above
Migration | PASS | TestMigration001 applied original SQL, stored input, migrated twice and recovered original receipt without pins
Transcript authority and stale revisions | PASS | TestRevisionAuthority, TestLateFinalAndCoverage
History and speaker correction | PASS | retained invalidations, C, correction traces
Immutable versions and pinning | PASS | TestPolicyAPI, TestPhase2Races and version cohorts
Instant rules | PASS | four rule families in engineering suite
Temporal rules and completeness | PASS | windows, exemptions, forced deadlines, gap and terminal test
Sequential rules | PASS | F, G, consent and overlap tests
Alert identity and lifecycle | PASS | independent utterances, multi-policy trigger, reconfirmation and ordinal assertions
Dependent corrections | PASS | prerequisite removal and backdated evidence
Transactional effects and worker recovery | PASS | seven event crash points including post-commit, five legacy windows
Deadline recovery | PASS | two timer crash points, multiple competing workers
Tenant isolation | PASS | API denial and database reference failures under tested credentials
Acceptance workload | PASS | manifest above
Race detector | PASS | no reported races during executed run
Documentation | PASS | implementation and runbook, structural diagram review only
Git operations | PASS | no Git operations, no .git entry
Phase boundary | PASS | no Phase 3 implementation
Docker runtime | BLOCKED | prior daemon blocker, no container run claimed

Test subprocesses exited with code 74 before revision, after revision, after evidence, after alert mutation, after transition, before commit, after commit, during timer processing and after deadline effects before commit. Parent assertions check recovered database rows and restart processing. These are real process exits at internal hooks. Database outage separately uses private PostgreSQL stop and restart. No arbitrary disk-loss guarantee.

Review covered parent lock order, revision identity, append-only triggers, composite FKs, statement parameters, bounds, trigger provenance, context cancellation, worker backoff, error rollback and thread-safe timing collection. No per-timer goroutines. Long histories, concurrent page shifts, producer assertions, unsynchronized clocks, missing timer retry counters, local admin permissions and absence of automated redaction remain limitations. See [implementation](PHASE_2_IMPLEMENTATION.md) and [temporal notes](TEMPORAL_EVALUATION.md). Diagram CLI unavailable, no visual render verification. Ready for review as a deterministic baseline. Before live integration define real coverage and segmentation contracts and investigate queue lag.
