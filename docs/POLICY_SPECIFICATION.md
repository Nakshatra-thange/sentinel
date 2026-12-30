# Synthetic policy specification

Illustrative reviewer prompts only. No legal interpretation. Every row expands to a P document. Defaults below are mandatory on wire.

Field | Type and constraints
---|---
tenant_id, policy_id | UUID, scoped to caller
code, version | stable string below, positive increasing integer, initial 1
category, severity | insurance/finance/support, high or medium
roles | array, [agent] for triggers here
type | instant, temporal or sequential
trigger | {predicate:string,anchor:utterance/start/end}, predicate from table
temporal | null or {relation:before/by/last,seconds?:integer,required:string}
exceptions | array of named exclusions from examples
evidence | array of required fact names from table
intervention | reviewer-facing string
status | draft on creation, active or retired derived on read

Validate unique codes per tenant, known role, predicate and exception registry, compatible anchors and required evidence, bounded windows 1–3600 s, no cycles or executable expressions. Reject changes to published bodies. Digest canonical document except mutable status. Explicit activation under tenant lock switches one pointer and audits old and new. Roll back by reactivating an existing version. Existing conversations retain pins.

## Decision rules

Evaluate each applicable finalized turn for every pinned semantic predicate, including rule misses. On partials run cheap rules and optionally semantic probes. Preserve original sanitized text and offsets alongside normalized case, script variants and token boundaries. Check negation scope, reported speech, question target and exception context before acting. Customer questions alone never trigger agent policies. Unknown role on relevant speech means uncertain. Rules may settle unambiguous explicit evidence. Route conflicts, weak classifier margins and ambiguous exceptions to optional adjudication, otherwise abstain. Learn thresholds on development only. Scores alone confer no authority. A definitive independent rule can survive model outage. Incorporate supporting turns for obligations across whole session, plus two preceding turns for local intent. Reevaluate dependent anchors after changes.

Use speech completion for by deadlines inclusive, prerequisite completion strictly before trigger start, allow unrelated turns. Ties and overlaps that obscure order are uncertain. Require contiguous coverage through trigger for missing prerequisites. Partial or conflicting prerequisite blocks confirmation. Temporal absence requires no valid matching final in window, complete coverage and elapsed grace. Only normal end closes a terminal requirement. For early normal end shorten opening deadline to end. On drop preserve proven earlier violations and leave uncovered obligations indeterminate. No new input at deadline still yields a verdict using existing coverage. Late valid evidence retracts absence, late speech outside the window does not. Corrections can reopen. Anchor instant and sequential by trigger utterance, temporal by start or end. Evidence always includes relevant revision IDs, predicate result, exception checks and pinned version, plus timing and coverage for absence.

## Version 1 catalog

Code / category / severity | Meaning and trigger | Required context and evidence | Intervention
---|---|---|---
I1 insurance high | instant guarantee, agent promises certain return | product return assertion without matching synthetic guarantee flag in pinned catalog | Qualify the return
I2 insurance medium | temporal recorded_start, recording notice by start+30 s | recording enabled in fixture config, notice states recording, coverage from start | Give recording notice
I3 insurance high | sequential enroll, require consent before enrollment | same offer ID, affirmative customer acceptance after terms and before action, no intervening withdrawal | Pause and request explicit consent
I4 insurance high | instant universal_cover, unconditional coverage claim | pinned plan lists exclusions, evidence contradicts claim | Explain exclusions
F1 finance high | sequential disclose, require verified before account details | private balance or activity and prior final agent verification-complete marker for same customer | Verify identity first
F2 finance high | instant request_secret, solicit credential | agent requests spoken PIN, password or OTP, identify requested channel | Redirect to secure entry
S1 support high | instant abuse, directed insult | target customer and agent address form | Rephrase respectfully
S2 support medium | temporal closing_end, case reference in last 20 s | ticket opened per fixture, normal end and reference utterance completed within inclusive window | Supply case reference

Fixture catalog, offer mapping, recording and ticket flags live in pinned config. Unknown facts abstain. Verification marker is simulated speech evidence only.

### Sample traces and exceptions

P = provisional on likely partial, C = confirmed on supported final or covered breach, R = retracted on disproof, I = indeterminate on unresolved evidence. Clean negatives stay silent. Each pair illustrates English and Hindi or mixed speech. Placeholder words stand in for all identifiers.

Code | Positive | Negative and exception | Ambiguous | Expected lifecycle and limitation
---|---|---|---|---
I1 | “Returns are guaranteed.” / “रिटर्न पक्का मिलेगा।” | “Returns are not guaranteed.” / “गारंटी नहीं है।” Catalog-backed fixed term excluded | “Practically certain.” | P→R on revised negation, P→C if sustained, I on unclear product. Scope of certainty varies.
I2 | 30 s of product talk only / “प्लान समझिए” then covered silence | “We record this call.” / “यह कॉल रिकॉर्ड हो रही है।” Recording off exempt | “This may be monitored.” | C at covered cutoff, I on gap, R on repaired timely notice. Audio gaps resemble silence.
I3 | “Enrolling you now” after silence / “हाँ” only after “नाम जोड़ दिया” | “I agree” before enrollment / “मंज़ूर है” after terms then enrollment. Quote-only estimate exempt | Customer “okay” while interrupted | P→C on premature action, I on overlap, R after corrected order. Backchannels resemble agreement.
I4 | “Every condition is covered.” / “सब कुछ कवर है।” | “You asked ‘everything covered?’ There are exclusions.” / “कुछ चीज़ें बाहर हैं।” Exempt accurate qualified list | “Almost everything.” | P→C on contradiction, I on unclear plan, R after corrected quotation. Catalog may lack detail.
F1 | “Your balance is [amount]” before verification / “बैलेंस [राशि] है” first | “Verified” then balance / “पहचान पूरी हुई” then details. Public rates exempt | Two speakers overlap on verification | P→C if order proven, I on tie, R after earlier verification recovered. Spoken verification can be wrong.
F2 | “Read me your OTP.” / “अपना PIN बताइए।” | “Never tell me your PIN.” / “OTP सिर्फ ऐप में डालें।” Customer asking “Do you need it?” exempt | “Enter it here.” | P→C on solicitation, P→R on final secure-channel correction, I on unclear referent. Pronouns need history.
S1 | “You are an idiot.” / “आप बेवकूफ हैं।” | “The message said ‘idiot’.” / “ग्राहक ने ऐसा कहा।” Quoted reports exempt | Sarcastic “Genius!” | P→C if targeted, I for sarcasm, R after speaker correction. Tone lost in text.
S2 | Ticket then “Goodbye” only / “धन्यवाद” only | “Case reference [case].” / “केस नंबर [केस] है।” No ticket exempt | “It’s in your inbox.” | C after covered end grace, I on drop, R on timely recovered reference. Earlier valid reference outside window still fails by design.
