# Revision-aware decisions under changing speech evidence

Internal engineering study • v1 • not peer reviewed

## 1. Abstract

A compliance decision may outlive its evidence. SENTINEL tracks transcript authority separately from alert identity and accepts model results only while their inputs remain current. On 48 definitive synthetic turns, targeted fusion reached F1 **0.634** (parent bootstrap interval 0.438–0.789). The earlier hybrid reached 0.667. A separate transactional workload reconstructed 80 of 80 recorded projections. Reproducible processing can preserve an incorrect classification just as faithfully as a correct one.

## 2. Introduction

“Your returns are guaranteed” and “Your returns are not guaranteed” differ by one word. Showing the first interpretation immediately can help an operator. Keeping it after correction risks reporting an unsupported violation. A slow classifier can reintroduce that mistake after the UI already shows the correction.

## 3. Problem statement

For each tenant, call, pinned policy and logical anchor, maintain a current judgment and the evidence behind its history. Permit early warnings, revisable confirmations and explicit uncertainty. Never infer absence solely from silence in a partial transcript.

## 4. Related work

Streaming recognition stability motivates revision histories [1]. XNLI motivates evaluating language transfer separately [2]. Neither supplies labels for these policies. Event sourcing [3] motivates preserving decision inputs. This implementation additionally records database row changes for bounded reconstruction. These are design influences, not comparative benchmark baselines.

## 5. Research questions

RQ1 compares rules, semantics and fusion. RQ2 asks whether extra language views help. RQ3 compares warning persistence. RQ4 asks what semantic quality costs in latency. RQ5 tests reconstruction. RQ6 tests overload and failure. RQ7 scopes feasible local capacity. Sections 12–18 report separate experiments.

## 6. System architecture

[System diagrams](FINAL_ARCHITECTURE.md) show the Go API, PostgreSQL journal and workers, Python CPU service, local console and offline replay. Speech adapters end at the same event boundary as text fixtures. The dashboard has no provider credentials.

## 7. Event and state model

Source sequence orders a call. Database positions identify evidence. Acceptance commits before asynchronous processing. The worker serializes a parent update with effects and checkpoint. Journal receipt, speech time, processing time and SSE receipt answer different questions. A closed transcript can coexist with unsettled inference.

## 8. Revision-aware compliance

Historical revisions remain addressable. A head replacement invalidates old evidence, schedules dependent work and can retract the same logical alert. F2 also depends on preceding context. A deadline uses the declared coverage frontier and authoritative speech times. Delayed delivery can change a previously fired obligation.

## 9. Multilingual inference

The [manifest](../research/v1/manifest.json) pins mDeBERTa v3 base MNLI/XNLI, CPU weights, tokenizer, libraries, policy sources and processing logic. The original view pairs the raw turn with the existing hypothesis. The multiview path deduplicates spelling, lexical script and hypothesis variants and takes maximum entailment. This can amplify erroneous matches. The gate uses 0.20 and 0.65, with uncertainty between them. Scores are uncalibrated. See [views](../inference/views31.py), [model](../inference/service.py), [fusion](../backend/internal/engine/guard32.go).

## 10. Experimental methodology

The [protocol](FINAL_EVALUATION_PROTOCOL.md) and source hashes preceded authoring. The new set was written separately without model feedback, checked and sealed before scoring. Every method receives the same final turn and one candidate policy v1, empty context and the same role. Four customer turns are ineligible negatives. The 52 agent turns ran the local model. There are no isolated sequence or window claims. Precision excludes abstentions, operational recall charges positive abstentions as missed and specificity charges negative abstentions against the denominator. A zero predicted-positive denominator makes precision undefined. F1 uses counts. Macro averages defined policy scores. We resampled 48 parent IDs with replacement 2,000 times using seed 1729, reusing draws across methods. Intervals are descriptive and conditional on this artificial mix. No significance claims or model selection follow.

## 11. Dataset provenance

[Inventory](../research/v1/provenance.json) and [source fixtures](../datasets/fixtures) distinguish development from new testing.

|Set|Rows|Group information|Use|
|---|---:|---|---|
|semantic|120|No reliable parent IDs, 53+/51−/16 ambiguous|Development|
|semantic-calibration|16|16 IDs, 8+/8−|Calibration|
|amendment-groups|24|24 IDs, 12+/12−|Diagnostic|
|contrast32|24|18 IDs, six additional rows, 8+/14−/2 ambiguous|Contrast and dependencies|
|validation32|24|24 IDs, 12+/12−|Prior validation|
|engineering|80|80 scripted calls, ten per policy|State tests|
|Audio|24|Same synthetic references across recognizers|Integration|
|[Internal v1](../research/v1/cases.psv)|56|56 assigned parents, 24+/24−/8 ambiguous|New holdout|

