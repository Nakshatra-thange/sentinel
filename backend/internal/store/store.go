package store

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"sentinel/internal/core"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed 001.sql
var schema string

//go:embed 002.sql
var phaseTwo string

//go:embed 003.sql
var phaseThree string

//go:embed 004.sql
var phaseFour string
var Conflict = errors.New("conflict")
var Expired = errors.New("expired")
var Invalid = errors.New("invalid")
var Missing = pgx.ErrNoRows

type DB struct {
	*pgxpool.Pool
	Cfg core.Config
	// No production caller installs a hook.
	Hook       func(string) error
	ops        counters4
	lastTenant atomic.Pointer[string]
	Queries    atomic.Int64
	Observe    func(string, time.Duration)
}

func (d *DB) hit(point string) error {
	if d.Hook != nil {
		return d.Hook(point)
	}
	return nil
}
func Open(ctx context.Context, c core.Config) (*DB, error) {
	p, e := pgxpool.ParseConfig(c.URL)
	if e != nil {
		return nil, e
	}
	p.MaxConns = int32(c.Pool)
	p.ConnConfig.ConnectTimeout = c.Connect
	p.ConnConfig.RuntimeParams["synchronous_commit"] = "on"
	d := &DB{Cfg: c}
	p.ConnConfig.Tracer = d
	pool, e := pgxpool.NewWithConfig(ctx, p)
	if e != nil {
		return nil, e
	}
	d.Pool = pool
	return d, nil
}
func (d *DB) Migrate(ctx context.Context) error {
	return pgx.BeginFunc(ctx, d.Pool, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, "select pg_advisory_xact_lock(931401)"); e != nil {
			return e
		}
		if _, e := tx.Exec(ctx, schema); e != nil {
			return e
		}
		var installed bool
		if e := tx.QueryRow(ctx, "select to_regclass(current_schema()||'.phase2') is not null").Scan(&installed); e != nil {
			return e
		}
		if !installed {
			if _, e := tx.Exec(ctx, phaseTwo); e != nil {
				return e
			}
		}
		if e := tx.QueryRow(ctx, "select to_regclass(current_schema()||'.jobs') is not null").Scan(&installed); e != nil {
			return e
		}
		if !installed {
			if _, e := tx.Exec(ctx, phaseThree); e != nil {
				return e
			}
		}
		if e := tx.QueryRow(ctx, "select to_regclass(current_schema()||'.replay_changes') is not null").Scan(&installed); e != nil || installed {
			return e
		}
		_, e := tx.Exec(ctx, phaseFour)
		return e
	})
}
func (d *DB) Ready(ctx context.Context) error {
	var v int
	return d.QueryRow(ctx, "select version from sentinel_schema where version=1 and not exists(select 1 from replay_changes where false) and not exists(select 1 from jobs where false) and exists(select 1 from phase2 where version=2) and (select count(*) from sentinel_schema)=1 and not pg_is_in_recovery() and current_setting('transaction_read_only')='off' and not exists(select c.checkpoint,j.body,p.status,t.digest from conversations c,journal j,processing p,tenants t where false)").Scan(&v)
}
func Tenant(n int) string { return "00000000-0000-4000-8000-" + fmt.Sprintf("%012d", n+1) }
func (d *DB) Seed(ctx context.Context) error {
	return pgx.BeginFunc(ctx, d.Pool, func(tx pgx.Tx) error {
		for i, k := range d.Cfg.Keys {
			h := sha256.Sum256([]byte(k))
			_, e := tx.Exec(ctx, "insert into tenants values($1,$2) on conflict(tenant) do update set digest=excluded.digest", Tenant(i), h[:])
			if e != nil {
				return e
			}
		}
		return nil
	})
}
func (d *DB) Auth(ctx context.Context, k string) (string, error) {
	h := sha256.Sum256([]byte(k))
	var t string
	e := d.QueryRow(ctx, "select tenant::text from tenants where digest=$1", h[:]).Scan(&t)
	return t, e
}

type Conversation struct {
	Tenant     string     `json:"tenant_id"`
	ID         string     `json:"conversation_id"`
	State      string     `json:"state"`
	Health     string     `json:"processing_health"`
	Created    time.Time  `json:"created_at"`
	Started    *time.Time `json:"started_at"`
	Ended      *time.Time `json:"ended_at"`
	Checkpoint int64      `json:"checkpoint"`
	Processed  int64      `json:"processed"`
	Pending    int64      `json:"pending"`
	core.Create
}

