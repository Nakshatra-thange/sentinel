# Phase 3 runtime

[Component and data flows](PHASE_3_IMPLEMENTATION.md) and [job protocol](INFERENCE_ARCHITECTURE.md) describe the implemented subset. The earlier design follows for historical comparison.

# Proposed architecture

One Go deployment with separately runnable worker roles. PostgreSQL owns all durable facts and scheduling. Synthetic sources can bypass speech entirely. See [events](EVENT_CONTRACTS.md), [storage](DATABASE_DESIGN.md) and [failure boundaries](FAILURE_MODEL.md).

## Context
~~~mermaid
flowchart LR
 Audio --> Adapter --> Sentinel
 Simulator --> Sentinel
 Admin --> Sentinel
 Sentinel --> Reviewer
 Sentinel -->|optional redacted input| Model
~~~

## Components
~~~mermaid
flowchart TD
 API --> Journal[(PostgreSQL journal)]
 Journal --> Reducer
 Scheduler --> Journal
 Reducer --> Rules --> Decisions
 Reducer --> Jobs[(PG jobs)]
 Jobs --> Pool --> Classifier --> Gate
 Gate -->|ambiguous| Adjudicator
 Gate --> Journal
 Adjudicator --> Journal
 Decisions --> Store[(PG state and outbox)]
 Store --> SSE
 Journal --> Replay
~~~

All cylinders share a transaction manager. Decisions consume recorded results via reducer. The classifier and optional adjudicator use separate jobs. No network call inside a reduction.

## Processing
~~~mermaid
sequenceDiagram
 participant S as Source
 participant A as API
 participant P as PostgreSQL
 participant W as Worker
 participant D as SSE
 participant V as Viewer
 S->>A: Bearer request with event ID
 A->>P: Lock conversation and append input
 P-->>A: Durable commit
 A-->>S: 202 receipt
 W->>P: Lock conversation and read next input
 W->>W: Fold timeline and evaluate rules
 W->>P: Commit state, jobs, deadlines, transitions, feed and checkpoint
 D->>P: Read committed feed after cursor
 D-->>V: Authorized subscriber update
~~~

T1 authenticates, validates, locks tenant conversation row, allocates gapless input position by transactional counter and appends. Creation pins active versions under tenant lock shared with activation protocol. T2 selects a pending conversation FOR UPDATE SKIP LOCKED, takes exactly checkpoint+1, records disposition, advances checkpoint and writes all effects together. Fair rotation by last serviced time. Recheck after lock under READ COMMITTED. Outputs have feed positions allocated under same lock and never recursively enter input. Workers poll on startup and continuously. A rolled back claim needs no lease.

## Revision example
~~~mermaid
sequenceDiagram
 participant A as Adapter
 participant W as Reducer
 participant M as Inference
 participant U as Viewer
 A->>W: U1 r1 partial returns guaranteed
 W-->>U: PROVISIONAL
 W->>M: Queue r1 via committed job
 A->>W: U1 r2 revised returns not guaranteed
 W-->>U: RETRACTED
 M-->>W: r1 positive via journal
 W->>W: Archive as stale
 A->>W: U1 r3 final returns not guaranteed by us
 W->>W: Keep retracted on negative finding
~~~

Arrows abbreviate journal and feed. Default demo shows immediate provisional warnings. The stability filter is experimental.

## Alert lifecycle
~~~mermaid
stateDiagram-v2
 [*] --> PROVISIONAL
 [*] --> CONFIRMED
 [*] --> INDETERMINATE
 PROVISIONAL --> CONFIRMED
 PROVISIONAL --> RETRACTED
 PROVISIONAL --> INDETERMINATE
 CONFIRMED --> RETRACTED
 CONFIRMED --> INDETERMINATE
 INDETERMINATE --> CONFIRMED
 INDETERMINATE --> RETRACTED
 INDETERMINATE --> PROVISIONAL
 RETRACTED --> PROVISIONAL
 RETRACTED --> CONFIRMED
 RETRACTED --> INDETERMINATE
~~~

One alert per tenant, conversation, pinned policy version and anchor. Anchor is violating utterance ID or obligation key. Preserve original anchor through corrections. New positive partial → provisional, sufficient finalized evidence → confirmed, unresolved relevant conflict, coverage failure at decision or exhausted inference → indeterminate, disproved or invalidated trigger → retracted. Apply only edges shown. Reopening a finalized utterance requires final replacement so confirmed cannot regress directly to provisional. No initial alert for negative or merely pending. Same state appends changed evidence without a transition. Reconfirmation needs intervening state change. Each change increments ordinal and stores cause. Confirmation expresses policy evidence, never factual certainty.

## Conversation
~~~mermaid
stateDiagram-v2
 [*] --> CREATED
 CREATED --> ACTIVE: start
 ACTIVE --> DRAINING: end
 ACTIVE --> INCOMPLETE: inactivity
 DRAINING --> CLOSED: complete after grace
 DRAINING --> INCOMPLETE: unresolved at cutoff
 INCOMPLETE --> DRAINING: repaired with end
 INCOMPLETE --> ACTIVE: resumed without end
~~~

After 60 s idle without heartbeat mark incomplete via timer. End starts 5 s drain from receipt. Require contiguous source through end, no unresolved partials, gaps or pending jobs and coverage through end for closed. Otherwise incomplete and reevaluate on repair. Closed fixes session boundaries. Explicit amendments within 24 h can change assessments while closed. Block new speech beyond end. Purge unstarted sessions at retention without scoring.

