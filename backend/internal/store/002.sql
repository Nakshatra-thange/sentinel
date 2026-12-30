-- Runs once, after 001 under the same migration lock.
CREATE TABLE phase2(version int PRIMARY KEY CHECK(version=2));
INSERT INTO phase2 VALUES (2);
ALTER TABLE conversations ADD COLUMN coverage timestamptz, ADD COLUMN coverage_pos bigint,
 ADD COLUMN conflict boolean NOT NULL DEFAULT false, ADD COLUMN legacy boolean NOT NULL DEFAULT true;
ALTER TABLE conversations ALTER COLUMN legacy SET DEFAULT false;
ALTER TABLE conversations ADD FOREIGN KEY(tenant,id,coverage_pos) REFERENCES journal;
CREATE TABLE policies(
 tenant uuid REFERENCES tenants, code text, version int CHECK(version>0), config jsonb NOT NULL,
 PRIMARY KEY(tenant,code,version));
CREATE TABLE active_policy(
 tenant uuid,code text,version int NOT NULL,
 PRIMARY KEY(tenant,code), FOREIGN KEY(tenant,code,version) REFERENCES policies);
CREATE TABLE pins(
 tenant uuid,conversation uuid,code text,version int NOT NULL,
 PRIMARY KEY(tenant,conversation,code), UNIQUE(tenant,conversation,code,version),
 FOREIGN KEY(tenant,conversation) REFERENCES conversations,
 FOREIGN KEY(tenant,code,version) REFERENCES policies);
CREATE TABLE revisions(
 tenant uuid,conversation uuid,pos bigint, utterance uuid NOT NULL, revision bigint NOT NULL CHECK(revision>0),
 final boolean NOT NULL, speech jsonb NOT NULL, created timestamptz NOT NULL DEFAULT clock_timestamp(),
 disposition text NOT NULL CHECK(disposition IN ('selected','stale','conflict','duplicate')),
 PRIMARY KEY(tenant,conversation,pos), UNIQUE(tenant,conversation,utterance,pos),
 FOREIGN KEY(tenant,conversation,pos) REFERENCES journal);
CREATE UNIQUE INDEX snapshot_identity ON revisions(tenant,conversation,utterance,revision) WHERE disposition IN ('selected','stale');
CREATE INDEX nonfinal ON revisions(tenant,conversation,utterance,pos) WHERE NOT final;
CREATE TABLE heads(
 tenant uuid,conversation uuid,utterance uuid,pos bigint NOT NULL,
 PRIMARY KEY(tenant,conversation,utterance),
 FOREIGN KEY(tenant,conversation,utterance,pos) REFERENCES revisions(tenant,conversation,utterance,pos));
CREATE TABLE evidence(
 tenant uuid,conversation uuid,pos bigint,code text,version int NOT NULL, fact jsonb NOT NULL,
 relevant boolean NOT NULL,
 PRIMARY KEY(tenant,conversation,pos,code),
 FOREIGN KEY(tenant,conversation,pos) REFERENCES revisions,
 FOREIGN KEY(tenant,conversation,code,version) REFERENCES pins(tenant,conversation,code,version));
CREATE INDEX fact_context ON evidence(tenant,conversation,code,pos) WHERE relevant;
CREATE TABLE invalidations(
 tenant uuid,conversation uuid,pos bigint,successor bigint NOT NULL,
 PRIMARY KEY(tenant,conversation,pos), FOREIGN KEY(tenant,conversation,pos) REFERENCES revisions,
 FOREIGN KEY(tenant,conversation,successor) REFERENCES revisions);
CREATE TABLE obligations(
 tenant uuid,conversation uuid,code text,version int NOT NULL, deadline timestamptz NOT NULL,
 eligible timestamptz NOT NULL, fired timestamptz, state text NOT NULL CHECK(state IN ('PENDING','SATISFIED','VIOLATED','INDETERMINATE')),
 PRIMARY KEY(tenant,conversation,code), FOREIGN KEY(tenant,conversation,code,version) REFERENCES pins(tenant,conversation,code,version));
CREATE INDEX timers_due ON obligations(eligible,tenant,conversation) WHERE fired IS NULL;
CREATE TABLE decisions(
 n bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,tenant uuid NOT NULL,conversation uuid NOT NULL,code text NOT NULL,version int NOT NULL,
 anchor text NOT NULL,cause bigint NOT NULL, timer boolean NOT NULL, at timestamptz NOT NULL DEFAULT clock_timestamp(),
 engine text NOT NULL, reason text NOT NULL, verdict text NOT NULL, obligation text, coverage timestamptz, coverage_pos bigint,deadline timestamptz, complete boolean NOT NULL,
 UNIQUE(tenant,conversation,code,n),FOREIGN KEY(tenant,conversation,code,version) REFERENCES pins(tenant,conversation,code,version),
 FOREIGN KEY(tenant,conversation,cause) REFERENCES journal, FOREIGN KEY(tenant,conversation,coverage_pos) REFERENCES journal);
CREATE INDEX decision_lookup ON decisions(tenant,conversation,code,anchor,n);
CREATE TABLE decision_evidence(
 tenant uuid,conversation uuid,code text,n bigint,pos bigint,
 PRIMARY KEY(tenant,conversation,code,n,pos),
 FOREIGN KEY(tenant,conversation,code,n) REFERENCES decisions(tenant,conversation,code,n),
 FOREIGN KEY(tenant,conversation,pos,code) REFERENCES evidence);
CREATE TABLE alerts(
 tenant uuid,conversation uuid NOT NULL,code text NOT NULL,version int NOT NULL,anchor text NOT NULL,id uuid,
 state text NOT NULL CHECK(state IN ('PROVISIONAL','CONFIRMED','INDETERMINATE','RETRACTED')),ordinal int NOT NULL CHECK(ordinal>0),
 PRIMARY KEY(tenant,id),UNIQUE(tenant,conversation,code,anchor), UNIQUE(tenant,conversation,code,id),
 FOREIGN KEY(tenant,conversation,code,version) REFERENCES pins(tenant,conversation,code,version));
CREATE TABLE transitions(
 tenant uuid,conversation uuid NOT NULL,code text NOT NULL,id uuid,ordinal int,n bigint NOT NULL UNIQUE,
 previous text NOT NULL,current_state text NOT NULL CHECK(current_state IN ('PROVISIONAL','CONFIRMED','INDETERMINATE','RETRACTED')),
 CHECK(previous<>current_state AND NOT(previous='' AND current_state='RETRACTED') AND NOT(previous='CONFIRMED' AND current_state='PROVISIONAL')),
 PRIMARY KEY(tenant,id,ordinal),FOREIGN KEY(tenant,conversation,code,id) REFERENCES alerts(tenant,conversation,code,id),
 FOREIGN KEY(tenant,conversation,code,n) REFERENCES decisions(tenant,conversation,code,n));
DO $$
DECLARE tbl text;
BEGIN
 FOREACH tbl IN ARRAY ARRAY['policies','pins','revisions','evidence','invalidations','decisions','decision_evidence','transitions']
 LOOP EXECUTE format('CREATE TRIGGER immutable BEFORE UPDATE OR DELETE ON %I FOR EACH ROW EXECUTE FUNCTION immutable_input()',tbl); END LOOP;
END $$;
