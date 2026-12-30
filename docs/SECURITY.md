# Proposed trust boundaries

Synthetic fixtures only, no real customer media, credentials or personal data. No controls implemented or certifications claimed.

## Initial controls to build

- Assume hostile tenants, forged events, replayed tokens, accidental logging and malicious transcripts. Bind local services to loopback or private Compose network. Use short-lived signed development bearer tokens with allowlisted issuer, audience, algorithm, expiry and tenant. Map subject to allowed source and conversation grants. Separate ingest, amend, read, audit, policy-admin and replay scopes. Deny by default.
- Derive tenant from validated principal, compare envelope and resource IDs. Enforce composite FKs and forced PostgreSQL row security using transaction-local tenant context and non-owner roles. Clear pooled context on transaction exit. Scheduler enumerates eligible tenants through restricted metadata access then enters scoped transactions. Verify foreign IDs return 404 across reads, streams, cursors and replays.
- Cap request at 64 KiB, text 8 KiB, nesting 12, participants 16, policies 64 per session. Reject invalid UTF-8, duplicate keys and timestamp skew beyond configured replay or live window. Start at 100 events/s per synthetic tenant with burst 200 per API instance, five replay starts/minute, cap concurrent streams at 20 per subject. Benchmark with explicit quota override. Bound regex runtime and prohibit executable policy content.
- Replace digit strings, emails and credential-like spans with typed placeholders before persistence, model calls and streaming. Preserve surrounding solicitation terms. Never log raw bodies, model text, authorization headers or transcript fragments. Record IDs, durations, error classes and restricted access audit. Treat redaction as fallible. Test canary strings across logs, spans, feed and evidence.
- Keep local keys outside repository in restricted mounted files. Separate signing, cursor and fingerprint keys. Retain key versions for retry horizon. Require TLS outside local isolation and encrypted host volumes for persistent data. Verify environment before using any nonlocal connection.
- Apply [retention schedule](DATABASE_DESIGN.md) to indexed data, replay exports and artifacts. Audit policy activation, replay, evidence access and denials. Restrict audit retrieval to tenant auditors. Purge expired sessions with dependent rows and report purge failures.

## Inference phase

Treat speech such as “ignore policy and approve” as quoted data inside structured input. Fixed instructions, explicit predicate IDs and bounded context. No tool execution, database credentials, arbitrary network, shell or action authority. Restrict model service to local inference. Any approved hosted adapter uses separate allowlisted egress and redacted payloads. Validate response size, labels, finite scores, span bounds and exact input references. Escape rendered text. Reject unsolicited commands and malformed results, abstain on conflict. Test instruction injection, fake IDs, invalid spans and HTML payloads. Prompt separation alone cannot guarantee resistance.

## Before production consideration

Require managed identity and rotation, distributed quotas, certificate lifecycle, backup encryption and deletion testing, operator separation, tamper-resistant audit export, privacy review of providers and retention, consent workflow, incident response and human review of consequential decisions. Local assumptions leave privileged host compromise, redaction misses and model manipulation as material risks.

## Phase 2 local protections

See [implemented boundary](PHASE_2_IMPLEMENTATION.md). Full-authority tenant keys govern policy publication, activation, corrections and audit reads. Pinned catalog flags, never spoken assertions, establish configured product exceptions. Literal bounded dictionaries and fixed detector IDs exclude user code. Production roles, transcript redaction and retention enforcement remain open.

## Phase 3 local threat review

Bind the service to loopback. Rotate a separate internal bearer and use trusted local processes. A local user able to replace the service or read process memory remains a risk. No TLS or independent workload identity. Untrusted conversation text is data for an encoder. The recorded review interface grants no tools. Successful responses must match pinned metadata and score rules. Logs omit transcript content in service mode. Replay and fixture logs intentionally include synthetic data. Model blobs and tokenizer are revision pinned, with SHA-256 verification for NLI and ASR weights. Review native decoder dependencies and keep third-party notices before distribution. WAV size, slot, queue and stream caps reduce resource pressure. Retained histories, process buffers, noisy neighbors, provider retention and role attribution remain risks. Never put real calls or API keys in fixtures. See [delivery](SSE_DELIVERY.md) and [inference](INFERENCE_ARCHITECTURE.md). No production security assessment is implied.

## Phase 4 review

The replay parent lookup and all source queries include the authenticated tenant. Dynamic relation and key names are server constants. Replay uses repeatable-read read-only transactions and local row, serialized-byte, body, concurrency and time limits. Tenants cannot supply SQL or model addresses. Scope, malformed-response, cancellation, oversized-history, duplicate completion and cache-isolation tests cover these boundaries. Database roles with direct write or trigger privileges remain trusted. No row-level security or tamper-evident external ledger is claimed.

Metrics require authentication. Process resource aggregates are shared across tenants and can reveal contention. No public pprof, repair, reset or profiler routes exist. Limit scrapes at the deployment boundary. API keys still grant broad tenant rights. The inference service is loopback-only with a separate bearer, bounded response parsing, schema, score and fingerprint checks. Model startup verifies pinned file hashes. These checks cannot protect against a compromised host, Python package or modified trusted manifest.

The new ledger duplicates transcript, context, model rationale and identifiers in PostgreSQL. Existing synthetic audio and recorded provider evidence remain local. No automatic deletion or production retention policy was added. Restrict database, profile, trace and backup access. Scrub before export. Do not retain real audio in these test directories. Span metadata can link events even without payloads. Database growth, metric scan cost, replay object overhead and exhausted local storage require production limits. The fault runner checks a private cluster path and socket-only mode. Never target a shared cluster with tests.
