# Explaining SENTINEL

Start with an example. A fast warning based on “guaranteed” should disappear when “not guaranteed” becomes authoritative. A queued answer must not undo that correction. The most useful distinction is between a physical attempt and a logical decision. Source paths below are relative to backend/internal unless otherwise noted.

1. **Why Go?** HTTP ingestion, background loops and cancellation share typed contracts. DB.Run in store/worker.go starts a configured worker pool. Python remains useful for the model runtime.
2. **Why PostgreSQL first?** DB.Accept in store/store.go and DB.Step in store/worker.go can use one database for identity, ordering and committed effects. A broker would introduce an additional acknowledgment boundary. This choice pays locking and WAL costs.
3. **What does durable acceptance mean?** DB.Accept checks parent and source, then persists the journal entry and processing work in one transaction. HTTP success acknowledges receipt, not a compliance verdict.
4. **What if a worker crashes?** DB.Step groups progress with effects. Before commit PostgreSQL rolls back. After commit the next worker sees the new checkpoint. Model calls outside that transaction may be repeated.
5. **How are duplicates handled?** Compare repeated event identities and payloads at acceptance. The constraints in store/001.sql through 003.sql protect positions, decisions and winning outputs. An alert transition requires a legal state change.
6. **Why avoid claiming exactly once?** A caller can lose a successful response. A worker can lose its lease after the provider runs. Job.Call and DB.Complete separate physical work from a conditional committed effect.
7. **What fences a claim?** DB.Claim in store/jobs.go increments generation and sets an expiry. DB.Complete checks the current job and authority under lock. The older worker cannot win merely because it returned last.
8. **How does correction invalidate inference?** fold.revise links old positions to successors. fold.schedule supersedes obsolete jobs and revisits the F2 successor if prior context changes. See store/compliance.go and store/jobs.go.
9. **Why are partials risky?** An omitted negation reverses meaning. engine.Judge and Legal in engine/engine.go allow warning and retraction with the original identity and evidence retained.
10. **How are deadlines evaluated?** fold.window and engine.Window combine pinned duration, event time, current observations and coverage. A persisted pending timer can be recovered after interruption.
11. **Why separate finalization and coverage?** Final text may cover only part of a call. The compliance projection in store/views.go also checks coverage, conflicts, jobs and uncertain obligations. U demonstrates the missing-frontier case.
12. **Why two detectors?** engine.Detect supplies transparent phrase facts. engine.Local32 in engine/guard32.go combines them with semantic labels and exceptions. Rules missed every positive on the final challenge sample, so deterministic coverage alone would be misleading.
13. **Why did Romanized Hindi struggle?** Spelling variation weakens exact matches and may obscure associations with the hypothesis. Repository inference/views31.py applies lexical variants. The F1 gain bundles spelling, script and hypothesis changes.
14. **What reduced false positives?** Apply32 added context-specific checks after contrast diagnostics. Development FP declined from nine to two. The improvement did not repeat on the new set, where one additional positive was lost.
15. **Why does the held-out score differ?** Development data informed design. The sealed sample used indirect constructions and different class balance. Compare research/stats.py and docs/FINAL_EVALUATION_RESULTS.md. Avoid attributing all of the gap to one cause.
16. **Why asynchronous Gemini?** Review may be slow, unavailable or obsolete. store/jobs.go keeps a separate review job and checks evidence against the input. Only historical results are available here.
17. **Where did queue time come from?** Creation precedes claim and model execution. When arrivals exceed completion, later jobs wait. Compare creation and compute distributions in docs/verification/p4/bench.md without subtracting percentiles.
18. **How does reuse work?** Job.cacheKey and DB.Infer scope reuse to matching inputs and configuration in the supported local mode. Completion still validates the individual job. A repeated 640-job run made 64 physical calls.
19. **Why little benefit on unique text?** No equal cache key means full work. The unique workload made 640 calls. Do not assume reuse for targeted multiview.
20. **How was capacity established?** Compare paced 65-second trials, tails and final outstanding counts. Fifteen passed on one configuration, twenty breached the latency target. Ten is a conservative planning choice, not a service guarantee.
21. **How does backpressure work?** fold.enqueue in store/jobs.go serializes the tenant capacity check. At 4,096 outstanding jobs it records capacity failure. Worker limits and bounded HTTP streams protect separate resources.
22. **What if the model stops?** Job.Call can fail or time out. DB.Complete manages retry and failure. api/diagnostics.go probes readiness. Unresolved work remains visible. The browser test suspends only its own model process.
23. **How does SSE reconnect?** api/stream.go validates Last-Event-ID against tenant and call. frontend/src/live.ts keeps an increasing cursor, ignores duplicates, reconnects with bounded backoff and refreshes authoritative views.
24. **Why SSE?** The browser needs one-way notifications. An authenticated fetch reader supports headers. Ordinary HTTP handles commands. No second bidirectional control protocol is needed.
25. **How does replay work?** DB.Replay in store/replay.go folds ordered committed row images into private relation maps. A canonical comparison uses live rows in the same read snapshot. Matching hashes establish projection agreement only.
26. **What is counterfactual replay?** ReplayResult.simulate and window4 apply a supported alternative to one code. A shorter I2 window can change satisfaction to uncertainty. The alternate decision is ephemeral.
27. **How are tenants separated?** DB.Auth derives the tenant from the key. DB.View, DB.Desk and DB.Replay scope lookups. The browser test switches keys and verifies 404 on another tenant's transcript and replay.
28. **What did profiling show?** Round trips and parent serialization mattered. The historical five-run median reached 2,329 events/s. Dense corrections still rewrite dependent evidence. See docs/PERFORMANCE_PROFILING.md.
29. **Biggest weakness?** Missed positives, synthetic labels, weak multilingual generalization and costly bursts. A correct replay cannot repair a wrong classifier.
30. **What changes before production?** Introduce managed identity, privacy controls, retention and restoration tests, calibrated evaluation on representative consented speech, worker heartbeats and long mixed-tenant trials. None is implied by the demo.

## AI-assisted development

An AI coding assistant helped author implementation, tests, synthetic scenarios, labels and documentation. Describe the collaboration honestly. Before presenting, trace a journal transaction, a dependency correction, generation fencing, a deadline with incomplete coverage and a read-only replay. Recompute F1 from the six confusion counts. Explain why nine scripted schedules and three audio timings cannot support a population claim. Present only decisions and code you can defend.
