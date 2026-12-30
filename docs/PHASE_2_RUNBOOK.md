# Phase 2 local operations

Use Go 1.26.1, PostgreSQL 17.5 binaries, Make, curl and Python 3. Work from the repository root. Only synthetic text. See [Phase 1 setup](PHASE_1_RUNBOOK.md) for native script isolation, local credentials, service startup, retention of temporary clusters and shutdown. Do not point outage tests at a shared instance.

## Verified commands

~~~sh
sh scripts/native.sh make phase2-verify process-smoke phase2-demo
sh scripts/native.sh make migrate seed policies phase2-integration phase2-recovery
~~~

The first command runs formatting, vet, unit and integration suites, build, race detector, old acceptance, evaluation and both process demonstrations. The second uses a different empty private cluster. Each native invocation stops its own server. Local loopback port 18081 must be free for demos. The tests create and drop UUID-named schemas, separate from the public demonstration tables. The Phase 2 demo publishes I1 v2, activates it, creates an insurance conversation, posts two revisions and fetches summary, alerts, transitions and obligations. Run it once per fresh database.

Individual targets used by these commands:

| Target | Scope |
|---|---|
| make migrate | original 001 then additive 002 |
| make seed | two local tenants |
| make policies | publish catalog and activate missing pointers, never reset an active version |
| make phase2-unit | policy validation, spans, sequential intervals and streaming comparison |
| make phase2-traces | all 80 deterministic cases, including temporal and sequential |
| make phase2-integration | legacy migration, API, concurrency, revision and deadline repair |
| make phase2-recovery | crash points, original recovery, private outage and blocked deadline |
| make phase2-acceptance | independent two-tenant manifest and timing sample |
| make phase2-evaluate | units, traces and acceptance |
| make phase2-verify | complete regression and evaluation |
| make phase2-demo | private process demonstration including version activation and history reads |

## Interactive session

Start `sh scripts/native.sh sh` from root. Inside this shell execute `make migrate seed policies`, then run `make api` and `make worker` using separate terminals inheriting the native shell environment or via a multiplexer started within it. Stop services before exiting the shell. Docker startup remains unverified. Do not use the Phase 1 generator as a policy oracle. It supplies no explicit coverage.

For a reproducible working HTTP client see [phase2-demo.sh](../scripts/phase2-demo.sh). These interactive requests assume the first local demonstration key and existing session and alert UUIDs.

~~~sh
base=http://127.0.0.1:18081/v1
auth='Authorization: Bearer local-sentinel-alpha-demo-only'
curl -fsS -H "$auth" "$base/policies/I1"
curl -fsS -H "$auth" "$base/conversations/$cid/compliance"
curl -fsS -H "$auth" "$base/conversations/$cid/transcript?limit=20"
curl -fsS -H "$auth" "$base/conversations/$cid/obligations"
curl -fsS -H "$auth" "$base/conversations/$cid/alerts"
curl -fsS -H "$auth" "$base/alerts/$aid/transitions"
~~~

To publish a version copy the config object returned by GET policies/I1, increase version by one and POST it to policies/I1/versions. Activate via POST policies/I1/versions/2/activate with JSON {"expected_active":1} for an active v1. Zero denotes no current pointer. Resolve a 409 by rereading current versions. Do not retry a conflicting edit blindly.

## Interpreting unknowns

Check processing_health and pending_events before interpreting a summary. For a gap use the Phase 1 journal listing to find the missing producer sequence. Replay that original event, not a fabricated progress assertion. On conflict inspect revision disposition and predecessor. For a pending timer compare deadline, eligible and fired with the database clock. A missing marker leaves absence uncertain. An INDETERMINATE result may persist even after closure. No automatic unblock or conflict reset exists.

## Fixture format

[engineering.psv](../datasets/fixtures/engineering.psv) contains hand-authored development traces. Each line specifies ID, policy family, language, progress seconds or minus for none, script, last observed fact result, chronological transition initials and expected final obligation state. All use a single isolated catalog pin, v1 except guarantee_catalog which uses catalog-backed v2. Time origin is 2042-01-01T00:00:00Z. The harness advances eligibility explicitly. Scripts use integer seconds, a/c/u for agent/customer/unknown, p/r/f/k for partial/revised/final/corrected, then a letter naming the logical utterance. Each use increments that utterance's expected revision. T makes pending deadlines due, E70 ends at 70 seconds. M/N/X/I mean match, no match, not applicable and indeterminate. Minus in history or obligation means none. Each script expects the latest named revision authoritative, no block and all submitted positions applied. Separate tests cover stale snapshots, duplicates, blocked inputs and multi-policy calls. These cases are not holdout parents.
