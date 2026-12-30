# Phase 1 implementation notes

Scope is local synthetic text. [ADR-011](adr/ADR-011.md) records implementation choices. The [runbook](PHASE_1_RUNBOOK.md) is authoritative for today's commands and HTTP subset.

~~~mermaid
flowchart LR
 Producer --> HTTP[Go API]
 HTTP --> PG[(PostgreSQL)]
 Worker[Bounded Go workers] --> PG
 CLI[Migration and seed roles] --> PG
 PG --> HTTP
 HTTP --> Reader
~~~

One Go module, shared explicit SQL and four executable roles plus eventgen. No broker is needed for this workload. A committed row remains discoverable without a second publication step. PostgreSQL also serializes lifecycle changes. This couples availability and queue throughput to one primary.

## Storage

Embedded internal/store/001.sql executes in one advisory-locked transaction. Version 1 creates tenants, conversations, journal and processing plus a schema marker. Repetition is safe on the expected schema. Readiness probes version, required relations and selected columns, writable session and primary status. It does not validate arbitrary catalog drift. Maintain forward migrations. For rollback stop writers, restore a verified pre-upgrade backup to a new database, reconcile accepted work and switch configuration. No automated down migration.

Tenants store digests. Conversations store immutable creation spec, creation key, projection, scheduling and counters. Primary key (tenant,id), unique (tenant,request_key). Journal primary key (tenant,conversation,pos), unique tenant/event and tenant/conversation/seq. Composite references protect tenant membership for journal and processing. Trigger rejects ordinary journal UPDATE and DELETE. The database owner can bypass this. Processing has one row per journal position. Indexes support service order and status inspection. Session roster remains bounded in JSONB.

### Admission

~~~mermaid
sequenceDiagram
 participant A as API
 participant P as PostgreSQL
 A->>P: Authenticate key digest
 A->>A: Validate typed envelope
 A->>P: T1 lock tenant conversation
 A->>P: Insert journal, pending row and counter
 P-->>A: Synchronous commit
 A-->>A: Return HTTP 202 receipt
~~~

Require one registered sequencer, matching roster and route. Server receipt is database wall time at insert. Occurrence and speech times are producer metadata. T1 uses READ COMMITTED, locks parent first and allocates position accepted+1. Failed writes release the position. T1 never touches external services. A lost commit reply is ambiguous, so retry unchanged.

### Identical retry

~~~mermaid
sequenceDiagram
 participant C as Client
 participant A as API
 participant P as PostgreSQL
 C->>A: Resend same identity
 A->>P: Lock parent and compare original JSONB
 alt equivalent
 P-->>A: Original position and receipt
 A-->>C: 202 after commit
 else changed
 A-->>C: 409 conflict
 end
~~~

Equality covers the complete validated client object including timestamp strings, IDs, payload and sequence. Object member order and formatting are irrelevant. Array order matters. Receipt time and position are excluded. Keys are lower-case and unique, unrelated fields rejected. Unique indexes arbitrate races even across two conversations reusing an event ID. Creation retries return the original CREATED representation, GET returns current state.

### Concurrent processing

~~~mermaid
sequenceDiagram
 participant W as Worker one
 participant P as PostgreSQL
 participant V as Worker two
 W->>P: Lock eligible conversation A
 V->>P: Skip A and lock B
 W->>P: Apply sequence processed plus one for A
 V->>P: Commit B independently
 W->>P: Commit A with checkpoint and status
~~~

Claim by service time using FOR UPDATE SKIP LOCKED, then inspect the next source sequence under that lock. T1 and T2 use the same parent-first ordering. Neither locks a second conversation. Locks can delay admission for a hot session. No call to an inference or other external service while locked.

Position is append order. Checkpoint means all arrivals through it have a disposition, possibly buffered. Processed counts the contiguous applied sequence prefix, pending = accepted − processed including terminal and buffered. Revision numbers never reorder events. A jump beyond processed+129 returns 409. Missing next sequence suspends that conversation until another admission. Health changes BUFFERING → GAP at two seconds. Repair resumes in sequence. No interpolation across unknown speech.

Sequence 1 must start with the exact roster. New start or end duplicates cannot replace earlier facts. End arriving ahead reserves the last sequence. An end earlier than an already admitted later sequence conflicts. Empty earlier slots can fill within 24 hours of end receipt. No later speech sequence or post-final amendment endpoint yet. Speech before start or ending after observation blocks processing. Partial, revised, finalized and progress events advance processing without a compliance judgment. Idle active sessions become INCOMPLETE after 60 seconds without new applied work, resume on valid input. End enters DRAINING, then after five seconds from receipt closes on normal end and final coverage of observed partial revision numbers. Drop or unmatched partial yields INCOMPLETE. The check is provisional until full revision handling. While a sequence gap holds work, gap health takes priority over idle evaluation.

### Rollback

~~~mermaid
sequenceDiagram
 participant W as Worker
 participant P as PostgreSQL
 W->>P: Lock parent and update projection
 W->>P: Mark applied in open transaction
 W--xP: Process exits before commit
 P->>P: Roll back projection and disposition
~~~

### Recovery

~~~mermaid
sequenceDiagram
 participant R as Restarted worker
 participant P as PostgreSQL
 R->>P: Scan eligible parents and lock
 P-->>R: Durable processed prefix
 alt previous commit missing
 R->>P: Apply same sequence and commit
 else commit survived
 R->>P: Consider only next sequence
 end
~~~

Permanent transition errors set terminal and BLOCKED atomically. Transient folds record attempt and next eligible wall time with capped exponential delay. For SQLSTATE 40001, 40P01 or 55P03 after target selection, a second transaction locks the parent and verifies old prefix, attempt and status before recording failure. A competing success wins. At the configured limit the session blocks. Connection loss and cancellation roll back without consuming poison budget. Process-level retry backs off independently. Attempts count recorded outcomes, excluding killed, uncommitted executions. No administrative unblock API.

## Local security and operations

Digest lookup authenticates each bearer secret before tenant access. Queries scope tenant and conversation. Source registration is per session. Database constraints enforce relationship isolation. Worker and local operator are trusted across tenants. No forced RLS, signed sessions, separate user permissions, automated expiry, rate limiting, transcript redaction, access audit, purge or TLS enforcement yet. Use only invented text. Never submit personal data. Raw inputs remain in the local journal. Key rotation requires updating the same slot and reseeding. Removing a key from configuration alone does not revoke its database row.

JSON slog records service and request correlation, duration and selected event identifiers at debug level. No credentials or transcript logging by application code. Review PostgreSQL logging separately. Signals cancel workers and bound HTTP drain, with a hard process deadline. Diagnostic SQL reports counts and pending age. A process crash can leave a client uncertain about success, never a guarantee of exactly-once delivery. No protection against storage loss.