func (d *DB) Get(ctx context.Context, t, id string) (Conversation, error) {
	var c Conversation
	e := d.QueryRow(ctx, `select tenant::text,id::text,lifecycle,case when blocked then 'BLOCKED' when gap_since is not null then
case when clock_timestamp()-gap_since>=interval '2 seconds' then 'GAP' else 'BUFFERING' end
when exists(select 1 from processing p where p.tenant=c.tenant and p.conversation=c.id and status='retry') then 'RETRY' else 'OK' end,
created_at,started,ended,checkpoint,processed,accepted-processed,spec from conversations c where tenant=$1 and id=$2`, t, id).Scan(&c.Tenant, &c.ID, &c.State, &c.Health, &c.Created, &c.Started, &c.Ended, &c.Checkpoint, &c.Processed, &c.Pending, &c.Create)
	return c, e
}
func (d *DB) Create(ctx context.Context, t, key string, s core.Create) (Conversation, error) {
	c := Conversation{Tenant: t, ID: uuid.NewString(), Create: s, State: "CREATED", Health: "OK"}
	e := pgx.BeginFunc(ctx, d.Pool, func(tx pgx.Tx) error {
		if e := lockTenant(ctx, tx, t); e != nil {
			return e
		}
		fresh := c.ID
		err := tx.QueryRow(ctx, `insert into conversations(tenant,id,request_key,spec,detection,inference_config) values($1,$2,$3,$4,$5,case when $5='deterministic' then null else $6 end)
on conflict(tenant,request_key) do update set request_key=excluded.request_key where conversations.spec=excluded.spec returning id::text,created_at`, t, c.ID, key, s, mode(), revision()).Scan(&c.ID, &c.Created)
		if err != nil || fresh != c.ID {
			return err
		}
		_, err = tx.Exec(ctx, `insert into pins select a.tenant,$2,a.code,a.version from active_policy a join policies p using(tenant,code,version) where a.tenant=$1 and p.config->>'category'=any($3::text[])`, t, c.ID, s.Categories)
		return err
	})
	if errors.Is(e, Missing) {
		e = Conflict
	}
	return c, e
}

type Receipt struct {
	ID       string    `json:"event_id"`
	Position int64     `json:"position"`
	Received time.Time `json:"received_at"`
}

