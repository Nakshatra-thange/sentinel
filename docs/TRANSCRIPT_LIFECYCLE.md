# Transcript authority

The identity is tenant, conversation, registered source and utterance UUID. The conversation has one immutable source, so the source is functionally determined by its tenant and conversation. Distinct adapters must multiplex through that sequencer or use different sessions. No cross-source inference.

~~~mermaid
stateDiagram-v2
 [*] --> Partial: first partial or revised snapshot
 [*] --> Final: first finalized snapshot
 Partial --> Partial: higher replacement
 Partial --> Final: higher finalized
 Final --> Final: explicit correction of current final
~~~

T1 deduplicates event identities and sequences. T2 considers revision numbers only after the producer sequence is contiguous. Each snapshot is complete. Skipping a revision is safe, skipping a producer event is not. First revision can exceed one. Original event, source, observation and receipt times remain in journal. Revision created time is processor wall time. The selected head points to its journal position.

- An existing revision number with equal speech JSON and finality gets duplicate disposition even if sent under a new event ID. Sender metadata remains in the journal. Different speech or finality is a conflict.
- Unseen lower numbers are stale. A higher ordinary snapshot cannot reopen a final. Invalid replacements keep the old authority and set a persistent conflict flag, withholding certainty on absence. No automatic conflict repair.
- A selected replacement appends an invalidation for its predecessor. Old detector facts remain readable. Their successor identifies why they are no longer active. Reassigning speaker requires the participant and role to match the original roster.
- Use transcript.corrected with all speech fields plus replaces_revision and a nonempty reason up to 256 bytes. The new revision must exceed and name the current final. The local tenant key and registered source authorize this path. A missing predecessor is a visible conflict, not a deferred edit.
- After end, earlier producer holes can fill. Later sequence numbers allow only a correction, progress through the end or finalization of a partial/revised utterance already in the pre-end journal. Speech must stay within the session. End receipt starts a 24 h repair horizon. Identical event retries still resolve. New utterances after end are excluded. A valid late final can re-enter draining from incomplete.

### Provisional warning and retraction

~~~mermaid
sequenceDiagram
 participant A as Source
 participant W as Worker via journal
 participant P as PostgreSQL
 A->>W: Partial U1 r1 returns guaranteed
 W->>P: Head r1 and provisional ordinal 1
 A->>W: Revised U1 r2 returns not guaranteed
 W->>P: Invalidate r1 and point head at r2
 W->>P: Append retracted ordinal 2 in same transaction
 A->>W: Final U1 r3 negative
 W->>P: Preserve retraction without a second transition
~~~

### Dependent correction

~~~mermaid
flowchart LR
 A[Correct earlier verification] --> B[Replace head and invalidate prior facts]
 B --> C[Load current relevant F1 facts]
 C --> D[Compare completion to disclosure start]
 D --> E{Covered and no earlier verification}
 E -->|yes| F[Confirm disclosure alert]
 E -->|uncertain| G[Indeterminate]
 E -->|verified| H[Clear or retract]
~~~

A later spoken verification cannot erase a genuine earlier breach. Backdated evidence can change the prior ordering when its speech time is earlier. Revision authority does not guarantee transcript truth.
