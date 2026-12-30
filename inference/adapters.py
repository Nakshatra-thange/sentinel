"""Offline protocols. No external transport or credentials."""

import base64
import asyncio
import io
import wave
from typing import Protocol, Literal
from pydantic import BaseModel, ConfigDict, Field
from asr import Session


class Sarvam:
    coverage = False

    def __init__(self, session: Session):
        self.session = session

    @staticmethod
    def frame(pcm):
        if not 0 < len(pcm) <= 3200 or len(pcm) % 2:
            raise ValueError("PCM frame")
        buf = io.BytesIO()
        with wave.open(buf, "wb") as w:
            w.setparams((1, 2, 16000, 0, "NONE", ""))
            w.writeframes(pcm)
        return {
            "audio": {
                "data": base64.b64encode(buf.getvalue()).decode(),
                "sample_rate": "16000",
                "encoding": "audio/wav",
            }
        }

    def receive(self, message, start, end, *, final=False):
        if message.get("type") == "error":
            return self.session.finish(end, drop=True)
        if message.get("type") != "data":
            raise ValueError("provider event")
        data = message["data"]
        key = data["request_id"]
        if not isinstance(key, str) or not 0 < len(key) <= 128:
            raise ValueError("identity")
        return self.session.accept(
            (key, final), key, 2 if final else 1, data["transcript"], start, end, final
        )


class Review(BaseModel):
    model_config = ConfigDict(extra="forbid", strict=True)
    policy: Literal["I1", "I4", "F2", "S1"]
    version: int = Field(gt=0)
    transcript: str = Field(min_length=1, max_length=8192)
    context: str = Field(max_length=256)


class Verdict(BaseModel):
    model_config = ConfigDict(extra="forbid", strict=True)
    model: Literal["recorded-v1"]
    result: Literal["MATCH", "NO_MATCH", "INDETERMINATE"]
    cost_micros: Literal[0]


class Reviewer(Protocol):
    async def __call__(self, payload: bytes) -> bytes: ...


async def review(request: Review, adapter: Reviewer):
    for _ in range(2):
        try:
            raw = await asyncio.wait_for(adapter(request.model_dump_json().encode()), 1)
            if len(raw) > 2048:
                break
            return Verdict.model_validate_json(raw)
        except TimeoutError:
            continue
        except ValueError:
            break
    return None
