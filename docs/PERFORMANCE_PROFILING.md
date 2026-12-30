# Backend performance

[Environment](verification/p4/preflight.txt) · [All repetitions](verification/p4/profile.md) · [Before](verification/p4/before/runs.txt) · [Merged](verification/p4/merged/runs.txt) · [Final](verification/p4/final/runs.txt)

## RQ1 • Dominant costs

Hypothesis: database round trips and serialized conversation updates cost more than dictionary matching. Apple M2, eight logical CPUs, 8 GiB, macOS 26.2, Go 1.26.1 arm64, Python 3.12.10, PostgreSQL 17.5 x86_64 local socket, synchronous commits and commit tracking. Four workers, pool 12, poll 20 ms. Each test creates a fresh schema and seeds policies. No discarded warm-ups. Repeat five times with seed 1729, two tenants, 20 support conversations, 50 events each, eight producer loops, 100 duplicate attempts and no model. Same process includes loopback HTTP load generator. Throughput below includes drain from launch. First and intermediate trials overlapped parts of baseline verification. Runs are descriptive and unrandomized.

|Median of five|Before|Merged|Final with ledger|
|---|---:|---:|---:|
|HTTP p95 ms|3.671|3.342|3.153|
|Claim query p95 ms|0.200|0.154|0.164|
|Worker transaction p95 ms|3.484|2.757|2.932|
|Journal receipt to processing commit p95 ms|332.701|270.243|276.207|
|Traced SQL operations/event|27.48|25.46|25.48|
|Completed events/s|1978.2|2323.3|2328.7|
|Allocations/event|1643|1607|1606|
|Allocated bytes/event|90017|88009|87682|

The final median increased 17.7% over the measured baseline. Ranges overlap. Stronger evidence is two fewer client operations per event. Tracer counts include retries, polls, control queries and transactions and exclude nested SQL. The table's claim time includes query execution and SKIP LOCKED selection. It is not pure blocking time. The wait_ms field in profile logs measures total pool acquisition time including idle acquisitions. The metrics endpoint separately reports empty-pool waits. [Phase 1](PHASE_1_REPORT.md) used a lighter workload without this policy and evidence work. Its 4,555/s is historical, not a matched speed target.

## Profiles

One separate instrumented pass per stage includes the short profile workload and correction sweep. Sampling perturbs timings. [Baseline CPU](verification/p4/before/cpu.txt) sampled 49.5% in raw syscalls. [Final CPU](verification/p4/final/cpu.txt) sampled 51.3% there and 14.1% in kevent. [Allocations](verification/p4/final/alloc.txt) attribute 11.51 MiB flat to JSON decoder refill and 12.01 MiB cumulative to revision handling. [Blocking](verification/p4/before/block.txt) was mostly select and channel waits. [Mutex](verification/p4/before/mutex.txt) showed 15.95 ms in runtime unlock. No reason emerged to replace synchronization or relax strict JSON validation. Heap, block, mutex, CPU and execution traces are retained alongside the compiled probes. Trace and window samples cover goroutine activity. CPU sampling does not measure database CPU.

## Early correction

Each sweep starts at 8, 32 or 128 events, all categories, first guarantee corrected five times after later neutral finals. Expected confirmation then retraction is checked independently. Final median acceptance plus synchronous step cost was 1.695/1.814/1.878 ms. The first edit carries a transition cost. The very short baseline sweep was noisy. Indexed head/invalidations and relevant fact lookup remain in place. This test does not imply constant complexity. Dense sequential evidence, simultaneous deadlines and multiple inference dependencies require separate checks. See [raw profile](verification/p4/final/profile.txt).

## Timed client delivery

[One hundred matched alerts](verification/p4/verify/timing.txt), one authenticated SSE subscription, deterministic I1 only, 5 ms pause after each HTTP reply. Each row uses its own start and stop timestamps. Numbers in milliseconds are p50/p95/p99.

|Boundary|Measured|
|---|---|
|Client HTTP|1.393 / 3.403 / 5.750|
|Submit to journal commit|1.155 / 3.169 / 5.577|
|Journal commit to fold commit|39.573 / 92.526 / 94.000|
|Submit to confirmed alert commit|40.798 / 93.803 / 96.185|
|Delivery commit to SSE frame received|53.976 / 94.671 / 99.613|
|Submit to SSE frame received|95.516 / 162.261 / 183.377|

The client joins source positions, decision cause, transition number and delivery cursor. Fold and delivery commits were identical. Go monotonic elapsed durations are used within the process. Comparisons with PostgreSQL commit timestamps use the host wall clock. No separate Phase 3.2 trace of this exact client workload is available.

### Dense dependency stress

[Final dense sweep](verification/p4/closure/dense.txt) alternated removing and restoring identity verification before 8, 32 or 128 dependent F1 disclosures. Every transition and current state was checked after each of five edits. Unfired obligations grew 1/4/16 and pending F2 jobs 9/33/129. Median edit time rose from 4.069 to 10.294 to 67.546 ms. The median traced query count rose from 81 to 201 to 681. At 128, the largest edit reached 157.198 ms. Reconstruction at this density is costly even with current-head lookups. These known dependencies require real evidence and transition writes. No generic graph or complexity claim is warranted.

The first two dense runs exposed the 20,000-row replay limit. The largest ledger contained 30,016 images (about 8 MB). After raising only the row ceiling to 32,768, this history matched twice in 434 and 408 ms, while [TestReplayLimit4](verification/p4/closure/replay.txt) rejected an oversized history. The 16 MiB serialized history cap, combined byte cap, single slot and timeouts remain.
