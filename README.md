# SENTINEL — Revision-aware conversation compliance infrastructure

A local research prototype for investigating how a warning changes when a transcript changes. Go workers process durable events, a CPU model evaluates multilingual speech transcripts and a React console shows the evidence behind each decision.

An agent appears to say “Your returns are guaranteed.” One revision later the sentence reads “Your returns are **not** guaranteed.” SENTINEL retains both versions, retracts the original warning and checks whether an outstanding classifier answer still applies. A delayed disclosure can also change an obligation after its timer fires.

![Monitor showing the provisional warning, invalidated quotation and retraction](docs/screenshots/monitor.png)

## Design

~~~mermaid
flowchart LR
 Input[Speech or transcript] --> API[Go API]
 API --> DB[(PostgreSQL journal)]
 DB --> Worker[Ordered conversation and deadline processing]
 Worker --> DB
 DB --> Jobs[Leased inference]
 Jobs --> Model[Python CPU model]
 Model --> Fence[Validate authority]
 Fence --> DB
 DB --> Replay[Read only replay]
 Replay --> API
 API --> UI[React console over REST and SSE]
~~~

- **Durability.** Acceptance commits before processing. The worker commits effects with progress. Repeated requests and late model attempts are checked independently.
- **Evidence.** Synthetic rules can warn on partials. The local semantic path evaluates eligible finals. A claim generation, current revision and context checks guard the commit. Incomplete coverage can leave a decision indeterminate.
- **Reconstruction.** Recorded row changes reconstruct a bounded snapshot. A separate comparison supports specific policy, rule or score alternatives without writing live state.
- **Inspection.** The dashboard reads tenant-scoped history, follows authenticated SSE, shows exact Unicode quotations and loads versioned evaluation artifacts.

Go 1.26 · PostgreSQL 17 · Python 3.12 · ONNX Runtime · mDeBERTa · Faster-Whisper · React 19 · TypeScript · Vite · Playwright

## Quickstart

Use the [setup and runbook](docs/FINAL_RUNBOOK.md) for PostgreSQL tools, Python environment, model files, local npm cache and free ports. No provider keys are needed. From the repository root on the tested Mac, with these prerequisites available, run

~~~sh
export GOPROXY=off
(cd frontend && npm install --offline --no-audit --no-fund --ignore-scripts)
make demo5
~~~

After Ready, open http://127.0.0.1:18081 and copy the temporary key in a second terminal.

~~~sh
cut -d, -f1 "$(cat .tmp/console5)/keys" | pbcopy
~~~

Sign in and clear the clipboard. In Live monitor choose C for archived Hinglish recognition, E for a correction, F for a rejected result and H for late evidence. In Replay Lab select A and compare I2 v2. Use **New correction demo** to submit an actual synthetic partial and finalize it interactively. Follow the [three-minute script](docs/DEMO_SCRIPT.md).

![Replay Lab showing an isolated disclosure-window alternative](docs/screenshots/alternative.png)

## Evidence and boundaries

|Experiment|Observed result|
|---|---|
|[Historical backend profile](docs/PERFORMANCE_PROFILING.md)|Five-run median 2,329 events/s. HTTP p95 3.153 ms and worker transaction p95 2.932 ms|
|[Acceptance](docs/verification/p5/closure/acceptance.txt)|40 calls, 1,000 events, 100 retries, 80 recorded matches and 40 counterfactual executions|
|[Fault injection](docs/FAULT_INJECTION.md)|101 duplicate completion attempts, zero extra confirmations|
|[Local inference](docs/verification/p4/bench.md)|15 unique jobs/s passed a 65-second single-view trial. Conservative planning rate 10/s. Unique burst p95 7.72 s missed 500 ms|
|[Scale](docs/SCALABILITY_REPORT.md)|1,000 simulated active conversations over a short schedule. Live audio capacity unknown|
|[Internal holdout](docs/FINAL_EVALUATION_RESULTS.md)|Targeted F1 **0.634** with 95% bootstrap interval 0.438–0.789 and 81.25% coverage. 48 definitive parents and eight ambiguous probes|
|[Earlier comparisons](docs/verification/p32/comparison.md)|Development F1 .900 and prior validation .800. Gemini partial with 49/120 valid responses|

The evaluation is internally authored. There is no independent human validation or regulatory certification. Historical speech streams and replayed recognition outputs are labeled separately. See the [study](docs/RESEARCH_REPORT.md) and [limitations](docs/LIMITATIONS.md).

## Testing

Stop the demo first. The complete local gate requires Docker, native PostgreSQL, cached dependencies, model assets and Chrome. It creates disposable databases and refreshes browser screenshots.

~~~sh
make verify5
~~~

For narrower checks use the following commands individually.

~~~sh
make verify4
sh scripts/reproduce5.sh
(cd frontend && npm test && npm run build)
.audioenv/bin/python scripts/audit5.py
~~~

## Repository guide

|Path|Contents|
|---|---|
|[backend](backend)|Commands, Go HTTP, reducers, transactional storage, migrations and integration tests|
|[inference](inference)|Local models, speech adapters, contracts and service tests|
|[frontend](frontend)|Console, browser tests and public aggregate results|
|[research](research)|Frozen inputs, raw outputs, hashes and statistics|
|[datasets](datasets)|Synthetic text and audio fixtures|
|[scripts](scripts)|Native and Docker checks, offline reproduction and demonstration|
|[docs](docs)|Historical phases, raw logs, diagrams and operating guides|

[Final report](docs/PHASE_5_REPORT.md) · [Architecture](docs/FINAL_ARCHITECTURE.md) · [Dashboard](docs/DASHBOARD_ARCHITECTURE.md) · [Protocol](docs/FINAL_EVALUATION_PROTOCOL.md) · [Interview guide](docs/INTERVIEW_GUIDE.md) · [Portfolio materials](docs/PORTFOLIO_MATERIALS.md)

## Security and attribution

Use synthetic data on a trusted local host. Keep credentials, model caches, temporary databases, build output, virtual environments and logs containing private data out of publication. Never expose this demo on a public interface. See [security notes](docs/SECURITY.md). This independent project has no affiliation with Convin.

No project license file was found. No permission to redistribute third-party weights or recordings is implied. Review [model provenance](docs/MODEL_SELECTION.md), [speech provenance](docs/ACTUAL_AUDIO_EVALUATION.md), [Go modules](backend/go.mod), [Python packages](inference/requirements.txt) and [frontend dependencies](frontend/package.json) before redistribution. AI assistance supported implementation, tests, synthetic authoring and documentation.
