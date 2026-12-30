# SENTINEL Phase 3.2 closure report

**Partial acceptance. Recommend continuing to Phase 4 for local integration under the measured limits.** Remote review remains optional and incomplete. This is not production clearance. No user action is required for the local path. [Plan](PHASE_3_AMENDMENT_02_PLAN.md) and [prior results](PHASE_3_AMENDMENT_01_REPORT.md) remain available. No Git operations occurred. No final research holdout was opened or used. No label changes, Phase 4 work or Phase 5 work occurred.

## Providers and cost

No new Gemini requests, including quota probes. The existing key previously worked. Last recorded status was 429 and current quota is unknown. 49 of 120 scenarios succeeded and 71 remain. The unused 59 reservations do not override the user's refusal. To reopen only if desired, check quota for the key's project in [AI Studio](https://aistudio.google.com/rate-limit) and authorize a new capped run. No evidence requires replacement keys. [Attempt accounting, error diagnosis and resume design](GEMINI_COMPLETE_EVALUATION.md) include 17 failures in 66 historical attempts and estimated $0.005137 for measured successes. Incremental Gemini spend $0.

Sarvam processed four synthetic streams totaling 11.695 seconds, estimated ₹0.096 within five streams, 30 seconds and ₹1. No invoice was verified. The remaining reservation was unused.

## Matched comparison

104 binary development rows with 53 positives. Recall includes missed positive abstentions. [Detailed metrics](verification/p32/comparison.md) include confusion counts, abstention, coverage, each policy and language, common 42, curated contrasts, frozen validation and separate ambiguous outcomes.

|Method|Precision|Recall|F1|FP|Positive misses incl. abstention|
|---|---:|---:|---:|---:|---:|
|Original rules|91.7%|20.8%|0.338|1|42|
|Original semantic|82.6%|35.8%|0.500|4|34|
|Original hybrid|92.3%|45.3%|0.608|2|29|
|Multilingual semantic|80.4%|84.9%|0.826|11|8|
|Earlier local hybrid|83.3%|84.9%|0.841|9|8|
|Targeted local hybrid|95.7%|84.9%|0.900|2|8|
|Gemini with missing responses|100% on returned positives|41.5%|0.587|0|31|
|Earlier tier simulation|96.4%|50.9%|0.667|1|26|

[False-positive analysis](SEMANTIC_FALSE_POSITIVE_ANALYSIS.md) documents seven corrected F2 false alarms, independent I1/I4 evidence, and a remaining reimbursement failure. Romanized positives stayed 11/12 with FP down from two to zero. The 24 fresh groups yielded 100% precision, 66.7% recall and 0.800 F1 for both local hybrids. The 0.900 development result cannot establish generalization.

## Decisions and reuse audit

Use targeted hybrid for local experimentation. [Architecture](ARCHITECTURE.md) and [API semantics](API_SPECIFICATION.md) describe the optional queued review, pending status, failure, timeout, disagreement and correction handling. A local alert can change. No measured live Gemini adjudication after a local alert exists. Historical provider generation p95 was 4,778 ms. Synthetic delayed completion tests verify fencing independently of network availability.

Only opt-in local_model uses memoization. A SHA-256 key covers tenant, role, exact text, language, supplied context, policy code and version, model identity and revision, schema 1 and raw-pair fp32-v2. That revision pins the tokenizer, raw normalization, hypothesis map by policy, graph and decision thresholds. A regression digest protects hypothesis changes. Any input-contract change requires a new revision. No cross-process or persistent cache. Each serial inference loop holds up to 1,024 predictions for two minutes of eligibility and clears at capacity. Independent loops may compute the same input twice. Reuse carries scores and label, zero computation duration and a reuse flag. Job ID, generation and fingerprint are rebound. The same completion transaction checks claim expiry, pins and current transcript and context heads. Stale attempts remain audit records. Gemini rejects reused output.

[Race tests](verification/p32/concurrent.txt) cover two simultaneous identical-input completions with separate identities, expired claims, corrected context, and review after supersession. The injected outputs test job validation. Real repeated bursts separately establish physical call reduction. Store tests vary tenant, role, language, text, context, policy/version and model mode.

## Demonstration and performance

[Continuous audio timings](CONTINUOUS_AUDIO_LATENCY.md) trace the first transmitted frame to confirmed SSE in 2.939 s (English), 4.113 s (Hindi) and 7.092 s (Hinglish). English negation emitted no alert. The last example retained both raw matches and confirmed only I1. No native partial or aligned phrase end was timed. [Operating envelope](INFERENCE_OPERATING_ENVELOPE.md) includes CPU, RSS, backlog, concurrency and rates. Across repeated, mixed and unique bursts the reuse rates were 90%, 40% and 0%. All missed 500 ms p95. Longer tests overturned the initial 15 and 20 jobs/s results.

## Verification and acceptance

[Full regression log](verification/p32/regression.txt) covers native PostgreSQL, 80/80 twice, tenant isolation, immutable journal, pinning, timers, recovery, claims, transcript and dependency corrections, SSE reconnect, Go race detection, local ONNX, adapter recovery, recorded audio, matched replay and Docker persistence (60 rows before and after restart). [Final Python checks](verification/p32/voice-final.txt) show 15 passing tests and one Starlette dependency deprecation warning. [Reproduction commands](PHASE_3_RUNBOOK.md) cover local and authorized-only procedures.

|Gate|Verdict|
|---|---|
|Existing regression, recovery and Docker|Pass|
|Live Sarvam, continuous timing and SSE|Pass for four synthetic clips|
|Live Gemini integration|Previously verified, current availability unverified under user restriction|
|Reuse, targeted analysis, measured unique throughput|Pass|
|Credential and spending checks|No exact provider key matches in [scanned files](verification/p32/audit.txt), no unauthorized traffic identified|
|Critical correctness|No critical defect identified in tested paths. Review requires separate live validation|
|Development ≥85% precision, ≥80% recall, ≥0.82 F1|Pass all three. Development F1 reaches 0.90|
|Fresh groups|Recall and F1 miss. Research generalization unproven|
|Full Gemini comparison|Incomplete, 71 missing|
|Burst p95 ≤500 ms|Miss across all three workloads|
|Sustained p95 ≤500 ms|Pass at 10 unique single-view jobs/s (188.3 ms over 65 seconds). Miss at 15 and 20/s|

Proceed only with the measured local scope. Preserve backpressure and visible unresolved states. Budget multilingual throughput separately before deployment. Phase 3.2 stops here.
