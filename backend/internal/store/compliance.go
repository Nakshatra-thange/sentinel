package store

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"sentinel/internal/core"
	"sentinel/internal/engine"
	"strings"
	"time"
)

type fold struct {
	ctx                    context.Context
	tx                     pgx.Tx
	db                     *DB
	t, id                  string
	pos                    int64
	start                  time.Time
	end, coverage          *time.Time
	coveragePos            *int64
	timer, drop, uncertain bool
	dirty                  map[string]bool
	all                    bool
	detected               map[string]engine.Fact
}

func (f *fold) args(rest ...any) []any { return append([]any{f.t, f.id}, rest...) }
func (f *fold) exec(sql string, args ...any) error {
	_, e := f.tx.Exec(f.ctx, sql, f.args(args...)...)
	return e
}
func (f *fold) row(sql string, args ...any) pgx.Row {
	return f.tx.QueryRow(f.ctx, sql, f.args(args...)...)
}
func (f *fold) covered(at time.Time) bool {
	return !f.uncertain && f.coverage != nil && !f.coverage.Before(at)
}

// Only inspect the current head and one claimed revision number, never replay the journal.
func (f *fold) revise(a core.Event, s core.Speech, policies []engine.Policy, config string) (bool, error) {
	if e := f.db.hit("before_revision"); e != nil {
		return false, e
	}
	final := a.Kind == "transcript.finalized" || a.Kind == "transcript.corrected"
	var old, rev int64
	var sealed bool
	err := f.row(`select pos,revision,final from heads join revisions using(tenant,conversation,utterance,pos) where tenant=$1 and conversation=$2 and utterance=$3`, s.ID).Scan(&old, &rev, &sealed)
	if err != nil && !errors.Is(err, Missing) {
		return false, err
	}
	var same bool
	err = f.row(`select speech=$5::jsonb and final=$6 from revisions where tenant=$1 and conversation=$2 and utterance=$3 and revision=$4 and disposition in ('selected','stale')`, s.ID, s.Rev, s, final).Scan(&same)
	status := "selected"
	switch {
	case err == nil:
		status = "conflict"
		if same {
			status = "duplicate"
		}
	case !errors.Is(err, Missing):
		return false, err
	case int64(s.Rev) < rev:
		status = "stale"
	case a.Kind == "transcript.corrected":
		var correction core.Correction
		if !core.Decode(a.Payload, &correction) || !sealed || int64(correction.Replaces) != rev {
			status = "conflict"
		}
	case sealed:
		status = "conflict"
	}
	if e := f.exec("insert into revisions(tenant,conversation,pos,utterance,revision,final,speech,disposition) values($1,$2,$3,$4,$5,$6,$7,$8)", f.pos, s.ID, s.Rev, final, s, status); e != nil {
		return false, e
	}
	if e := f.db.hit("after_revision"); e != nil {
		return false, e
	}
	if status == "conflict" {
		f.all = true
		return false, f.exec("update conversations set conflict=true where tenant=$1 and id=$2")
	}
	if status != "selected" {
		return false, nil
	}
	if old != 0 {
		f.all = true
		if e := f.exec("insert into invalidations values($1,$2,$3,$4)", old, f.pos); e != nil {
			return false, e
		}
	}
	if e := f.exec(`insert into heads values($1,$2,$3,$4) on conflict(tenant,conversation,utterance) do update set pos=excluded.pos`, s.ID, f.pos); e != nil {
		return false, e
	}
	if !final {
		f.all = true
	}
	var batch pgx.Batch
	for _, p := range policies {
		started := time.Now()
		fact := engine.Detect(p, s)
		if strings.Contains(config, "@guard32-") && p.Type == "instant" {
			fact = engine.Apply32(fact, s)
		}
		f.db.observe("detector", started)
		f.detected[p.Code] = fact
		if fact.Result == "MATCH" || fact.Result == engine.I {
			f.dirty[p.Code] = true
		}
		batch.Queue("insert into evidence values($1,$2,$3,$4,$5,$6,$7)", f.t, f.id, f.pos, p.Code, p.Version, fact, fact.Result == "MATCH" || fact.Result == engine.I)
	}
	if batch.Len() > 0 {
		started := time.Now()
		err := f.tx.SendBatch(f.ctx, &batch).Close()
		f.db.observe("evidence_batch", started)
		if err != nil {
			return false, err
		}
	}
	return true, f.db.hit("after_evidence")
}
func (f *fold) facts(p engine.Policy) ([]engine.Observation, error) {
	rows, e := f.tx.Query(f.ctx, `select r.utterance::text,r.pos,r.final,(speech->>'start_at')::timestamptz,(speech->>'end_at')::timestamptz,e.fact
 from evidence e join revisions r using(tenant,conversation,pos) join heads h using(tenant,conversation,utterance,pos)
 where e.tenant=$1 and e.conversation=$2 and e.code=$3 and (e.relevant or e.pos=$4) order by r.pos`, f.t, f.id, p.Code, f.pos)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []engine.Observation
	for rows.Next() {
		var o engine.Observation
		if e = rows.Scan(&o.U, &o.Pos, &o.Final, &o.Start, &o.End, &o.Fact); e != nil {
			return nil, e
		}
		out = append(out, o)
	}
	return out, rows.Err()
}
func (f *fold) record(p engine.Policy, anchor string, d engine.Decision, obligation string, deadline *time.Time, complete bool) error {
	var id, prior string
	var n int
	var key int64
	e := f.row("select id::text,state,ordinal from alerts where tenant=$1 and conversation=$2 and code=$3 and anchor=$4", p.Code, anchor).Scan(&id, &prior, &n)
	if e != nil && !errors.Is(e, Missing) {
		return e
	}
	if prior == "" && d.State == engine.R && obligation == "" && d.Reason == "no current trigger" {
		return nil
	}
	// A missing trigger is a negative evaluation, never an initial retracted alert.
	verdict := d.State
	if prior == "" && verdict == engine.R {
		verdict = "NO_MATCH"
	}
	e = f.row(`insert into decisions(tenant,conversation,code,version,anchor,cause,timer,engine,reason,verdict,obligation,coverage,coverage_pos,deadline,complete)
 values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,nullif($11,''),$12,$13,$14,$15) returning n`, p.Code, p.Version, anchor, f.pos, f.timer, engine.Build, d.Reason, verdict, obligation, f.coverage, f.coveragePos, deadline, complete).Scan(&key)
	if e != nil {
		return e
	}
	if len(d.Refs) > 0 {
		if e = f.exec("insert into decision_evidence select $1,$2,$3,$4,unnest($5::bigint[])", p.Code, key, d.Refs); e != nil {
			return e
		}
	}
	if prior == d.State || verdict == "NO_MATCH" {
		return nil
	}
	if !engine.Legal(prior, d.State) {
		return errors.New("illegal alert transition")
	}
	defer f.db.observe("alert_write", time.Now())
	defer Trace4("alert_write", f.t, f.id, f.pos, "", time.Now())
	if id == "" {
		id = uuid.NewString()
		e = f.exec("insert into alerts values($1,$2,$3,$4,$5,$6,$7,1)", p.Code, p.Version, anchor, id, d.State)
	} else {
		e = f.exec("update alerts set state=$4,ordinal=ordinal+1 where tenant=$1 and conversation=$2 and id=$3", id, d.State)
	}
	if e != nil {
		return e
	}
	if e = f.db.hit("after_alert"); e != nil {
		return e
	}
	if e = f.exec("insert into transitions values($1,$2,$3,$4,$5,$6,$7,$8)", p.Code, id, n+1, key, prior, d.State); e != nil {
		return e
	}
	return f.db.hit("after_transition")
}
func (f *fold) window(p engine.Policy, facts []engine.Observation) error {
	left := f.start
	right := left.Add(time.Duration(p.Seconds) * time.Second)
	if p.Code == "S2" {
		if f.end == nil {
			return nil
		}
		right = *f.end
		left = right.Add(-time.Duration(p.Seconds) * time.Second)
	} else if f.end != nil && f.end.Before(right) {
		right = *f.end
	}
	var terminal, fired bool
	var prior string
	e := f.row(`insert into obligations(tenant,conversation,code,version,deadline,eligible,state) values($1,$2,$3,$4,$5,$5::timestamptz+interval '2 seconds','PENDING')
 on conflict(tenant,conversation,code) do update set deadline=excluded.deadline,
 eligible=case when obligations.deadline<>excluded.deadline then excluded.eligible else obligations.eligible end,
 failures=case when obligations.deadline<>excluded.deadline then 0 else obligations.failures end,
 terminal=obligations.terminal and obligations.deadline=excluded.deadline,
 fired=case when obligations.deadline<>excluded.deadline then null else obligations.fired end
 returning fired is not null,state,terminal`, p.Code, p.Version, right).Scan(&fired, &prior, &terminal)
	if e != nil {
		return e
	}
	if terminal {
		return nil
	}
	elapsed := fired
	if f.timer && fired {
		return nil
	}
	if f.timer && !fired {
		e = f.row(`with due as (update obligations set fired=clock_timestamp() where tenant=$1 and conversation=$2 and code=$3 and not terminal and eligible<=clock_timestamp() and fired is null returning 1) select exists(select from due)`, p.Code).Scan(&elapsed)
		if e != nil {
			return e
		}
		if !elapsed {
			return nil
		}
	}
	complete := f.covered(right) && !(f.drop && f.end != nil && right.Equal(*f.end))
	state, decision := engine.Window(p, left, right, facts, elapsed, complete)
	if state == prior && !f.timer && state == "PENDING" {
		return nil
	}
	if e = f.exec("update obligations set state=$4 where tenant=$1 and conversation=$2 and code=$3", p.Code, state); e != nil {
		return e
	}
	return f.record(p, "window", decision, state, &right, complete)
}
func (d *DB) compliance(ctx context.Context, tx pgx.Tx, a core.Event, pos int64, start time.Time, end *time.Time, drop, timer, degraded bool) error {
	f := fold{dirty: map[string]bool{}, detected: map[string]engine.Fact{}, ctx: ctx, tx: tx, db: d, t: a.Tenant, id: a.Conversation, pos: pos, start: start, end: end, drop: drop, timer: timer}
	var detection, config string
	var ps []engine.Policy
	e := f.row(`select c.detection,coalesce(c.inference_config,''),coalesce((select jsonb_agg(config order by code) from pins join policies using(tenant,code,version) where tenant=$1 and conversation=$2),'[]'::jsonb) from conversations c where c.tenant=$1 and c.id=$2`).Scan(&detection, &config, &ps)
	if e != nil {
		return e
	}
	speech := strings.HasPrefix(a.Kind, "transcript.")
	var s core.Speech
	changed := false
	if speech {
		var ok bool
		s, ok = a.Transcript()
		if !ok {
			return Invalid
		}
		began := time.Now()
		changed, e = f.revise(a, s, ps, config)
		if a.Kind == "transcript.corrected" {
			f.db.observe("correction", began)
		}
		if e != nil {
			return e
		}
	}
	if a.Kind == "conversation.progress" {
		var p core.Progress
		if !core.Decode(a.Payload, &p) {
			return Invalid
		}
		if e = f.exec("update conversations set coverage=$3,coverage_pos=$4 where tenant=$1 and id=$2 and (coverage is null or coverage<$3)", core.Time(p.Through), pos); e != nil {
			return e
		}
	}
	if changed {
		if e = f.exec("insert into delivery(tenant,conversation,kind,body) values($1,$2,$3,jsonb_build_object('position',$4::bigint))", a.Kind, pos); e != nil {
			return e
		}
		if detection != "deterministic" {
			if e = f.schedule(s, ps, detection, a.Kind, config); e != nil {
				return e
			}
		}
	}
	if len(ps) == 0 {
		return nil
	}
	var repaired bool
	if e = f.row(`select coverage,coverage_pos,gap_since is not null,conflict or blocked or exists(select from journal where tenant=$1 and conversation=$2 and seq>accepted) or exists(select 1 from heads join revisions using(tenant,conversation,utterance,pos) where tenant=$1 and conversation=$2 and not final) from conversations where tenant=$1 and id=$2`).Scan(&f.coverage, &f.coveragePos, &repaired, &f.uncertain); e != nil {
		return e
	}
	f.uncertain = f.uncertain || degraded
	for _, p := range ps {
		if p.Type == "instant" {
			if changed {
				fact := f.detected[p.Code]
				o := engine.Observation{U: s.ID, Pos: pos, Final: a.Kind == "transcript.finalized" || a.Kind == "transcript.corrected", Fact: fact}
				decision := engine.Judge(p, o, nil, true)
				if detection == "semantic" && s.Role == "agent" && p.Context == "" {
					decision.State = engine.I
					decision.Reason = "semantic pending"
				}
				if e = f.record(p, s.ID, decision, "", nil, true); e != nil {
					return e
				}
			}
			continue
		}
		if p.Context == "recording_off" || p.Context == "no_ticket" {
			continue
		}
		if timer && p.Type != "temporal" {
			continue
		}
		if speech && !f.all && !f.dirty[p.Code] && !degraded {
			if !repaired {
				continue
			}
		}
		facts, e := f.facts(p)
		if e != nil {
			return e
		}
		if p.Type == "temporal" {
			if e = f.window(p, facts); e != nil {
				return e
			}
			continue
		}
		for _, o := range facts {
			if o.Rule != p.Detector && o.Result != engine.I && o.Pos != pos {
				continue
			}
			covered := f.covered(o.Start)
			decision := engine.Judge(p, o, facts, covered)
			if e = f.record(p, o.U, decision, "", nil, covered); e != nil {
				return e
			}
		}
	}
	return nil
}
func (d *DB) deadline(ctx context.Context, tx pgx.Tx) (bool, error) {
	var a core.Event
	var start time.Time
	var end *time.Time
	var drop, degraded bool
	var pos int64
	e := tx.QueryRow(ctx, `select c.tenant::text,c.id::text,c.started,c.ended,c.dropped,c.blocked or c.accepted>c.processed,j.pos
 from conversations c join journal j on j.tenant=c.tenant and j.conversation=c.id and j.seq=c.processed
 where (c.accepted=c.processed or c.blocked or c.gap_since is not null)
 and exists(select 1 from obligations o where o.tenant=c.tenant and o.conversation=c.id and o.fired is null and not o.terminal and o.eligible<=statement_timestamp())
 order by c.serviced limit 1 for update of c skip locked`).Scan(&a.Tenant, &a.Conversation, &start, &end, &drop, &degraded, &pos)
	if errors.Is(e, Missing) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	err := pgx.BeginFunc(ctx, tx, func(inner pgx.Tx) error {
		defer Trace4("deadline", a.Tenant, a.Conversation, pos, "", time.Now())
		if e := d.hit("during_deadline"); e != nil {
			return e
		}
		if e := d.compliance(ctx, inner, a, pos, start, end, drop, true, degraded); e != nil {
			return e
		}
		return d.hit("after_deadline")
	})
	if err != nil {
		_, err = tx.Exec(ctx, `update obligations set failures=failures+1,terminal=failures>=2,eligible=clock_timestamp()+interval '1 second'*(failures+1), state=case when failures>=2 then 'INDETERMINATE' else state end where tenant=$1 and conversation=$2 and not terminal and fired is null and eligible<=statement_timestamp()`, a.Tenant, a.Conversation)
	}
	return true, err
}

// Revisit absence verdicts without advancing across a missing or terminal input.
func (d *DB) degrade(ctx context.Context, tx pgx.Tx, t, id string, start time.Time, end *time.Time, drop bool) error {
	var pos int64
	if e := tx.QueryRow(ctx, "select j.pos from conversations c join journal j on c.tenant=j.tenant and c.id=j.conversation and j.seq=c.processed where c.tenant=$1 and c.id=$2", t, id).Scan(&pos); e != nil {
		return e
	}
	return d.compliance(ctx, tx, core.Event{Tenant: t, Conversation: id}, pos, start, end, drop, false, true)
}
