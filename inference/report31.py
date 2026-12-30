import json
import math
import sys
import statistics
from pathlib import Path

D = Path("docs/verification/p31")


def rows(file):
    return [json.loads(x) for x in (D / file).read_text().splitlines()]


def q(v):
    v = sorted(v)
    return (
        "/".join(f"{v[math.ceil(len(v) * p) - 1]:.2f}" for p in (0.5, 0.95, 0.99))
        if v
        else "—"
    )


original = [
    line.split("|")
    for line in Path("docs/verification/p3-final.txt").read_text().splitlines()
    if line.startswith("SAMPLE|")
]
views = rows("views.jsonl")
live = {}
for p in sorted(D.glob("gemini*.txt")):
    for line in p.read_text().splitlines():
        if line.startswith("LIVE|"):
            _, i, elapsed, res = line.split("|", 3)
            r = json.loads(res)
            assert (
                r["evidence"]
                in Path("datasets/fixtures/semantic.psv")
                .read_text()
                .splitlines()[int(i) - 1]
                .split("|")[3]
            )
            live[int(i)] = dict(r, elapsed=int(elapsed))
if "prepare" in sys.argv:
    with (D / "matched.jsonl").open("w") as file:
        for r in views[:120]:
            print(
                json.dumps(
                    dict(
                        id=r["id"],
                        multi=r["multi"],
                        review=live.get(r["id"], {}).get("result", ""),
                    )
                ),
                file=file,
            )
    sys.exit()
comp = [
    line.split("|")
    for line in (D / "compare.txt").read_text().splitlines()
    if line.startswith("COMPARE|")
]
assert len(original) == len(comp) == 120


def label(x):
    return "MATCH" if x >= 0.65 else "NO_MATCH" if x <= 0.20 else "INDETERMINATE"


observations = []
for o, r, c in zip(original, views, comp):
    i = r["id"]
    assert int(o[1]) == i == int(c[1]) and o[5] == c[2] and label(r["original"]) == o[6]
    observations.append(
        dict(
            id=i,
            lang=r["lang"],
            policy=r["policy"],
            gold=r["gold"],
            rules=o[5],
            base=o[6],
            hybrid=o[7],
            **{k: label(r[k]) for k in ("normalized", "devanagari", "hindi", "multi")},
            improved=c[3],
            route=c[4] == "true",
            tier=c[5],
            gemini=live.get(i, {}).get("result"),
        )
    )


def stats(subset, k):
    a = [r for r in subset if r[k] is not None]
    if not a:
        return "—"
    yes = {"MATCH", "CONFIRMED"}
    tp = sum(r["gold"] == "1" and r[k] in yes for r in a)
    fp = sum(r["gold"] == "0" and r[k] in yes for r in a)
    fn = sum(r["gold"] == "1" for r in a) - tp
    abst = sum(r[k] == "INDETERMINATE" for r in a)

    def ratio(n, d):
        return f"{n / d:.3f}" if d else "—"

    return "|".join(
        map(
            str,
            [
                len(a),
                tp,
                fp,
                fn,
                ratio(tp, tp + fp),
                ratio(tp, tp + fn),
                ratio(2 * tp, 2 * tp + fp + fn),
                ratio(abst, len(a)),
                ratio(len(a) - abst, len(a)),
            ],
        )
    )


paths = (
    "rules base hybrid normalized devanagari hindi multi improved gemini tier".split()
)
with (D / "metrics.md").open("w") as file:
    print(
        "# Development observations\n\nBinary groups only. A missing Gemini row is excluded from Gemini-only metrics. Common includes only successful live cases for every method. Tier uses indeterminate on unavailable escalation unless the rule is positive. Coverage is the decided fraction within the row.\n\n|Group|Method|N|TP|FP|FN|P|R|F1|Abstain|Coverage|\n|---|---|---|---|---|---|---|---|---|---|---|",
        file=file,
    )
    for g in ["all", "common", "en", "hi", "roman", "mix", "I1", "I4", "F2", "S1"]:
        sub = [
            r
            for r in observations
            if r["gold"] != "?"
            and (
                g == "all"
                or g == "common"
                and r["gemini"]
                or g in {r["lang"], r["policy"]}
            )
        ]
        for k in paths:
            v = stats(sub, k)
            if v != "—":
                print(f"|{g}|{k}|{v}|", file=file)
    print(
        "\nAmbiguous inputs by method, number observed / positive / abstained\n",
        file=file,
    )
    for k in paths:
        a = [r[k] for r in observations if r["gold"] == "?" and r[k]]
        print(
            "-",
            k,
            len(a),
            sum(y in {"MATCH", "CONFIRMED"} for y in a),
            a.count("INDETERMINATE"),
            file=file,
        )
