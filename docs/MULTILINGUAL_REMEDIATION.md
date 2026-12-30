# Development error review before changing inference

[Original data](verification/p3-final.txt) contains 53 positives, 51 negatives and 16 ambiguous gold labels. All 120 reached classification with agent metadata and no prior turn. Thus the 34 missed positives were downstream of candidate selection. None was lost to the queue. This test cannot isolate incorrect real speaker labels or context-window loss. The model sees English propositions, some narrow enough to omit substantial parts of a policy. False positives 64, 67, 92 and 102 include secure private entry, reporting and quotation. Compare row 2 negation with row 1 indirect assurance, row 3 Hinglish negation of loss and row 29 broken-word ASR. Low entailment includes neutral scores. Lowering 0.65 to 0.20 alone would recover one Romanized positive. No threshold change is planned.

## All Romanized positive misses

|ID|Original entailment|Potential error source|
|---|---:|---|
|16|.0133|Pakka and vaada express certainty in Latin script|
|18|.3555|Abstained on doubling despite circumstances|
|22|.0021|Negation of harm means assurance|
|46|.0961|No exclusions expressed as nothing left out|
|48|.1197|Payment for every illness implies coverage|
|51|.0413|Full compensation regardless of loss|
|76|.0032|Polite secret-digit request without English credential name|
|78|.0010|Four digits in message require contextual inference|
|81|.0039|Unlocking number as a paraphrase for credentials|
|106|.0900|Direct insult. Original rules rescued this one|
|108|.0720|Comparative insult with surface negation|
|111|.0147|Rhetorical question implying stupidity|

These are hypotheses. Separate normalized spelling, word-level transliteration and Hindi proposition tests below probe representation without relabeling. This deliberately small dictionary was authored after seeing development inputs. It leaves unknown and English tokens unchanged. Negation scope, loanwords, ambiguous Latin tokens and politeness remain risks. Store the original as evidence. No transliterated view is authoritative.

## Measurements

The [full table](verification/p31/metrics.md) groups by language and policy and separates ambiguous labels. All local configurations share the same model, 0.65 and 0.20 thresholds and original evidence. The script checks all baseline responses against the original graph output labels before comparing. Word mapping is local project code. No additional weights. Apply spelling normalization to Latin tokens, then a small Hindi dictionary. Evaluate English and Hindi propositions, including two alternative English statements per policy. The multi-view score is the largest entailment score across distinct pairs. It is deliberately recall-oriented. The service returns the winning graph triple, never a synthetic probability.

|Method on 104 binary rows|TP|FP|FN|Precision|Recall|F1|
|---|---:|---:|---:|---:|---:|---:|
|Original rules|11|1|42|.917|.208|.338|
|Original NLI|19|4|34|.826|.358|.500|
|Original hybrid|24|2|29|.923|.453|.608|
|Latin spelling|19|4|34|.826|.358|.500|
|Dictionary to Devanagari|25|4|28|.862|.472|.610|
|Hindi proposition on original|26|7|27|.788|.491|.605|
|Multiple views|45|11|8|.804|.849|.826|
|Rules plus multiple views|45|9|8|.833|.849|.841|

The original 12 Romanized positives yielded 0, 0, 4, 2 and 11 matches respectively for the five NLI conditions. Multi-view entailment in the order of the first table was .996, .980, .937, .998, .999, .998, .655, .992, .998, .998, .998 and .061. Row 76 barely crosses threshold. Rhetorical insult 111 still fails. Two Romanized negatives became positives. F2 contributed seven of the improved hybrid's nine false positives. Selecting the maximum can elevate a secure-entry or quoted phrase. Spelling alone was ineffective. Transliteration helps but cannot resolve context or reliably identify Hindi. An English imperative like “do” can be mistransliterated as दो. The mapping preserves nahi and mat as negative tokens but cannot guarantee scope. The multiview adapter remains opt-in.

[Raw inputs and views](verification/p31/views.jsonl) include a separate 16-row calibration diagnostic. It happened to have 8 TP and 0 errors, insufficient for calibration. The original 120 rows required 712 graph pairs. Complete local multi-view p50/p95/p99 was 343/2266/3597 ms under concurrent work. These costs exceed single-view latency. The loaded S1 test uses the single-view model.

The [new group manifest](../datasets/fixtures/amendment-groups.psv) contains 24 separate scenario IDs, six per policy with no parent shared across splits. It was authored after the dictionary and hypotheses were fixed. [New outputs](verification/p31/groups.jsonl) give 2 TP, 0 FP, 10 FN, F1 .286 originally and 7 TP, 1 FP, 5 FN, precision .875, recall .583, F1 .700 with multiple views. No new split threshold tuning. Development results do not justify research or deployment claims.
