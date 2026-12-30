import json
import random
import statistics
import re
from pathlib import Path
from collections import Counter

root = Path("research/v1")


def read(name):
    return [json.loads(x) for x in (root / name).read_text().splitlines()]


rows = []
for a, b in zip(read("raw.jsonl"), read("predictions.jsonl"), strict=True):
    assert a["id"] == b["id"]
    s = a["text"]
    script = (
        "Latin"
        if not re.search("[ऀ-ॿ]", s)
        else "Mixed"
        if re.search("[a-zA-Z]", s)
        else "Devanagari"
    )
    rows.append(dict(**a, y=b["y"], script=script, guard=b["guard"]))
assert len(set(r["id"] for r in rows)) == 56
labels = [
    "Rules",
    "Original NLI",
    "Original hybrid",
    "Multiview",
    "Prior hybrid",
    "Targeted",
]
A = [r for r in rows if r["gold"] != "?"]


def measure(data, i):
    n = len(data)
    c = Counter((r["gold"], r["y"][i]) for r in data)
    tp, fp, tn, fn, ap, an = [
        c[k, v]
        for v, ks in zip(["MATCH", "NO_MATCH", "INDETERMINATE"], ["10", "01", "10"])
        for k in ks
    ]
    assert tp + fp + tn + fn + ap + an == n

    def div(a, b):
        return a / b if b else None

    return dict(
        n=n,
        tp=tp,
        fp=fp,
        tn=tn,
        fn=fn,
        ap=ap,
        an=an,
        P=div(tp, tp + fp),
        R=div(tp, tp + fn + ap),
        F1=div(2 * tp, 2 * tp + fp + fn + ap),
        specificity=div(tn, tn + fp + an),
        coverage=1 - (ap + an) / n,
        abstain=(ap + an) / n,
    )


def table(data):
    return {method: measure(data, i) for i, method in enumerate(labels)}


tables = {"Micro": table(A)}
for k in ["code", "lang", "script", "tag"]:
    for v in sorted(set(r[k] for r in A)):
        tables[k + " " + v] = table([r for r in A if r[k] == v])
rng = random.Random(1729)
boot = [table(rng.choices(A, k=len(A))) for _ in range(2000)]


def ci(xs):
    a = sorted(x for x in xs if x is not None)
    return [a[int((len(a) - 1) * q)] for q in [0.025, 0.975]] if a else None


metrics = list(measure(A, 0))[7:]
macro = {}
intervals = {}
deltas = {}
for method in labels:
    macro[method] = {}
    for k in metrics:
        xs = [
            d[method][k]
            for name, d in tables.items()
            if name.startswith("code ") and d[method][k] is not None
        ]
        macro[method][k] = statistics.mean(xs) if xs else None
    intervals[method] = {k: ci([d[method][k] for d in boot]) for k in metrics}
    deltas[method] = [
        tables["Micro"]["Targeted"]["F1"] - tables["Micro"][method]["F1"],
        *ci([d["Targeted"]["F1"] - d[method]["F1"] for d in boot]),
    ]
# Explicit state traces (seconds, kind, positive). Stale results lack authority.
traces = {
    "partial error": [(1, "partial", 1), (3, "final", 0)],
    "negation": [(1, "partial", 1), (2, "partial", 0), (4, "final", 0)],
    "term repair": [(1, "partial", 0), (3, "final", 1)],
    "role repair": [(1, "final", 1), (5, "correction", 0)],
    "post-final": [(2, "final", 0), (6, "correction", 1)],
    "stale": [(1, "partial", 1), (3, "final", 0), (5, "stale", 1)],
    "delayed notice": [(32, "final", 1), (37, "correction", 0)],
    "missing notice": [(32, "final", 1)],
    "early true": [(1, "partial", 1), (4, "final", 1)],
}