func (d *DB) Accept(ctx context.Context, a core.Event) (Receipt, error) {
	began := time.Now()
	duplicate := false
	r := Receipt{ID: a.ID}
	e := pgx.BeginFunc(ctx, d.Pool, func(tx pgx.Tx) error {
		var s core.Create
		var n, done int64
		var end *int64
		t, id := a.Tenant, a.Conversation
		if e := tx.QueryRow(ctx, "select spec,accepted,processed,end_seq from conversations where tenant=$1 and id=$2 for update", t, id).Scan(&s, &n, &done, &end); e != nil {
			return e
		}
		var same bool
		e := tx.QueryRow(ctx, "select pos,received,body=$3::jsonb from journal where tenant=$1 and event=$2", t, a.ID, a).Scan(&r.Position, &r.Received, &same)
		if e == nil {
			duplicate = true
			if !same {
				return Conflict
			}
			return nil
		}
		if !errors.Is(e, Missing) {
			return e
		}
		if a.Source != s.Source {
			return Invalid
		}
		if a.Kind == "conversation.started" {
			var p core.Start
			if !core.Decode(a.Payload, &p) || !slices.Equal(p.Participants, s.Participants) {
				return Invalid
			}
		}
		if strings.HasPrefix(a.Kind, "transcript.") {
			p, ok := a.Transcript()
			if !ok || !slices.Contains(s.Participants, core.Participant{ID: p.Speaker, Role: p.Role}) {
				return Invalid
			}
		}
		if end != nil && a.Seq > *end {
			switch a.Kind {
			case "transcript.corrected", "conversation.progress":
			case "transcript.finalized":
				p, _ := a.Transcript()
				var known bool
				if e = tx.QueryRow(ctx, `select exists(select 1 from journal where tenant=$1 and conversation=$2 and seq<$3 and body->>'event_type' in ('transcript.partial','transcript.revised') and body#>>'{payload,utterance_id}'=$4)`, t, id, *end, p.ID).Scan(&known); e != nil {
					return e
				}
				if !known {
					return Conflict
				}
			default:
				return Conflict
			}
		}
		if a.Seq > done+129 {
			return Conflict
		}
		if end != nil {
			var expired bool
			if e = tx.QueryRow(ctx, "select received+interval '24 hours'<clock_timestamp() from journal where tenant=$1 and conversation=$2 and seq=$3", t, id, *end).Scan(&expired); e != nil {
				return e
			}
			if expired {
				return Expired
			}
		}
		if a.Kind == "conversation.ended" {
			var higher bool
			if e = tx.QueryRow(ctx, "select exists(select 1 from journal where tenant=$1 and conversation=$2 and seq>$3)", t, id, a.Seq).Scan(&higher); e != nil {
				return e
			}
			if end != nil || higher {
				return Conflict
			}
			end = &a.Seq
		}
		e = tx.QueryRow(ctx, "insert into journal(tenant,conversation,pos,event,seq,body) values($1,$2,$3,$4,$5,$6) on conflict do nothing returning pos,received", t, id, n+1, a.ID, a.Seq, a).Scan(&r.Position, &r.Received)
		if errors.Is(e, Missing) {
			return Conflict
		}
		if e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "insert into processing(tenant,conversation,pos) values($1,$2,$3)", t, id, n+1); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "update conversations set accepted=$3,end_seq=$4,wake=case when gap_since is not null or accepted=processed then null else wake end where tenant=$1 and id=$2", t, id, n+1, end); e != nil {
			return e
		}
		return d.hit("before_accept")
	})
	if e == nil {
		e = d.hit("after_accept")
	}
	if e == nil {
		if duplicate {
			d.Count4(a.Tenant, "duplicate_total", 1)
		}
		Trace4("journal_commit", a.Tenant, a.Conversation, r.Position, "", began)
	} else {
		d.Count4(a.Tenant, "rejected_total", 1)
	}
	d.Count4(a.Tenant, "accept_us_sum", time.Since(began).Microseconds())
	return r, e
}

type Item struct {
	Receipt
	Body     json.RawMessage `json:"body"`
	Status   string          `json:"status"`
	Attempts int             `json:"attempts"`
	Reason   *string         `json:"reason"`
}

func (d *DB) List(ctx context.Context, t, id string, after int64, limit int) ([]Item, error) {
	if _, e := d.Get(ctx, t, id); e != nil {
		return nil, e
	}
	rows, e := d.Query(ctx, `select j.event::text,pos,received,body,status,attempts,reason from journal j join processing using(tenant,conversation,pos) where tenant=$1 and conversation=$2 and pos>$3 order by pos limit $4`, t, id, after, limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Item{}
	for rows.Next() {
		var x Item
		if e = rows.Scan(&x.ID, &x.Position, &x.Received, &x.Body, &x.Status, &x.Attempts, &x.Reason); e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (d *DB) observe(stage string, start time.Time) {
	if d.Observe != nil {
		d.Observe(stage, time.Since(start))
	}
}

func (d *DB) TraceQueryStart(ctx context.Context, _ *pgx.Conn, q pgx.TraceQueryStartData) context.Context {
	d.Queries.Add(1)
	if d.Observe != nil {
		name := "other"
		sql := strings.ToLower(q.SQL)
		for _, k := range []string{"from pins", "from evidence", "into evidence", "into invalidations", "into revisions", "into delivery", "into jobs", "from jobs", "from obligations", "from conversations", "update conversations", "update processing", "into decisions", "into transitions", "from journal", "commit", "begin"} {
			if strings.Contains(sql, k) {
				name = k
				break
			}
		}
		return context.WithValue(ctx, queryKey{}, querySpan{name, time.Now()})
	}
	return ctx
}

type queryKey struct{}
type querySpan struct {
	name  string
	start time.Time
}

func (d *DB) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	if span, ok := ctx.Value(queryKey{}).(querySpan); ok {
		d.observe("sql_"+strings.ReplaceAll(span.name, " ", "_"), span.start)
	}
}
