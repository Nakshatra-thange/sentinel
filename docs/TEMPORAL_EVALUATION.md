# Deadlines and uncertainty

Only a contiguous applied conversation.progress payload with through advances the monotonic synthetic watermark. End.through remains validated for Phase 1 compatibility but cannot by itself certify the transcript. Progress must lie between session start and occurrence and, for post-end updates, cannot exceed end. The producer is trusted to report coverage truthfully.

~~~mermaid
stateDiagram-v2
 [*] --> PENDING
 PENDING --> SATISFIED
 PENDING --> VIOLATED
 PENDING --> INDETERMINATE
 SATISFIED --> PENDING
 SATISFIED --> VIOLATED
 SATISFIED --> INDETERMINATE
 VIOLATED --> SATISFIED
 VIOLATED --> INDETERMINATE
 INDETERMINATE --> SATISFIED
 INDETERMINATE --> VIOLATED
 VIOLATED --> PENDING: shortened window reset
 INDETERMINATE --> PENDING: shortened window reset
~~~

I2 opens at session start. Deadline is start plus the pinned duration, shortened to earlier end. S2 opens on end and tests the final pinned duration. Compare speech completion inclusively. Positive final evidence satisfies immediately. Removing it reopens evaluation. Missing proof before firing stays pending. Eligibility is the event-time deadline plus two seconds, compared to PostgreSQL wall time. A drop cannot establish terminal absence. A pending partial anywhere, unresolved conflict, detected sequence hole or terminal processing block conservatively prevents absence confirmation. Even after firing, a new progress assertion, correction or gap can change the outcome. A recorded positive is direct evidence even with incomplete coverage elsewhere.

~~~mermaid
sequenceDiagram
 participant W as Polling worker
 participant P as PostgreSQL
 W->>P: Find due unfired obligation and lock parent SKIP LOCKED
 P-->>W: Current prefix and session bounds
 W->>P: Read pinned policy and current evidence
 W->>P: Mark eligible timer fired conditionally
 W->>P: Write obligation, decision and any transition
 W->>P: Commit all or roll back
~~~

The ordinary worker pool checks timers before claiming event work. Drain an already admitted runnable prefix first. A gap or blocked session permits timer evaluation with incomplete evidence. Multiple due policies under one parent are evaluated in the same transaction. The fired timestamp suppresses duplicate execution. Changing the deadline resets eligibility. A rollback leaves the timer due. On restart the next poll picks up overdue rows. Retry uses the worker's capped outage backoff. There is no separate durable failed-attempt counter for timers. A persistent timer error or continuous backlog could delay other work.

The decision log preserves committed evaluations rather than putting internal deadlines into the producer sequence. Timers use statement time for candidate selection and clock time at update. Clock skew or jumps affect lateness. Tests move eligible to database now while retaining the synthetic deadline. Reported timer lateness measures this forced eligibility interval. No timers use per-conversation sleeping goroutines.

The five-second lifecycle drain is independent of the two-second deadline grace. Ended, finalized, covered and settled are separate summary fields. Settlement requires a closed, fully processed covered session with pins, no conflict, no unfired or indeterminate obligation and no current uncertain or provisional alert. Corrections can reopen assessments. Reliable coverage, clock alignment, speaker attribution and segmentation remain unresolved for live audio.
