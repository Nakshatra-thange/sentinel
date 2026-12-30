# SENTINEL • Phase 5 closure

**Complete as a tested local research and engineering prototype.** The [combined make verify5 run](verification/p5/combined.log) [exited 0](verification/p5/combined.exit). The [private demo](verification/p5/aggregate-demo.log) shut down cleanly. Research targets remain unmet.

## 1–3. Executive summary, prerequisites and system

SENTINEL combines durable event acceptance, stateful policy evaluation, multilingual inference and bounded replay in a local inspection console. The strongest result is reproducible state and correction behavior. The classifier missed its research targets. There is no production or regulatory claim.

[Preflight](verification/p5/preflight.txt) verified the existing Go, Python, database and Docker environment. No new provider account or user action is required on the tested host. A fresh host needs the [prerequisites and commands](FINAL_RUNBOOK.md). [Fifteen architecture diagrams](FINAL_ARCHITECTURE.md) trace the Go API, PostgreSQL transaction boundaries, CPU model, alert lifecycle, deadlines, replay, observability and browser.

## 4–6. Freeze, provenance and isolation

[Protocol](FINAL_EVALUATION_PROTOCOL.md) • [manifest](../research/v1/manifest.json) • [sealed data](../research/v1/cases.sha256) • [inventory](../research/v1/provenance.json)

The configuration digest is af25e1a60412425d1aa9b26ae8a979c35191cf62b2730baba7e0ff9161fedfbc. It pins mDeBERTa, local artifacts and source hashes for rules, multilingual views, fusion, thresholds .20/.65, four version-one policies and backend behavior. The new read-only desk projection and test harness are outside classifier code. No previously sealed 360-parent corpus existed. A separate synthetic set of 56 assigned parents was sealed before inference. No detected normalized duplicates or above-threshold neighbors. The same assistant authored and scored the set. Semantic independence cannot be certified. See [study sections 9–11](RESEARCH_REPORT.md).

## 7–12. Results, uncertainty, slices, failures and revisions

[Raw scores](../research/v1/raw.jsonl) • [Go predictions](../research/v1/predictions.jsonl) • [all slice tables and failures](FINAL_EVALUATION_RESULTS.md) • [statistical output](../research/v1/results.json)

Of 48 definitive parents the targeted system had 13 TP, 4 FP, 16 TN, 6 explicit FN, 5 positive and 4 negative abstentions. Precision .765, recall .542, F1 .634, macro F1 .625 and coverage .8125. The 2,000 paired parent draws gave F1 interval .438–.789 and a targeted-minus-prior effect −.033 (−.110 to 0). No significance claim. Eight ambiguous probes were excluded from correctness, with three matches and five negatives.

Each language and each policy contributed 12 definitive cases. F1 was .727 English, .727 Hindi, .600 Romanized Hindi and .444 Hinglish. I1, I4, F2 and S1 scored .667, .500, .667 and .667. All four false alarms involved credential solicitation, including a warning about PIN disclosure. Indirect commitments, negated exceptions, phonetic spelling and mixed-language abuse caused misses. The prior hybrid reached .667. Development .900 and validation .800 are separate historical measures.

[Programmed schedules](../research/v1/schedules.json) produced five, two and zero incorrect final confirmations for sticky, first-final and current respectively. Current retracted five times. These observations assume correct authoritative inputs. They are neither provider-native revision traces nor an independent quality test.

## 13–19. Audio, performance, scale, replay, alternatives and faults

- [Historical audio](ACTUAL_AUDIO_EVALUATION.md) used 24 synthetic clips with Sarvam and Whisper. [First-frame to confirmed SSE](CONTINUOUS_AUDIO_LATENCY.md) took 2.939, 4.113 and 7.092 seconds in three English, Hindi and Hinglish demonstrations. No percentile or spoken-phrase alignment. [Gemini](GEMINI_COMPLETE_EVALUATION.md) remains at 49/120.
- [Profiling](PERFORMANCE_PROFILING.md) recorded 2,329 backend events/s, acceptance p95 3.153 ms, worker p95 2.932 ms and receipt-to-processing p95 276.207 ms in the historical matched profile. Dense correction of 128 dependents reached median 67.546 ms.
- [Capacity](verification/p4/bench.md) reached 15 single-view jobs/s over 65 seconds. Retain 10/s for conservative planning. The 640-job unique burst missed the 500 ms objective at 7,719.68 ms p95. [Scale](SCALABILITY_REPORT.md) reached 1,000 simulated conversations, with 189 outstanding jobs in the last local sample.
- [Acceptance](verification/p5/closure/acceptance.txt) reproduced 40 calls on two tenants, 1,000 events, 100 retries, 40 stale results, 120 transitions, 80 matched recorded replays and 40 alternatives. Historical replay p95 of 46.59 ms was under race detection. [Counterfactual](verification/p5/demo.log) changed I2 from SATISFIED to INDETERMINATE with an identical live digest before and after.
- [Fault injection](FAULT_INJECTION.md) observed no extra confirmations under 101 duplicate completions. [Regression](verification/p5/closure/failures.txt) covers fencing, interruptions, expiry and recovery. Tested local resilience is bounded by workload and failure type.

