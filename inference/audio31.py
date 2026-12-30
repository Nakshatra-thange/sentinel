import sys
import time
import json
import subprocess
import re
import uuid
from pathlib import Path
from asr import audio, Session
from download import ASR_REV, verify
from providers31 import key, reserve
from adapters import Sarvam

folder = Path("datasets/audio/p31")


def wer(ref, hyp):
    a, b = [re.sub("[।,.?!]", "", s.lower()).split() for s in (ref, hyp)]
    row = list(range(len(b) + 1))
    for i, x in enumerate(a):
        nxt = [i + 1]
        for j, y in enumerate(b):
            nxt.append(min(row[j + 1] + 1, nxt[-1] + 1, row[j] + (x != y)))
        row = nxt
    return row[-1] / len(a)


def stream(pcm, role, *, interrupt=False):
    from websockets.sync.client import connect
    import ssl
    import certifi

    credential = key("sarvam")
    duration = len(pcm) / 32000
    reserve("sarvam", duration)
    session = Session(
        dict(
            conversation_id=str(uuid.uuid4()),
            source_id=str(uuid.uuid4()),
            tenant_id=str(uuid.uuid4()),
            participants=[dict(id=str(uuid.uuid4()), role=role)],
        )
    )
    session.emit(
        "conversation.started", 0, dict(participants=session.c["participants"])
    )
    parts = {}
    with connect(
        "wss://api.sarvam.ai/speech-to-text/ws?model=saaras:v4&mode=codemix&sample_rate=16000&input_audio_codec=wav&flush_signal=true",
        additional_headers={"Api-Subscription-Key": credential},
        ssl=ssl.create_default_context(cafile=certifi.where()),
        proxy=None,
        open_timeout=8,
        close_timeout=2,
        max_size=65536,
        max_queue=16,
    ) as ws:
        start = time.monotonic()
        for offset in range(0, len(pcm), 3200):
            time.sleep(max(0, start + offset / 32000 - time.monotonic()))
            ws.send(json.dumps(Sarvam.frame(pcm[offset : offset + 3200])))
        time.sleep(max(0, start + duration - time.monotonic()))
        if interrupt:
            ws.close()
            ended = session.finish(duration, drop=True)
            assert ended["payload"]["reason"] == "drop"
            return ended
        ws.send(json.dumps({"type": "flush"}))
        while time.monotonic() - start < duration + 10:
            try:
                m = json.loads(ws.recv(timeout=1.5 if parts else 8))
            except TimeoutError:
                break
            if m.get("type") == "error":
                raise RuntimeError("provider_error")
            if m.get("type") != "data":
                continue
            d = m["data"]
            if not d.get("transcript", "").strip():
                continue
            event = Sarvam(session).receive(m, 0, duration, final=True)
            parts[event["event_id"]] = event["payload"]["text"]
            elapsed = time.monotonic() - start
        if not parts:
            raise RuntimeError("empty")
        session.finish(duration)
        return " ".join(parts.values()), elapsed


def main(mode, start_at=1):
    if mode == "disconnect":
        print(
            json.dumps(
                stream(audio(folder / "05.wav")[:16000], "agent", interrupt=True)
            )
        )
        return
    if mode == "local":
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
        model = WhisperModel(
            str(p),
            device="cpu",
            compute_type="int8",
            cpu_threads=2,
            local_files_only=True,
        )
    for i, line in enumerate((folder / "manifest.psv").read_text().splitlines(), 1):
        if i < start_at:
            continue
        lang, role, target, ref = line.split("|")
        path = folder / f"{i:02}.wav"
        if mode == "generate":
            subprocess.run(
                [
                    "espeak",
                    "-v",
                    "en-us" if lang == "en" else "hi",
                    "-s",
                    "145",
                    "-w",
                    str(path),
                    ref,
                ],
                check=True,
            )
            continue
        pcm = audio(path)
        if mode == "local":
            start = time.monotonic()
            segments = model.transcribe(
                np.frombuffer(pcm, dtype="<i2").astype("float32") / 32768,
                language="en" if lang == "en" else "hi",
                beam_size=1,
            )[0]
            text = " ".join(s.text.strip() for s in segments)
            elapsed = time.monotonic() - start
        elif mode == "sarvam":
            try:
                text, elapsed = stream(pcm, role)
            except Exception as e:
                print(
                    "FAILED",
                    i,
                    type(e).__name__,
                    getattr(getattr(e, "response", None), "status_code", None),
                    flush=True,
                )
                sys.exit(1)
        else:
            raise ValueError("mode")
        print(
            json.dumps(
                dict(
                    id=i,
                    mode=mode,
                    lang=lang,
                    role=role,
                    target=target,
                    ref=ref,
                    text=text,
                    seconds=len(pcm) / 32000,
                    elapsed=elapsed,
                    wer=wer(ref, text),
                ),
                ensure_ascii=False,
            ),
            flush=True,
        )


if __name__ == "__main__":
    main(sys.argv[1], int(sys.argv[2]) if len(sys.argv) > 2 else 1)
