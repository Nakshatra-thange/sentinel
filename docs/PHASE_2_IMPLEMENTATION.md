# Phase 2 architecture and implementation

See [plan](PHASE_2_IMPLEMENTATION_PLAN.md), [authority](TRANSCRIPT_LIFECYCLE.md), [engine](POLICY_ENGINE.md), [temporal semantics](TEMPORAL_EVALUATION.md), [alerts](ALERT_LIFECYCLE.md), [operations](PHASE_2_RUNBOOK.md) and [verification](PHASE_2_REPORT.md).

~~~mermaid
flowchart TD
 Source --> API[Authenticated Go API]
 API --> T1[Admission transaction]
 T1 --> Journal[(PostgreSQL journal)]
 API --> Pins[Policy versions and pins]
 Journal --> Worker[Go worker pool]
 Due[(Due obligations)] --> Worker
 Worker --> Lock[Lock conversation]
 Lock --> Heads[Revision heads and evidence]
 Pins --> Engine[Deterministic engine]
 Heads --> Engine
 Engine --> Effects[Obligations and alert decisions]
 Effects --> Commit[Commit T2 with checkpoint or timer firing]
 Commit --> Views[Authenticated read views]
~~~

Only one PostgreSQL authority. T1 commits validated client input and processing row before returning 202. Successful receipt does not imply evaluation. T2 holds the same conversation lock across revision selection, evidence invalidation, evaluation, history writes, disposition and checkpoint. Buffering may advance the disposition checkpoint, never the applied prefix. A separate transaction under the same lock evaluates due timers without manufacturing producer input. Tenant locks serialize policy publication, activation and conversation creation. There are no external model calls or live notifications.

~~~mermaid
sequenceDiagram
 participant W as Worker
 participant P as PostgreSQL
 participant R as Replacement
 W->>P: Lock parent and write transcript and evidence
 W->>P: Write obligation or transition
 W--xP: Process exits before commit
 P->>P: Abort all changes and release lock
 R->>P: Claim unchanged source prefix or unfired obligation
 R->>P: Commit effects with checkpoint or firing
~~~

## Additive migration

[002.sql](../backend/internal/store/002.sql) runs after unchanged 001 under one advisory transaction lock. Marker phase2 has a single global version key 2. Readiness checks both markers and the original schema probe. Existing conversations receive legacy=true. New rows default false. No backfill or historical classifications. Existing active legacy sessions can continue ingestion without newly assigned policies. Original journal triggers remain. Use forward migrations and backup restore as described in Phase 1. The marker is not a catalog drift detector.

C below denotes tenant and conversation UUIDs, P code and V immutable version, J journal position. Composite FKs always include tenant. Indexes follow PKs and unique constraints unless specified. Immutable tables reject UPDATE and DELETE via trigger. New data retains the original operator trust and indefinite local retention.

Table | Key, constraints and access | Owner and mutability
---|---|---
policies | tenant/P/V PK, tenant FK, positive version, config JSONB | admin append only
active_policy | tenant/P PK, tenant/P/V FK | admin compare and switch
pins | C/P PK, C/P/V unique, session and policy FKs | creation inserts immutable selection
revisions | C/J PK and journal FK, C/utterance/J unique, partial unique index for claimed revision numbers, nonfinal index | T2 immutable receipt classification
heads | C/utterance PK, matching revision FK | T2 current pointer
evidence | C/J/P PK, revision and exact pin FKs, partial relevant index | T2 immutable detector results
invalidations | C/J PK, predecessor and successor revision FKs | T2 append on replacement
obligations | C/P PK, pin FK, due index on unfired eligibility | T2 or timer updates window, state and firing
decisions | global identity n PK, C/P/n unique, pin and journal cause and coverage FKs, anchor history index | immutable T2 and timer evaluations
decision_evidence | C/P/n/J PK, same-scope decision and observation FKs | append-only provenance
alerts | tenant/id PK, C/P/anchor unique, C/P/id unique, pin FK | T2 or timer updates current state and ordinal
transitions | tenant/id/ordinal PK, decision number unique, same-scope alert and decision FKs | immutable state changes

~~~mermaid
erDiagram
 tenants ||--o{ policies : defines
 policies ||--o| active_policy : selects
 policies ||--o{ pins : fixes
 conversations ||--o{ pins : owns
 conversations ||--o{ journal : accepts
 journal ||--|| processing : tracks
 journal ||--o| revisions : supplies
 revisions ||--o| heads : current
 revisions ||--o| invalidations : superseded
 revisions ||--o{ evidence : supports
 pins ||--o{ evidence : evaluates
 pins ||--o| obligations : schedules
 pins ||--o{ decisions : governs
 evidence ||--o{ decision_evidence : cited
 decisions ||--o{ decision_evidence : links
 pins ||--o{ alerts : scopes
 alerts ||--|{ transitions : changes
 decisions ||--o| transitions : explains
~~~

## Security boundary

All new routes share bearer authentication and derive tenant from digest lookup. Tenant keys are local full-authority credentials for policy activation, correction and historical reads. Foreign identifiers look absent. Database operators remain privileged. Parameterized values and server-selected SQL projections prevent client-supplied expressions. No user regex or executable rules. UTF-8, request, depth, transcript and configuration bounds still apply. Exposed raw synthetic content is restricted to authenticated local views. Do not submit actual credentials or private conversations. No production RBAC, redaction, secret rotation automation, tamper-proof audit or certification.