## 20–23. Dashboard, screenshots, Chrome and demo

[Dashboard architecture](DASHBOARD_ARCHITECTURE.md) • [three-minute script](DEMO_SCRIPT.md) • [browser transcript](verification/p5/browser.log)

Real API access and authenticated SSE drive the [overview](screenshots/overview.png), [monitor](screenshots/monitor.png), [history](screenshots/history.png), [policies](screenshots/policies.png), [replay](screenshots/replay.png), [alternative](screenshots/alternative.png), [infrastructure](screenshots/infrastructure.png) and [research](screenshots/research.png) pages. Additional captures show [obsolete work](screenshots/stale.png), [deadlines](screenshots/deadline.png), [service degradation](screenshots/degraded.png) and [phone width](screenshots/mobile.png).

A–D replay historical transcripts with fresh inference. E retracts a warning, F rejects real held inference, G demonstrates absence, H recovers delayed evidence and U shows missing coverage. I and J verify replay and a shorter policy window. K and L use actual service suspension and stream disconnect. The browser sent a new correction while disconnected and recovered the new authority. Another tenant's transcript and replay both returned 404.

## 24–25. Engineering audit and verification

The audit reviewed admission and atomic progress, claim generation, context replacement, pinning, deadlines, replay isolation, job limits, retry handling, stream lifecycle, evidence spans and credentials. The console binds loopback, scopes the extra projection to the authenticated tenant, uses a memory-only key and adds no admin reset route. Job capacity is 4,096 outstanding per tenant. Browser details are bounded and aborted on navigation. Metrics mix explicitly labeled process totals and tenant counts. Some views can briefly disagree during concurrent commits. No critical defect is known in the tested local path. A local scan does not constitute a security certification.

[Commands and exits](verification/p5/commands.md) • [baseline](verification/p5/baseline.log) • [backend closure](verification/p5/closure.log) • [nested regression](verification/p5/closure/regression.txt) • [fresh score comparison](verification/p5/reproduce.log) • [frontend tests](verification/p5/unit.log) • [build](verification/p5/build.log)

Failures retained. Offline npm ci [failed](verification/p5/npm.log) on optional foreign binaries. Cached npm install worked. An [expanded browser trial](verification/p5/browser-race.log) clicked before the selected call changed. Waiting for the new call fixed the test. The [first aggregate attempt](verification/p5/combined-first.log) failed the dense oracle after [a wall-clock gap](verification/p5/dense-clock.log). The original test assumed a worker step always selected its target. A test-only frontier check now allows intervening idle wakeups while retaining every count assertion. The [forced wakeup run](verification/p5/idle.log) passed with 18 intervening steps. These samples are excluded from profiling. The exact original interleaving could not be recovered after schema cleanup.

## 26–27. Limitations and acceptance

[Full limitations](LIMITATIONS.md) cover annotation, latency, security, retention, platform and replay constraints.

|Requirement|Assessment|
|---|---|
|Prior regression suites|Pass on local native and Docker paths|
|Classifier freeze|Verified by hashes and reproduction|
|Provenance|Documented with missing legacy lineage|
|Holdout isolation|Separate sealed internal split verified. Independent authorship and semantic disjointness unproven|
|Final evaluation|Complete. F1 and coverage targets missed|
|Statistical analysis|Paired descriptive parent bootstrap with small-slice caveats|
|Dashboard|Pass, seven backend-connected views including static research snapshot|
|Live monitor|Pass, authenticated SSE and correction during disconnect|
|Revision inspector|Pass, original and invalidated text visible|
|Evidence inspector|Pass, backend rune spans and source revision links|
|Replay Lab|Pass for supported recorded histories|
|Counterfactual comparison|Pass for supported alternatives and live digest check|
|Infrastructure|Pass for available readings and real degradation|
|Research dashboard|Pass, versioned analysis matches public copy|
|Demo runner|Pass on private native cluster|
|Frontend tests|Unit and Chrome runs passed|
|Backend tests|Go race, PostgreSQL, local inference and Python gates passed|
|Security|Local scope only. No known critical defect|
|Documentation|Runbook, study, source references, screenshots and interview materials delivered|
|Additional external expenditure|Zero|
|Git operations|None|

## 28–30. Changes, execution and readiness

New work includes frontend source and tests, research scripts and v1 artifacts, backend/cmd/console, evaluate and hold5, store/dashboard5.go, demo and verification scripts, documentation, screenshots and verification logs. Updated README, Makefile, ignore rules and the dense integration test. No frozen classifier or earlier report was changed. Use [the exact commands](FINAL_RUNBOOK.md) and [verification ledger](verification/p5/commands.md). See also [interview preparation](INTERVIEW_GUIDE.md) and [portfolio copy](PORTFOLIO_MATERIALS.md).

The supported scope is a tested local research and engineering prototype. It is unsuitable for unattended real compliance judgments. No additional external API requests or expenditure, no ground-truth manipulation, no post-holdout classifier tuning, no Git initialization, staging, commits, pushes, pull requests, history or author changes. No public deployment or Phase 6.
