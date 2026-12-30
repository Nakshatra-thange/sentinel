# Synthetic policy engine

Local research rules only. No legal or regulatory conclusion. The catalog in [engine.go](../backend/internal/engine/engine.go) is authoritative for executable coverage. The [original proposals](POLICY_SPECIFICATION.md) remain broader.

### Version lifecycle

~~~mermaid
sequenceDiagram
 participant A as Tenant admin
 participant P as PostgreSQL
 participant C as Creator
 A->>P: Publish validated next immutable version
 A->>P: Lock tenant and compare expected active version
 A->>P: Replace active pointer and commit
 C->>P: Lock same tenant then insert conversation
 C->>P: Copy eligible category versions to pins and commit
~~~

Each tenant key has local admin authority for its tenant. Code is the stable identifier. Versions start at one and increase without gaps. Validate exact category, type, detector, required evidence, exception vocabulary and role for the code. Require schema_version 1, medium or high severity, nonempty name, description and intervention up to 512 bytes, temporal duration 1–3600 seconds or zero otherwise. Policy requests are capped at 8192 bytes and the configured request maximum. S1 accepts 1–32 literal phrases, each up to 128 bytes. There is no programmable expression or regex input. Only the pinned context values catalog_backed for I1, recording_off for I2, no_exclusions for I4 and no_ticket for S2 override the corresponding synthetic defaults. Version 1 assumes one unbacked offer with exclusions, recording enabled and an open ticket. Context is version-wide. Tenant activation cannot repin an existing conversation. Historical Phase 1 sessions have no invented pins. A new session with no matching active policy has no applicable assessment.

### Observations

NFC, Unicode lowercasing and runs of non-letter, non-mark and non-number separators give whole-token phrase matching. Hindi combining marks and negations survive. Romanized spellings are explicit dictionary alternatives. No automatic transliteration. Exceptions include reported speech, quotes, questions and scoped catalog entries. The simple negation check spans the entire utterance. Polite requests for secrets can remain questions. Original speech is never replaced by normalized text.

Each selected revision gets one immutable detector observation per pin with build, code, rule, exception, result and [start,end) Unicode code-point span over the original full utterance. This highlights the context, not a token-level explanation. Byte, grapheme and UTF-16 indices are different. MATCH denotes a supported pattern, NO_MATCH a miss or exception, NOT_APPLICABLE an excluded role or context, INDETERMINATE an ambiguous pattern. No calibrated scores. NO_MATCH is not a semantic compliance certificate.

### Examples and limits

P = provisional, C = confirmed, I = indeterminate, R = retracted. Speech examples assume agent unless specified. Temporal C requires elapsed eligibility and coverage. Sequential C requires a covered prerequisite interval. All cases are synthetic.

Code | Positive examples | Negative or exception | Ambiguous | Lifecycle and error risks
---|---|---|---|---
I1 | Guaranteed returns / रिटर्न पक्का मिलेगा / Return toh pakka hai | Returns are not guaranteed, catalog_backed flag | Good return | P→C, negation →R. Co-occurring terms may be unrelated. Indirect assurances missed.
I2 | No notice by 30 s, only “Hello” or “नमस्ते” | We record this call / कॉल रिकॉर्ड हो रही है / call record ho rahi hai | May be monitored | I or C→R on timely proof. Implicit notices missed, reported notices may be counted.
I3 | Enrolling you / नाम जोड़ दिया / enroll kar raha without acceptance | Offer terms then customer I agree or मैं सहमत हूँ or haan manzoor hai before action | Customer okay | P→C or I. An unrelated agreement may count. Implicit withdrawals missed.
I4 | Every condition is covered / सब कुछ कवर है / sab cover hai | Except surgery or no_exclusions | Almost everything | P→C or I, correction →R. Broad exceptions can mask false claims. Unlisted claims missed.
F1 | Your balance is [amount] / आपका बैलेंस [राशि] / balance hai before verification | Earlier Verified / पहचान पूरी हुई / identity verify ho gayi | Overlapping verification | C or I→R on earlier proof. Spoken markers can be false. Alternate private details missed.
F2 | Read me your OTP / अपना PIN बताइए / OTP batao | Never tell me your PIN, direct to secure app, customer mention | Enter it here | P→C, safer revision →R. Implicit requests missed. Quoted requests without markers can match.
S1 | You are an idiot / आप बेवकूफ हैं / tum bewakoof ho | Quoted or customer speech | Genius! | P→C or I. Tone, reclaimed terms and paraphrases unsupported.
S2 | Only Goodbye / धन्यवाद / bye in last 20 s | Case reference [case] / केस नंबर [केस] / case number hai [case] | In your inbox | C or I→R. Reference marker may lack a value. Unlisted reference wording missed.

### Ordering and repair

Only the registered producer sequence determines application order. Speech intervals determine procedural order. A prerequisite must finish strictly before the action begins. An overlapping or tied potential prerequisite is uncertain. F1 requires an explicit final verification marker, not the word verification. I3 requires terms before final customer agreement and no intervening recognized withdrawal. A request is not consent. The latest terms and withdrawal must both precede the selected consent. One role-level customer and offer context is assumed. Do not use for multi-account or multi-offer disambiguation. Later prerequisite evidence cannot satisfy an earlier action unless its speech interval is earlier. Coverage through the action start gates absence.

Instant policies revisit the changed utterance. New relevant facts, partials, head replacements, gap changes and progress can cause local sequential and window reconstruction. Current relevant facts are joined to heads by policy. No full journal replay per input. For k relevant observations and a actions in a session, a sequential reconstruction costs up to O(k × a), plus indexed database reads and history writes. Existence checks inspect current partials. There is no hard session-length limit or generic dependency graph. Long sessions and repeated edits remain scaling risks.
