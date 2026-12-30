"""Offline publication and evidence checks. No provider credentials required."""

import json
import re
from pathlib import Path

D = Path("docs/verification/p4/closure")
for name in (
    "PHASE_4_IMPLEMENTATION_PLAN",
    "PHASE_4_IMPLEMENTATION",
    "PHASE_4_REPORT",
    "PHASE_4_RUNBOOK",
    "PERFORMANCE_PROFILING",
    "POSTGRESQL_OPTIMIZATION",
    "BACKPRESSURE_AND_SCHEDULING",
    "REPLAY_ARCHITECTURE",
    "OBSERVABILITY",
    "FAULT_INJECTION",
    "SCALABILITY_REPORT",
):
    p = Path("docs", name + ".md")
    for href in re.findall(r"\]\(([^)]+)\)", p.read_text()):
        if not href.startswith("https://"):
            assert (p.parent / href).exists(), (p, href)

links = set()
python = set()
stages = set()
for f in ("failures", "timing", "pipeline"):
    for line in (D / (f + ".txt")).read_text().splitlines():
        if not line.startswith("{"):
            continue
        v = json.loads(line)
        if "span" in v:
            assert set(v) == {
                "trace",
                "span",
                "started_us",
                "duration_us",
                "link",
                "position",
            }
            stages.add(v["span"])
            if v["span"] == "model_request":
                links.add(v["link"])
        elif v.get("event") == "inference":
            assert not {"text", "context", "authorization", "tenant_id"} & set(v)
            python.add(v["link"])
assert len(python) == 8 and python <= links
assert {
    "validation_obsolete",
    "http_ingest",
    "claim",
    "schedule",
    "deadline",
    "sse_flush",
    "alert_write",
    "journal_commit",
    "worker_commit",
} <= stages
print("Linked local Python requests", len(python), "stages", sorted(stages))
assert (D / "expected").read_bytes() == (D / "rows").read_bytes()
print("Unchanged classification decisions", len((D / "rows").read_text().splitlines()))
rows = [
    x.split() for x in (D / "acceptance.txt").read_text().splitlines() if "MATCH4 " in x
]
assert len(rows) == 80
assert all(a[-3] == b[-3] for a, b in zip(rows[::2], rows[1::2]))
lat = sorted(int(row[-2]) for row in rows)
print("Recorded projection replay n=80 us", lat[39], lat[75], lat[79])
print("Phase 4 local links verified")
