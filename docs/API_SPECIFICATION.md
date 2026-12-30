# Implemented Phase 3 additions

GET /v1/conversations/{id}/stream uses tenant auth and a decimal Last-Event-ID. See [exact delivery contract](SSE_DELIVERY.md) for timing, status codes and the supported event set. This section takes precedence over the earlier proposed stream limits below. Obligation reads add failures and terminal. Compliance settlement also checks unfinished or failed jobs.

Internal loopback port 18082 exposes GET /health, GET /ready and bearer-authenticated POST /v1/infer. See [schema](../inference/service.py) and [identity rules](INFERENCE_ARCHITECTURE.md). Responses carry explicit inference_mode. A configuration mismatch returns 409. Payload limit 65536 bytes, strict field set, no batching. Busy returns 429. Timeouts return 504. General model failure returns 503. No public inference or raw score endpoint.

# Proposed HTTP v1

Base /v1. JSON objects described by required field names, ? optional. UUID IDs, timestamps and event types follow [contracts](EVENT_CONTRACTS.md). Bearer principal fixes tenant and scopes. Follow [security](SECURITY.md). No public list across tenants.

Route | Request | Success
---|---|---
POST /conversations | {source_id, participants:[{id,role}], categories:[insurance/finance/support]} | 201 C, including immutable active versions for requested categories. Reject empty selection
POST /conversations/{id}/events | one client envelope | 202 {event_id,position,received_at}, indicates durability only
GET /conversations/{id} | none | 200 C
GET /conversations/{id}/transcript | history? boolean default false | 200 page of U plus revision_id, event_id and disposition
GET /conversations/{id}/alerts | state? enum | 200 page of {alert_id,anchor,policy_version_id,state,ordinal,transitions:[A],evidence:[E]}
POST /policies/validate | P | 200 {valid:boolean,issues:[{path,code}]}, no writes
POST /policies | P | 201 {policy_version_id,digest,status:draft}
POST /policies/{id}/versions/{version}/activate | {expected_active:integer or null} | 200 {policy_version_id,status:active}, conflicting pointer 409
POST /replays | {conversation_id,mode:recorded/counterfactual,versions?:[UUID],config_ref?:string} overrides only in counterfactual | 202 {run_id,status:queued}
GET /replays/{run_id} | none | 200 {run_id,status:queued/running/complete/failed,checkpoint,manifest_digest,transition_digest?,diff_count?,error_code?}
GET /replays/{run_id}/results | cursor?,limit? | 200 page of {position,alert:A,evidence:E,change:equal/added/removed/changed}, 409 until complete
GET /conversations/{id}/stream | Last-Event-ID? decimal feed position | 200 text/event-stream
GET /health, GET /ready | none, internal network | 200 {status:ok}, ready 503 {status:unavailable} if database, schema or admission capacity unavailable. Health tests process only

C = {conversation_id,source_id,participants,categories,policy_version_ids:[UUID],state,started_at?,ended_at?,checkpoint,feed_position,missing_ranges:[[integer,integer]]}. E = {evidence_id,revision_ids:[UUID],result_ids:[UUID],reason_code,window?:[timestamp,timestamp],coverage?:timestamp,explanation:string}. P follows [policy specification](POLICY_SPECIFICATION.md). Restrict detailed evidence fields to audit scope, otherwise omit revision and result identifiers and return sanitized explanation.

Require Idempotency-Key UUID for mutating POST except ingestion which uses event_id. Store request hash and response with write for 24 h scoped by tenant, actor and resource path. Identical retry returns original status and body after authorization. Conflicting hash 409. Event dedup survives journal lifetime. After retention reject unknown sessions, never recreate on ingestion.

Pages accept limit 1–100 default 50 and opaque signed cursor binding tenant, resource, filters, checkpoint and last key. Return {items,next_cursor:null|string,feed_position}. Sort ascending by speech start then utterance and revision, alert ID, or replay position then alert ID respectively. Reject changed checkpoint with 409 and restart. Obtain snapshot pages at same feed position before subscribing. Validate enum, byte, time and ownership constraints before writes.

