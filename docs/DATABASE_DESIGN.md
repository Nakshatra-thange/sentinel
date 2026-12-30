# PostgreSQL logical design

Proposed dictionary, no migrations. Every row includes tenant_id UUID FK tenants except tenants itself. Every PK, unique key, index and FK implicitly starts with tenant_id. C means conversation_id UUID FK conversations. Child references within a conversation include C and reference a matching composite unique key. All IDs UUID unless noted. i bigint, t timestamptz, s text, j JSONB, b boolean, ? nullable. Named parent references denote FKs. Enum checks per contracts. U means unique, I secondary index. Standard PK lookup implied. Index FK columns for deletion. Global due scans additionally index (due_at,tenant_id) on pending rows via restricted scheduler.

Retention classes proposed for synthetic data: H session bundle through 30 days after end or inactivity, delete atomically including dependent runs. P retained while referenced plus 30 days after retirement. F feed 48 h. K request receipts 24 h. T tenant lifetime. Disable admission on purge. Audit history bounded by retention.

Relation and purpose | PK and remaining columns | Constraints, access, writer and retention
---|---|---
tenants ownership | tenant_id, name s, enabled b, quota i | admin lock for activation and creation, T
conversations session | C, source_id, categories s[], created_at t, started_at t?, ended_at t?, end_received t?, next_input i, next_feed i | I(created_at), API allocates IDs and positions, reducer sets boundaries, H
participants roster | C+participant_id, role s | creation, lookup attribution, H
policies identity | policy_id, code s, active_id? FK versions within policy | U(code), activation compare and swap, P
versions immutable body | version_id, policy_id FK policies, version i, body j, digest s, created_at t | U(policy_id,version), U(policy_id,version_id), admin insert, P
pins session rules | C+policy_id, version_id FK versions within policy, config_ref s | creation snapshot, read on fold, H
journal durable inbox | C+position i, event_id, source_id, sequence i, external b, type s, schema i, occurred t, received t, trace s, hash s, key_version i, payload j | U(event_id), U(C,sequence) external only, I(C,received), T1 or internal append, H
dispositions processing history | C+input_pos i+applied_at_pos i both FK journal, outcome s, reason s, attempts i, reducer_ref s | append on buffering, application or quarantine, I(C,applied_at_pos), T2, H
state live checkpoint | C, status s, checkpoint i, frontier i, holes int8multirange, coverage t?, serviced t, snapshot j | I(serviced), creation initializes, T2 rebuildable obligations and revision head cache, H
utterances logical anchors | C+utterance_id, first_pos i FK journal | T2 groups snapshots, H
revisions speech history | C+revision_id, utterance_id FK utterances, revision i, participant_id FK participants, input_pos i FK journal, start_at t, end_at t, language s, text s, final b | U(C,utterance_id,revision), I(C,start_at), T2 accepted snapshots, conflicts remain in journal, H
timers wakeups | C+timer_id+generation i, kind s, anchor s, due_at t, status s, fired_pos i? FK journal | U(C,kind,anchor,generation), I(status,due_at), T2 plans, scheduler fires, H
jobs durable inference | C+job_id, version_id FK versions, anchor s, revision_id FK revisions, context_hash s, generation i, tier i, model_ref s, request j, status s, attempt i, lease_until t?, expires_at t, ready_at t | U(C,version_id,anchor,generation,tier), I(status,ready_at), I(lease_until), T2 enqueues, pool claims, H
results attempt evidence | C+result_id, job_id FK jobs, attempt i, input_pos i FK journal, response j, elapsed_ms i, disposition s | U(C,job_id,attempt), pool stores first terminal attempt response, T2 marks stale or applied, H
alerts logical identity | C+alert_id, version_id FK versions, anchor s, state s, ordinal i | U(C,version_id,anchor), I(C,state,alert_id), T2 locks via parent, H
evidence reasoning | C+evidence_id, alert_id FK alerts, input_pos i FK journal, reason s, facts j | I(C,alert_id,input_pos), T2 immutable explanation and coverage, H
evidence_revisions support | C+evidence_id FK evidence+revision_id FK revisions | T2 many-to-many lookup, H
evidence_results support | C+evidence_id FK evidence+result_id FK results | T2 many-to-many lookup, H
transitions history | C+alert_id FK alerts+ordinal i, evidence_id FK evidence, from_state s?, to_state s, changed_at t | U(C,evidence_id), T2 appends only legal changes, H
feed transactional outbox | C+position i, event_id, envelope j, created_at t | U(event_id), I(created_at), API creation or T2 append, SSE range read, F
requests retry receipts | actor_id+path s+key UUID, hash s, response j, status i, expires_at t | I(expires_at), API transactional dedup, K
runs isolated replay | run_id, C, mode s, checkpoint i, manifest j, status s, digest s?, error s?, lease_until t? | I(status,lease_until), API freezes manifest, worker leases and completes, H
run_items comparison | run_id FK runs+position i+alert_id, body j | replay worker replaces incomplete run output transactionally, H
audit access trail | audit_id, actor_id, action s, resource s, occurred t, outcome s | I(resource,occurred), append for access and admin, 30 days independent of resource

