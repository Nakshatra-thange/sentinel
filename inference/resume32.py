"""Fingerprint the immutable generation request. Default command is offline."""

from types import SimpleNamespace
from contextlib import contextmanager
import json
import hashlib
import os
import sys
import time
import fcntl
import httpx
from providers31 import BASE, OUT, MODEL, CONFIG, request_body, HALTED

D = OUT.parent / "p32"


def digest(x):
    return hashlib.sha256(
        json.dumps(
            x, ensure_ascii=False, sort_keys=True, separators=(",", ":")
        ).encode()
    ).hexdigest()


def identify(req, body):
    return digest([req.policy, req.version, req.text, req.context, req.role]), digest(
        [MODEL, CONFIG, body]
    )


def inventory():
    out = {}
    for i, line in enumerate(
        (BASE / "datasets/fixtures/semantic.psv").read_text().splitlines(), 1
    ):
        code, _, _, text = line.split("|")
        req = SimpleNamespace(
            policy=code, text=text, version=1, context="", role="agent"
        )
        sid, fp = identify(req, request_body(req))
        if sid in out:
            raise ValueError("duplicate")
        out[sid] = dict(index=i, fingerprint=fp)
    return out


def missing():
    original = json.loads((D / "manifest.json").read_text())
    now = inventory()
    if original != now:
        raise ValueError(
            "scenario or configuration changed, separate experiment required"
        )
    completed = set()
    for file in [*OUT.glob("gemini*.txt"), *D.glob("resume-*.txt")]:
        for line in file.read_text().splitlines():
            if not line.startswith("LIVE|"):
                continue
            _, index, _, raw = line.split("|", 3)
            r = json.loads(raw)
            if r["model_revision"] != CONFIG or r["model_id"] != MODEL:
                raise ValueError("model mismatch")
            completed.add(int(index))
    return [v["index"] for v in now.values() if v["index"] not in completed]


@contextmanager
def attempt(req, body):
    sid, fp = identify(req, body)
    entry = json.loads((D / "manifest.json").read_text()).get(sid)
    if not entry or entry["fingerprint"] != fp or entry["index"] not in missing():
        raise PermissionError("incompatible or completed")
    with (D / "attempts.jsonl").open("a+") as f:
        fcntl.flock(f, fcntl.LOCK_EX)
        f.seek(0)
        history = [json.loads(x) for x in f]
        previous = [x for x in history if x["scenario"] == sid]
        n = sum(x["phase"] == "reserved" for x in history)
        if (
            "gemini" in HALTED
            or n >= 100
            or (n + 1) * 0.001576 > 0.5
            or any(x.get("validated") for x in previous)
            or sum(x["phase"] == "reserved" for x in previous) >= 3
        ):
            raise PermissionError("budget or prior generation")

        def append(row):
            f.write(json.dumps(row, ensure_ascii=False) + "\n")
            f.flush()
            os.fsync(f.fileno())

        audit = dict(
            scenario=sid,
            index=entry["index"],
            fingerprint=fp,
            model=MODEL,
            job=str(req.job_id),
            number=n + 1,
            started=time.time(),
            phase="reserved",
        )
        append(audit)
        try:
            yield audit
            audit["classification"] = "validated"
        except BaseException as e:
            audit["classification"] = failure(e, audit.get("http_status"))
            if audit.get("retry_after"):
                HALTED.add("gemini")
            raise
        finally:
            audit.update(phase="finished", finished=time.time())
            append(audit)


def failure(e, status):
    if status == 429:
        return "quota"
    if status and status >= 500:
        return "upstream_server"
    if status and status >= 400:
        return "upstream_rejection"
    if isinstance(e, httpx.TimeoutException):
        return "timeout"
    if isinstance(e, httpx.TransportError):
        return "transport"
    if isinstance(e, (ValueError, IndexError, KeyError)):
        return "invalid_output"
    return "internal"


if __name__ == "__main__":
    if "freeze" in sys.argv:
        with (D / "manifest.json").open("x") as f:
            json.dump(inventory(), f, indent=2)
    print(",".join(map(str, missing())))
