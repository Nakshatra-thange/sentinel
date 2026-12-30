# Failure and recovery evidence

## RQ6 • Active recovery

Hypothesis: the transaction boundary protects accepted work and generations prevent a late claimant from becoming authoritative. [Closure log](verification/p4/closure/failures.txt) includes test names and linked traces. [Earlier run](verification/p4/verify/failures.txt) provides an independent timing observation.

```mermaid
sequenceDiagram
 participant P as Producer
 participant DB as Private PostgreSQL
 participant W as Worker subprocess
 participant R as Recovery worker
 P->>DB: Accept stable IDs
 W->>DB: Begin fold or claim
 Note over W: Process killed
 Note over DB: Uncommitted writes roll back
 P->>DB: Retry same IDs during restart
 R->>DB: Resume pending events and timer
 R->>DB: Reclaim expired generation
 DB-->>R: Deduplicate committed output
```

TestFault4 launches separate Go test processes against a disposable socket-only PostgreSQL cluster. The producer sends 100 final turns about 55 ms apart while another tenant has an eligible job and deadline. The harness kills processes paused before fold commit, after claim and inside deadline evaluation. It also kills a loop repeatedly replaying the other conversation after a matching run. The exact kill instruction within that loop is uncontrolled. The deadline worker is the existing conversation worker in its timer branch.

|Observation|Closure run|
|---|---:|
|Pending processing after four kills|1, 1, 2, 2|
|Database stop through readiness|594 ms|
|Producer retries through outage|44|
|Pending processing at readiness|4|
|Timer confirmed since outage start|616 ms|
|Remaining processing drain after producer stopped|0.515 ms|
|Full recovery including abandoned lease|9.980 s|
|Accepted journal rows and completed processing|104 each|
|Accepted inference winners|101|
|Extra duplicate completions / duplicate confirmations|101 / 0|

The recovery loop injects fixture completions and waits for the actual 10-second lease. These are idempotent logical effects under test. Physical attempts can repeat. No terminal processing failure. The producer eventually catches up, and both conversations replayed twice. The database interruption is a controlled clean stop with lost connections, without power loss or disk corruption.

[Active Python fault](verification/p4/service-test.txt) first returned a delayed malformed response from a temporary loopback handler. Validation made that job visibly failed. While another 100 finals arrived, the real Python fixture process was killed after a claim. The offline request retried. Replacement readiness took 314 ms, with 12 pending or retry jobs. Final drain took 11.9 ms after the producer finished. All 100 valid jobs confirmed and one malformed failure remained. The separate TestServiceRecovery31 terminates the actual ONNX process between claim and request. Its single-job recovery test is separate from the fixture load.

Other tests cover pool exhaustion with a 50 ms acquisition deadline, transaction rollback at multiple fold boundaries, missing producer sequences, context and transcript changes, malformed scores, terminal retries, simulated external timeout, capacity at 4096, SSE reconnect, slow writer and pressure. The extended workload fires 40 timers. [Dense corrections](verification/p4/closure/dense.txt) stress shared prerequisites. [Scale runs](SCALABILITY_REPORT.md) drive queue growth. Some of these are focused unit or integration cases, not sustained simultaneous faults. No claim is made for a multi-host partition, permanent storage loss, arbitrary kill timing or every possible failure combination.
