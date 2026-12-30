# SENTINEL architecture

Read left to right unless an edge points back. The default demo runs entirely on one host. The optional external path is disabled. These diagrams describe responsibilities and state, not independently deployed microservices.

## 1. System

~~~mermaid
flowchart LR
 Speech[Speech adapter or fixture] --> API[Go HTTP]
 Browser[React console] --> API
 API --> Store[(PostgreSQL)]
 Store --> Worker[Conversation and deadline loops]
 Worker --> Store
 Store --> Jobs[Inference worker]
 Jobs --> CPU[Python ONNX]
 CPU --> Jobs
 Jobs --> Store
 Store --> Replay[Read only reconstruction]
 Replay --> API
 Store --> Delivery[Delivery log reader]
 Delivery --> Browser
~~~

See [console](../backend/cmd/console/main.go), [process entry](../backend/cmd/sentinel/main.go) and [database schema](../backend/internal/store/001.sql).

## 2. Ingestion

~~~mermaid
sequenceDiagram
 participant C as Client
 participant A as Handler
 participant D as PostgreSQL
 C->>A: Bearer and typed event
 A->>D: Resolve tenant and validate parent
 A->>D: Accept under conversation lock
 alt New input
 D->>D: Journal and processing row
 else Retry
 D->>D: Compare existing identity and content
 end
 D-->>A: Commit receipt or reject conflict
 A-->>C: HTTP outcome
~~~

[DB.Accept](../backend/internal/store/store.go) separates committed receipt from a completed judgment.

## 3. Transactional processing

~~~mermaid
flowchart LR
 Claim[Lock eligible parent] --> Order{Next sequence available}
 Order -->|No| Gap[Record gap or wait]
 Order -->|Yes| Fold[Validate event and fold]
 Fold --> Effects[Evidence decisions jobs and delivery]
 Effects --> Checkpoint[Update progress]
 Checkpoint --> Commit[Atomic commit]
 Fold -->|Error| Abort[Rollback or retry path]
~~~

[DB.Step and DB.Run](../backend/internal/store/worker.go) serialize changes within a call. Retry and terminal processing status are distinct from semantic uncertainty.

## 4. Conversation lifecycle

~~~mermaid
stateDiagram-v2
 [*] --> CREATED
 CREATED --> ACTIVE: start
 ACTIVE --> DRAINING: end
 ACTIVE --> INCOMPLETE: idle
 INCOMPLETE --> ACTIVE: resumed speech or progress
 INCOMPLETE --> DRAINING: end
 DRAINING --> CLOSED: normal complete drain
 DRAINING --> INCOMPLETE: drop or pending partial
 CLOSED --> CLOSED: accepted correction
~~~

[Transition](../backend/internal/core/core.go) handles event legality. Worker wakeups also advance lifecycle. Closure and settlement differ.

## 5. Revision authority

~~~mermaid
flowchart LR
 First[First accepted turn] --> Head[Current head]
 Head -->|Partial replacement or final| New[Append revision]
 Head -->|Explicit post-final correction| New
 New --> Invalidate[Link predecessor to successor]
 Invalidate --> Recompute[Revisit affected evidence and jobs]
 Recompute --> Head
~~~

[fold.revise](../backend/internal/store/compliance.go) preserves prior text. Corrections must identify the replaced revision. A final may arrive without any partial.

## 6. Logical alert state

~~~mermaid
stateDiagram-v2
 [*] --> PROVISIONAL
 [*] --> CONFIRMED
 [*] --> INDETERMINATE
 PROVISIONAL --> CONFIRMED
 PROVISIONAL --> INDETERMINATE
 PROVISIONAL --> RETRACTED
 CONFIRMED --> RETRACTED
 CONFIRMED --> INDETERMINATE
 INDETERMINATE --> PROVISIONAL
 INDETERMINATE --> CONFIRMED
 INDETERMINATE --> RETRACTED
 RETRACTED --> PROVISIONAL
 RETRACTED --> CONFIRMED
 RETRACTED --> INDETERMINATE
~~~

[Legal and Judge](../backend/internal/engine/engine.go) distinguish a decision from a change of state. The transition ordinal stays attached to the same identity.

## 7. Temporal obligation

~~~mermaid
flowchart LR
 Start[Trigger and pinned window] --> Pending[Persist deadline and eligibility]
 Pending --> Evaluate[Evaluate current evidence]
 Wake[Due worker after restart] --> Evaluate
 Evaluate -->|Timely satisfying fact| S[Satisfied]
 Evaluate -->|Elapsed and covered absence| V[Violated]
 Evaluate -->|Elapsed and insufficient evidence| U[Indeterminate]
 Late[Late arrival or correction] --> Evaluate
~~~

[Window](../backend/internal/engine/engine.go) uses event time. A processing timer is not evidence of absence. Recovery and terminal timer behavior are covered by [fault tests](FAULT_INJECTION.md).

## 8. Inference and optional review