Journal retains original sanitized envelopes. Revisions and state are query projections. JSON stores immutable documents or derived snapshots, never independently editable relationships. Version status derived from pointer and activation audit. Use disjoint server UUID namespace for feed versus input (reserve UUIDv5 for feed and require UUIDv4 for input). Enforce pin membership via unique (C,version_id) on pins and matching jobs and alerts FKs. Keep model, prompt, config and reducer artifacts by digest in read-only local archive for H, manifest records identifiers and checksums. Missing bytes invalidate replay.

~~~mermaid
erDiagram
 tenants ||--o{ conversations : owns
 tenants ||--o{ policies : defines
 tenants ||--o{ requests : deduplicates
 tenants ||--o{ audit : records
 policies ||--|{ versions : publishes
 versions ||--o{ pins : fixes
 conversations ||--o{ pins : uses
 conversations ||--o{ participants : includes
 conversations ||--|| state : projects
 conversations ||--o{ journal : accepts
 journal ||--o{ dispositions : tracks
 conversations ||--o{ timers : schedules
 conversations ||--o{ utterances : groups
 utterances ||--|{ revisions : changes
 participants ||--o{ revisions : speaks
 journal ||--o| revisions : provides
 revisions ||--o{ jobs : prompts
 jobs ||--o{ results : returns
 pins ||--o{ jobs : governs
 pins ||--o{ alerts : governs
 alerts ||--|{ transitions : changes
 alerts ||--|{ evidence : explains
 evidence ||--o| transitions : supports
 evidence ||--o{ evidence_results : links
 results ||--o{ evidence_results : cited
 evidence ||--o{ evidence_revisions : links
 revisions ||--o{ evidence_revisions : cited
 conversations ||--o{ feed : streams
 conversations ||--o{ runs : compares
 runs ||--o{ run_items : contains
~~~

Expected B-tree lookup O(log N), ordered page O(log N + page size) before joins. Fetch evidence in batches. Normal fold scans affected policies and bounded context. Full repair may cost O(turns × policies + revisions) with indexed traversal and repeated repair can be quadratic across a session. Measure hot parent lock waits, JSON size, vacuum lag and oldest due age before adding snapshots or partitioning. No independent processed-events table needed because checkpoint and dispositions share T2.

For a failed fold at position p, lock the conversation after rollback, verify checkpoint p−1 and upsert disposition (p,p) as retrying with incremented attempts. Preserve the counter when T2 replaces retrying with its final outcome. A buffered row applied later gets an additional disposition keyed by the repair input. A checkpoint means consumed through position, including deferred rows. Retain replay digests independently of short-lived feed rows by ordering transitions by causal input position then policy code, anchor and ordinal. Save the original transition tuples and configuration references in the frozen manifest at request time under a consistent snapshot.
