# Observability and diagnostics

GET /health checks process response. GET /ready checks schema and writable PostgreSQL. Authenticated GET /v1/diagnostics reports database, processing, deadline, inference, model, SSE and replay conditions independently. It probes only the fixed loopback model readiness route with a 300 ms timeout and no redirects. Aged backlog, sequence gaps, terminal failures, expired leases and overdue timers indicate degradation. These are work-based signals. An idle dead worker cannot be detected without a heartbeat. Replay is synchronous and exposes slot occupancy. SSE occupancy is shared by the process.

GET /v1/metrics returns Prometheus text scoped by authenticated tenant plus aggregate process resource counters. No user or utterance labels. Journal, processing, job, alert and timer gauges come from durable rows. Rejection and duplicate counters count calls that reach storage. API authentication errors and malformed HTTP bodies are outside those totals. SSE errors include disconnects as well as slow writes. Replay counters measure HTTP runs. In-memory totals reset on process restart. Queue age covers pending, running and retry. Returned model responses exclude reuse. Failures without responses require the service and request traces for physical attempt counts. Runtime busy seconds are a Go runtime estimate. Benchmark CPU comes from process sampling. Expensive historical scans require low scrape frequency.

```mermaid
flowchart LR
  Ingest[HTTP] --> Receipt[Journal commit]
  Receipt -. trace and position .-> Fold[Worker commit]
  Fold -.-> Schedule
  Schedule -. fingerprint .-> Claim
  Claim --> Request[Go model request]
  Request -. fingerprint .-> Python[Python inference]
  Python -.-> Validate[Accepted or obsolete]
  Validate --> Write[Alert write]
  Fold --> Write
  Write -. delivery cursor .-> Flush[SSE flush]
```

TRACE4=1 enables local JSON spans. Go emits hashed conversation scope, position, stage, start in epoch microseconds, duration and an optional job fingerprint or delivery cursor. Python logs the same fingerprint. These are linked asynchronous operations. Separate spans can overlap or represent aborted attempts. Only committed rows are authoritative. A flush span ends at the server and covers time since subscription or previous flush. The [client timing test](verification/p4/verify/timing.txt) joins individual events directly to client receipt. The Python log reconstructs start time from elapsed monotonic duration. Cross-host clocks were not evaluated.

[Deterministic trace](verification/p4/verify/timing.txt) · [Recorded audio through actual local inference](verification/p4/verify/pipeline.txt) · [Stale, deadline, unavailable and recovery traces](verification/p4/verify/failures.txt). Filter TestContextFence for injected timeouts and TestFault4 for worker loss. The unavailable span does not identify timeout by itself. No OTLP collector, central sampling or automatic retention. Trace mode logs every instrumented call. Keep disabled outside controlled diagnostics. Transcript text appears in synthetic demo evidence, never in span fields. Treat hashes as linkable metadata.
