package store

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"log/slog"
	"sentinel/internal/core"
	"strings"
	"sync"
	"time"
)

var Retry = errors.New("retryable fold")

func Failure(err error, n, max int) string {
	if errors.Is(err, Retry) && n < max {
		return "retry"
	}
	return "terminal"
}

const claim = `select tenant::text,id::text,lifecycle,accepted,processed,started,ended,dropped
from conversations where not blocked and ((accepted>processed and wake is null) or wake<=clock_timestamp())
order by serviced,tenant,id limit 1 for update skip locked`

func (d *DB) Step(ctx context.Context) (bool, error) {
	began := time.Now()
	var worked bool
	var target *attempt
	e := pgx.BeginFunc(ctx, d.Pool, func(tx pgx.Tx) error {
		poll := time.Now()
		timer, err := d.deadline(ctx, tx)
		d.observe("deadline_poll", poll)
		if timer || err != nil {
			worked = timer
			return err
		}
		var t, id, state string
		var n, done int64
		var start, end *time.Time
		var drop bool
		lock := time.Now()
		e := tx.QueryRow(ctx, claim).Scan(&t, &id, &state, &n, &done, &start, &end, &drop)
		d.observe("claim_parent", lock)
		if errors.Is(e, Missing) {
			return nil
		}
		if e != nil {
			return e
		}
		worked = true
		if n == done {
			next := "INCOMPLETE"
			if state == "DRAINING" && !drop {
				var partial bool
				e = tx.QueryRow(ctx, `select case when legacy then (select exists(select 1 from journal j where tenant=$1 and conversation=$2 and body->>'event_type' in ('transcript.partial','transcript.revised') and not exists(
select 1 from journal f where f.tenant=j.tenant and f.conversation=j.conversation and f.body->>'event_type'='transcript.finalized' and f.body#>>'{payload,utterance_id}'=j.body#>>'{payload,utterance_id}' and (f.body#>>'{payload,revision}')::bigint>=(j.body#>>'{payload,revision}')::bigint))) else exists(select 1 from heads join revisions using(tenant,conversation,pos,utterance) where tenant=$1 and conversation=$2 and not final) end from conversations where tenant=$1 and id=$2`, t, id).Scan(&partial)
				if e != nil {
					return e
				}
				if !partial {
					next = "CLOSED"
				}
			}
			_, e = tx.Exec(ctx, "update conversations set lifecycle=$3,wake=null where tenant=$1 and id=$2", t, id, next)
			return e
		}
		begin := time.Now()
		var a core.Event
		var pos int64
		var attempts int
		e = tx.QueryRow(ctx, `select pos,body,attempts from journal join processing using(tenant,conversation,pos) where tenant=$1 and conversation=$2 and seq=$3`, t, id, done+1).Scan(&pos, &a, &attempts)
		if errors.Is(e, Missing) {
			if _, e = tx.Exec(ctx, "update processing set status='buffered' where tenant=$1 and conversation=$2 and status='pending'", t, id); e != nil {
				return e
			}
			_, e = tx.Exec(ctx, "update conversations set checkpoint=accepted,gap_since=coalesce(gap_since,clock_timestamp()),wake='infinity',serviced=clock_timestamp() where tenant=$1 and id=$2", t, id)
			if e == nil && start != nil {
				e = d.degrade(ctx, tx, t, id, *start, end, drop)
			}
			return e
		}
		if e != nil {
			return e
		}
		attempts++
		target = &attempt{t, id, pos, done, attempts}
		log := slog.With("tenant", t, "conversation", id, "event", a.ID, "type", a.Kind, "attempt", attempts)
		next, valid := core.Transition(state, a.Kind)
		if end != nil && (a.Kind == "transcript.finalized" || a.Kind == "conversation.progress") {
			next = state
			valid = true
			if state == "INCOMPLETE" && !drop {
				next = "DRAINING"
			}
		}
		at := core.Time(a.At)
		if start != nil && at.Before(*start) {
			valid = false
		}
		if a.Kind == "conversation.started" {
			start = &at
		}
		if a.Kind == "conversation.ended" {
			var p core.End
			if !core.Decode(a.Payload, &p) {
				return Invalid
			}
			drop = p.Reason == "drop"
			end = &at
		}
		if a.Kind == "conversation.progress" {
			var p core.Progress
			if !core.Decode(a.Payload, &p) || start == nil || core.Time(p.Through).Before(*start) || end != nil && core.Time(p.Through).After(*end) {
				valid = false
			}
		}
		if strings.HasPrefix(a.Kind, "transcript.") {
			p, ok := a.Transcript()
			if !ok || end != nil && core.Time(p.End).After(*end) || start == nil || core.Time(p.Start).Before(*start) || core.Time(p.End).After(at) {
				valid = false
			}
		}
		cause := d.hit("before_fold")
		if cause != nil && !errors.Is(cause, Retry) {
			return cause
		}
		if !valid {
			cause = Invalid
		}
		if cause != nil {
			if e = d.fail(ctx, tx, *target, cause); e != nil {
				return e
			}
			if start != nil && Failure(cause, attempts, d.Cfg.Attempts) == "terminal" && done > 0 {
				return d.degrade(ctx, tx, t, id, *start, end, drop)
			}
			return nil
		}
		if e = d.compliance(ctx, tx, a, pos, *start, end, drop, false, false); e != nil {
			return e
		}
		// Disposition every currently visible arrival. Apply just one contiguous source event.
		if _, e = tx.Exec(ctx, `update conversations set lifecycle=$3,started=$4,ended=$5,dropped=$6,checkpoint=accepted,
processed=processed+1,serviced=clock_timestamp(),gap_since=null,
wake=case when accepted>processed+1 then null when $3='CLOSED' or ($3='INCOMPLETE' and $5::timestamptz is not null) then null when $3='DRAINING' then greatest(clock_timestamp(),(select received from journal where tenant=$1 and conversation=$2 and pos=$7)+interval '5 seconds') else clock_timestamp()+interval '60 seconds' end
where tenant=$1 and id=$2`, t, id, next, start, end, drop, pos); e != nil {
			return e
		}
		tag, e := tx.Exec(ctx, `with buffered as (update processing set status='buffered' where tenant=$1 and conversation=$2 and pos<>$3 and status='pending') update processing set status='done',attempts=$4,reason=null,eligible=null,finished=clock_timestamp(),duration_us=$5 where tenant=$1 and conversation=$2 and pos=$3 and status<>'done'`, t, id, pos, attempts, time.Since(begin).Microseconds())
		if e == nil && tag.RowsAffected() != 1 {
			return errors.New("checkpoint inconsistent")
		}
		if e != nil {
			return e
		}
		log.Debug("fold", "duration", time.Since(begin))
		return d.hit("before_commit")
	})
	// A database abort releases the original claim. Account for retryable
	// contention only if a competing worker has not already moved the frontier.
	var pg *pgconn.PgError
	if target != nil && errors.As(e, &pg) && (pg.Code == "40001" || pg.Code == "40P01" || pg.Code == "55P03") {
		e = pgx.BeginFunc(ctx, d.Pool, func(tx pgx.Tx) error {
			a := *target
			var done int64
			if err := tx.QueryRow(ctx, "select processed from conversations where tenant=$1 and id=$2 for update", a.t, a.id).Scan(&done); err != nil {
				return err
			}
			if done != a.done {
				return nil
			}
			var count int
			var status string
			if err := tx.QueryRow(ctx, "select attempts,status from processing where tenant=$1 and conversation=$2 and pos=$3", a.t, a.id, a.pos).Scan(&count, &status); err != nil {
				return err
			}
			if count+1 != a.number || status == "terminal" || status == "done" {
				return nil
			}
			return d.fail(ctx, tx, a, Retry)
		})
	}
	if e == nil && target != nil {
		d.observe("transaction", began)
		Trace4("worker_commit", target.t, target.id, target.pos, "", began)
	}
	if e == nil && worked {
		e = d.hit("after_commit")
	}
	return worked, e
}
func (d *DB) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for range d.Cfg.Workers {
		wg.Go(func() {
			failures := 0
			for ctx.Err() == nil {
				op, cancel := context.WithTimeout(ctx, d.Cfg.Request)
				worked, e := d.Step(op)
				cancel()
				delay := d.Cfg.Poll
				if e != nil {
					failures++
					delay = core.Backoff(d.Cfg, failures)
					if ctx.Err() == nil {
						slog.Warn("worker unavailable", "category", "transaction", "delay", delay)
					}
				} else {
					failures = 0
					if worked {
						continue
					}
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(delay):
				}
			}
		})
	}
	wg.Wait()
}

