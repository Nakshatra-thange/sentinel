-- Ordered physical row changes, separate from the live SSE cursor.
create table replay_changes(
 tenant uuid not null, conversation uuid not null, ordinal bigint generated always as identity,
 observed timestamptz not null default clock_timestamp(), xid xid8 not null default pg_current_xact_id(),
 relation text not null, operation text not null, image jsonb not null,
 primary key(tenant,conversation,ordinal));
create trigger immutable before update or delete on replay_changes for each row execute function immutable_input();
create function capture4() returns trigger language plpgsql set search_path from current set timezone='UTC' as $$
declare r jsonb; c uuid;
begin
 if tg_op='DELETE' then r:=to_jsonb(old); else r:=to_jsonb(new); end if;
 c:=coalesce(r->>'conversation',r->>'id')::uuid;
 insert into replay_changes(tenant,conversation,relation,operation,image)
 values((r->>'tenant')::uuid,c,tg_table_name,tg_op,r);
 return null;
end $$;
do $$
declare tbl text;
begin
 foreach tbl in array array['conversations','journal','processing','pins','revisions','heads','evidence','invalidations','obligations','decisions','decision_evidence','alerts','transitions','jobs','outputs','delivery','neighbors']
 loop execute format('create trigger record4 after insert or update or delete on %I for each row execute function capture4()',tbl); end loop;
end $$;