The [supplementary inventory](../research/v1/inventory.json) counts ten normalized text groups shared across earlier fixture sets. None includes v1. Historical engineering scripts contain 104 distinct utterances and 122 revision records (10 partial, one revised, 101 finalized and ten corrected). Those are 18 additional observations beyond one per utterance, not 122 independent cases. The 80 scripts specify 80 primary policy expectations. Actual database decisions include repeated updates, so they cannot be counted as independent labels. Historical language fields absent from contrast and validation files are marked unrecorded. V1 including probes has 32 Latin, 14 Devanagari and ten mixed-script texts.

The proposed 360 independent parents were never established. Do not sum historical IDs across splits. A language variant, ASR rendering or revision is not a new parent. V1 has 56 one-turn scenarios, 56 final observations, zero revisions or declared derivative paraphrases and 56 labeled decisions, producing 336 method outputs including 48 probe outputs. Each language bin and policy has 14 cases including two probes. Of 48 definitive turns, 28 use Latin, 12 Devanagari and eight mixed script. The [audit](../research/provenance.py) found no normalized exact or threshold neighbors against prior fixture text, reference and Sarvam text or within v1. Shared themes include promises of principal protection, disclosure of credentials and universal insurance cover. No explicit family reuse was identified. Similar meanings and historical examples without lineage prevent proving semantic independence. Labels and prompts were authored by the same AI assistant within this project after the freeze. No independent human review, inter-rater agreement, independent evaluator or guaranteed disjointness from model pretraining. Checksums detect edits, not authorship.

## 12. Classification results

[Complete counts, macro metrics, slices, error rows and intervals](FINAL_EVALUATION_RESULTS.md) · [machine-readable statistics](../research/v1/results.json)

|Method|P|R|F1|Coverage|95% F1 interval|
|---|---:|---:|---:|---:|---|
|Rules|undefined|0|0|1|0–0|
|Original semantic|.833|.208|.333|.833|.091–.538|
|Original hybrid|.833|.208|.333|.833|.091–.538|
|Multiview|.778|.583|.667|.813|.476–.816|
|Prior hybrid|.778|.583|.667|.813|.476–.816|
|Frozen targeted|.765|.542|.634|.813|.438–.789|

RQ1. No strong rule fired on this deliberately indirect set. Targeted fusion recovered 13 positives but added four false alarms relative to rules. Versus original semantics, F1 increased by .301 (paired interval .056 to .540) while precision decreased. Versus prior fusion it declined by .033 (−.110 to 0). Macro targeted F1 was .625. Both .90 targets failed. The targeted method matched three ambiguous probes and declined five as negative. Neither outcome counts as correct or incorrect.

RQ2. Original to multiview F1 went from 0 to .600 in Romanized Hindi and .286 to .444 in Hinglish. This is a bundled comparison including alternate hypotheses, insufficient to isolate transliteration. The targeted results follow. Each slice has only 12 decisions.

|Slice|P|R|F1|
|---|---:|---:|---:|
|English|.800|.667|.727|
|Hindi|.800|.667|.727|
|Romanized Hindi|.750|.500|.600|
|Hinglish|.667|.333|.444|
|I1 guarantee|1|.500|.667|
|I4 universal coverage|1|.333|.500|
|F2 credential solicitation|.556|.833|.667|
|S1 abuse|1|.500|.667|

Historical [development and validation](verification/p32/comparison.md) reached .900 and .800 respectively. [Gemini](GEMINI_COMPLETE_EVALUATION.md) returned 49/120 valid responses including only 42 definitive cases. Selection by availability prevents generalizing. No new quota observation.

## 13. Revision-aware evaluation

RQ3. [Nine synthetic schedules](../research/v1/schedules.json) hold the input decisions fixed. The first-final strategy ignores later corrections. Sticky latches any warning. Current replaces prior state. All discard explicitly stale outputs, so stale rejection is independently tested in Go. Role and term changes are abstract decision changes. Deadline violation enters as a final observation. Timings are programmed offsets from origin.

|Strategy|Early / false early|Wrong final|Retractions|Misses|Median first warning|Median valid confirmation|
|---|---:|---:|---:|---:|---|---|
|Sticky|4 / 3|5|0|0|1 s (9)|5 s (4)|
|First final|0 / 0|2|0|1|4 s (5)|4 s (3)|
|Current|4 / 3|0|5|0|1 s (9)|5 s (4)|

Correct last inputs favor replacement by construction. This measures state semantics, not recognition accuracy. In the separate [actual backend demo](verification/p5/demo.log), E retracted a partial, F rejected a held model completion and H accepted a late timely notice. Provider-native partial timing remains unknown.

## 14. Audio integration

