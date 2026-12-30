import sys
import time
import wave
import subprocess
import json
import uuid
import datetime
from pathlib import Path
from download import ASR_REV, verify


def audio(path):
    with wave.open(str(path)) as w:
        if (
            w.getsampwidth() != 2
            or w.getnchannels() not in (1, 2)
            or not 8000 <= w.getframerate() <= 48000
            or not 0 < w.getnframes() <= 30 * w.getframerate()
        ):
            raise ValueError("expected <=30 seconds PCM16 WAV")
        raw = w.readframes(w.getnframes())
        if len(raw) != w.getnframes() * 2 * w.getnchannels():
            raise ValueError("truncated")
        return subprocess.run(
            [
                "ffmpeg",
                "-v",
                "error",
                "-f",
                "s16le",
                "-ar",
                str(w.getframerate()),
                "-ac",
                str(w.getnchannels()),
                "-i",
                "pipe:",
                "-ar",
                "16000",
                "-ac",
                "1",
                "-f",
                "s16le",
                "pipe:",
            ],
            input=raw,
            capture_output=True,
            timeout=10,
            check=True,
        ).stdout


class Session:
    def __init__(self, conversation):
        if len(conversation["participants"]) != 1:
            raise ValueError("one assigned speaker required")
        self.c = conversation
        self.seq = 0
        self.seen = {}
        self.head = {}
        self.epoch = uuid.uuid4()
        self.origin = datetime.datetime.now(datetime.timezone.utc)
        self.closed = False

    def at(self, seconds):
        return (
            (self.origin + datetime.timedelta(seconds=seconds))
            .isoformat()
            .replace("+00:00", "Z")
        )

    def emit(self, kind, seconds, payload):
        self.seq += 1
        return dict(
            schema_version=1,
            event_id=str(uuid.uuid4()),
            conversation_id=self.c["conversation_id"],
            tenant_id=self.c["tenant_id"],
            source_id=self.c["source_id"],
            sequence_number=self.seq,
            event_type=kind,
            occurred_at=self.at(seconds),
            payload=payload,
        )

    def accept(self, key, segment, revision, text, start, end, final, correction=False):
        signature = (segment, revision, text, start, end, final, correction)
        if key in self.seen:
            if self.seen[key][0] != signature:
                raise ValueError("message collision")
            return self.seen[key][1]
        if len(self.seen) >= 1024:
            raise ValueError("session capacity")
        old, sealed = self.head.get(segment, (0, False))
        if (
            self.closed
            or revision <= old
            or correction != sealed
            or correction
            and not final
            or not 0 <= start <= end
            or not text.strip()
            or len(text.encode()) > 8192
        ):
            raise ValueError("provider order")
        speaker = self.c["participants"][0]
        uid = uuid.uuid5(self.epoch, str(segment))
        payload = dict(
            utterance_id=str(uuid.UUID(bytes=uid.bytes, version=4)),
            revision=revision,
            text=text,
            participant_id=speaker["id"],
            role=speaker["role"],
            start_at=self.at(start),
            end_at=self.at(end),
            language="unknown",
        )
        if correction:
            payload.update(replaces_revision=old, reason="provider correction")
        event = self.emit(
            "transcript."
            + (
                "corrected"
                if correction
                else "finalized"
                if final
                else "revised"
                if old
                else "partial"
            ),
            end,
            payload,
        )
        self.head[segment] = revision, final
        self.seen[key] = signature, event
        return event

    def finish(self, duration, drop=False):
        if self.closed:
            raise ValueError("closed")
        self.closed = True
        return self.emit(
            "conversation.ended",
            duration,
            dict(through=self.at(duration), reason="drop" if drop else "normal"),
        )


if __name__ == "__main__":
    import numpy as np
    from faster_whisper import WhisperModel

    p = (
        Path.home()
        / ".cache/huggingface/hub/models--Systran--faster-whisper-base/snapshots"
        / ASR_REV
    )
    verify(
        p / "model.bin",
        "d01c3014881c9c6f3133c182f3d2887eb6ca1c789a7538c5c007196857a0a6a9",
    )
    a = time.perf_counter()
    model = WhisperModel(
        str(p), device="cpu", compute_type="int8", cpu_threads=2, local_files_only=True
    )
    b = time.perf_counter()
    pcm = audio(sys.argv[1])
    data = np.frombuffer(pcm, dtype="<i2").astype(np.float32) / 32768
    c = time.perf_counter()
    segments = list(model.transcribe(data, language="en", beam_size=1)[0])
    end = time.perf_counter()
    print(
        json.dumps(
            dict(
                load=b - a,
                buffer=c - b,
                seconds=len(data) / 16000,
                recognition=end - c,
                rtf=(end - c) * 16000 / len(data),
                segments=[[s.start, s.end, s.text] for s in segments],
            )
        )
    )
