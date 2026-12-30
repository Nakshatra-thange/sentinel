import pytest
import json
import providers31
from views31 import rewrite, words
from audio31 import wer


def test_reserve(monkeypatch, tmp_path):
    monkeypatch.setattr(providers31, "OUT", tmp_path)
    monkeypatch.delenv("P31_LIVE", raising=False)
    with pytest.raises(PermissionError):
        providers31.reserve("sarvam", 1)
    monkeypatch.setenv("P31_LIVE", "sarvam")
    providers31.reserve("sarvam", 300)
    with pytest.raises(PermissionError):
        providers31.reserve("sarvam", 0.01)
    monkeypatch.setenv("P31_LIVE", "gemini")
    for _ in range(125):
        providers31.reserve("gemini")
    with pytest.raises(PermissionError):
        providers31.reserve("gemini")


def test_evidence():
    payload = dict(
        result="MATCH", evidence="password", reason="request", exception="none"
    )
    assert providers31.validate(json.dumps(payload), "your password").result == "MATCH"
    with pytest.raises(ValueError):
        providers31.validate(json.dumps(payload), "hello")
    with pytest.raises(ValueError):
        providers31.validate(json.dumps(dict(payload, tool="run")), "password")


def test_language():
    assert rewrite("market nahi", words) == "market नहीं"
    assert wer("not guaranteed", "guaranteed") == 0.5


def test_halt(monkeypatch, tmp_path):
    monkeypatch.setattr(providers31, "OUT", tmp_path)
    monkeypatch.setenv("P31_LIVE", "gemini")
    monkeypatch.setattr(providers31, "HALTED", {"gemini"})
    with pytest.raises(PermissionError):
        providers31.reserve("gemini")
