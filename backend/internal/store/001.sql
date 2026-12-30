CREATE TABLE IF NOT EXISTS sentinel_schema(version integer PRIMARY KEY CHECK(version=1));
INSERT INTO sentinel_schema VALUES(1) ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS tenants(
 tenant uuid PRIMARY KEY, digest bytea UNIQUE NOT NULL CHECK(octet_length(digest)=32)
);
CREATE TABLE IF NOT EXISTS conversations(
 tenant uuid REFERENCES tenants, id uuid, request_key uuid NOT NULL, spec jsonb NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 lifecycle text NOT NULL DEFAULT 'CREATED' CHECK(lifecycle IN ('CREATED','ACTIVE','DRAINING','INCOMPLETE','CLOSED')),
 started timestamptz, ended timestamptz, end_seq bigint, dropped boolean NOT NULL DEFAULT false,
 accepted bigint NOT NULL DEFAULT 0, checkpoint bigint NOT NULL DEFAULT 0, processed bigint NOT NULL DEFAULT 0,
 serviced timestamptz NOT NULL DEFAULT clock_timestamp(), wake timestamptz, gap_since timestamptz,
 blocked boolean NOT NULL DEFAULT false,
 PRIMARY KEY(tenant,id), UNIQUE(tenant,request_key),
 CHECK(0<=processed AND processed<=checkpoint AND checkpoint<=accepted),
 CHECK(end_seq IS NULL OR end_seq>1)
);
CREATE INDEX IF NOT EXISTS runnable ON conversations(serviced,wake) WHERE NOT blocked;
CREATE TABLE IF NOT EXISTS journal(
 tenant uuid, conversation uuid, pos bigint CHECK(pos>0), event uuid NOT NULL, seq bigint NOT NULL CHECK(seq>0),
 body jsonb NOT NULL, received timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(tenant,conversation,pos), UNIQUE(tenant,event), UNIQUE(tenant,conversation,seq),
 FOREIGN KEY(tenant,conversation) REFERENCES conversations,
 CHECK(body->>'tenant_id'=tenant::text AND body->>'conversation_id'=conversation::text AND
 body->>'event_id'=event::text AND (body->>'sequence_number')::bigint=seq)
);
CREATE OR REPLACE FUNCTION immutable_input() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'immutable journal'; END $$;
CREATE OR REPLACE TRIGGER immutable BEFORE UPDATE OR DELETE ON journal FOR EACH ROW EXECUTE FUNCTION immutable_input();
CREATE TABLE IF NOT EXISTS processing(
 tenant uuid, conversation uuid, pos bigint, status text NOT NULL DEFAULT 'pending'
 CHECK(status IN ('pending','buffered','retry','done','terminal')),
 attempts int NOT NULL DEFAULT 0 CHECK(attempts>=0), reason text, eligible timestamptz,
 finished timestamptz, duration_us bigint,
 PRIMARY KEY(tenant,conversation,pos), FOREIGN KEY(tenant,conversation,pos) REFERENCES journal,
 CHECK((status='done')=(finished IS NOT NULL))
);
CREATE INDEX IF NOT EXISTS work_status ON processing(tenant,status);