print(
    "live",
    len(live),
    "routed",
    sum(r["route"] for r in observations),
    "routed_available",
    sum(r["route"] and r["id"] in live for r in observations),
)
for k in ["input_tokens", "output_tokens", "duration_ms", "elapsed"]:
    print(k, sum(x[k] for x in live.values()), q([x[k] for x in live.values()]))
print("views", sum(x["calls"] for x in views[:120]), q([x["ms"] for x in views[:120]]))
print(
    "calibration",
    stats([dict(r, multi=label(r["multi"])) for r in views[120:]], "multi"),
)
for g in ["before", "after"]:
    logs = (D / (g + ".txt")).read_text().splitlines()
    traces = [json.loads(x.split("TRACE31 ")[1]) for x in logs if "TRACE31 " in x]
    assert len(traces) == 5 and all(len(x) == 320 for x in traces)
    flat = sum(traces, [])
    print(g, "queue/app/receipt", *[q([a[i] for a in flat]) for i in [1, 2, 3]])
    print(
        "model calls", sum(a[4] > 0 for a in flat), q([a[4] for a in flat if a[4] > 0])
    )
    for t in traces:
        start = t[0][5]
        end = max(a[5] + a[2] for a in t)
        peak = max(sum(y[5] <= a[5] < y[6] for y in t) for a in t)
        print(
            "rates peak busy",
            round(320000 / (t[-1][5] - start)),
            round(320000 / (end - start), 1),
            peak,
            round(sum(a[4] for a in t) / (end - start), 3),
            q([a[2] for a in t]),
        )
    resources = [
        list(map(float, s.split()))
        for s in (D / (g + "-resource.txt")).read_text().splitlines()
        if len(s.split()) == 2
    ]
    print(
        "resource median cpu peak rss",
        statistics.median(x[0] for x in resources),
        max(x[1] for x in resources),
    )
    for stage in [
        "http",
        "claim",
        "schedule",
        "deadline_poll",
        "claim_parent",
        "transaction",
        "evidence_batch",
    ]:
        values = [
            float(x.split("us=")[-1].split("/")[1])
            for x in logs
            if f": {stage} n=" in x
        ]
        if values:
            print(stage, statistics.median(values))
for name in ["sarvam2", "local"]:
    a = rows(name + ".jsonl")
    print(
        name,
        len(a),
        sum(x["seconds"] for x in a),
        q([1000 * x["elapsed"] for x in a]),
        [
            round(statistics.mean(x["wer"] for x in a if x["lang"] == k), 3)
            for k in ["en", "hi", "mix"]
        ],
    )
    print(
        "fold",
        q(
            [
                int(x.split("|")[-1]) / 1000
                for x in (D / "audio.txt").read_text().splitlines()
                if x.startswith("AUDIO|" + a[0]["mode"] + "|")
                and x.split("|")[3] == "1"
            ]
        ),
    )
neg = [r for r in observations if r["rules"] == r["multi"] == "NO_MATCH"]
print(
    "agreed negatives",
    len(neg),
    "gold positive",
    sum(r["gold"] == "1" for r in neg),
    "routed",
    sum(r["route"] for r in neg),
    "missed positives",
    [r["id"] for r in neg if not r["route"] and r["gold"] == "1"],
)
extra = rows("groups.jsonl")
for k in ("original", "multi"):
    print("new parents", k, stats([dict(r, pred=label(r[k])) for r in extra], "pred"))
print(
    "Romanized misses",
    [
        (r["id"], round(r["multi"], 3))
        for r in views[:120]
        if r["lang"] == "roman" and r["gold"] == "1"
    ],
)
print(
    "Gemini reservation and seconds",
    sum(r["provider"] == "gemini" for r in rows("reservations.jsonl")),
    sum(r["seconds"] for r in rows("reservations.jsonl")),
)