Errors {code,message,trace_id,retryable:boolean,fields?:[string],expected_sequence?:integer}. 400 malformed, 401 missing/expired, 403 scope, 404 absent or foreign, 409 collision or stale cursor, 410 expired history, 413 oversized, 422 invalid semantics, 429 quota, 503 dependency. Return Retry-After on throttling or outage. Retry transport uncertainty with same key.

SSE id is feed position, event is type and data is authorized envelope projection. Filter privileged events, permit cursor jumps. Resume strictly after last applied position from database then tail same ordered query. Client persists cursor after local apply, deduplicates by position and transition ordinal. No server acknowledgment of human receipt. Send comments every 15 s, cap buffer at 128 messages or 1 MiB, disconnect on overflow or token expiry. Reauthorize reconnect. Cursor beyond head 409, expired 410 requires new snapshot. Use authenticated streaming fetch.

## Implemented Phase 2 differences

The preceding design remains a proposal for the full system. [Runbook](PHASE_2_RUNBOOK.md) describes execution. Use the original local bearer key and tenant authority. Responses below are JSON. Policy IDs on wire are catalog codes. Policy mutation uniqueness uses immutable code/version and expected_active, not a separate receipt key.

Route below /v1 | Implemented contract
---|---
POST /policies/validate | complete [Policy](../backend/internal/engine/engine.go) JSON, 200 valid=true or 422
POST /policies | v1 body, 201 immutable config
POST /policies/{code}/versions | next version body, 201 or 409
POST /policies/{code}/versions/{version}/activate | expected_active integer, 0 for first activation, 200 code and active version
GET /policies and /policies/{code} | version pages with config and active boolean, code then descending version
GET /conversations/{id}/transcript | all revisions by journal position, disposition and authoritative flag, speaker, source and correction metadata
GET /conversations/{id}/evidence | facts by position and code, validity and source
GET /conversations/{id}/obligations | by code, state, deadline, eligible and fired timestamps
GET /conversations/{id}/decisions | decision number order, reason, trigger position, coverage, evidence positions and verdict
GET /conversations/{id}/alerts | current logical rows by UUID
GET /conversations/{id}/compliance | summary with pinned versions, lifecycle, processing and coverage status, settlement and counts
GET /alerts/{id} | one current row
GET /alerts/{id}/transitions | ordinal order, previous and current state plus decision provenance

Lists use items and next_cursor with limit 1–100 default 50. New views use decimal nonnegative offset, max 10 million, across ordered live data. Concurrent changes can shift pages. Phase 1 event listing retains its exclusive position cursor. Reads are individually consistent, not a cross-request snapshot. Foreign IDs return 404. No SSE or inference endpoints.

## Phase 3.1 opt-in inference

INFERENCE_MODE=multiview uses the private local port and a distinct pinned @views31 revision. The internal synthetic Gemini adapter uses loopback port 18085 with a distinct @p31 configuration, validated evidence and usage metadata. External testing requires separate opt-in and a reservation. No public endpoint or tenant authorization change. See [contract](LLM_ADJUDICATION.md).

## Phase 3.2 review visibility

The compliance response adds pending_inference (all pending, running or retry jobs), pending_reviews (the Gemini subset) and failed_reviews. Do not sum overlapping counters. A review.queued SSE entry references local_job. An alert.confirmed event can precede adjudication. Follow subsequent events and reload compliance after reconnect. Pending or failed inference prevents settlement. Zero pending work alone does not establish compliance. Reused inference output has reused=true and retains its own job and generation.

## Phase 4 authenticated operations

The standard bearer key scopes all three routes. POST /v1/conversations/{id}/replays accepts at most 1 KiB. Supported bodies are shown in the [runbook](PHASE_4_RUNBOOK.md). Results are synchronous and ephemeral. Response fields include Run, Status, Engine, Options, Original, Rebuilt, SequenceHash, Timeline, Clock, Policies, ModelConfig, Settled, Alternative, Changes, Window, Differences and Diagnostic. Settled describes the recorded snapshot. Check Status before interpreting any hash. A 200 can carry matched, counterfactual, partial, blocked or mismatch. Invalid body is 400, absent scoped object 404, unsupported override or exceeded history budget 422, busy or unavailable 503. No server-side result retrieval endpoint.

GET /v1/metrics returns Prometheus text. GET /v1/diagnostics returns component conditions as JSON. A responsive API may have an unavailable model. [Interpretation](OBSERVABILITY.md).
