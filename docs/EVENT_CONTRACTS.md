# Event contract v1

JSON, UTF-8. IDs are UUIDs unless specified. Times are RFC3339 UTC microseconds. All fields mandatory except those marked ?. Reject unknown fields, duplicate keys, malformed timestamps and incompatible versions. New incompatible semantics require a new major version.

Field | Authority and meaning
---|---
schema_version | producer integer 1
event_id | producer, stable across retries, unique within tenant across lanes
event_type | producer, exact name below
tenant_id, conversation_id | producer echoes authorized resource, server verifies
source_id | registered producer UUID, server principal for internal events
sequence_number | positive int64, sole external sequencer per conversation starts at 1. Internal producers use allocated lane position
occurred_at | producer observation time, internal server decision time
received_at | server only, first durable admission timestamp taken inside transaction
trace_id | server assigned 32 lowercase hex, diagnostic only
payload | producer object below
lane, position | server only, input or feed and dense positive int64 per conversation per lane

Client omits server fields. Equality uses RFC 8785 canonical client JSON with integers limited to safe JSON range. Hash before storage using tenant keyed HMAC-SHA256 with retained key version. Replay reads retained sanitized payload. Same ID and hash returns original receipt, different content or reused external sequence with different ID returns conflict. External events enter input only. Feed mirrors applied external changes as new server events with same type and payload plus origin_event_id and original_sequence_number in payload. Internal types cannot be posted.

## Payloads

Name | Body and constraints
---|---
conversation.started | participants array of {id,role}, roles agent/customer/unknown, distinct registered IDs matching creation, sequence 1. occurred_at fixes start
conversation.progress | through timestamp, producer asserts complete audio transcription coverage through this time for contiguous prefix. Also heartbeat
transcript.partial | U below, first hypothesis
transcript.revised | U, replacement partial
transcript.finalized | U, complete snapshot, may be first
transcript.corrected | U plus replaces_revision integer and reason string, authorized final amendment
conversation.ended | through timestamp ≤ occurred_at and reason normal/drop. occurred_at fixes end, normal requires through=end. Drop implies uncertain terminal coverage
policy.deadline_reached | timer_id, generation integer, due_at, kind obligation/gap/drain/idle/job, anchor string. Input from scheduler
inference.requested | job_id, policy_version_id, utterance_id, revision, context_hash, model_ref, tier 2/3, expires_at. Internal feed audit, queue is jobs
inference.completed | job_id, attempt integer, context_hash, result_id, label positive/negative/unknown, score? number 0..1, spans array of {revision_id,start,end} Unicode scalar half-open offsets in sanitized text. Input
inference.failed | job_id, attempt, context_hash, result_id, code timeout/unavailable/invalid/overload, terminal boolean. Input
alert.created | A below with from=null and initial state
alert.confirmed, alert.retracted, alert.indeterminate, alert.provisional | A, subsequent transitions to named state
conversation.status | state and reason string, feed for lifecycle changes including creation
alert.evidence | alert_id, ordinal and evidence_id for supplemental evidence, feed

U = utterance_id, revision positive integer, participant_id, role, text (1–8192 UTF-8 bytes), language en/hi/mixed/unknown, start_at and end_at inclusive speech times with start ≤ end in session. Role is per-revision attribution and must match selected participant. A speaker correction selects another participant or unknown. A = alert_id, policy_version_id, anchor, ordinal positive integer, from, to, evidence_id, reason_code and intervention string. First confirmed uses created only. Restrict job metadata to audit readers.

## Two orders and repair

Adapter serializes all speakers. Input position records admission including timer and result races. Buffer ahead-of-prefix external rows in journal with buffered disposition. On missing sequence schedule gap at first receipt +2 s. Hold at most 128 ahead, reject larger jumps with retryable 409 and expected sequence. On fill drain buffered prefix under lock. On timeout record missing ranges, apply available snapshots in source order with uncertainty, advance scan frontier and retain holes until repaired. No start means defer scoring. Rebuild impacted timeline on late fill, including previously buffered end. Progress cannot prove completeness across holes. Reject new external speech sequences after known end sequence except corrections. Accept delayed earlier events and amendments through end receipt +24 h then 410. Validate deferred constraints at fold, quarantine contradictions.

Use highest valid revision per utterance. Equal content and revision across new sequence is a no-op, conflicting snapshot at same revision quarantines and flags uncertainty. Ignore lower arrivals for current text. Missing revision numbers are safe for self-contained snapshots, record discontinuity. Final seals against ordinary higher revisions. Corrections must increase and reference current final. Buffer missing predecessor until repair, mark unresolved at gap timeout. Resolve conflicting arrivals by canonical source sequence when rebuilding. Recompute downstream obligations and context on text, timing or attribution changes. A spoken self-correction in a new utterance preserves the earlier speech. No assumption of ASR truth.

## Timers and inference

Due timers indexed by database wall time. Scheduler locks conversation then due row, appends unique (timer,generation) input and marks fired atomically. Restart scans overdue rows. Recheck generation and obligation under reducer lock. Reschedule via new generation. Record actual fire time. For policy deadline D schedule evaluation at D+2 s grace. Use latest contiguous through assertion, never infer coverage from silence. Later progress triggers reevaluation.

Hash ordered relevant revision IDs, speaker roles, coverage and obligation facts, pinned policy/config, prompt, tier and model artifact digest. Jobs unique per anchor and dependency generation including hash. Recompute hash and compare active job ID, generation, attempt, target revision and unexpired receipt time under lock before applying. Archive mismatches as stale. Invalidate dependent jobs on context change and resubmit if needed. A result preceding a queued correction can affect history temporarily, then must be superseded.

Proposed limits per instance: 8 concurrent calls, tenant pending cap 256 under quota lock, fair round robin. Claim pending job in short transaction with attempt token and 3 s lease. Call outside transaction. Tier 2 timeout 600 ms, tier 3 2 s, absolute budget 3 s per chain. Retry one transient failure with 50–100 ms recorded jitter only if budget allows. Persist attempt and result input together, reducer schedules retries. Expired lease or absolute timer yields failure input if no timely completion journaled. Cancel obsolete work best effort. Five consecutive transport failures open circuit 30 s then one probe. Overload or exhaustion records terminal failure and uncertain dependent verdict. Preserve independent rule findings.

Internal envelope conventions: use UUIDv4 input IDs and UUIDv5 feed IDs derived from a reserved namespace and tenant, session and feed position. Persist terminal job attempt outcome once. A later response for an already settled attempt is recorded only as a stale diagnostic in the audit trail with job ID, attempt and response digest. Server timestamps apply to internal events. Timer anchors encode the target job, obligation or gap ID. Result spans must reference revisions in the captured job request. When a policy requires evidence independent of any existing utterance, evaluate its absence via timers and deterministic coverage checks. Semantic jobs always attach to an observed revision.

## Implemented Phase 2 subset

[Transcript authority](TRANSCRIPT_LIFECYCLE.md) defines exceptions to the Phase 1 end fence and finality rules. [Temporal evaluation](TEMPORAL_EVALUATION.md) requires explicit progress. Normal end does not advance coverage by itself. Internal deadlines use durable obligation and decision records under the parent lock rather than inserting an external sequence. Alert transitions are database history only. Legacy conversations are never retroactively pinned.
