"""Live synthetic demonstration or explicitly labelled offline transcript playback."""

import json
import time
import os
import uuid
import threading
import subprocess
import fcntl
import ssl
from pathlib import Path
import httpx
import certifi
from websockets.sync.client import connect
from asr import Session, audio
from adapters import Sarvam
from providers31 import key

D = Path("docs/verification/p32")
CASES = (1, 2, 9, 17)


def reserve(seconds):
    if os.getenv("P32_AUDIO") != "approved" or not 0 < seconds <= 10:
        raise PermissionError("audio not approved")
    with (D / "speech-ledger.jsonl").open("a+") as f:
        fcntl.flock(f, fcntl.LOCK_EX)
        f.seek(0)
        existing = [json.loads(line)["seconds"] for line in f]
        total = sum(existing) + seconds
        if len(existing) >= 5 or total > 30 or total * 0.49 / 60 > 1:
            raise PermissionError("speech cap")
        f.write(json.dumps(dict(seconds=seconds, epoch=time.time())) + "\n")
        f.flush()
        os.fsync(f.fileno())


def speech(i, pcm, times):
    if os.getenv("P32_AUDIO") != "approved":
        saved = (
            Path("docs/verification/p31/sarvam2.jsonl").read_text().splitlines()[i - 1]
        )
        times["recorded_read"] = time.time()
        return json.loads(saved)["text"]
    credential = key("sarvam")
    reserve(len(pcm) / 32000)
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
        times["first_send"] = time.time()
        start = time.monotonic()
        for offset in range(0, len(pcm), 3200):
            time.sleep(max(0, start + offset / 32000 - time.monotonic()))
            ws.send(json.dumps(Sarvam.frame(pcm[offset : offset + 3200])))
        time.sleep(max(0, start + len(pcm) / 32000 - time.monotonic()))
        times["flush"] = time.time()
        ws.send(json.dumps({"type": "flush"}))
        parts = {}
        while time.monotonic() - start < 20:
            try:
                m = json.loads(ws.recv(timeout=0.65 if parts else 8))
            except TimeoutError:
                break
            if m.get("type") == "error":
                raise RuntimeError("provider failure")
            if m.get("type") != "data":
                continue
            r = m["data"]
            v = r.get("transcript", "").strip()
            if not v:
                continue
            if parts.setdefault(r["request_id"], v) != v:
                raise ValueError("provider identity collision")
            times["last_data"] = time.time()
        if not parts:
            raise ValueError("empty result")
        return " ".join(parts.values())


def demo(i):
    pcm = audio(Path(f"datasets/audio/p31/{i:02}.wav"))
    times = {}
    events = []
    ready = threading.Event()
    stop = threading.Event()
    headers = {"Authorization": "Bearer " + os.environ["LOCAL_KEYS"].split(",")[0]}
    with httpx.Client(
        base_url="http://" + os.environ["HTTP_ADDR"] + "/v1/",
        headers=headers,
        trust_env=False,
        timeout=10,
    ) as c:

        def post(url, obj):
            return (
                c.post(url, json=obj, headers={"Idempotency-Key": str(uuid.uuid4())})
                .raise_for_status()
                .json()
            )

        agent = dict(role="agent", id=str(uuid.uuid4()))
        call = post(
            "conversations",
            dict(
                source_id=str(uuid.uuid4()),
                participants=[agent],
                categories=["insurance"],
            ),
        )
        cid = str(uuid.UUID(call["conversation_id"]))
        path = f"conversations/{cid}/"
        s = Session(call)
        post(
            path + "events",
            s.emit("conversation.started", 0, dict(participants=[agent])),
        )

        complete = threading.Event()

        def consume():
            count = 0
            with c.stream("GET", path + "stream") as response:
                response.raise_for_status()
                ready.set()
                for line in response.iter_lines():
                    if line.startswith("id: "):
                        cursor = int(line[4:])
                    if line == "event: inference.completed":
                        count += 1
                    if line.startswith("data: "):
                        events.append([cursor, time.time()])
                        if count == 2:
                            complete.set()
                            return
                    if stop.is_set():
                        return

        reader = threading.Thread(target=consume, daemon=True)
        reader.start()
        try:
            assert ready.wait(6)
            transcript = speech(i, pcm, times)
            duration = len(pcm) / 32000
            final = s.accept(i, i, 1, transcript, 0, duration, True)
            times["normalized"] = time.time()
            post(path + "events", final)
            times["receipt"] = time.time()
            assert complete.wait(25), events
            for _ in range(400):
                state = c.get(path + "compliance").raise_for_status().json()
                if (
                    state["pending_events"] == state["pending_inference"] == 0
                    and len(events) >= 3
                ):
                    break
                time.sleep(0.05)
            assert (
                state["pending_events"] == state["pending_inference"] == 0
                and state["coverage"] is None
            )
            time.sleep(0.25)
        finally:
            stop.set()
            reader.join(6)
        query = f"""select json_build_object(
         'journal',(select extract(epoch from pg_xact_commit_timestamp(xmin)) from journal where conversation='{cid}' and pos=2),
         'processed',(select extract(epoch from pg_xact_commit_timestamp(xmin)) from processing where conversation='{cid}' and pos=2),
         'delivery',(select json_agg(json_build_array(n,kind,extract(epoch from pg_xact_commit_timestamp(xmin))) order by n) from delivery where conversation='{cid}'),
         'rules',(select json_object_agg(code,fact->>'result') from evidence where conversation='{cid}'),
         'alerts',(select json_object_agg(code,state) from alerts where conversation='{cid}'),
         'models',(select json_agg(json_build_array(j.code,j.state,o.body->>'result',extract(epoch from pg_xact_commit_timestamp(o.xmin)),j.pos,j.version,j.fingerprint)) from jobs j join outputs o using(tenant,conversation,id) where j.conversation='{cid}' and o.accepted))"""
        db = json.loads(
            subprocess.check_output(
                ["psql", os.environ["DATABASE_URL"], "-XAt", "-c", query], text=True
            )
        )
        assert len(db["models"]) == 2
        assert all(n in dict(events) for n, _, _ in db["delivery"]), (db, events)
        post(path + "events", s.finish(duration))
        print(
            "PIPE32",
            json.dumps(
                dict(
                    id=i,
                    live=os.getenv("P32_AUDIO") == "approved",
                    text=transcript,
                    times=times,
                    events=events,
                    db=db,
                ),
                ensure_ascii=False,
            ),
            flush=True,
        )


def check_batch():
    if os.getenv("P32_AUDIO") != "approved":
        return
    path = D / "speech-ledger.jsonl"
    history = (
        [json.loads(line)["seconds"] for line in path.read_text().splitlines()]
        if path.exists()
        else []
    )
    if len(history) + len(CASES) > 5:
        raise PermissionError("insufficient stream reservations for full demo")
    total = sum(history) + sum(
        len(audio(Path(f"datasets/audio/p31/{i:02}.wav"))) / 32000 for i in CASES
    )
    if total > 30 or total * 0.49 / 60 > 1:
        raise PermissionError("insufficient audio allowance for full demo")


if __name__ == "__main__":
    check_batch()
    for i in CASES:
        demo(i)
