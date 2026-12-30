from uuid import UUID
from typing import Literal
from pydantic import BaseModel, ConfigDict, Field


class Request(BaseModel):
    model_config = ConfigDict(extra="forbid")
    schema_version: Literal[1]
    configuration: str
    language: Literal["unknown", "hi", "en", "mixed"]
    job_id: UUID
    tenant_id: UUID
    conversation_id: UUID
    utterance_id: UUID
    revision: int = Field(gt=0)
    policy: Literal["I1", "I4", "F2", "S1"]
    version: int = Field(gt=0)
    role: Literal["agent", "customer", "unknown"]
    text: str = Field(min_length=1, max_length=8192)
    fingerprint: str = Field(pattern="^[a-f0-9]{64}$")
    context: str = Field(default="", max_length=256)
    generation: int = Field(gt=0)