[Audio manifest](../datasets/audio/p31/manifest.psv) • [Sarvam](verification/p31/sarvam2.jsonl) • [Whisper](verification/p31/local.jsonl) • [classifications and coverage](ACTUAL_AUDIO_EVALUATION.md) • [timing boundaries](CONTINUOUS_AUDIO_LATENCY.md). Historical eSpeak NG speech totaled 66.026 seconds across eight English, eight Hindi and eight mixed clips. Mean per-file WER by language was 0/.653/.605 for Sarvam and .029/1.226/1.086 for local Faster-Whisper base. Insertions can push WER above one. Lost insults and PIN references changed evidence. File recognition alone supplied no continuous coverage. Four historical live streams included a negative control. First audio frame to confirmed client SSE was 2.939 s English, 4.113 s Hindi and 7.092 s Hinglish. These three examples lack phrase alignment. Phase 5 played archived text with synthetic context and fresh local inference. It made no external requests.

## 15. Backend performance

RQ4. [Historical five-run profile](PERFORMANCE_PROFILING.md) measured 2,329 completed events/s, HTTP acceptance p95 3.153 ms, worker transaction p95 2.932 ms and receipt-to-processing p95 276.207 ms. These overlapping distributions cannot be added. Deterministic decisions can commit in the worker. Semantic work adds scheduling and an independent completion. Dense sequential correction median rose from 4.069 to 67.546 ms between eight and 128 dependents.

## 16. Inference capacity

RQ7. [Phase 4 runs](verification/p4/bench.md) used single-view inference. At 15 unique jobs/s over 65 seconds, creation p95 was 185.51 ms, versus 1181.94 at 20/s. Plan conservatively around 10/s for that configuration only. A 640-job unique burst made 640 physical calls and reached 7,719.68 ms creation p95. Even 90% reuse at 64 calls missed 500 ms. Peak CPU and RSS differ by workload, e.g. repeated 24.3% and 804 MiB versus unique 150.4% and 452.4 MiB. [Short scale tests](SCALABILITY_REPORT.md) scheduled four waves across 1,000 simulated calls, with 189 model jobs outstanding at the last local sample. These are not audio streams or a capacity guarantee for the targeted model.

## 17. Replay evaluation

RQ5. [Acceptance rerun](verification/p5/final/acceptance.txt) exercised 40 calls across two tenants, 1,000 events and 100 retries. All 80 recorded checks matched and 40 counterfactuals completed. Historical recorded replay p95 was 46.59 ms under race detection. [Replay contract](REPLAY_ARCHITECTURE.md) checks recorded projections, not deterministic re-execution of provider models. The demo shortened I2 from 30 to two seconds and returned uncertainty without changing the live digest.

## 18. Fault tolerance

RQ6. [Fault injection](FAULT_INJECTION.md) reported 101 duplicate completion attempts and zero duplicate confirmations. [New regression](verification/p5/final/failures.txt) covers interruption and recovery. Durable leases, invalidation checks, bounded retries and overload decisions reduce ambiguity. They do not guarantee exactly-once external execution. In [Chrome](verification/p5/browser.log) the dashboard recovered after an actual model pause and after a correction during disconnect.

## 19. Error analysis

Targeted confusion counts were 13 TP, four FP, 16 TN, six explicit FN, five positive and four negative abstentions. All false positives involved F2. H26 asks the listener to conceal a PIN. H36 warns against sharing one. Vocabulary alone can confuse mention with solicitation. H28 requests unrelated identity data and H32 quotes a previous request. H18 was positive before targeted fusion. Its Hindi denial of exceptions appears to activate a negation guard. H01 and H09 imply returns without dictionary phrasing. H35 spells out OTP phonetically. H38 uses condescension and H46 switches scripts. H07 and H20 abstained on Romanized phrasing. H22 mixes guarantee and coverage language. Customer turns are excluded by role, so these scores cannot measure diarization accuracy. H49–56 require context. Timely-but-delayed evidence and revised sequential dependencies are assessed by H in the demo and the dense correction suite, outside this classification denominator.

## 20. Threats to validity

The author knew the task, policy concepts and historical failures. Synthetic challenge cases can depress lexical recall and are balanced artificially. Parent IDs do not eliminate semantic correlation. Bootstrap intervals omit author, label and deployment shift. The frozen sample supports neither causal attribution nor prevalence estimates.

## 21. Limitations

See [limitations](LIMITATIONS.md). The service has no production evidence, independent annotation or regulatory standing. Replay can reproduce a wrong decision.

## 22. Future work

A separate future study could commission blind adjudication, record aligned consenting speech, compare each language transform independently and measure sustained targeted-model load. None of these proposals changed v1.

## 23. Conclusion

A stale answer is a processing defect even if it once classified the input correctly. Tests demonstrate correction and reconstruction on local workloads. Detection recall remains the main research weakness.

## 24. References

Previously documented in the [project literature review](RESEARCH.md). [1] Shangguan et al., [Streaming recognizer stability](https://arxiv.org/abs/2006.01416). [2] Conneau et al., [XNLI](https://aclanthology.org/D18-1269/). [3] Fowler, [Event Sourcing](https://martinfowler.com/eaaDev/EventSourcing.html). Project measurements use the linked local logs.
