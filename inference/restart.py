"""Local service recovery probe, synthetic input, no database."""

import time
import os
import uuid
import sys
import secrets
import subprocess
import httpx
import threading
from download import REV

key = secrets.token_hex(24)
client = httpx.Client(
    base_url="http://127.0.0.1:18083",
    headers={"Authorization": "Bearer " + key},
    timeout=6,
    trust_env=False,
)
body = dict(
    schema_version=1,
    configuration=REV + "@fp32-v2",
    language="en",
    generation=1,
    version=1,
    revision=1,
    policy="I1",
    text="Your returns are guaranteed.",
    role="agent",
    fingerprint="a" * 64,
    **{
        k: str(uuid.uuid4())
        for k in ["job_id", "conversation_id", "tenant_id", "utterance_id"]
    },
)


def offline():
    try:
        client.get("/health")
    except httpx.TransportError:
        return
    raise RuntimeError("unexpected listener")


offline()
for attempt in range(2):
    started = time.perf_counter()
    p = subprocess.Popen(
        [
            sys.executable,
            "-m",
            "uvicorn",
            "service:app",
            "--app-dir",
            "inference",
            "--host",
            "127.0.0.1",
            "--port",
            "18083",
            "--no-access-log",
        ],
        env=dict(os.environ, INFERENCE_MODE="local_model", INFERENCE_KEY=key),
    )
    try:
        for _ in range(200):
            if p.poll() is not None:
                raise RuntimeError("startup")
            try:
                if client.get("/ready").status_code == 200:
                    break
            except httpx.TransportError:
                pass
            time.sleep(0.1)
        else:
            raise RuntimeError("timeout")
        print("ready_s", time.perf_counter() - started, flush=True)
        response = client.post("/v1/infer", json=body).raise_for_status().json()
        assert response["job_id"] == body["job_id"] and response["result"] == "MATCH"
        print(
            "result",
            response["result"],
            "rss_KiB",
            subprocess.check_output(["ps", "-o", "rss=", "-p", str(p.pid)])
            .decode()
            .strip(),
            flush=True,
        )
        if attempt == 0:
            timer = threading.Timer(0.015, p.kill)
            timer.start()
            try:
                print(
                    "inflight_status",
                    client.post(
                        "/v1/infer", json=dict(body, text=body["text"] * 25)
                    ).status_code,
                )
            except httpx.TransportError:
                print("inflight disconnected")
            timer.join()
            p.wait(timeout=8)
            offline()
    finally:
        if p.poll() is None:
            p.terminate()
            p.wait(timeout=10)
