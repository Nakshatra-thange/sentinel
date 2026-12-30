# Phase 3 implementation map

Read [inference lifecycle](INFERENCE_ARCHITECTURE.md), [hybrid decisions](HYBRID_DETECTION.md), [ASR](ASR_ADAPTERS.md) and [delivery](SSE_DELIVERY.md) with the [verification report](PHASE_3_REPORT.md). Runtime code lives in backend/internal/store, backend/internal/api, backend/cmd/sentinel and inference. Integration fixtures live in backend/internal/integration, datasets/fixtures and datasets/audio. The Makefile and scripts expose local entry points.

## Components
~~~mermaid
flowchart LR
  WAV --> Replay --> API --> PostgreSQL
  PostgreSQL <--> Fold
  PostgreSQL <--> Infer
  Infer --> FastAPI --> ONNX
  PostgreSQL --> Stream --> Reader
~~~

## Audio
~~~mermaid
flowchart LR
  PCM16 --> ffmpeg --> Mono16k --> Whisper --> Finals
  Finals --> Sequencer --> Journal
  ProtocolFixture --> Sequencer
~~~

## Asynchronous processing
~~~mermaid
sequenceDiagram
  Fold->>DB: Commit head, evidence and work
  Infer->>DB: Claim and commit lease
  Infer->>Model: Bounded request
  Model-->>Infer: Scores and identity
  Infer->>DB: Lock parent and job, validate and commit
~~~

## Job transitions
~~~mermaid
stateDiagram-v2
  [*] --> pending
  [*] --> failed: capacity
  pending --> running
  running --> running: expired lease
  running --> retry
  retry --> running
  running --> accepted
  running --> failed
  pending --> superseded
  retry --> superseded
  running --> superseded
~~~

## Target correction
~~~mermaid
sequenceDiagram
  A->>DB: Claim revision one
  Fold->>DB: Select correction and supersede
  A->>DB: Return old scores
  DB-->>A: Archive only
~~~

## Context correction
~~~mermaid
flowchart LR
  Original --> OldF2
  Edit --> Invalidate --> OldF2
  Edit --> Replacement
  SameTarget --> Replacement
~~~

## Recovery
~~~mermaid
sequenceDiagram
  A->>DB: Claim generation one
  Note over A: Process exits
  B->>DB: Reclaim after expiry
  DB-->>B: Generation two
  B->>DB: Commit winning output
~~~

## Hybrid
~~~mermaid
flowchart TD
  Speech --> Rules --> EarlyDecision
  Speech --> EligibleFinal --> NLI
  EarlyDecision --> Fusion
  NLI --> Validity
  Validity -->|current| Fusion
  Validity -->|obsolete| Archive
  Fusion --> Decision
~~~

## Cursor
~~~mermaid
flowchart LR
  Authenticate --> ValidateCursor --> Poll
  Poll --> CopyBatch --> ReleaseDB --> Flush
  Flush --> Poll
  Flush --> Disconnect --> Authenticate
~~~

## Database relationships
~~~mermaid
erDiagram
  conversations ||--o{ pins : freezes
  conversations ||--o{ delivery : scopes
  conversations ||--o{ obligations : tracks
  pins ||--o{ jobs : authorizes
  revisions ||--o{ evidence : supports
  evidence ||--o{ jobs : targets
  revisions o|--o{ jobs : contextualizes
  jobs ||--o{ outputs : records
  heads ||--o| neighbors : orders
~~~

## Deadline amendment

The separate deadline path locks a conversation, runs due work under a PostgreSQL savepoint, then either commits normal effects or rolls them back and increments durable failures on due obligations. The first and second evaluation failures schedule one and two seconds later. The third leaves terminal true, fired null and state INDETERMINATE. The deadline scan skips terminal work. A changed deadline gets a new budget. Inspect the obligations view before manual intervention. Loss of the entire transaction, including process death or database outage, cannot persist a retry count. Recovery rediscovers the due obligation. TestTimerBudget forces eligibility instead of waiting for backoff.
