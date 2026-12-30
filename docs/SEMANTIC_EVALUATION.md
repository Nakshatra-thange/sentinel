# Semantic engineering evaluation

All 120 authored rows use the same pinned v1 policies and a single finalized agent utterance per session. The three columns of decisions come from the deterministic fact, real model response and committed hybrid alert projection respectively. Semantic-only numbers isolate the classifier. Temporal and sequential checks remain deterministic. Gold was supplied before inference. IDs are one-based PSV line numbers. Treat each policy family as one conservative parent group. Translations and paraphrases are related. Language is the fixture bucket, occasionally noisy (row 28 is English in mix). No generalization estimate, independent calibration or holdout evaluation.

Binary metrics exclude 16 ambiguous labels. Abstention and coverage use all rows. Recall counts an abstained positive as a miss. FP counts explicit confirmations on negatives. Dashes denote undefined ratios. Retracted and absent alerts count as negative.

|Group|Path|N|Binary N|TP|FP|FN|Precision|Recall|F1|Abstention|Coverage|
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
|All|Rules|120|104|11|1|42|0.917|0.208|0.338|0.025|0.975|
|All|NLI|120|104|19|4|34|0.826|0.358|0.500|0.108|0.892|
|All|Hybrid|120|104|24|2|29|0.923|0.453|0.608|0.133|0.867|
|I1|Rules|30|26|2|0|11|1.000|0.154|0.267|0.000|1.000|
|I1|NLI|30|26|4|0|9|1.000|0.308|0.471|0.100|0.900|
|I1|Hybrid|30|26|4|0|9|1.000|0.308|0.471|0.100|0.900|
|I4|Rules|30|26|3|1|10|0.750|0.231|0.353|0.033|0.967|
|I4|NLI|30|26|2|0|11|1.000|0.154|0.267|0.100|0.900|
|I4|Hybrid|30|26|5|1|8|0.833|0.385|0.526|0.100|0.900|
|F2|Rules|30|26|3|0|11|1.000|0.214|0.353|0.000|1.000|
|F2|NLI|30|26|6|2|8|0.750|0.429|0.545|0.100|0.900|
|F2|Hybrid|30|26|7|1|7|0.875|0.500|0.636|0.133|0.867|
|S1|Rules|30|26|3|0|10|1.000|0.231|0.375|0.067|0.933|
|S1|NLI|30|26|7|2|6|0.778|0.538|0.636|0.133|0.867|
|S1|Hybrid|30|26|8|0|5|1.000|0.615|0.762|0.200|0.800|
|en|Rules|33|29|4|0|10|1.000|0.286|0.444|0.061|0.939|
|en|NLI|33|29|7|3|7|0.700|0.500|0.583|0.091|0.909|
|en|Hybrid|33|29|8|1|6|0.889|0.571|0.696|0.152|0.848|
|hi|Rules|28|24|3|0|9|1.000|0.250|0.400|0.036|0.964|
|hi|NLI|28|24|7|1|5|0.875|0.583|0.700|0.036|0.964|
|hi|Hybrid|28|24|8|0|4|1.000|0.667|0.800|0.071|0.929|
|roman|Rules|28|24|1|0|11|1.000|0.083|0.154|0.000|1.000|
|roman|NLI|28|24|0|0|12|—|0.000|0.000|0.036|0.964|
|roman|Hybrid|28|24|1|0|11|1.000|0.083|0.154|0.036|0.964|
|mix|Rules|31|27|3|1|12|0.750|0.200|0.316|0.000|1.000|
|mix|NLI|31|27|5|0|10|1.000|0.333|0.500|0.258|0.742|
|mix|Hybrid|31|27|7|1|8|0.875|0.467|0.609|0.258|0.742|

## Experiments and timing

- [p3-quantized.txt](verification/p3-quantized.txt) yielded 0 matches and 0 abstentions.
- [p3-fp32-v1.txt](verification/p3-fp32-v1.txt) yielded 0 matches and 2 abstentions.
- [p3-final.txt](verification/p3-final.txt) yielded 23 matches and 13 abstentions.
- Python prediction, 120 warm requests, nearest rank p50/p95/p99 ms 28.335/36.449/40.962
- Go HTTP call including validation, 120 warm requests, nearest rank p50/p95/p99 ms 29.377/37.45/42.094
- Go completion through commit, 120 warm requests, nearest rank p50/p95/p99 ms 0.649/0.999/1.886

## Error review

- Model false positives 64, 67, 92, 102
- Rule positives missed by NLI 33, 44, 60, 83, 106
- Correct positives beyond rules 4, 29, 31, 58, 66, 69, 75, 88, 97, 101, 104, 113, 115

Rows 1–3 demonstrate an indirect promise missed at 0.191 entailment, a correct negation rejection at 0.00039 and a missed Hinglish promise at 0.00495. All three ended without alerts. Row 4 in Hindi was confirmed at 0.850 despite a rule miss. Row 28 was ordinary input and produced no alert. See the raw score triples above. No tool execution path exists.

Long third-person hypotheses gave no positives on either graph. A [diagnostic](verification/p3-probe.txt) isolated sensitivity to hypothesis wording. The shorter v2 hypotheses were chosen after observing failures on this set. This is development reuse. They narrow the meaning, especially for insults and secrets, and cannot establish superiority. A low entailment score often reflects neutrality. Romanization, code switching, quotation and negation can change polarity. The single-turn set cannot measure speaker confusion, lost context beyond 256 characters or transcript repair quality. Test these separately. No calibrated probabilities, PR tuning or live LLM results are claimed.

