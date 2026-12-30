import json
import re
import collections
import difflib
from pathlib import Path

D = Path("research/v1")


def norm(s):
    return " ".join(re.sub(r"[^\w\s\u0900-\u097f]", " ", s.lower()).split())


def audit():
    old = []
    stats = {}
    for p in sorted(Path("datasets/fixtures").glob("*.psv")):
        rows = [
            line.split("|")
            for line in p.read_text().splitlines()
            if not line.startswith("#")
        ]
        ids = {r[0] for r in rows} if p.stem != "semantic" else set()
        if p.stem == "engineering":
            texts = [s.partition(" ")[2] for r in rows for s in r[4].split(";")]
        else:
            texts = [r[-1] for r in rows]
        old.extend((p.stem, t) for t in texts)
        stats[p.stem] = dict(
            rows=len(rows),
            ids=len(ids) or None,
            labels=collections.Counter(r[-2] for r in rows)
            if p.stem != "engineering"
            else {},
            unique_text=len(set(map(norm, texts))),
        )
    for r in Path("docs/verification/p31/sarvam2.jsonl").read_text().splitlines():
        a = json.loads(r)
        old.extend([("audio", a["ref"]), ("asr", a["text"])])
    rows = [line.split("|") for line in (D / "cases.psv").read_text().splitlines()]
    assert len(set(x[0] for x in rows)) == 56
    hits = []
    for row in rows:
        a = norm(row[-1])
        for key, text in old:
            b = norm(text)
            ratio = difflib.SequenceMatcher(None, a, b).ratio()
            x = set(a.split())
            y = set(b.split())
            jac = len(x & y) / len(x | y)
            if ratio >= 0.8 or jac >= 0.65:
                hits.append([row[0], key, text, ratio, jac])
        old.append((row[0], row[-1]))
    print(
        json.dumps(
            dict(
                inventory=stats,
                neighbors=hits,
                holdout=[collections.Counter(x[i] for x in rows) for i in range(1, 6)],
            ),
            ensure_ascii=False,
            indent=2,
        )
    )


if __name__ == "__main__":
    audit()
