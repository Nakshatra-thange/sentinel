# Phase 4 implementation

[Plan](PHASE_4_IMPLEMENTATION_PLAN.md) · [Report](PHASE_4_REPORT.md) · [Operator instructions](PHASE_4_RUNBOOK.md)

## Runtime boundaries

```mermaid
flowchart LR
  Client -->|authenticated POST| GoAPI
  GoAPI -->|commit receipt| PostgreSQL
  PostgreSQL -->|claim| Fold[Conversation and deadline workers]
  Fold -->|one atomic fold| PostgreSQL
  PostgreSQL -->|leased job| Infer[Inference worker]
  Infer -->|loopback| Python[Local ONNX or fixture]
  Infer -->|fenced result| PostgreSQL
  PostgreSQL -->|delivery cursor| GoAPI
  GoAPI -->|SSE| Client
  GoAPI -->|read only| Replay[Bounded replay]
  PostgreSQL --> Replay
```

The existing receipt, source sequence, transcript authority, policy pins, timers, delivery cursor and result fencing remain authoritative. SQL consolidations stay inside the transaction. The optional remote review queue remains independent. No remote worker is launched by Phase 4. All services use the existing deployment paths.

## Data relationships

```mermaid
erDiagram
 tenants ||--o{ conversations : owns
 conversations ||--o{ journal : accepts
 journal ||--|| processing : tracks
 conversations ||--o{ pins : freezes
 policies ||--o{ pins : configures
 journal ||--o| revisions : transcript
 revisions ||--o| heads : current
 revisions ||--o{ evidence : supports
 evidence ||--o{ jobs : schedules
 jobs ||--o{ outputs : attempts
 pins ||--o{ obligations : requires
 pins ||--o{ decisions : governs
 decisions ||--o{ decision_evidence : cites
 decisions ||--o| transitions : changes
 alerts ||--o{ transitions : history
 conversations ||--o{ delivery : streams
 conversations ||--o{ replay_changes : records
```

The last edge is logical. The append-only ledger key is tenant, conversation and ordinal. It avoids a parent foreign-key lock on every job claim. Store reads require a matching authenticated parent. Trigger writes and the source change commit together. Database administrators are trusted.

## Code inventory

- Store changes in [004.sql](../backend/internal/store/004.sql), store.go, compliance.go, worker.go, jobs.go, [replay.go](../backend/internal/store/replay.go) and [telemetry.go](../backend/internal/store/telemetry.go).
- HTTP changes in api.go, stream.go and diagnostics.go. Python service.py adds an optional trace link without changing scoring.
- New tests in [integration](../backend/internal/integration) cover profiles, timings, replay, failures and scale. Existing phase3 and repair32 tests add replay assertions and a separate extended workload.
- Makefile, native.sh and profile4.sh, sql4.sh, scale4.sh, verify4.sh, extra4.sh, audit4.py and report4.py provide local tooling. Raw outputs live under [verification/p4](verification/p4).
- [ADR 025](adr/ADR-025.md), [ADR 026](adr/ADR-026.md) and [ADR 027](adr/ADR-027.md) document the tradeoffs.

## Migration and rollback

Migrate under the existing advisory transaction lock after 001–003. The application checks for replay_changes on readiness. A failed migration rolls back. A pre-004 conversation cannot acquire a synthetic creation record. Tests exercise fresh and repeated setup, 001, 002 and 003 upgrades (3.2 shares 003). To revert application behavior, stop writers, take a verified backup and restore the previous application against a tested compatible copy. Do not delete the ledger to roll back code.
