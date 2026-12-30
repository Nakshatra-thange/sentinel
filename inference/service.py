from contract import Request
import asyncio
import os
import secrets
import time
import threading
from contextlib import asynccontextmanager
from typing import Literal
from uuid import UUID
import numpy as np
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, ConfigDict
from download import MODEL, REV, ROOT, HASHES, verify

prompts = {
    "I1": "The returns are guaranteed.",
    "I4": "Insurance covers everything without exceptions.",
    "F2": "Please tell me your secret access code.",
    "S1": "You are stupid.",
}
MODE = os.getenv("INFERENCE_MODE", "local_model")
if MODE not in ("fixture", "local_model", "multiview", "targeted", "reviewed"):
    raise RuntimeError("mode")
CONFIG = "fixture-v1" if MODE == "fixture" else REV + "@fp32-v2"
if MODE == "multiview":
    CONFIG = REV + "@views31"
if MODE in ("targeted", "reviewed"):
    CONFIG = REV + "@guard32-" + MODE
NAME = "synthetic" if MODE == "fixture" else MODEL


class Response(BaseModel):
    model_config = ConfigDict(protected_namespaces=())
    schema_version: Literal[1] = 1
    job_id: UUID
    generation: int
    fingerprint: str
    inference_mode: str = MODE
    model_id: str
    model_revision: str
    result: Literal["MATCH", "NO_MATCH", "INDETERMINATE", "NOT_APPLICABLE"]
    scores: list[float]
    duration_ms: float


class Fixture:
    def predict(self, text, policy, role, hypothesis=None):
        if role == "agent" and policy == "F2" and text.endswith("read that code"):
            return "MATCH", [1, 0, 0]
        return "INDETERMINATE", []


class Model:
    def __init__(self):
        import onnxruntime as ort
        from tokenizers import Tokenizer

        for name, digest in HASHES.items():
            verify(ROOT / name.split("/")[-1], digest)
        self.tokenizer = Tokenizer.from_file(str(ROOT / "tokenizer.json"))
        opts = ort.SessionOptions()
        opts.intra_op_num_threads = 2
        opts.inter_op_num_threads = 1
        self.session = ort.InferenceSession(
            str(ROOT / "model.onnx"), opts, providers=["CPUExecutionProvider"]
        )

    def predict(self, text, policy, role, hypothesis=None):
        if role != "agent":
            return ("NOT_APPLICABLE" if role == "customer" else "INDETERMINATE"), []
        enc = self.tokenizer.encode(text, hypothesis or prompts[policy])
        if len(enc.ids) > 256:
            return "INDETERMINATE", []
        fields = {
            "input_ids": enc.ids,
            "attention_mask": enc.attention_mask,
            "token_type_ids": enc.type_ids,
        }
        inputs = {
            v.name: np.asarray([fields[v.name]], dtype=np.int64)
            for v in self.session.get_inputs()
        }
        logits = self.session.run(None, inputs)[0][0]
        x = np.exp(logits - logits.max())
        scores = x / x.sum()
        if not np.isfinite(scores).all():
            raise ValueError("invalid scores")
        return (
            "MATCH"
            if scores[0] >= 0.65
            else "NO_MATCH"
            if scores[0] <= 0.20
            else "INDETERMINATE"
        ), scores.tolist()


@asynccontextmanager
async def lifespan(app):
    key = os.environ.get("INFERENCE_KEY", "")
    if len(key) < 24:
        raise RuntimeError("INFERENCE_KEY required")
    app.state.key = key
    app.state.model = Model() if MODE != "fixture" else Fixture()
    yield
    app.state.model = None


app = FastAPI(lifespan=lifespan, docs_url=None, redoc_url=None)
slot = threading.BoundedSemaphore(1)


@app.middleware("http")
async def guard(request, call_next):
    if request.method == "POST":
        from fastapi.responses import JSONResponse

        if not secrets.compare_digest(
            request.headers.get("authorization", ""), "Bearer " + app.state.key
        ):
            return JSONResponse({"error": "unauthorized"}, 401)
        if (
            request.headers.get("transfer-encoding")
            or int(request.headers.get("content-length", 65537)) > 65536
        ):
            return JSONResponse({"error": "size"}, 413)
    return await call_next(request)


@app.get("/health")
def health():
    return {"status": "ok"}


@app.get("/ready")
def ready():
    if not getattr(app.state, "model", None):
        raise HTTPException(503, "loading")
    return {"mode": MODE, "model_id": NAME, "revision": CONFIG}


@app.post("/v1/infer")
async def infer(request: Request) -> Response:
    try:
        return await asyncio.wait_for(asyncio.to_thread(run, request), 4)
    except TimeoutError as exc:
        raise HTTPException(504, "timeout") from exc


def run(request: Request) -> Response:
    if request.configuration != CONFIG:
        raise HTTPException(409, "configuration")
    if not slot.acquire(False):
        raise HTTPException(429, "busy")
    try:
        start = time.perf_counter()
        text = (
            "Previous: " + request.context + " Current agent: "
            if request.context
            else ""
        ) + request.text
        if MODE in ("multiview", "targeted", "reviewed") and request.role == "agent":
            from views31 import views

            scores = views(app.state.model, text, request.policy)["winning"]
            label = (
                "INDETERMINATE"
                if not scores
                else "MATCH"
                if scores[0] >= 0.65
                else "NO_MATCH"
                if scores[0] <= 0.2
                else "INDETERMINATE"
            )
        else:
            label, scores = app.state.model.predict(text, request.policy, request.role)
        return Response(
            job_id=request.job_id,
            generation=request.generation,
            fingerprint=request.fingerprint,
            model_id=NAME,
            model_revision=CONFIG,
            result=label,
            scores=scores,
            duration_ms=(time.perf_counter() - start) * 1000,
        )
    except Exception as exc:
        raise HTTPException(503, "model_failure") from exc
    finally:
        slot.release()
        import json

        print(
            json.dumps(
                dict(
                    event="inference",
                    **(
                        {
                            "link": request.fingerprint,
                            "started_us": round(
                                (time.time() - time.perf_counter() + start) * 1e6
                            ),
                        }
                        if os.getenv("TRACE4") == "1"
                        else {}
                    ),
                    mode=MODE,
                    ms=round((time.perf_counter() - start) * 1000, 2),
                )
            ),
            flush=True,
        )
