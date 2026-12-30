# Phase 1 verification report

**PASS on the permitted native PostgreSQL path.** Docker service startup remains blocked separately. Scope ends at durable ingestion and lifecycle projection. No compliance processing or AI.

## Environment and execution record

Apple Mac14,15 M2, eight logical CPUs, 8 GiB RAM, macOS 26.2, Darwin arm64. Go 1.26.1 darwin/arm64, pgx/v5 5.11.0, google/uuid 1.6.0. Native PostgreSQL 17.5 (installed x86_64 build), private Unix socket, local storage, synchronous_commit on, default initdb durability and track_commit_timestamp on. No containers in measurements. Docker Compose v2.39.1-desktop.1. The Compose definition pins postgres:17.5-bookworm and binds only loopback.

Executed from repository root unless specified. Final combined command `sh scripts/native.sh make verify process-smoke` exited 0. Go commands below ran in backend. Exits in the chained Make recipe follow from successful completion of every command.

Command | Exit | Evidence
---|---|---
docker compose config -q | 0 | configuration parsed
docker compose up -d --wait db | 1 | cannot connect to Docker daemon at unix:///Users/nakshatravijaythange/.docker/run/docker.sock
make deps | 0 | go mod download
sh scripts/native.sh make migrate seed status | 0 | new database, two key slots and empty diagnostic result
go fmt ./... | 0 | formatted changed Go sources
go vet ./... | 0 | no diagnostics
go test -count=1 ./... | 0 | API and core unit cases. Database tests gated off in this invocation
go build ./... | 0 | both commands and packages built
INTEGRATION=1 go test -count=1 -v ./internal/integration | 0 | integration package 14.277 s, including outage
INTEGRATION=1 go test -count=1 -race ./... | 0 | api 2.091 s, core 1.615 s, integration 16.910 s, no reported race in this run
INTEGRATION=1 go test -count=1 -v ./internal/integration -run '^TestAcceptance$' | 0 | dedicated rerun, package 5.561 s
sh scripts/process-smoke.sh via native Make target | 0 | ready ok, generated 60, accepted 60, retries 12, processed 60, pending 0, both processes exited cleanly

Earlier attempts encountered sandbox restrictions for Go cache writes, resolved with reviewed execution. The first private database restart lost command-line-only socket settings and tried occupied localhost port 5432. Persisting private socket configuration fixed startup. A later schema cleanup then encountered a stale connection after restart. Resetting the test cleanup pool fixed that. Final verification included real server stop and restart. The system PostgreSQL instance was not stopped.

## Acceptance matrix

Requirement | Status | Evidence and boundaries
---|---|---
Go build | PASS | fmt, vet and build above
PostgreSQL integration | PASS | native 17.5, private schema per test
Migrations | PASS | TestSchema and repeated setup, indexes, immutable trigger, foreign keys and duplicate rejection
API | PASS | TestHTTP, typed errors, size, pagination, creation retry, health
Authentication | PASS | invalid and missing keys rejected, digest lookup
Tenant isolation | PASS | foreign GET, list and injected events rejected, processing FK negative case and workload split
Durable ingestion | PASS | TestCrashWindows before_accept and after_accept, PostgreSQL restart
Identical retries | PASS | stable receipt including reordered JSON keys and 100 extra submissions
Conflicting retries | PASS | HTTP 409 and original payload verified, four separate conflict scenarios
Concurrent admission | PASS | TestContended with 40 submissions and extra concurrent retry workload
Worker concurrency | PASS | four goroutines, TestSkipLockedConversation and contended out-of-order admission
Ordering | PASS | TestOrdering holds early end until repair, extra gap and reorder workloads
Rollback | PASS | cancellation, subprocess before_commit, real SQLSTATE 40001 raised by test trigger with durable retry and successful second attempt
Recovery | PASS | five exit points, blocked poison case, private server outage, 503 readiness and admission while liveness remains 200
Acceptance workload | PASS | independent checks below
Race detector | PASS | instrumented run completed, no general proof
Documentation | PASS | plan, implementation, ADR, runbook, README and report
Git boundary | PASS | no Git commands in Phase 1, no .git entry
Phase boundary | PASS | no Phase 2 work
Docker runtime | BLOCKED | daemon unavailable, approved native fallback exercised

