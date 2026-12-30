# Reliability contract and fault plan

Assume crash-stop processes, unreliable networks, bounded clock error (proposed 250 ms), eventual database recovery with committed WAL intact and fair retries. Require fsync and synchronous local commit. Exclude disk destruction, corrupt backups, Byzantine producers, permanent outage and retention expiry. No availability or end-to-end exactly-once claim.

HTTP can fail before admission or lose its response. Retry with stable identity for at-least-once attempts. T1 makes one durable input per identity. T2 serializes by (tenant_id,conversation_id) with checkpoint and unique effects. Pending work retries until committed or visibly quarantined. Durable acceptance means retained even if invalid on contextual inspection. Processing may execute repeatedly. Exactly one logical change per actual transition is a design invariant to test. Inference calls may repeat and incur cost. A single SSE write is best effort, resumable reads permit repeated delivery within retention. No proof of human receipt.

Optional broker experiment only: relay committed input pointers via transactional outbox with separate publication cursor. Publish then advance cursor, allowing duplicates. Key by tenant and conversation. Broker offset orders append within partition only. Retries, producers, partition expansion and source delays can invert speech order. Use journal position to drain contiguous work. Commit only contiguous processed offsets after T2, disable auto-commit. A later pointer cannot bypass unresolved earlier offsets. Database poller remains recovery path. Redis if introduced caches version-keyed projections only. Discard on restart and refill from state at matching checkpoint.

Fault | Detection | Response and recovery | Consistency and planned verification
---|---|---|---
Duplicate ingestion | ID/hash constraint | return receipt or conflict | race 20 clients, one input
Reordering | sequence above frontier | buffer then drain | permute within bound and compare clean projection
Missing event | expired gap timer | retain holes, request resend | omit verification, assert no certain absence then repair
Crash before T2 commit | pending position | rollback and reclaim | kill after alert insert, assert no split effect
Crash after commit before ack | saved checkpoint | skip completed input | lose commit reply and redeliver pointer, one ordinal
Broker outage if enabled | relay backlog | retain pointers and resume from cursor | stop broker, compare journal and drain counts
PostgreSQL outage | connection errors | fail readiness, retry uncertain keys, reconnect | interrupt commit and restart same volume, reconcile receipts
Redis outage if enabled | cache errors | bypass and rehydrate | flush and compare state digests
Inference timeout | timer or lease expiry | cancel, bounded retry then abstain | delay response beyond expiry, verify no late confirmation
Inference service down | consecutive errors | open breaker, probe and resume | stop service and assert deterministic decisions continue
Stale result | dependency mismatch | archive and resubmit current | invert r1 and r2 replies, inspect evidence
Poison input | schema failure or repeated deterministic fold error | reject pre-admission, otherwise after three recorded failed attempts quarantine under lock and advance with uncertainty | inject bad fixture, verify durable disposition and unaffected neighbor
Consumer lag | oldest pending age | shed new sessions at 10 s lag, drain fairly | saturate hot key and measure cold progress
Slow SSE or future socket | buffer cap | disconnect then resume | pause reads, verify bounded memory and ordered catchup
Disconnect | failed write or heartbeat | reconnect by cursor or snapshot | drop mid-event and dedup repeated frame
Policy activation mid-call | differing active pointer | retain pins, apply on next creation | race creation with activation, assert coherent bundle
Timer process death | overdue pending row | reclaim on restart | kill before and after append, one firing per generation
Replay interruption | expired run lease | retry isolated run | kill during output, no partial complete or live emission

Record deterministic fold failures as disposition attempts using a count field updated in a separate guarded transaction after rollback. Infrastructure errors never count as poison. Quarantine blocks affected completeness until reviewed. Test acceptance accounting and lag per [protocol](EVALUATION_PROTOCOL.md).
