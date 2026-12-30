# Phase 0 review

**Decision requested:** approve or revise the Phase 1 scope. No implementation has begun. Initial directory inspection found no files or Git repository. Deliverables are README, eleven documents here and ten proposed ADRs. [Index](../README.md).

## Recommendation

Start with a single database transaction boundary around conversation effects. Keep a durable input journal and a separate committed feed. Benchmark before adding a broker. Model partial evidence explicitly and retain the decisions made with earlier evidence. Prioritize a synthetic crash-and-retry trace over a live provider integration.

[Research](RESEARCH.md) links inspected abstracts, document sections and public product descriptions. The runtime verification and CEP entries also draw on indexed excerpts. This focused review supports investigating transcript instability, uncertain prefixes, calibration and idempotent processing. It supplies no Sentinel performance estimates and makes no claims about Convin internals. Six hypotheses and the [evaluation plan](EVALUATION_PROTOCOL.md) remain untested.

## Documentation acceptance audit

Area | Review outcome
---|---
Diagrams | Nine architecture blocks plus one storage ER diagram. Reviewed flow against text, including separate SSE viewer and common PostgreSQL boundary. Mermaid CLI unavailable, visual rendering unverified.
Events and storage | Input and feed have independent counters. T1 owns acceptance. T2 advances checkpoint with state, dispositions, jobs and outbox. Buffered and retrying dispositions distinguished. Broker acknowledgment conditional on adoption.
Revision and alert rules | Immutable snapshots, sealed finals, explicit amendments and speaker changes feed stable anchors. Diagram enumerates transitions. Repeated evidence does not generate duplicate state changes.
Asynchronous results | Job identity, dependencies, attempts, generation and expiry checked under lock. Late outcomes archived or diagnosed. Requires concurrency tests.
Deadlines | Database due scan and unique generations survive worker restart by design. Missing coverage yields uncertainty even when no new input arrives.
Replay | Archived reconstruction bounded by retention. Fresh runs isolated and potentially variable. Digests test reconstruction fidelity only.
Failures | Failure matrix includes detection, recovery, consistency and planned injections. Optional component cases conditional.
Metrics | Workload, warm-up, paired comparisons, counts, latency boundaries and proposed targets documented. No benchmark, inference or reliability experiment executed.
Roadmap | Five future gates with tests, commands and stops. Commands describe future interfaces only.
Scope | Markdown only. No staging, commits, pushes, history edits, identity changes or pull requests. Git status unavailable outside a repository.

## Decisions still open

- Validate whether each adapter can provide a trustworthy coverage watermark and stable utterance IDs. Splits and merges need a lineage contract before live use.
- Tune reorder tolerance, grace, session limits, correction horizon and evidence retention with workload and privacy review. Test timer delay during database outages.
- Select a licensed multilingual classifier and bilingual reviewers. Validate sample adequacy by slice. External costs and credentials remain unauthorized.
- Measure hot-row contention, queue fairness and model capacity. Revisit transport only with evidence. Define replication and disaster recovery objectives before production.
- Decide whether an emergency policy override can interrupt pinned sessions. Current proposal preserves pins. Independent audit integrity beyond database trust remains open.

Next authorized work would be [Phase 1](BUILD_PHASES.md) after explicit approval. Stop here.
