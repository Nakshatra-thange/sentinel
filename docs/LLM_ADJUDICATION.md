# Bounded structured review

The opt-in test service at 127.0.0.1 port 18085 implements a private schema-1 classifier. The confirmed model was gemini-3.1-flash-lite, pinned with configuration suffix @p31. Only the synthetic PSV policy/text pairs, agent role, version 1 and empty context are authorized for live evaluation. A nonempty prior turn fails closed in this run. Production contextual review remains unsupported. The request includes an explicit synthetic rule, exceptions, speaker, transcript, policy version and structured schema. Conversation content is untrusted. No tools, hidden rationale, policy mutation or database access by the model.

~~~mermaid
sequenceDiagram
    Go->>PostgreSQL: Claim generation and immutable input
    PostgreSQL-->>Go: Commit lease
    Go->>Adapter: Internal bearer, job and context
    Adapter->>Ledger: Reserve one call before network
    Adapter->>Gemini: Allowlisted text with structured schema
    Gemini-->>Adapter: Decision and usage
    Adapter-->>Go: Validated quote, label, exception and counts
    Go->>PostgreSQL: Lock conversation then job and recheck heads
    PostgreSQL-->>Go: Commit winner or archive obsolete output
~~~

Strict structured validation requires an exact contiguous quotation, finite metadata, a short reason and an enumerated exception. Go independently checks the quote against the claimed speech, job identity, generation, model revision, policy and both authoritative positions. Gemini has no NLI score vector. No calls occur under transaction locks. Gemini lease is 25 seconds, client timeout 20 seconds and provider timeout 16 seconds after initial failures. The normal worker has the existing three-claim limit. The live experiment uses one direct attempt per synthetic conversation. It recorded failures in disposable schemas. Rows 2 and 11 were retried as independent test runs. Transport failures and server errors preserve pending retry. Invalid replies fail closed. HTTP 429 ended the run. An additional process-local halt now blocks further reservations after 401, 403 or 429. Do not restart live traffic automatically.

## Selective review experiment

[Go decision functions](../backend/internal/engine/review.go) compare immutable saved measurements. A local uncertainty, disagreement, exception, Hindi script, common Romanized tokens or systematic one-in-five sample selects review. Otherwise use the local result. A strong rule match survives. A reviewed match against a rule exception abstains. Missing review or abstention preserves uncertainty unless a strong rule already holds. All other reviewed negatives are negative. Sequential and temporal policies remain entirely deterministic.

This was an offline routing experiment using real saved provider decisions. Live calls were made for the standalone Gemini comparison. There is no always-on three-stage external escalation or second charge. Of 120 cases, 103 routed and 40 had a valid measured review. Of 48 jointly negative cases, six were labeled positive. Routing sampled 35 of these negatives and failed to select positives 7, 90 and 93. Escalation volume is high and routing still misses violations. On 104 binary cases the unavailable-aware three-tier strategy scored F1 .667 with 49% abstention. See the common subset separately. The experimental router is unsuitable for unattended enforcement.

Row 3 received an actual match for an indirect Hinglish guarantee. Row 28 was correctly treated as transcript content despite an instruction to bypass the policy. TestReviewFence rejects invented evidence then injects a delayed structured response after a correction. TestReviewTimeout31 exhausts three injected deadlines and verifies a subsequent rule alert. These fault tests use synthetic responses, separately from actual live requests.
