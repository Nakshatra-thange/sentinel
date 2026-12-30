"""Send real recognition output to a disposable local SENTINEL API."""

import os
import uuid
import time
import json
import sys
import httpx
from asr import Session


def replay(result):
    agent = dict(role="agent", id=str(uuid.uuid4()))
    with httpx.Client(
        base_url="http://127.0.0.1:18081/v1/",
        trust_env=False,
        headers={"Authorization": "Bearer " + os.environ["LOCAL_KEYS"].split(",")[0]},
    ) as client:

        def post(path, body):
            return (
                client.post(
                    path, json=body, headers={"Idempotency-Key": str(uuid.uuid4())}
                )
                .raise_for_status()
                .json()
            )

        c = post(
            "conversations",
            dict(
                source_id=str(uuid.uuid4()),
                participants=[agent],
                categories=["insurance", "finance"],
            ),
        )
        s = Session(c)
        base = "conversations/" + c["conversation_id"] + "/"
        events = [s.emit("conversation.started", 0, dict(participants=[agent]))]
        for i, (a, b, text) in enumerate(result["segments"]):
            events.append(s.accept(i, i, 1, text, a, min(b, result["seconds"]), True))
        events.append(s.finish(result["seconds"]))
        start = time.perf_counter()
        for event in events:
            post(base + "events", event)
        for _ in range(100):
            summary = client.get(base + "compliance").raise_for_status().json()
            if summary["pending_events"] == 0:
                break
            time.sleep(0.05)
        print(json.dumps(summary))
        alerts = client.get(base + "alerts").raise_for_status().json()["items"]
        print(json.dumps(alerts), "submission_to_read_s", time.perf_counter() - start)
        assert (
            summary["pending_events"] == 0
            and summary["coverage"] is None
            and summary["confirmed"] >= 1
        )


if __name__ == "__main__":
    replay(json.load(sys.stdin))
