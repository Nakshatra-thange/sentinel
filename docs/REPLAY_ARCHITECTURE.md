# Replay contract

## Recorded projection

```mermaid
flowchart LR
  Mutation --> Trigger --> Change[Ordered row image]
  Change --> Fold[Apply by relation and primary key]
  Fold --> Hash[Canonical projection digest]
  Tables[Same-snapshot live rows] --> Compare
  Hash --> Compare
  Compare --> Result[Status and field paths]
```

Engine row-fold-4.1 records INSERT, UPDATE and DELETE row images on 17 relations. Ordered ordinals break equal-time ties. The transaction ID groups related changes. Only committed rows are visible. Identity gaps can arise from rollback. Concurrent independent transactions can allocate ordinals before committing in another order. This is a deterministic recording order, not a global commit clock. Per-conversation locks serialize decision writes. Separate job leases retain generations and dispositions. The journal preserves both arrival positions and producer sequence. Updates to processing, coverage, deadlines, jobs, outputs, decisions, transitions and delivery preserve the internal sequence.

The clock advances to each recorded observation. Deadline playback consumes recorded eligibility, firing and decisions. It never tests today's clock. The returned timeline exposes ordered milestones and a separate sequence hash. The SHA-256 projection hashes compare sorted Go JSON maps keyed by relation and full logical primary key within scope. PostgreSQL serializes images in UTC. The comparison retains original identifiers, timestamps, model scores and fingerprints, policy pins, reasons, evidence references, invalidations, retries, obligations and delivery. Replay run IDs and computation duration are outside the projection. Settlement is separately derived and checked against the compliance SQL. The snapshot compares final projections. It does not rerun detectors or independently verify model truth, detect privileged tampering or prove that every intermediate overwritten row was recorded.

## Counterfactual

```mermaid
flowchart LR
  Match[Verified recorded projection] --> Override
  Override -->|policy or deterministic| Detect[Evaluate authoritative heads]
  Override -->|threshold or earlier hybrid| Scores[Compatible accepted local scores]
  Scores --> Fusion
  Detect --> Fusion
  Override -->|temporal version| Window[Recorded evidence horizon]
  Window --> Diff
  Fusion --> Diff
```

Explicit scope is one pinned code. Deterministic and alternative instant versions rerun deterministic detection on current heads. A policy change never borrows predictions from another version. Threshold mode uses only accepted local outputs for the same pinned job configuration and fingerprint, excluding obsolete dependencies, external review and unscored outputs. Missing applicable scores defer. Earlier hybrid requires targeted multiview inputs and removes the scoped exceptions. It does not reconstruct single-view predictions. Missing models require a separate new experiment. No model is run during replay. A temporal override recomputes the window. A later unobserved deadline remains pending absent sufficient evidence. Sequenced-policy overrides and arbitrary alternate model execution are unsupported. The output describes final-state sensitivity, without simulating every hypothetical intervening alert. RETRACTED represents no current violation, including absent prior alerts.

## Isolation

```mermaid
flowchart TD
  Key[Tenant key] --> Slot[One local execution slot]
  Slot --> Parent[Check scoped conversation]
  Parent --> Snapshot[Repeatable read, read only]
  Snapshot --> Memory[Private projection and differences]
  Memory --> Response[Ephemeral result with run UUID]
  Memory -->|failure or cancellation| Discard
```

Authentication occurs before the slot. Parent lookup runs inside the snapshot. One run per process, no waiting queue, five-second context, three-second SQL statement timeout, 32,768 changes, 16 MiB history, 32 MiB combined serialized input, and 1 KiB override body. Object overhead is additional. HTTP request timeout can shorten execution. A missing creation with no recorded rows is blocked. A later suffix without origin is partial. Both prohibit exact claims. Mismatch reports differing field paths. No writes, SSE emissions, replay daemon or durable result lookup occur.

## Test map

[Recorded tests](verification/p4/verify/replay.txt) verify A–C (PRCR and independent S1 confirmation), D (obsolete semantic output), E (synthetic delayed Gemini-shaped reply), F (context replacement), G–H (I2 absence then timely disclosure), I (gap), J (S1 pin), K (changed S1 terms and two-second I2 window), L (fixture score .72 with threshold .80), M (child process), N (other tenant returns 404) and O (invalid override, cancellation, unchanged digest). Additional tests cover earlier hybrid and legacy suffixes. TestReplay4 produced the same digest before and after a fresh executable process. E uses an injected contract response persisted with its obsolete disposition. No live adjudication was performed.
