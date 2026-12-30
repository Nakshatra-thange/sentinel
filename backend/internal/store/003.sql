alter table conversations add column detection text not null default 'deterministic' check(detection in ('deterministic','semantic','hybrid'));
alter table obligations add column failures int not null default 0,add column terminal boolean not null default false;
create table jobs(
 tenant uuid,conversation uuid,pos bigint,code text,version int not null,id uuid not null,model text not null,
 fingerprint text not null, state text not null default 'pending' check(state in ('pending','running','retry','accepted','failed','superseded')),
 generation int not null default 0, ready timestamptz not null default clock_timestamp(),created timestamptz not null default clock_timestamp(),
 primary key(tenant,conversation,id),unique(tenant,conversation,pos,code,version,fingerprint,model),
 foreign key(tenant,conversation,pos,code) references evidence,
 foreign key(tenant,conversation,code,version) references pins(tenant,conversation,code,version));
create index eligible_jobs on jobs(ready) where state in ('pending','retry','running');
create table outputs(
 tenant uuid,conversation uuid,id uuid,generation int,accepted boolean not null,body jsonb not null,at timestamptz default clock_timestamp(),
 primary key(tenant,conversation,id,generation),foreign key(tenant,conversation,id) references jobs);
create unique index one_winner on outputs(tenant,conversation,id) where accepted;
create trigger immutable before update or delete on outputs for each row execute function immutable_input();
create table delivery(tenant uuid,conversation uuid,n bigint generated always as identity,kind text not null,body jsonb not null,at timestamptz default clock_timestamp(),primary key(tenant,conversation,n),foreign key(tenant,conversation) references conversations);
create function notify_transition() returns trigger language plpgsql as $$
begin
 insert into delivery(tenant,conversation,kind,body) values(new.tenant,new.conversation,'alert.'||lower(new.current_state),to_jsonb(new));
 return new;
end $$;
create trigger transition_event after insert on transitions for each row execute function notify_transition();
create function job_guard() returns trigger language plpgsql as $$
begin
 if old.state in ('failed','accepted','superseded') or (old.state in ('pending','retry') and new.state not in ('running','superseded')) or new.state='running' and new.generation<>old.generation+1 then raise exception 'invalid job transition'; end if;
 return new;
end $$;
create trigger fence before update of state,generation on jobs for each row execute function job_guard();
alter table jobs add column dependency bigint,add foreign key(tenant,conversation,dependency) references revisions;
create table neighbors(tenant uuid,conversation uuid,utterance uuid,previous uuid,seq bigint not null,primary key(tenant,conversation,utterance),unique(tenant,conversation,seq), foreign key(tenant,conversation,utterance) references heads,foreign key(tenant,conversation,previous) references heads);
alter table jobs add column claimed timestamptz, add column failure text;
alter table outputs add column disposition text not null;
create index queue_tenant on jobs(tenant) where state in ('pending','retry','running');
create index neighbors_next on neighbors(tenant,conversation,previous);
alter table conversations add column inference_config text;
alter table conversations add constraint detection_config check((detection='deterministic')=(inference_config is null));
create trigger immutable before update or delete on delivery for each row execute function immutable_input();
