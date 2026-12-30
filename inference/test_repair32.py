from types import SimpleNamespace
import pytest
import httpx
import continuous32 as speech
import resume32
from providers31 import request_body


def test_identity_and_failure():
    x = SimpleNamespace(
        policy="I1",
        text="Your returns are guaranteed.",
        version=1,
        role="agent",
        context="",
    )
    b = request_body(x)
    sid, fp = resume32.identify(x, b)
    b["generationConfig"]["temperature"] = 1
    assert resume32.identify(x, b)[0] == sid
    assert fp != resume32.identify(x, b)[1]
    assert resume32.failure(httpx.ReadTimeout("timeout"), None) == "timeout"
    assert resume32.failure(ValueError(), 200) == "invalid_output"
    assert resume32.failure(RuntimeError(), 503) == "upstream_server"
    assert resume32.failure(RuntimeError(), 429) == "quota"


def test_audio_cap(tmp_path, monkeypatch):
    monkeypatch.setattr(speech, "D", tmp_path)
    monkeypatch.delenv("P32_AUDIO", raising=False)
    with pytest.raises(PermissionError):
        speech.reserve(2)
    monkeypatch.setenv("P32_AUDIO", "approved")
    for _ in range(5):
        speech.reserve(6)
    with pytest.raises(PermissionError):
        speech.reserve(0.1)
    assert len((tmp_path / "speech-ledger.jsonl").read_text().splitlines()) == 5


def test_inventory(monkeypatch):
    assert len(resume32.inventory()) == 120
    monkeypatch.setattr(resume32, "MODEL", "different")
    with pytest.raises(ValueError):
        resume32.missing()


def test_raw_hypotheses_pinned():
    from service import prompts

    # Changing these inputs requires bumping the fp32-v2 revision in both runtimes.
    assert (
        resume32.digest(prompts)
        == "9d2e412119310d1fdfefa988ab72d614e2c17233a8cd2a118ae071fc265ab7fa"
    )


def test_no_partial_live_batch(tmp_path, monkeypatch):
    monkeypatch.setattr(speech, "D", tmp_path)
    monkeypatch.setenv("P32_AUDIO", "approved")
    speech.reserve(2)
    speech.reserve(2)
    with pytest.raises(PermissionError):
        speech.check_batch()


def test_archived_pipeline():
    import json
    from pathlib import Path

    for name in ("live", "recorded"):
        lines = Path("docs/verification/p32", name + ".txt").read_text().splitlines()
        traces = [json.loads(line[7:]) for line in lines if line.startswith("PIPE32 ")]
        assert tuple(x["id"] for x in traces) == speech.CASES
        for trace in traces:
            assert trace["live"] == (name == "live")
            db = trace["db"]
            confirmed = [
                (cursor, stamp)
                for cursor, kind, stamp in db["delivery"]
                if kind == "alert.confirmed"
            ]
            if trace["id"] == 2:
                assert not confirmed and not db["alerts"]
            else:
                assert db["alerts"]["I1"] == "CONFIRMED"
                assert db["alerts"].get("I4") != "CONFIRMED"
                assert len(confirmed) == 1
                cursor, stamp = confirmed[0]
                assert (
                    trace["times"]["normalized"]
                    <= db["journal"]
                    <= db["processed"]
                    <= stamp
                    <= dict(trace["events"])[cursor]
                )
