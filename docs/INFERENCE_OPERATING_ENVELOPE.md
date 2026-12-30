# Local inference operating envelope

These measurements cover short synthetic S1 finals under the original single-view CPU model with two ONNX threads, one inference loop, four processing workers and PostgreSQL commit tracking. They do not size multilingual multi-view, multi-policy, long-context or external workloads. A job is one policy decision, not a call. Input uniqueness includes number suffixes and does not imply diverse semantics.

[Raw derived table](verification/p32/rates.md) lists nearest-rank p50/p95/p99 in ms. Queue runs from job creation to claim. Compute is reported model time for physical calls only. Decision ends at accepted output commit. Receipt begins at journal receipt. Throughput averages runs from earliest receipt through final commit. CPU is mean service process percentage (100 per core), RSS peak sampled MiB, roughly 500 ms sampling. Excludes database and Go resources. Trace arrays list receipt to creation, queue, creation to commit, receipt to commit, compute, creation epoch and claim epoch in ms.

## Bursts

Two runs each of 20 conversations × 50 events with two tenants and 320 jobs per run. All drained. Repeated required 64/640 physical calls, mixed 384/640 and unique 640/640. Pooled creation-to-commit p95 was 1,339.6, 8,113.1 and 8,636.4 ms respectively. Receipt-to-decision p95 was 2,054, 8,831 and 9,115 ms. Even reuse missed 500 ms. Unique queue p95 alone was 8,613 ms. At 32.51 completed jobs/s the observed single consumer cannot clear a simultaneous burst of this scale in half a second.

[Warm graph experiment](verification/p32/concurrency.txt) rotated serial, two simultaneous callers and batches of four on 48 tokenized inputs for three rounds. Median inputs/s were 29.34, 33.66 and 33.55. Logits matched within absolute and relative tolerances of 0.0001. The first round overlapped other local work. Graph-only throughput omits queueing, tokenization and batch fill delays. No change to the single-slot service or worker count was justified by these small trials alone.

## Paced input

At 5, 10, 15 and 20 jobs/s over 40 seconds all 2,000 jobs were physical calls. Creation p95 was 277, 196, 180 and 205 ms respectively. The longer [65-second checks](verification/p32/extended/rates.md) are decisive for upper rates. The last backlog window there spans five seconds. At 20/s mean outstanding rose to 62.8 in one window and recovered. Completion averaged 19.96/s but p95 reached 4,298 ms. Drain alone is insufficient. Do not promise 20/s. The cause of the transient stall is unisolated.

At 15/s, p95 reached 1,231 ms and mean outstanding rose from 2 to 16.4 by the final partial window. At 10/s, 650 distinct jobs completed at 10.01/s with 188.3 ms p95, 338.3 ms p99, window means 1.6–2.1 and zero pending after drain. **10 jobs/s is the highest tested rate consistently meeting 500 ms.** Use this as a short-run single-view planning bound only. The trials do not establish a theoretical limit or an all-day service level.
