# Logical alerts and evidence

The unique database key is tenant, conversation, code and anchor. A pin fixes exactly one immutable version per code. For spoken actions the anchor is the utterance UUID. For either temporal policy it is the constant window, with one obligation per code per conversation. The first actionable decision allocates an independent UUID. One utterance can trigger different policies. Repeated violations of one rule inside the same utterance coalesce.

~~~mermaid
stateDiagram-v2
 [*] --> PROVISIONAL
 [*] --> CONFIRMED
 [*] --> INDETERMINATE
 PROVISIONAL --> CONFIRMED
 PROVISIONAL --> RETRACTED
 PROVISIONAL --> INDETERMINATE
 CONFIRMED --> RETRACTED
 CONFIRMED --> INDETERMINATE
 RETRACTED --> PROVISIONAL
 RETRACTED --> CONFIRMED
 RETRACTED --> INDETERMINATE
 INDETERMINATE --> PROVISIONAL
 INDETERMINATE --> CONFIRMED
 INDETERMINATE --> RETRACTED
~~~

A partial trigger opens provisional. A final trigger with required support or a covered missing obligation can confirm directly. Uncertain attribution, ambiguous dictionary patterns, missing coverage or ambiguous prerequisite evidence can produce indeterminate. A disproof, speaker change or satisfaction retracts. A corrected positive can reconfirm the same ID with a new ordinal. Confirmed cannot go directly to provisional. No initial retracted alert and no repeated same-state transition.

Each transition points to one append-only decision. Read ordinal, prior and next state, cause journal position and event ID, timer marker, evaluation timestamp, engine build, reason, window, coverage and referenced evidence positions together. For timer decisions the journal pointer is the last applied input at evaluation, not a fabricated speech event. The decision number identifies the internal evaluation. For observed matches join position and code to evidence. For missing evidence an empty observation list is valid. Coverage position, deadline and completeness explain the inference. Detector outcomes also survive when there is no alert.

The complete flag is the relevant decision's coverage gate. Instantaneous matches do not require window coverage, so their flag can be true during an incomplete session. Use the conversation summary for overall evidence status. Read-only HTTP views expose local audit data. There are no delivery or acknowledgment records in this phase.
