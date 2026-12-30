# Phase 3.1 repair plan

Preserve the original [gate](PHASE_3_REPORT.md) and [labels and scores](SEMANTIC_EVALUATION.md). Before implementation repeat make phase3-verify, archive the new output under verification/p31 and restore the original service log. Keep native PostgreSQL, local CPU and Docker database tests separate. Use synthetic inputs only. No holdout work.

Measure the 320-job burst before changing scheduling. Compare five runs per condition with creation through application, journal receipt through decision, queue and model timing. Investigate work repetition, one model slot, idle polling and SQL costs. Reuse only identical model inputs under pinned scope. Recheck every generation at commit. Report burst and paced load separately.

Inspect original errors before experiments. Compare normalized Hindi, Devanagari and Hindi hypotheses with fixed thresholds. Reserve existing calibration rows. Compare live structured adjudication with original and improved paths on the same development rows. Keep Go responsible for decisions. Evaluate selective escalation including negatives. Exclude ambiguous gold only from binary metrics.

Bound actual external tests to the approved 125 Flash-Lite calls and USD 0.50, 26 Sarvam streams totaling at most 300 seconds and INR 5. Stop on authorization or budget failure. Generate 24 local synthetic recordings. Keep timing and coverage limitations explicit. Test migration, recovery, stale responses, restart, SSE, timer failure, Docker persistence and previous regressions. No Phase 4 changes.
