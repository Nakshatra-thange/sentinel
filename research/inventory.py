"""Supplement the sealed nearest-neighbor report with historical split counts."""

from collections import Counter, defaultdict
from pathlib import Path
import re
import json
from provenance import norm


def script(text):
    if not re.search("[ऀ-ॿ]", text):
        return "Latin"
    return "Mixed" if re.search("[A-Za-z]", text) else "Devanagari"


result = {}
sources = defaultdict(list)
for f in [
    *sorted(Path("datasets/fixtures").glob("*.psv")),
    Path("research/v1/cases.psv"),
]:
    rows = [
        s.split("|") for s in f.read_text().splitlines() if s and not s.startswith("#")
    ]
    name = f.stem
    group = result[name] = {"rows": len(rows)}
    lang, policy, writing, labels, kinds = (
        Counter(),
        Counter(),
        Counter(),
        Counter(),
        Counter(),
    )
    heads = set()
    for i, r in enumerate(rows):
        pid = str(i + 1) if name == "semantic" else r[0]
        offset = 0 if name == "semantic" else 1
        policy[r[offset]] += 1
        v = r[offset + 1]
        lang[v if v not in ("customer", "agent", "unknown") else "unrecorded"] += 1
        if name == "engineering":
            labels[r[5]] += 1
            texts = []
            for step in r[4].split(";"):
                h, _, text = step.partition(" ")
                if not text:
                    continue
                heads.add((pid, h[-1]))
                kinds[
                    {
                        "p": "partial",
                        "r": "revised",
                        "f": "finalized",
                        "k": "corrected",
                    }[h[-2]]
                ] += 1
                texts.append(text)
        else:
            texts = [r[-1]]
            labels[r[4] if name == "cases" else r[-2]] += 1
        for text in texts:
            writing[script(text)] += 1
            sources[norm(text)].append([name, pid])
    group.update(
        policy=policy,
        language=lang,
        script_per_text=writing,
        labels_or_last_result=labels,
    )
    if heads:
        group.update(
            revisions=kinds,
            unique_utterances=len(heads),
            additional_revisions=sum(kinds.values()) - len(heads),
        )
result["exact_cross_split_groups"] = [
    v for v in sources.values() if len({x[0] for x in v}) > 1
]
assert all(
    not any(x[0] == "cases" for x in v) for v in result["exact_cross_split_groups"]
)
print(json.dumps(result, indent=2))
