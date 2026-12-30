# Detection rules

Deterministic remains default. Semantic and hybrid schedule every eligible selected final or correction by an agent under I1, I4, F2 and S1. Explicit policy context overrides bypass NLI. Language and keyword presence never gate routing. All 120 isolated inputs reached the service, giving zero losses at routing in that experiment. Role errors upstream can still suppress work. In the matched run 960 revisions led to 320 calls for one policy. Evaluating every revision would triple calls before retries. Hybrid retains early deterministic alerts. Semantic puts supported agent turns in indeterminate state pending inference. Both retain deterministic prerequisite and deadline logic.

|Hybrid rule evidence|Pending|NLI match|NLI negative|NLI abstains or fails|
|---|---|---|---|---|
|Match|Rule alert|Confirm|Confirm|Confirm|
|Negative|Rule outcome|Confirm unless exception|Negative|Indeterminate|
|Indeterminate|Indeterminate|Confirm unless exception|Negative|Indeterminate|

Explicit exceptions with semantic positives produce indeterminate. Negative retracts an existing alert, otherwise means no alert. Pending uses the ordinary rule lifecycle including provisional state. Context replacement reopens uncertainty unless a strong hybrid rule still holds. Semantic mode uses the model column directly, with uncertainty on failures. Capacity rejection leaves the current decision and blocks settlement. Deterministic facts, invalidations and output scores remain separate. A confirmed alert is a synthetic policy decision, never a legal finding.

The graph produces three logits. Softmax converts them to relative entailment, neutral and contradiction weights. Entailment at least 0.65 triggers a match, at most 0.20 is negative and the middle abstains. Inputs above 256 tokens abstain. These thresholds are engineering choices. Cosine similarity would measure geometric closeness without polarity. Neither score is a calibrated probability. A neutral result can hide a violation. See [observations](SEMANTIC_EVALUATION.md).

Disclosure, consent, identity verification and closing statements could use separate propositions, but quoted or hypothetical speech and missing role context make a single positive unsafe as temporal proof. Keep those detectors deterministic. Optional review in inference/adapters.py accepts bounded data and a policy pin, validates a strict recorded verdict and limits two attempts to one second each. Invalid output or exhausted retries returns no verdict. No live provider, tools, automatic override, network transport or incurred charges.
