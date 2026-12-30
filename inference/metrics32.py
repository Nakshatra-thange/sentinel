"""Build measured comparisons without live inference."""

import math
import json
import statistics
from pathlib import Path
from collections import Counter

D = Path("docs/verification/p32")
old = D.parent / "p31"


def q(values):
    v = sorted(values)
    return (
        "/".join(f"{v[math.ceil(len(v) * p) - 1]:.1f}" for p in (0.5, 0.95, 0.99))
        if v
        else "—"
    )


def bench(extended=False):
    root = D / "extended" if extended else D
    paced = ("10", "15", "20") if extended else ("5", "10", "15", "20")
    seconds = 65 if extended else 40
    print(
        "|Run|Jobs|Calls|Reuse|Queue ms|Compute ms|Creation to commit ms|Receipt to decision ms|Jobs/s|CPU %|RSS MiB|Pending at last offer / drain|"
    )
    print("|---|" + "---:|" * 11)
    for tag in list(paced) if extended else ["repeated", "mixed", "unique", *paced]:
        lines = (root / (tag + ".txt")).read_text().splitlines()
        traces = [
            json.loads(line.split("TRACE31 ")[1])
            for line in lines
            if "TRACE31 " in line
        ]
        flat = sum(traces, [])
        model = [r[4] for r in flat if r[4] > 0]
        stats = [
            list(map(float, line.split()))
            for line in (root / (tag + "-resource.txt")).read_text().splitlines()
            if line.strip()
        ]
        rates = [
            len(t) * 1000 / (max(r[5] + r[2] for r in t) - min(r[5] - r[0] for r in t))
            for t in traces
        ]
        backlog = [int(line.split()[-1]) for line in lines if "BACKLOG " in line]
        pend = f"{backlog[-1]} / 0" if backlog else "— / 0"
        assert len(flat) == (seconds * int(tag) if tag.isnumeric() else 640)
        if tag == "unique" or tag.isnumeric():
            assert len(model) == len(flat)
        print(
            f"|{tag}|{len(flat)}|{len(model)}|{1 - len(model) / len(flat):.1%}|{q(r[1] for r in flat)}|{q(model)}|{q(r[2] for r in flat)}|{q(r[3] for r in flat)}|{statistics.mean(rates):.2f}|{statistics.mean(x[0] for x in stats):.1f}|{max(x[1] for x in stats) / 1024:.1f}|{pend}|"
        )
    for tag in paced:
        b = [
            int(line.split()[-1])
            for line in (root / (tag + ".txt")).read_text().splitlines()
            if "BACKLOG " in line
        ]
        print(
            f"\n{tag}/s mean outstanding by ten-second window",
            *[round(statistics.mean(b[i : i + 10]), 1) for i in range(0, seconds, 10)],
        )


def binary(records, k):
    c = Counter()
    for row in records:
        value = row[k]
        if row["gold"] == "?":
            continue
        pos = row["gold"] == "1"
        if value in ("MATCH", "CONFIRMED"):
            c["TP" if pos else "FP"] += 1
        elif value in ("NO_MATCH", "RETRACTED"):
            c["FN" if pos else "TN"] += 1
        else:
            c["AP" if pos else "AN"] += 1

    def div(a, b):
        return f"{a / b:.3f}" if b else "—"

    t, n, f, m, u, v = [c[x] for x in ("TP", "TN", "FP", "FN", "AP", "AN")]
    count = sum(c.values())
    return "|".join(
        map(
            str,
            [
                count,
                t,
                n,
                f,
                m,
                u,
                v,
                div(t, t + f),
                div(t, t + m + u),
                div(2 * t, 2 * t + f + m + u),
                div(u + v, count),
                div(count - u - v, count),
            ],
        )
    )


def quality():
    data = [
        x.split("|")
        for x in Path("docs/verification/p3-final.txt").read_text().splitlines()
        if x.startswith("SAMPLE|")
    ]
    comp = [
        x.split("|")
        for x in (old / "compare.txt").read_text().splitlines()
        if x.startswith("COMPARE|")
    ]
    hist = [
        json.loads(line) for line in (old / "matched.jsonl").read_text().splitlines()
    ]
    original = []
    extra = []
    for line in (D / "quality.txt").read_text().splitlines():
        if not line.startswith("QUALITY|"):
            continue
        _, group, i, code, gold, prior, new, reason = line.split("|")
        if group != "semantic":
            extra.append(
                dict(group=group, policy=code, gold=gold, prior=prior, targeted=new)
            )
            continue
        idx = int(i) - 1
        o = data[idx]
        h = hist[idx]
        c = comp[idx]
        assert c[3] == prior and o[4] == gold and o[2] == code
        multi = (
            "MATCH"
            if h["multi"] >= 0.65
            else "NO_MATCH"
            if h["multi"] <= 0.20
            else "INDETERMINATE"
        )
        original.append(
            dict(
                gold=gold,
                policy=code,
                lang=o[3],
                rules=o[5],
                semantic=o[6],
                hybrid=o[7],
                multi=multi,
                prior=prior,
                targeted=new,
                gemini=h["review"],
                tier=c[5],
            )
        )
    assert len(original) == 120
    print(
        "|Group|Method|N|TP|TN|FP|Explicit FN|Abstained +|Abstained −|P|R|F1|Abstain|Coverage|\n|---|---|"
        + "---:|" * 12
    )
    methods = "rules semantic hybrid multi prior targeted gemini tier".split()
    for g in ["all", "common", "en", "hi", "roman", "mix", "I1", "I4", "F2", "S1"]:
        sub = [
            x
            for x in original
            if g == "all"
            or g == "common"
            and x["gemini"]
            or g in (x["policy"], x["lang"])
        ]
        for k in methods:
            print(f"|{g}|{k}|{binary(sub, k)}|")
    for g in ["contrast32", "validation32"]:
        sub = [x for x in extra if x["group"] == g]
        for code in ["all", "F2", "I1", "I4", "S1"]:
            part = [x for x in sub if code in ("all", x["policy"])]
            if part:
                for k in ["prior", "targeted"]:
                    print(f"|{g} {code}|{k}|{binary(part, k)}|")
    print("\nAmbiguous original rows, empty means no response")
    for k in methods:
        print("\n", k, dict(Counter(r[k] for r in original if r["gold"] == "?")))


if __name__ == "__main__":
    import sys

    if "bench" in sys.argv:
        bench("extended" in sys.argv)
    else:
        quality()
