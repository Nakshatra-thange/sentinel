# Capacity and load

## RQ7 • Active conversations

Hypothesis: conversation workers scale until database contention or a separate model backlog dominates. [All 24 trials and three longer checks](verification/p4/scale.md) use two tenants alternating assignments, eight producers, four processing workers, pool 12, one inference loop where enabled, no reuse. Fixture and single-view fp32-v2 use actual loopback HTTP. Recorded mode replays 24 saved Sarvam texts through deterministic S1. It does not transmit audio. No timer policies were enabled in the scale sweep.

```mermaid
flowchart LR
  Plan[Timed event plan] --> Dispatch[128-slot producer queue]
  Dispatch --> Writers[Eight direct store producers]
  Writers --> Journal
  Journal --> Workers[Four processing loops]
  Workers --> Jobs[Optional S1 jobs]
  Jobs --> Model[One inference consumer]
  Journal -.-> Sample[Per-wave samples]
  Jobs -.-> Sample
```

Warm-up creates all conversations and drains starts. Each active conversation generates one event per second for four waves. A partial and matching final precede a correction on every fifth conversation or another final elsewhere, then a final. Each group of 20 conversations has two agent lanes, one per tenant. Incomplete groups round up. Other speakers are customers. Recorded mode uses agent turns for all. Input numbers, UUIDs and model views differ across trials. The ordering plan is fixed. Metadata uses seed 1729 with fresh IDs. At 1,000 calls there are 300 scheduled semantic jobs per four seconds. These are not 1,000 simultaneous audio streams.

The schedule is independent of replies. A full producer channel blocks dispatch, preserving target due times and measuring lag rather than discarding arrivals. PostgreSQL receipt-to-processing excludes launch lag and admission. The generator records worst dispatch lag separately. WINDOW4 records class, calls, second, accepted, processed, pending jobs, Go heap bytes, goroutines and total connections. The final SCALE4 line records separate submit, processing and all-work completion times from launch. There is one trial per class and size, plus a longer run for each main processing class. Use these as observations, not confidence intervals.

|1,000 active calls|Accepted / offered|Processing p95 ms|All work finished s|Inference accepted / superseded|
|---|---:|---:|---:|---:|
|Deterministic|4000/4000|19.144|4.011|—|
|Recorded provider text|4000/4000|18.784|4.022|—|
|Fixture|4000/4000|18.527|4.128|300 / 0|
|Local ONNX|4000/4000|38.837|8.091|272 / 28|

The largest actual model run showed 0, 68, 118 and 189 pending jobs across the four windows. Drain after submission took 4.092 s, about 46 outstanding jobs/s over that interval, including any work still being scheduled or superseded. The corresponding 500-call run finished at 4.435 s. Four seconds cannot establish sustainable operation at either level.

## RQ2 • Sustained rates and saturation

Each 40-second trial at 100 active calls accepted 4,000/4,000 scheduled turns. Processing p95 was 20.925 ms deterministic, 20.878 fixture and 21.798 local. Total finish was 40.008/40.004/40.023 s. Fixture accepted 300 outputs. Local accepted 299 and superseded one. No terminal jobs. Go heap samples ranged roughly 3.7–7.8 MB across these trials, with 19–22 goroutines and at most 12 connections. Heap includes the load plan and harness. It cannot estimate standalone memory per call. The longer fixture and deterministic checks overlapped other local verification. The maximum demonstrated longer-run event rate was 100/s per class. Their saturation points were not isolated.

[Inference table](verification/p4/bench.md) uses the Phase 3.2 workload, same single-view model revision, CPU and cache setting. Bursts pool two 320-job runs per class. Rate tests use one 65-second repeat per rate following the earlier phase, unique numbered prompts and no warm-up exclusions beyond service readiness. Queue, compute, creation and receipt columns are p50/p95/p99. Reused scores contribute zero physical calls. CPU is mean sampled Python process percentage and memory is maximum sampled RSS. Historical and current runs were not simultaneous paired controls.

|Workload|3.2 p95 ms|4 p95 ms|
|---|---:|---:|
|Repeated|1340|710|
|Mixed|8113|3869|
|Unique|8636|7720|
|10/s|188|184|
|15/s|1231|186|
|20/s|4298|1182|

15/s was the highest passing rate this run, with mean waiting and running work fluctuating around 2–4 jobs. Its p99 was 719 ms. The earlier 15/s trial failed. Retain 10/s as the conservative planning point until more long runs replicate the improvement. At 20/s backlog rose and recovered, but p95 exceeded 500 ms. All three bursts missed. The data do not establish a theoretical maximum or capacity for targeted multilingual inference. No classification changes were made to accelerate the runs.