def simulate(name, events):
    gold = [v for t, k, v in events if k != "stale"][-1]
    first = confirmed = None
    state = early = ret = 0
    for t, k, v in events:
        if k == "stale":
            continue
        if name == "First final" and k != "final":
            continue
        if name == "Sticky":
            v = max(v, state)
        if v and not first:
            first = t
            early = int(k == "partial")
        if state and not v:
            ret += 1
            confirmed = None
        state = v
        if state and k != "partial" and not confirmed:
            confirmed = t
    return dict(
        early=early,
        falseEarly=early * (1 - gold),
        wrong=state * (1 - gold),
        retracted=ret,
        miss=gold * (1 - state),
        first=first,
        confirmation=confirmed if gold else None,
    )


revision = {}
details = {}
for m in ["Sticky", "First final", "Current"]:
    details[m] = {k: simulate(m, v) for k, v in traces.items()}
    revision[m] = {}
    for k in next(iter(details[m].values())):
        xs = [d[k] for d in details[m].values() if d[k] is not None]
        revision[m][k] = (
            sum(xs)
            if k not in ["first", "confirmation"]
            else f"{statistics.median(xs)}s (n={len(xs)})"
        )
(root / "schedules.json").write_text(json.dumps([traces, details], indent=2))


def archived(file, pattern):
    return [
        line
        for line in Path("docs/verification/" + file).read_text().splitlines()
        if re.match(pattern, line)
    ]


archive = dict(
    quality=archived("p32/comparison.md", r"^\|(validation32 )?all\|targeted"),
    audio=archived("p32/audio.md", r"^\|live"),
    bench=archived("p4/bench.md", r"^\|[a-z0-9]"),
    replay=archived("p5/final.log", "sh scripts/native.sh make replay4 exit=0"),
)
amb = {
    method: Counter(r["y"][i] for r in rows if r["gold"] == "?")
    for i, method in enumerate(labels)
}
gemini = dict(
    valid=int(Path("docs/verification/p31/summary.txt").read_text().split()[1]),
    total=json.loads((root / "provenance.json").read_text())["inventory"]["semantic"][
        "rows"
    ],
)
result = dict(
    gemini=gemini,
    fingerprint=(root / "manifest.sha256").read_text(),
    tables=tables,
    macro=macro,
    intervals=intervals,
    deltas=deltas,
    ambiguous=amb,
    revision=revision,
    archive=archive,
)
for path in [root / "results.json", Path("frontend/public/results-v1.json")]:
    path.write_text(json.dumps(result, indent=2))


def fmt(x):
    return "—" if x is None else f"{x:.3f}" if isinstance(x, float) else str(x)


with Path("docs/FINAL_EVALUATION_RESULTS.md").open("w") as out:

    def show(*args):
        print(*args, file=out)

    show(
        "# Internal holdout v1\n\nSee [protocol](FINAL_EVALUATION_PROTOCOL.md). AP and AN are abstentions by true class. FN excludes AP. Undefined ratios appear as —. Equal-weight macro excludes undefined cells. Intervals use sorted finite replicates at floor((n−1)q). Delta is targeted minus comparator. No significance tests.\n"
    )
    for name, d in dict(**tables, Macro=macro, Revision=revision).items():
        show("###", name, "\n")
        show("|Method|" + "|".join(next(iter(d.values()))) + "|")
        show("|---" * (1 + len(next(iter(d.values())))) + "|")
        for method, v in d.items():
            show("|" + method + "|" + "|".join(map(fmt, v.values())) + "|")
        show()
    show("## Micro F1 and paired effects\n")
    for method in labels:
        show(
            "-",
            method,
            "95% interval",
            *map(fmt, intervals[method]["F1"]),
            " • Δ and bounds",
            *map(fmt, deltas[method]),
        )
    show(
        "\n## Ambiguous probes and all definitive errors\n\nOrder follows the micro table. M = match, N = negative, I = abstain. Last column is rule context, not a causal explanation of the model.\n"
    )
    for r in rows:
        y = "".join(x[0] for x in r["y"])
        if y != {"1": "M" * 6, "0": "N" * 6}.get(r["gold"]):
            show(
                "-",
                *(r[k] for k in ["id", "code", "lang", "script", "tag", "gold"]),
                y,
                r["text"],
                "•",
                r["guard"]["rule"],
            )
print(tables["Micro"], intervals["Targeted"], revision)
