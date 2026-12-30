"""Summarize archived observations, retaining independent run boundaries."""

import json
import math
import statistics as st
import sys
from pathlib import Path

D = Path("docs/verification/p4")


def q(v):
    x = sorted(v)
    return (
        "/".join(f"{x[math.ceil(p * len(x)) - 1]:.2f}" for p in (0.5, 0.95, 0.99))
        if x
        else "—"
    )


def bench():
    root = D / "inference"
    print(
        "|Workload|n|Calls|Reuse|Queue ms|Compute ms|Creation ms|Receipt ms|Jobs/s|CPU %|RSS MiB|Last pending|"
    )
    print("|---|" + "---:|" * 11)
    windows = []
    for k in ("repeated", "mixed", "unique", "10", "15", "20"):
        lines = (root / (k + ".txt")).read_text().splitlines()
        assert "PASS" in lines
        traces = [
            json.loads(line.split("TRACE31 ")[1])
            for line in lines
            if "TRACE31 " in line
        ]
        flat = sum(traces, [])
        assert len(flat) == (int(k) * 65 if k.isnumeric() else 640)
        calls = [r[4] for r in flat if r[4] > 0]
        rates = [
            len(t) * 1000 / (max(r[5] + r[2] for r in t) - min(r[5] - r[0] for r in t))
            for t in traces
        ]
        stats = [
            list(map(float, line.split()))
            for line in (root / (k + "-resource.txt")).read_text().splitlines()
            if line.strip()
        ]
        b = [int(line.split()[-1]) for line in lines if "BACKLOG " in line]
        if b:
            windows.append(
                (k, [round(st.mean(b[i : i + 10]), 2) for i in range(0, len(b), 10)])
            )
        print(
            f"|{k}|{len(flat)}|{len(calls)}|{1 - len(calls) / len(flat):.1%}|{q(r[1] for r in flat)}|{q(calls)}|{q(r[2] for r in flat)}|{q(r[3] for r in flat)}|{st.mean(rates):.2f}|{st.mean(x[0] for x in stats):.1f}|{max(x[1] for x in stats) / 1024:.1f}|{b[-1] if b else '—'}|"
        )
    for k, b in windows:
        print("\n", k, "jobs/s mean outstanding by 10 s window", b)


def profiles():
    for tag in ("before", "merged", "final"):
        lines = (D / tag / "runs.txt").read_text().splitlines()
        assert "PASS" in lines
        print("\n##", tag, "\n")
        print("|Metric|Five observations|Median|Min–max|\n|---|---|---|---|")
        for key in (
            "accepted_s",
            "done_s",
            "sql_event",
            "alloc_event",
            "bytes_event",
            "gc",
            "wait_ms",
        ):
            v = [
                float(line.split(key + "=")[1].split()[0])
                for line in lines
                if "BENCH4" in line
            ]
            print(f"|{key}|{v}|{st.median(v)}|{min(v)}–{max(v)}|")
        for key in (
            "http",
            "transaction",
            "claim_parent",
            "deadline_poll",
            "sql_from_pins",
            "sql_from_evidence",
            "sql_into_invalidations",
            "sql_update_processing",
            "sql_into_delivery",
            "sql_commit",
            "evidence_batch",
            "detector",
            "alert_write",
        ):
            v = [
                list(map(int, line.split()[-4:]))
                for line in lines
                if "STAGE4 " + key + " " in line
            ]
            if v:
                print(
                    f"|{key} p95 µs|{[r[2] for r in v]}|{st.median(r[2] for r in v)}|{min(r[2] for r in v)}–{max(r[2] for r in v)}|"
                )
        print(
            "\nReceipt to commit ms",
            *[line.split()[-1] for line in lines if "receipt_commit_ms" in line],
        )
        lines = (D / tag / "profile.txt").read_text().splitlines()
        for n in (8, 32, 128):
            x = [int(line.split()[-2]) for line in lines if f"CORRECT4 {n} " in line]
            print("\nCorrections", n, x, "median µs", st.median(x))


def scale():
    print(
        "|Source|Calls active|Offered|Accepted|Rejected|Submit ms|Fold ms|Drain finish ms|Max dispatch lag µs|Receipt ms|Scheduled|Completed|Failed|Superseded|\n|---|"
        + "---:|" * 13
    )
    for folder in ("scale", "soak"):
        for f in sorted((D / folder).glob("*.txt")):
            for line in f.read_text().splitlines():
                if "SCALE4 " in line:
                    print(
                        "|"
                        + folder
                        + "/"
                        + "|".join(line.split("SCALE4 ")[1].split())
                        + "|"
                    )


if __name__ == "__main__":
    {"bench": bench, "profile": profiles, "scale": scale}[sys.argv[1]]()
