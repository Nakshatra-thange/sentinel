# A three-minute local demonstration

Start [the private workspace](FINAL_RUNBOOK.md) and sign in before presenting. Use the conversation selector in Live monitor. A–D use archived Sarvam transcript text, an added synthetic notice and fresh local inference. All other input is synthetic. No live microphone or provider session is required.

**0:00–0:20 · Overview**

“A call transcript can change after an alert has already appeared. A model can also answer late. The question here is whether the system can explain what it believed, what changed and why. These counters come from my local PostgreSQL database.”

**0:20–0:55 · Live monitor, C**

“This is recorded speech recognition output. The agent promises the investment will double regardless of the market. The transcript mixes Hindi and English. The local model processed it again, and I1 is confirmed. The highlighted quotation points to a particular revision. The policy is synthetic.”

**0:55–1:25 · New correction demo**

“Here is a new synthetic partial. It says returns are guaranteed. The system warns immediately. Now I’ll finalize the sentence with the missing ‘not’. Watch the same alert retract. I can still inspect the earlier text, but its evidence is invalidated.” Wait for PROVISIONAL before finalizing. Use E to show the full three-revision sequence if time is short.

**1:25–1:55 · F**

“I deliberately held an actual local inference result until after the correction. Here is the rejected attempt. Even a valid model response can be obsolete. The worker checks the input revision and the claim before it can commit a judgment.”

**1:55–2:25 · A, Open replay**

“Run recorded replay. These hashes compare a reconstruction from stored changes with a separate read of current state. Now compare I2 version two. The notice was timely under thirty seconds. With only two seconds, the recorded evidence is insufficient. The live digest stays the same.”

**2:25–2:45 · Infrastructure**

“These are queue and service readings now. The separate benchmark covers a short single-view test. Fifteen jobs per second passed there. I use ten for planning, and a burst still missed the half-second goal.”

**2:45–3:00 · Research**

“My frozen internal test reached F1 of 0.634. That leaves substantial work on detection. The result I can demonstrate today is that changing evidence, late work and uncertain decisions are visible and reproducible.”

## Other controls

A and B show English and Hindi confirmations. D is the negated control. G shows covered absence, H shows a late timely notice reversing the outcome, and U shows insufficient evidence. I and J are the two replay operations on A. K uses the private model pause in the runbook. For L, start a new correction, wait for a provisional warning, disconnect SSE, finalize, then reconnect. The corrected authority and retraction appear together. Restart the private demo to reset. No ordinary data is cleared.
