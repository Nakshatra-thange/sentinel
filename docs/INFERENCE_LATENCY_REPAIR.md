# Latency repair

The original Phase 3 log remains [unchanged](verification/p3-final.txt). The [pre-edit rerun](verification/p31/baseline.txt) measured a 6744 ms queue p95 versus the original 6747 ms. The historical model, HTTP and application p95 values were 36.449, 37.450 and 0.999 ms respectively.

## Root cause

One single-slot CPU model and a single claiming loop received 320 eligible S1 finals over 20 calls, two tenants and four event workers. There were 960 revisions, one job per utterance and zero partial model jobs. No superseded work was required in this burst. In five measured control bursts the arrival rate over first-to-last creation was 239–682 jobs/s. Completed jobs averaged 27.6–38.7/s through last commit. Peak unclaimed counts were 300–312. Summed Python prediction time divided by the active job span was 88–91%. Claim median-of-run-p95 was 0.559 ms versus HTTP 43.492 ms. Claims in the busy loop immediately follow completions. The 150 ms sleep only applies after empty/error paths. PostgreSQL and worker wakeup cannot explain a multi-second active backlog. The primary constraint is serialized compute under burst arrivals. One slot also prevents a retry storm from competing local requests.

The generator repeats the same 16 exact synthetic utterances across calls. The opt-in LOCAL_REUSE=1 caches successful local scores only, with a maximum 1024 entries per inference loop and a two-minute validity check. The key hashes tenant, policy code and version, model configuration, role, language, original text and complete supplied context. No cross-tenant sharing. Every job gets its own new response identity with reused true and zero new prediction time. Stored evidence, application checks, cancellation, version fencing and generation checks are unchanged. Errors, Gemini and experimental multiple views are never reused. Expired entries are ignored and the map clears at capacity. No transcript string is retained in a key.

## Five repetitions per condition

The [before](verification/p31/before.txt) and [after](verification/p31/after.txt) experiments use 1000 journal entries, 100 retries and 320 accepted jobs each. The repaired condition combines request reuse, omitting F2 neighbor work when no F2 pin exists and sending a turn's evidence inserts as a pgx batch. No event or model work was dropped. All 1600 jobs per condition committed. No stale compute in these workloads. After repair there were 160 calls and 1440 reuses. Independent novel turns receive no such benefit.

|Boundary|Control p50 / p95 / p99 ms|Repair p50 / p95 / p99 ms|
|---|---:|---:|
|Queue creation to claim|4882.50 / 8806.50 / 9917.28|753.51 / 1072.77 / 1130.99|
|Creation to output commit|4905.14 / 8829.08 / 9938.37|756.46 / 1073.48 / 1131.61|
|Transcript receipt to output commit|5357.95 / 9536.41 / 10670.00|1141.71 / 1682.41 / 1760.92|
|Actual prediction only|20.88 / 39.85 / 90.27|23.74 / 107.07 / 292.94|

Pooled nearest ranks preserve per-job timing. TRACE31 arrays contain receipt-to-creation, queue, creation-to-commit, receipt-to-commit, prediction, creation epoch and claim epoch in ms. Timestamps use one PostgreSQL instance and commit timestamp tracking. Go HTTP timing includes response parsing. The median run HTTP p95 rose to 109.695 ms for the remaining 32 calls per run. Caching concentrates calls during the initial CPU-intensive event burst. Peak sampled service RSS was 774384 KiB before and 648128 after. Process CPU sample medians were 180.8% and 0.6%, heavily influenced by idle time waiting for conversation closure. Busy fractions after repair were 70–77% over the active interval. Completion rates were 151–225 jobs/s. Machine load varied and interventions were combined. No causal claim for individual SQL changes.

**The burst target failed.** The best run still had creation-to-commit p95 713.61 ms. A [paced probe](verification/p31/paced.txt) of 80 unique inputs at 10/s achieved 133/296/495 ms through commit. This establishes one tested rate during an eight-second interval, not a maximum sustainable rate. The [first probe](verification/p31/pace.txt) used a helper assuming an immediate lock. A concurrent completion caused SKIP LOCKED to return no work. The replacement submits normally to four event workers and verifies all outputs.

## Phase 2 checks

Each turn reloads pinned policy definitions. Eight separate evidence round trips were replaced by a transaction-local batch of the same eight statements. The Phase 2 workload retains 7040 rows for 880 speech revisions. The dedicated control repeat measured 1308.3 events/s, transaction p95 9.889 ms and revision repair p95 6.035 ms. The [post-edit dedicated repeat](verification/p31/final.txt) measured 1896.1/s, 4.442 ms and 1.332 ms respectively. Batched evidence p95 was 0.428 ms. The parent claim query p95 was 0.184 ms, including network and lock acquisition, and the deadline scan p95 was 1.095 ms. The first integrated run instead fell from 1551.3 to 1441.0/s. Mixed evidence and machine noise preclude claiming the historical throughput regression resolved.

The S1 control registered about 39.0 traced operations/event versus 36.1 after, including schema setup, verification and idle polls. pgx batch statements do not all appear as individual query callbacks. The counter is not a server statement count. Total pool acquisition time including uncongested acquisitions was 46–128 ms per control run and 50–111 ms after. Repeated policy reads, correction neighborhood reconstruction and deadline polling remain candidates for future study. No policy cache, broad rearchitecture or Phase 4 work was added.

[Summary and per-run peaks](verification/p31/summary.txt) · [Full service timing before](verification/p31/before-service.jsonl) · [After](verification/p31/after-service.jsonl)
