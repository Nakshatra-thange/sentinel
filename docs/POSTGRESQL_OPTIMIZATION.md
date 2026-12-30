# Query-level evidence

Isolated PostgreSQL 17.5 with pg_stat_statements tracking nested calls. A fresh counter reset precedes each archived test executable. [Earlier SQL](verification/p4/sql/before.csv) and [final SQL](verification/p4/sql/final.csv) report calls, totals, mean execution, rows, buffer reads and WAL for one 1,000-event run each. Nested timing overlaps parents. Do not sum. The five-run client comparison is [separate](PERFORMANCE_PROFILING.md).

|Operation|Final calls|Mean ms|Access and implication|
|---|---:|---:|---|
|Lock parent before receipt|1100|0.2456|Conversation primary key. Largest total, includes contention. Keep serialization to protect sequence and idempotency.|
|Journal insert|1000|0.0786|Primary, event and producer uniqueness. Earlier 0.0484. Replay adds writes.|
|Projection checkpoint|1000|0.0776|Parent key and runnable index. Earlier 0.0313.|
|Buffer siblings and finish event|1000|0.0639|Processing primary key. One statement with disjoint write sets.|
|Pin and configuration load|1029|0.0225|Pin prefix and policy primary key. One ordered aggregate also returns mode and model.|
|Evidence insert|1920|0.0322|Revision and policy FKs plus relevance index. Earlier 0.0177.|
|Invalidation|640|0.0380|Per-revision primary key. Retain prior facts.|
|Reconstruct facts|1029|0.0184|Join current heads to revision and evidence.|
|Deadline candidate check|1042|0.0150|Partial timer index plus locked parent. No busy-loop optimization assumed.|
|Delivery insert|960|0.0302|Scoped increasing cursor. Preserve atomic commit with source.|
|Replay ledger append|11649|0.0091|Tenant/conversation/ordinal prefix. 8,311,796 WAL bytes in nested inserts.|

[EXPLAIN ANALYZE with buffers](verification/p4/final/runs.txt) samples pins, relevant facts and pending processing in disposable schemas. The inference table above has no model workload. The [unique burst](verification/p4/inference/unique.txt) measures client-side job queries separately, including one group of 1,124 samples with 615 µs p95. This includes more than candidate selection. The eligible_jobs and queue_tenant indexes constrain eligible rows. Rotation can still require sorting. No new speculative index.

```mermaid
flowchart LR
 Claim[Lock one parent] --> Read[Next contiguous source event]
 Read --> Pins[Mode and ordered pinned configs]
 Pins --> Rev[Revise heads and evidence]
 Rev --> Decide[Policies, obligations and delivery]
 Decide --> Checkpoint[Checkpoint parent]
 Checkpoint --> Both[Buffer other positions and finish current]
 Both --> Commit[Commit with replay changes]
```

Both changes are inside the existing transaction. Empty policy sets still return mode and an empty array. The writable CTE buffers only positions different from the one completed. Checkpoint writes roll back on a bad completion count. Race, gap, rollback, pinning and replay tests guard these boundaries. The server now spends more time writing durable state. Client round-trip savings cannot remove the WAL and retention costs.
