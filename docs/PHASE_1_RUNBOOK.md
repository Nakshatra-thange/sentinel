# Phase 1 local runbook

Use synthetic data only. Commands start at repository root. Requires Go 1.26.1, Make, a POSIX shell and PostgreSQL 17.5 binaries or Docker Compose. Curl examples also need Python 3. No paid services.

## Verified native path

~~~sh
make deps
sh scripts/native.sh make verify process-smoke
~~~

The script puts /Library/PostgreSQL/17/bin first if present. Run as an unprivileged user with initdb and pg_ctl on PATH. Each invocation creates a fresh private /tmp/sentinel.* directory, uses a Unix socket only, enables commit timestamp tracking and stops the cluster on exit. The stopped directory and logs remain for inspection. Delete only your own stopped test directories when finished. Never point SENTINEL_PRIVATE_CLUSTER at a shared instance. The outage test verifies the server data path before stopping the private cluster.

To work interactively without Docker, run `sh scripts/native.sh sh` and run Make commands inside that shell. Start API and worker in the background in that shell, or use a terminal multiplexer inside it. Stop child processes before leaving the shell. The native path deliberately uses the example settings except for the private URL.

## Compose alternative

~~~sh
make up
make migrate
make seed
make api
# another terminal
make worker
# third terminal
make generate ARGS="-tenants 2 -conversations 20 -events 1000 -producers 8 -retries 100 -mode retry -seed 1729"
make status
~~~

Compose starts only the database and waits for its health check. It binds 127.0.0.1:55439 with named volume data. API and worker run on the host. Once started, stop Go commands with Ctrl-C, then `make stop`. Ordinary down preserves the volume. There is no automatic reset. Never use a shared database for these targets. The local image and startup still require verification with Docker running.

Make includes [.env.example](../.env.example) then optional ignored .env overrides. These are Make assignments. Avoid shell syntax and spaces. Use local settings only. A missing or invalid required setting fails direct binary startup. To use another isolated database, set DATABASE_URL in .env and keep its credentials local. Service roles use one connection pool each. Migrate before worker, seed before requests. Seed assigns tenant IDs in key order and replaces credentials for those slots.

## Checks

~~~sh
make test
make integration
make race
make acceptance
make build
make verify
~~~

Plain test runs units and skips database cases. Integration, race and acceptance require the database and permission to create temporary test schemas. They create UUID-named schemas and drop only those schemas. Outage is skipped unless using native.sh. Make verify chains formatting, vet, tests, build, integration, race and a separate acceptance run. Do not run the standalone process smoke against a preexisting database. It uses fixed seed and host port 18081. No credentials or providers outside the local prototype are required.

### Generator scenarios

Change seed for each run against a persistent database. IDs for events, participants and sources repeat by seed. Session IDs and request keys are fresh. Modes normal and retry share the same path with explicit retry count. Concurrent overlaps a retry with its first submission. Conflict alters start time under the original event ID. Reorder submits end first. Gap omits sequence 2 from each conversation. Interrupt is for externally stopped workers, it never sends signals itself.

~~~sh
make generate ARGS="-mode normal -retries 0 -seed 201"
make generate ARGS="-mode concurrent -seed 202"
make generate ARGS="-mode conflict -seed 203"
make generate ARGS="-mode reorder -seed 204"
make generate ARGS="-mode gap -seed 205"
# Stop worker first. Start it again in another terminal when prompted.
make generate ARGS="-mode interrupt -seed 206"
~~~

Use at least three planned events per conversation. Stay within 129 events per session for end-first and stopped-worker runs. Total events includes starts and ends before gap removal. Successful non-gap runs poll for processed counts up to five minutes. Closure can take another five seconds. Gap mode reports an immediate snapshot. Use make status to check the backlog later.

## HTTP example

Local public demonstration key only. Seed before running. The second demo tenant uses local-sentinel-bravo-demo-only and UUID ending 002.

~~~sh
base=http://127.0.0.1:18081
auth='Authorization: Bearer local-sentinel-alpha-demo-only'
json='Content-Type: application/json'
curl -fsS "$base/health"
curl -fsS "$base/ready"
session=$(curl -fsS -H "$auth" -H "$json" \
  -H 'Idempotency-Key: 00000000-0000-4000-8000-000000000011' \
  -d '{"source_id":"00000000-0000-4000-8000-000000000012","participants":[{"id":"00000000-0000-4000-8000-000000000013","role":"agent"}],"categories":["support"]}' \
  "$base/v1/conversations")
cid=$(printf '%s' "$session" | python3 -c 'import json,sys; print(json.load(sys.stdin)["conversation_id"])')
url="$base/v1/conversations/$cid"
curl -fsS -H "$auth" -H "$json" -d @- "$url/events" <<EOF
{
 "schema_version":1,
 "tenant_id":"00000000-0000-4000-8000-000000000001",
 "conversation_id":"$cid",
 "source_id":"00000000-0000-4000-8000-000000000012",
 "event_id":"00000000-0000-4000-8000-000000000014",
 "sequence_number":1,
 "occurred_at":"2026-01-01T00:00:00Z",
 "event_type":"conversation.started",
 "payload":{"participants":[{"id":"00000000-0000-4000-8000-000000000013","role":"agent"}]}
}
EOF
curl -fsS -H "$auth" "$url"
curl -fsS -H "$auth" "$url/events?limit=10&cursor=0"
~~~

Creation returns 201 with initial state. Ingestion returns 202 with event_id, position and received_at after commit, including equivalent retries. GET returns current projection and health. Journal GET orders ascending by position, cursor exclusive, limit 1–100 default 50. Use next_cursor until null. This is a live read, processing status can change across pages. Every request is tenant-scoped even if a cursor is reused.

Use the external fields in [event contracts](EVENT_CONTRACTS.md) for started, progress, partial, revised, finalized and ended. Require canonical lowercase UUIDv4, UTC Z with up to six decimals, positive safe integer sequences, revision ≥1, text ≤8192 bytes, request ≤65536 bytes, nesting ≤12, one source and up to 16 participants. Unknown, null or duplicate fields are rejected. No server-only fields. No feed or correction event yet.

Errors return code, message, trace_id and retryable. Expect 400 for malformed JSON or page, 401 for invalid key, 404 for unknown or foreign conversation, 409 for identity mismatch, occupied sequence or out-of-window admission, 410 for expired repair, 413 oversized body, 422 invalid semantics or version, 503 storage failure. Retry ambiguous admission with identical bytes or equivalent JSON. For GAP resend the missing original sequence. For BLOCKED inspect event status and reason. Preserve evidence, investigate and create a new synthetic scenario if needed. Do not edit journal rows. For readiness failure verify database URL, availability and schema version before restarting workers.