TestCrashWindows launches separate test processes executing actual store transactions and exits them with code 71 at deterministic hooks. Before ingestion commit leaves no row. After ingestion commit leaves one receipt before any HTTP write. Before fold and before worker commit leave one pending input and an unchanged prefix. After worker commit preserves one applied effect. The parent checks persisted state and restarts processing. These are genuine process exits at storage boundaries. They do not simulate an actual packet loss in a live HTTP connection. TestCancellation independently rolls back a cancelled transaction. TestDatabaseOutage uses a fast PostgreSQL shutdown with the data directory intact. Separate four-conversation fixtures exercise conflicts, simultaneous identical requests, end-first, a missing sequence and backlog with workers absent. Normal binaries also handled SIGTERM after a small live loopback run.

## Dedicated acceptance and timing sample

Seed 1729. Two tenants, 20 sessions, 50 inputs per session, eight producer loops and four worker goroutines, one shared pool of 12 connections, 20 ms idle poll. API runs via httptest on loopback and workers share the Go test process. No deliberate warm-up. New schema, server already running. Each session has a start, 48 transcript snapshots and normal end. No invalid traffic in this sample.

~~~text
unique=1000 retries=100 journal=1000 done=1000 duplicate_effects=0 failures=0 closed=20/20 tenants=500+500 pending_after_posts=316 pending_final=0
http_us=1006/1943/3272 unique/s=5317.95 drain/s=4555.31 submit=188.042291ms drain=219.52425ms
commit_to_commit_us {51518,97386,107854}
fold_us {260,564,954} receipt_to_finished_us {51767,97635,108215}
~~~

The oracle checks distinct generated event IDs, matching original receipt on every retry, exact tenant and source counts, one done row with attempts=1 per journal entry, position equals producer sequence in this ordered workload, prefix and checkpoint 50, no pending work, fixed UTC start at 00:00:00 and end at 00:00:49 on 2026-01-01 and eventual CLOSED for all 20. It does not invoke the lifecycle reducer to compute expected outcomes. Duplicate effects here mean repeated committed processing beyond the expected prefix or inconsistent one-to-one processing metadata. No alert logic exists.

Metric, 1,000 observations each | p50 ms | p95 ms | p99 ms
---|---:|---:|---:
First HTTP event call including encoding and decoded response | 1.006 | 1.943 | 3.272
Worker after claim through projection update before final processing write and commit | 0.260 | 0.564 | 0.954
PostgreSQL T1 commit timestamp to T2 commit timestamp | 51.518 | 97.386 | 107.854
Journal receipt to processing finished timestamp inside transactions | 51.767 | 97.635 | 108.215

Percentiles use nearest ranks. Commit timestamps come from journal and final processing tuple xmin with tracking enabled. Rates divide 1,000 by elapsed time from workload start including conversation creation and retry traffic through last submission response (5,317.95/s) or first observation of all done (4,555.31/s, includes polling delay). Five-second drain-to-closure checks are outside those rates. Queue snapshot fell from 316 unfinished after submissions to zero. The gap between fold and commit-to-commit time suggests queue delay, polling or lock contention. No attribution experiment was run. The 97.386 ms p95 exceeds the numerical 50 ms Phase 0 aspiration under this burst. This small run uses different boundaries and load from the planned controlled benchmark. It establishes no sustained capacity or live-call claim.

## Code review and limitations

Reviewed command entry points, settings, validators, requests, SQL, workers, generator, tests and shell scripts. Worker and producer loops are bounded. Requests have deadlines, header/body limits and bounded pages. Standard net/http still permits many simultaneous connections. No admission rate limiter. Database calls bind parameters. Test DDL concatenates only locally generated schema names. Claims lock one parent before changing children. Transaction helpers roll back on error, query rows close and shutdown cancels operations. Outage backoff is capped, without jitter. No global deadlock or race freedom claim. Test hooks have no HTTP or environment switch in production binaries.

Revisit hot-session lock waits, long closure scans, stalled gap recovery and unbounded history retention. Auth is local, one key slot per tenant. Tenant references are constrained but a privileged operator can read across tenants. No RLS or automatic secret rotation. Only synthetic text is permitted. Docker volume persistence and image startup were not tested. No provider, audio, policy or dashboard work. See [implementation](PHASE_1_IMPLEMENTATION.md) for exact differences from Phase 0.

Ready for review of Phase 2 prerequisites, especially gap repair, coverage and transcript corrections. Phase 2 requires separate approval.
