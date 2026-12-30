# Implementation gates

Future commands are proposed Makefile targets from repository root. Each phase must supply its own targets, pinned prerequisites, cleanup instructions and captured output. Stop at every gate for review. On any failed criterion record the failing fixture and remain in phase.

## Phase 1 — Core backend and durable ingestion

Depends on Phase 0 approval, local Go, Compose and review of the v1 schemas. Deliver a provider-free receipt-to-checkpoint path.

- Create Makefile, backend/cmd/sentinel, backend/internal/{auth,api,events,store,worker}, infrastructure/compose.yaml, backend/migrations and tests/ingest. Define keys, local tokens, schema checks, migrations for tenant, roster, sessions, requests, journal, dispositions, state, audit and feed. Permit fixture-only empty policy set until phase 2.
- Implement health, readiness, creation, ingestion and status GET, stable receipts, T1, ordered T2 basic lifecycle projection and restart scans. Retain transcript inputs without scoring. Keep policy evaluation, model calls and public feed out.
- Unit test envelope rejection, role validation, hashing and lifecycle. Integrate fresh migration, two tenants and duplicate races. Kill before and after commit, lose HTTP response and restart database.
- Run `make phase1-up phase1-test phase1-smoke`. Deliver API examples and reconciliation log. Stop when 1,000 unique synthetic inputs plus 100 retries leave exactly 1,000 journal rows, no missing dispositions after drain, one receipt per ID and zero foreign reads.

## Phase 2 — Stateful compliance processing

Depends on Phase 1 gate and approved synthetic semantics. Deliver deterministic auditable histories.

- Add backend/internal/{timeline,policy,alerts,timers}, policies/v1, datasets/fixtures and tests/reducer. Migrate pins, revisions, alerts, evidence and timers. Implement validation, activation, deadline scanner, repair, alert and transcript GET, all eight rule baselines and feed writes. Remove empty policy bypass.
- Unit test every legal and prohibited transition, negation, overlap and exact cutoff. Integrate partial-to-final paths, pin races and manual-clock silence. Kill scheduler at append and replay stale corrections. Exclude live SSE, ML and replay API.
- Run `make phase2-test phase2-traces`. Deliver expected trace snapshots. Stop when positive, negative and uncertain fixtures for all eight policies match expected state histories, no timer double-fires and repaired pins stay fixed.

## Phase 3 — Voice AI and semantic intelligence

Depends on Phase 2 gate and reviewed model licenses. Deliver tiered classification, transcript adapters and resumable feed.

- Add inference/{app,tests}, backend/internal/{jobs,routing,stream}, adapters/asr, tests/stream and job migrations. Implement fixture client, Python FastAPI classifier, multilingual normalization, context validation, lease budgets, provider-neutral ASR mapping and SSE. Optional authorized adjudicator and speech adapters only. No paid runs or dashboard.
- Unit test span, label and threshold validation with pytest and Go. Integrate English, Hindi and mixed turns through fixture and local model separately. Reverse replies, stall inference, inject instructions and disconnect readers.
- Run `make phase3-fixtures phase3-model phase3-stream`. Deliver model manifest and traces. Stop when all three languages traverse both paths, obsolete results change zero active verdicts, timeout cases settle within configured budget plus scheduler tolerance measured separately and resumed feed matches snapshot.

## Phase 4 — Reliability, replay and performance

Depends on Phase 3 gate and frozen workload. Deliver recoverable replay, fault evidence and load harness.

- Add backend/internal/{replay,telemetry}, benchmarks/cmd/load, tests/fault, infrastructure/monitoring, scripts and optional reviewed CI workflow. Migrate runs, enforce artifact checks, tune quotas and queues, instrument spans and histograms. Implement all applicable fault schedules. No holdout tuning or dashboard.
- Unit test manifest hashes, retry arithmetic and percentile boundaries. Integrate isolated replay and metrics collection. Run crash barriers, outage and pressure suite.
- Run `make phase4-faults phase4-replay phase4-load`. Deliver raw run manifests and bottleneck report. Stop on any lost committed event, duplicate logical effect, unexplained replay drift or missing applicable failure test. Document target misses and obtain review before advancing.

## Phase 5 — Evaluation and demonstration

Depends on Phase 4 gate, reviewed synthetic parents and frozen splits. Deliver comparative evidence and minimal viewer.

- Add datasets/manifests, experiments/{detection,streaming,reliability}, dashboard/src, tests/demo and docs/results. Execute authorized arms, report uncertainty and omissions, build evidence timeline, rehearse demo and finalize reproduction guide. Exclude production rollout and marketing site.
- Unit test metric denominators and UI state reduction. Integrate frozen trace and replay display. Rehearse crash and reconnect during demo.
- Run `make phase5-evaluate phase5-dashboard phase5-demo`. Stop when split leakage checks pass, all six questions have evidence or explicit blockers, every reported number traces to raw artifacts and a timed rehearsal fits 180 seconds. Report missed targets without adjusting holdout.

### Three-minute walkthrough

Seconds | Visible evidence
---|---
0–25 | Create synthetic multi-category call and follow receipt, source sequence and checkpoint
25–55 | I1 partial guarantee triggers provisional, revised negation retracts it, inspect both snapshots
55–85 | Final “अपना PIN बताइए” confirms F2. Show role, span and pinned version
85–110 | Show I2 missing recording notice after covered 30 s window and timer firing
110–140 | Kill worker at commit barrier, restart and compare checkpoint and ordinal
140–160 | Open recorded reconstruction and compare digest
160–180 | Display measured p95, workload, holdout F1, counts and limitations from actual report
