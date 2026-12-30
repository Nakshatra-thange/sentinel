# SENTINEL presentation materials

## One line

A local Go and PostgreSQL prototype that tracks how conversation compliance decisions change when transcripts are corrected.

## Thirty seconds

A speech recognizer can leave out “not” and add it later. SENTINEL lets an operator see the original warning, the revised text and the retraction. It also checks whether a model answer still belongs to the current transcript. I tested this with synthetic calls, recorded multilingual speech recognition and a local CPU model. The engineering tests were stronger than the classification results, and I report them separately.

## Two minutes

My starting point was a question about time. What should happen when an agent appears to guarantee a return, and a correction arrives after a model has started work?

SENTINEL commits the incoming event to PostgreSQL first. A worker processes source order, pins policy versions and updates the evidence and alert history together. If an earlier utterance changes, an inherited assumption in a later judgment can change too. For example, a credential request may depend on what a customer just said.

The model runs separately. The worker claims a job, performs local inference and checks the claim generation and relevant evidence again when the result returns. I can demonstrate this by deliberately holding a real answer across a correction. The attempt remains inspectable and cannot replace the newer decision.

The browser follows committed updates. It shows the actual quotation, original text and current revision. The replay view compares two independently assembled projections of the same snapshot. A restricted alternative can then ask how a shorter disclosure window would change the result.

I measured the limits too. Eighty recorded replay checks matched in one 40-call workload. A 640-job unique burst missed the latency goal, and an internally authored frozen evaluation reached 0.634 F1. The test set is small. The useful outcome is a system where I can distinguish an inference error from an ordering error and reproduce either for investigation.

## Résumé bullet options

- Built Go and PostgreSQL event processing with transactional checkpoints, revision invalidation and generation-fenced inference. Verified zero duplicate confirmations under 101 duplicate completion attempts in a local fault test.
- Implemented recorded projection replay and isolated policy alternatives. Verified 80 canonical matches and 40 counterfactual executions across a 40-call synthetic workload.
- Evaluated six multilingual detection configurations on 48 definitive internal scenarios using paired parent bootstrap intervals. Documented held-out F1 of 0.634 and failure patterns across four language groups.

## Repository description

Revision-aware conversation monitoring in Go, PostgreSQL, Python and React. Includes durable inference, evidence inspection, resumable SSE, replay and reproducible multilingual evaluation.

## LinkedIn

I built SENTINEL to study a small but consequential transcription error, a missing “not”. The demo shows how to retract the warning and reject a late model answer without losing the evidence. I also measured where the prototype falls short. Its frozen internal F1 was 0.634 and burst latency exceeded the target. The project includes local reproduction steps, a dashboard and failure tests.

## Introduction to a Convin recruiter or engineer

Hi, I’ve been working on an independent project called SENTINEL that explores changing speech transcripts and asynchronous inference in conversation intelligence. I built a local demo of evidence invalidation, stale-answer rejection and isolated replay. I’d be happy to walk you through the architecture, multilingual evaluation and limitations if that aligns with your engineering interests.

## Three-minute narration

Use the [timed spoken script](DEMO_SCRIPT.md), from the first provisional warning through the replay comparison and measured limitations.

## Five-minute technical walkthrough

**0–1 minute.** Open E. Read the original and revised text aloud. Explain how one utterance has multiple revisions and a single current head. Point out the distinction between speech timestamps and arrival time.

**1–2 minutes.** Follow DB.Accept and DB.Step. The acceptance transaction durably admits input. A worker later commits outcomes and progress. Explain why a retry should find the same logical input and why a sequence gap can prevent a negative decision.

**2–3 minutes.** Show F and the held answer. Walk through DB.Claim, Job.Call and DB.Complete. Ask what happens if a second worker acquires an expired lease. Show the rejected disposition and explain context invalidation.

**3–4 minutes.** Show H followed by replay A. The delayed notice had a timely speech timestamp. Reconstruct the recorded projection and compare a two-second I2 window. Explain why the alternative can be uncertain and why replay cannot recover missing history.

**4–5 minutes.** Open Research. Contrast .900 development with .634 frozen internal F1. Explain one PIN-warning false positive. Separate the backend event benchmark from CPU model throughput. Close with independent labels, representative speech and longer overload tests as prerequisites for stronger claims.

Only present results you have inspected. Credit AI assistance in implementation, test design, fixture authoring and writing. No employer affiliation, commercial deployment or certification is implied.