## Recovery
~~~mermaid
sequenceDiagram
 participant W as Worker
 participant P as PostgreSQL
 participant R as Replacement
 W->>P: T2 commit input 9
 P--xW: Commit response lost
 R->>P: Lock and read checkpoint
 alt checkpoint 9
 R->>P: Process 10 if present
 else transaction aborted
 R->>P: Retry 9 atomically
 end
~~~

## Replay
~~~mermaid
sequenceDiagram
 participant C as Reviewer
 participant R as Replay worker
 participant P as PostgreSQL
 C->>R: Mode and conversation
 R->>P: Freeze checkpoint and artifact manifest
 alt recorded
 R->>P: Read ordered inputs, decisions and pinned artifacts
 R->>R: Fold transitions and verify digest
 else counterfactual
 R->>R: Run isolated reducer with alternate pins and virtual clock
 end
 R->>P: Save run-scoped report
 R-->>C: Results via GET
~~~

Recorded mode reconstructs observed state using ordered dispositions, revision history, job responses including errors, timer firings and transition evidence. Verify canonical ordered transition tuples against captured digest. Missing artifacts fail closed. This checks reconstruction, not independent reclassification. Counterfactual preserves receipt intervals, regenerates timers and jobs, orders equal times by source before timer then job ID, records new outputs and timing. Never publish to live feed. Fresh inference can vary.

## Local deployment
~~~mermaid
flowchart LR
 CLI --> Go
 Browser --> Go
 subgraph Compose
 Go --> PG[(PostgreSQL)]
 Go -->|optional| Python
 Prometheus --> Go
 end
 PG --> Volume
~~~

ER diagram in [database design](DATABASE_DESIGN.md). Local profiles grow by phase.

## Stack review

Choice and entry phase | Need and fit | Simpler option | Burden
---|---|---|---
Go 1 | bounded concurrent API and worker roles in one binary | sequential script | cancellation, race tests
PostgreSQL 1 | durable journal and unique effects together | SQLite | vacuum, locks, backups
Compose 1 | repeatable database environment | native install | image and volume drift
Go testing 1 | table tests and race checks | manual fixtures | database test isolation
Python / FastAPI 3 | ML libraries behind typed HTTP | Go fixture adapter | model packaging, process memory, network
pytest 3 | parameterized multilingual fixtures | standard unittest | dependency management
Sarvam optional 3 | investigate hosted Indic recognition | synthetic adapter | authorization, privacy, quotas
faster-whisper optional 3 | local decoding with chunk wrapper | recorded text | compute, chunk alignment
LiveKit deferred | live room media transport | local file | sessions, reconnect and audio timing
SSE 3 | one-way resumable updates | polling | proxy buffering, slow clients
WebSockets deferred | future bidirectional controls | SSE plus REST | custom resume and heartbeat
Redpanda via Kafka APIs deferred | independent high-volume readers | PG journal | partitions, retention, offset coordination
Redis deferred | cache measured hot reads | indexed PG reads | invalidation and eviction
OpenTelemetry 4 | correlate async spans | structured IDs | collector, sampling
Prometheus 4 | lag and latency distributions | periodic counters | cardinality, retention
Go generator 4 | seeded revision and fault schedules | static replay | generator saturation
k6 optional 4 | independent HTTP load checks | Go generator | second harness and timing drift
GitHub Actions optional 4 | repeatable clean checks | local commands | runner secrets and minutes, require approval before remote use
React / TypeScript 5 | typed feed projection and history | plain HTML | bundle, dependency and reconnect state

## Phase 2 implementation record

The [current component diagram and transaction boundaries](PHASE_2_IMPLEMENTATION.md) supersede proposed flows for the implemented subset. ADRs 012–017 cover revision authority, anchors, pins, explicit coverage, durable obligation evaluation and dependency repair. The future inference and delivery diagrams remain proposals.

## Phase 3.1 amendment

The [repair report](PHASE_3_AMENDMENT_01_REPORT.md) documents the measured deployment, worker reuse scope and separate offline three-tier experiment. See [review contract](LLM_ADJUDICATION.md) for live boundaries.

## Phase 3.2 decision timing

With DETECTION=hybrid, pin INFERENCE_MODE=targeted for scoped exceptions and multilingual local scoring. The default single-view baseline remains available. The optional reviewed mode commits the local decision and any review job atomically. A separate Gemini worker claims only matching jobs. No remote call occurs in the transcript transaction. Review selects disagreement, exceptions, uncertainty, Devanagari and selected Hindi tokens plus every fifth position. Position sampling is deterministic and can be biased. The current synthetic allowlist limits live use.

A local confirmation remains visible while review is pending. Strong eligible deterministic evidence survives disagreement. Otherwise a valid negative can retract a weaker local match, a positive with conflicting exceptions defers, and a supported positive confirms. Unavailability, rate limits and timeouts leave work unresolved through bounded retries. Exhaustion records failure and indeterminacy absent strong evidence. Obsolete completions are recorded without changing alerts. The conversation stays unsettled while work is pending or failed. The [amendment report](PHASE_3_AMENDMENT_02_REPORT.md) separates measured local timing from historical provider timing.

## Phase 4

[Runtime and database diagrams](PHASE_4_IMPLEMENTATION.md) describe transactional change capture, scoped replay and model scheduling. The authoritative database retains the journal, current projections, history and replay images. [Recorded results](REPLAY_ARCHITECTURE.md) and [queue behavior](BACKPRESSURE_AND_SCHEDULING.md) document their limits.