type attempt struct {
	t, id     string
	pos, done int64
	number    int
}

func (d *DB) fail(ctx context.Context, tx pgx.Tx, a attempt, cause error) error {
	t, id, pos, attempts := a.t, a.id, a.pos, a.number
	var e error
	log := slog.With("tenant", t, "conversation", id, "position", pos, "attempt", attempts)
	status := Failure(cause, attempts, d.Cfg.Attempts)
	delay := core.Backoff(d.Cfg, attempts).Microseconds()
	reason := "invalid_lifecycle"
	if errors.Is(cause, Retry) {
		reason = "transient_fold"
	}
	log.Warn("processing failure", "category", reason, "status", status)
	if _, e = tx.Exec(ctx, `update processing set status=$4,attempts=$5,reason=$6,eligible=case when $4='retry' then clock_timestamp()+$7::bigint*interval '1 microsecond' end where tenant=$1 and conversation=$2 and pos=$3`, t, id, pos, status, attempts, reason, delay); e != nil {
		return e
	}
	_, e = tx.Exec(ctx, `update conversations set blocked=p.status='terminal',wake=p.eligible,gap_since=null,serviced=clock_timestamp() from processing p where conversations.tenant=$1 and id=$2 and p.tenant=$1 and p.conversation=$2 and p.pos=$3`, t, id, pos)
	return e
}
