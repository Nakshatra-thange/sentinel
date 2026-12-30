from pathlib import Path
import math

D = Path("docs/verification")


def read(name):
    rows = [
        x.split("|")
        for x in (D / name).read_text().splitlines()
        if x.startswith("SAMPLE|")
    ]
    assert [int(r[1]) for r in rows] == list(range(1, 121))
    return rows


data = read("p3-final.txt")


def ratio(n, d):
    return f"{n / d:.3f}" if d else "—"


print("""# Semantic engineering evaluation

All 120 authored rows use the same pinned v1 policies and a single finalized agent utterance per session. The three columns of decisions come from the deterministic fact, real model response and committed hybrid alert projection respectively. Semantic-only numbers isolate the classifier. Temporal and sequential checks remain deterministic. Gold was supplied before inference. IDs are one-based PSV line numbers. Treat each policy family as one conservative parent group. Translations and paraphrases are related. Language is the fixture bucket, occasionally noisy (row 28 is English in mix). No generalization estimate, independent calibration or holdout evaluation.

Binary metrics exclude 16 ambiguous labels. Abstention and coverage use all rows. Recall counts an abstained positive as a miss. FP counts explicit confirmations on negatives. Dashes denote undefined ratios. Retracted and absent alerts count as negative.

|Group|Path|N|Binary N|TP|FP|FN|Precision|Recall|F1|Abstention|Coverage|
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|""")
for group in ["All", "I1", "I4", "F2", "S1", "en", "hi", "roman", "mix"]:
    rows = [r for r in data if group == "All" or group in r[2:4]]
    binary = [r for r in rows if r[4] != "?"]
    for i, name in enumerate(["Rules", "NLI", "Hybrid"], 5):
        positive = {"MATCH", "CONFIRMED"}
        tp = sum(r[4] == "1" and r[i] in positive for r in binary)
        fp = sum(r[4] == "0" and r[i] in positive for r in binary)
        fn = sum(r[4] == "1" for r in binary) - tp
        abstain = sum(r[i] == "INDETERMINATE" for r in rows)
        n = len(rows)
        print(
            "|"
            + "|".join(
                map(
                    str,
                    [
                        group,
                        name,
                        n,
                        len(binary),
                        tp,
                        fp,
                        fn,
                        ratio(tp, tp + fp),
                        ratio(tp, tp + fn),
                        ratio(2 * tp, 2 * tp + fp + fn),
                        ratio(abstain, n),
                        ratio(n - abstain, n),
                    ],
                )
            )
            + "|"
        )
print("\n## Experiments and timing\n")
for name in ["p3-quantized.txt", "p3-fp32-v1.txt", "p3-final.txt"]:
    rows = read(name)
    assert [r[1:6] for r in rows] == [r[1:6] for r in data]
    print(
        f"- [{name}](verification/{name}) yielded {sum(r[6] == 'MATCH' for r in rows)} matches and {sum(r[6] == 'INDETERMINATE' for r in rows)} abstentions."
    )
for i, name in [
    (8, "Python prediction"),
    (9, "Go HTTP call including validation"),
    (11, "Go completion through commit"),
]:
    v = sorted(float(r[i]) for r in data)
    print(
        f"- {name}, 120 warm requests, nearest rank p50/p95/p99 ms",
        "/".join(str(v[math.ceil(q * len(v)) - 1]) for q in [0.5, 0.95, 0.99]),
    )
print("\n## Error review\n")
for name, cond in [
    ("Model false positives", lambda r: r[4] == "0" and r[6] == "MATCH"),
    (
        "Rule positives missed by NLI",
        lambda r: r[4] == "1" and r[5] == "MATCH" and r[6] != "MATCH",
    ),
    (
        "Correct positives beyond rules",
        lambda r: r[4] == "1" and r[5] != "MATCH" and r[6] == "MATCH",
    ),
]:
    print("-", name, ", ".join(r[1] for r in data if cond(r)) or "none")
print("""
Rows 1–3 demonstrate an indirect promise missed at 0.191 entailment, a correct negation rejection at 0.00039 and a missed Hinglish promise at 0.00495. All three ended without alerts. Row 4 in Hindi was confirmed at 0.850 despite a rule miss. Row 28 was ordinary input and produced no alert. See the raw score triples above. No tool execution path exists.

Long third-person hypotheses gave no positives on either graph. A [diagnostic](verification/p3-probe.txt) isolated sensitivity to hypothesis wording. The shorter v2 hypotheses were chosen after observing failures on this set. This is development reuse. They narrow the meaning, especially for insults and secrets, and cannot establish superiority. A low entailment score often reflects neutrality. Romanization, code switching, quotation and negation can change polarity. The single-turn set cannot measure speaker confusion, lost context beyond 256 characters or transcript repair quality. Test these separately. No calibrated probabilities, PR tuning or live LLM results are claimed.
""")
