# Durable inference under load

## RQ3 • What degrades first?

Hypothesis: a persistent queue and independently fenced claims let transcripts progress when the CPU consumer falls behind. [Local model run](verification/p4/scale/local_model.txt) showed 189 pending jobs at the last 1,000-call sample with all but two offered events already processed. [Fault checks](verification/p4/verify/failures.txt) exercise tenant rotation, expiry, terminal timeout, capacity and idempotency.

```mermaid
flowchart TD
  Event --> Commit[Durable transcript receipt]
  Commit --> Fold
  Fold -->|partial| Rule[Rule path only]
  Fold -->|final or correction| Valid[Supersede invalid dependencies]
  Valid --> Limit{Under 4096 per tenant}
  Limit -->|yes| Queue[Durable pending]
  Limit -->|no| Failed[Visible failed capacity, unsettled]
  Queue --> Rotate[Rotate eligible tenant, oldest ready first]
  Rotate --> Lease[Claim generation]
  Lease --> Inference[Bounded model service]
  Inference --> Fence{Still current}
  Fence -->|no| Audit[Obsolete output]
  Fence -->|valid| Apply[Commit result and transitions]
  Fence -->|retryable| Budget{Budget left}
  Budget -->|yes| Queue
  Budget -->|no| Failed
```

A transaction-level tenant lock serializes queue admission. The pre-existing 4,096 limit counts pending, running and retry combined for a tenant. At capacity the full job remains durably failed with reason capacity and prevents settlement. It is not automatically redriven. This explicit terminal behavior differs from the recoverable backlog below the cap. Corrections invalidate pending and in-flight work. Final agent turns remain eligible even under overload. No additional partial jobs, classifier threshold change or input dropping was introduced.

A local cursor rotates through eligible tenant UUIDs. Within a tenant order is ready, creation time and job ID. SKIP LOCKED and a single UPDATE claim prevent duplicate current leases. Concurrent loops can briefly choose the same tenant. No global strict fairness bound is claimed. A 10-to-1 test returned first tenant, second tenant, first tenant. Old jobs have priority within each turn. Claim expiration is 10 seconds locally and 25 for remote review. At most three model attempts, retry delays of 250 and 500 ms. Expired generations cannot win. The in-process cache is only for the original local_model mode. See [reuse audit](PHASE_3_AMENDMENT_02_REPORT.md).

One synchronous request per inference loop, one local service execution slot, bounded pool and no in-memory inference queue. Additional processes may hit service 429. The cap is per tenant, so total durable storage scales with tenants and retained history. Queue age above two seconds or depth at 4096 sets the saturation gauge. This is an operating warning. Transcript API overload and database errors are separate from model saturation. Retry the same event ID and body after a transient storage response. An explicit sequencing conflict is not an admission signal.

[Measured burst and rate details](verification/p4/bench.md) retain the pinned single-view model. Prior [graph exploration](verification/p32/concurrency.txt) lacked end-to-end evidence for promoting batching. Fair rotation was chosen for isolation, without attributing changing host speed to the scheduler.