~~~mermaid
flowchart LR
 Turn[Eligible final] --> J[Durable job]
 J --> Claim[Worker claim]
 Claim --> Local[ONNX views]
 Local --> Check[Validated completion]
 Check --> Fusion[Policy fusion]
 Fusion -->|Eligible reviewed mode only| Review[Separate external review job]
 Review --> CheckReview[Validate schema evidence and authority]
~~~

[Job.Call and DB.Complete](../backend/internal/store/jobs.go) keep the remote wait outside the parent lock. Targeted local mode does not request review.

## 9. Fencing

~~~mermaid
flowchart LR
 Lease[Claim generation g] --> Answer[Result and fingerprint]
 Answer --> Lock[Lock parent and job]
 Lock --> Check{Generation and dependencies current}
 Check -->|Yes and valid| Winner[Commit one winner]
 Check -->|No| Reject[Discard or retain rejected attempt]
 Retry[Expired lease] --> Next[Generation g plus one]
 Next --> Check
~~~

Superseded work may finish physically. Its output must not replace a newer head or context.

## 10. Recorded replay

~~~mermaid
flowchart LR
 Log[Ordered row images] --> Limit[Origin and size checks]
 Limit --> Fold[Private relation maps]
 Fold --> Hash[Canonical digest]
 Tables[Live rows in same snapshot] --> Hash2[Independent digest]
 Hash --> Compare[Compare fields]
 Hash2 --> Compare
 Limit -->|Insufficient history| Stop[Partial or blocked]
~~~

[DB.Replay](../backend/internal/store/replay.go) runs synchronously, in a read-only repeatable snapshot with one process slot, a five-second context, 32,768-change and 16 MiB bounds. It does not prove the original detector was correct.

## 11. Counterfactual

~~~mermaid
flowchart LR
 Snapshot[Reconstructed state] --> Validate[One code and compatible override]
 Validate --> Rules[Instant rule alternative]
 Validate --> Scores[Recorded score alternative]
 Validate --> Window[Supported policy window]
 Rules --> Diff[Ephemeral differences]
 Scores --> Diff
 Window --> Diff
 Diff --> Client[Result with provenance]
~~~

[Override scope](REPLAY_ARCHITECTURE.md) excludes model substitution and arbitrary sequential edits. No mutation edge leads to the journal.

## 12. SSE delivery

~~~mermaid
sequenceDiagram
 participant B as Browser
 participant A as API
 participant D as Database
 B->>A: Authenticated GET and optional Last-Event-ID
 A->>D: Check tenant parent and cursor
 loop While connected
 A->>D: Read ordered delivery rows
 A-->>B: ID and payload or heartbeat
 B->>A: Refresh bounded projections on progress
 end
 B->>A: Resume with last accepted ID
~~~

[Server stream](../backend/internal/api/stream.go) and [browser cursor](../frontend/src/live.ts) tolerate gaps in global IDs.

## 13. Backpressure

~~~mermaid
flowchart LR
 Input --> Limits[Request size and backlog checks]
 Limits -->|Accepted| Work[Durable work]
 Limits -->|Rejected| Client[Caller handles rejection]
 Work --> Pool[Bounded workers]
 Pool --> Cap{Job capacity}
 Cap -->|Available| Queue[Leased inference]
 Cap -->|Exhausted| Failed[Explicit failure and unsettled status]
 Queue --> Busy[Busy service or timeout]
 Busy --> Retry[Bounded retry or failure]
~~~

Backpressure limits work in flight. It does not bound lifetime database size.

## 14. Cross-process tracing

~~~mermaid
flowchart LR
 Receipt[Journal commit] --> Parent[Tenant conversation and position]
 Parent --> Process[Worker commit]
 Parent --> Link[Fingerprint link]
 Link --> Claim[Claim and model request]
 Claim --> Complete[Completion]
 Parent --> Flush[SSE flush]
 Flush --> Client[Separate client measurement]
~~~

[Trace4](../backend/internal/store/telemetry.go) emits correlated local spans. [Observability](OBSERVABILITY.md) separates process clocks, receipt boundaries and client latency. There is no hosted distributed collector.

## 15. Frontend

~~~mermaid
flowchart LR
 Login[Memory only key] --> Desk[Authenticated shell]
 Desk --> List[Bounded desk request]
 Desk --> Selected[Selected call]
 Selected --> Cursor[Abortable fetch stream]
 Cursor --> Refresh[Versioned snapshot refresh]
 Refresh --> Inspect[Transcript and evidence]
 Selected --> Lab[Replay Lab]
 Desk --> Metrics[Diagnostics and metrics]
 Desk --> Archive[Static results v1]
 Logout[Logout] --> Unmount[Unmount session and cancel readers]
~~~

[Dashboard design](DASHBOARD_ARCHITECTURE.md) documents refresh and isolation limitations. Mermaid source is included for compatible viewers. No local Mermaid renderer was installed.
