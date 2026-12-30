package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"io"
	"math"
	"net/http"
	"os"
	"sentinel/internal/core"
	"sentinel/internal/engine"
	"slices"
	"strings"
	"time"
)

const modelRev = "8adb042d524ecd5c26d3e3ba0e3fbcf7e2d0864c@fp32-v2"
const modelID = "MoritzLaurer/mDeBERTa-v3-base-mnli-xnli"

func mode() string {
	m := os.Getenv("DETECTION")
	if m == "" {
		return "deterministic"
	}
	return m
}

const gemini = "gemini-3.1-flash-lite"

const guardConfig = "guard32"

func inferenceMode() string {
	if m := os.Getenv("INFERENCE_MODE"); m == "targeted" || m == "reviewed" {
		return m
	}
	if os.Getenv("INFERENCE_MODE") == "multiview" {
		return "multiview"
	}
	if os.Getenv("INFERENCE_MODE") == "gemini" {
		return "gemini"
	}
	if os.Getenv("INFERENCE_MODE") == "fixture" {
		return "fixture"
	}
	return "local_model"
}
func revision() string {
	if m := inferenceMode(); m == "targeted" || m == "reviewed" {
		return strings.Split(modelRev, "@")[0] + "@" + guardConfig + "-" + m
	}
	if inferenceMode() == "multiview" {
		return strings.Split(modelRev, "@")[0] + "@views31"
	}
	if inferenceMode() == "gemini" {
		return gemini + "@p31"
	}
	if inferenceMode() == "fixture" {
		return "fixture-v1"
	}
	return modelRev
}
func modelName() string {
	if inferenceMode() == "gemini" {
		return gemini
	}
	if inferenceMode() == "fixture" {
		return "synthetic"
	}
	return modelID
}

type Job struct {
	Context                                     string
	Tenant, Conversation, ID, Code, Fingerprint string
	Pos                                         int64
	Version, Generation                         int
	Speech                                      core.Speech
}
type Result struct {
	Evidence    string    `json:"evidence,omitempty"`
	Reason      string    `json:"reason,omitempty"`
	Exception   string    `json:"exception,omitempty"`
	Input       int       `json:"input_tokens,omitempty"`
	Output      int       `json:"output_tokens,omitempty"`
	Reused      bool      `json:"reused,omitempty"`
	Mode        string    `json:"inference_mode"`
	Schema      int       `json:"schema_version"`
	ID          string    `json:"job_id"`
	Generation  int       `json:"generation"`
	Fingerprint string    `json:"fingerprint"`
	Model       string    `json:"model_id"`
	Revision    string    `json:"model_revision"`
	Label       string    `json:"result"`
	Scores      []float64 `json:"scores"`
	Duration    float64   `json:"duration_ms"`
}

func (j Job) valid(r Result) bool {
	if r.Schema != 1 || r.ID != j.ID || r.Generation != j.Generation || r.Fingerprint != j.Fingerprint || r.Mode != inferenceMode() || r.Model != modelName() || r.Revision != revision() || math.IsNaN(r.Duration) || math.IsInf(r.Duration, 0) || r.Duration < 0 {
		return false
	}
	if r.Label != "MATCH" && r.Label != "NO_MATCH" && r.Label != engine.I {
		return false
	}
	if r.Mode == "gemini" {
		return !r.Reused && len(r.Scores) == 0 && r.Input > 0 && r.Output > 0 && strings.TrimSpace(r.Evidence) != "" && strings.Contains(j.Speech.Text, r.Evidence) && strings.TrimSpace(r.Reason) != "" && len([]rune(r.Reason)) <= 240 && slices.Contains([]string{"none", "negation", "quotation", "question", "secure_entry", "other"}, r.Exception) && (r.Label != "MATCH" || r.Exception == "none")
	}
	if len(r.Scores) == 0 {
		return r.Label == engine.I
	}
	if len(r.Scores) != 3 {
		return false
	}
	sum := 0.
	for _, v := range r.Scores {
		if v < 0 || v > 1 {
			return false
		}
		sum += v
	}
	want := engine.I
	if r.Scores[0] >= .65 {
		want = "MATCH"
	} else if r.Scores[0] <= .20 {
		want = "NO_MATCH"
	}
	return want == r.Label && sum > .999 && sum < 1.001
}
func (f *fold) schedule(s core.Speech, ps []engine.Policy, m, kind, config string) error {
	defer f.db.observe("schedule", time.Now())
	if e := f.exec(`update jobs set state='superseded' where tenant=$1 and conversation=$2 and state in ('pending','retry','running') and pos in(select pos from invalidations where tenant=$1 and conversation=$2 and successor=$3)`, f.pos); e != nil {
		return e
	}
	if slices.ContainsFunc(ps, func(p engine.Policy) bool { return p.Code == "F2" }) {
		if e := f.exec(`insert into neighbors select $1,$2,$3,(select utterance from neighbors where tenant=$1 and conversation=$2 order by seq desc limit 1),seq from journal where tenant=$1 and conversation=$2 and pos=$4 on conflict do nothing`, s.ID, f.pos); e != nil {
			return e
		}
		if e := f.exec(`update jobs set state='superseded' where tenant=$1 and conversation=$2 and state in ('pending','retry','running') and dependency in(select pos from invalidations where tenant=$1 and conversation=$2 and successor=$3)`, f.pos); e != nil {
			return e
		}
	}
	for _, p := range ps {
		if p.Type != "instant" || p.Context != "" {
			continue
		}
		var dep *int64
		if p.Code == "F2" {
			var successor *int64
			if e := f.row(`select (select h.pos from neighbors n join heads h on h.tenant=n.tenant and h.conversation=n.conversation and h.utterance=n.previous where n.tenant=$1 and n.conversation=$2 and n.utterance=$3),
 (select h.pos from neighbors n join heads h using(tenant,conversation,utterance) join revisions r using(tenant,conversation,utterance,pos) where n.tenant=$1 and n.conversation=$2 and n.previous=$3 and r.final and r.speech->>'role'='agent')`, s.ID).Scan(&dep, &successor); e != nil {
				return e
			}
			if successor != nil {
				if e := f.enqueue(*successor, p, m, config, &f.pos); e != nil {
					return e
				}
				var u string
				var fact engine.Fact
				if e := f.row("select utterance::text,fact from heads join evidence using(tenant,conversation,pos) where tenant=$1 and conversation=$2 and pos=$3 and code='F2'", *successor).Scan(&u, &fact); e != nil {
					return e
				}
				if m != "hybrid" || fact.Result != "MATCH" {
					if e := f.record(p, u, engine.Decision{State: engine.I, Reason: "context replaced", Refs: []int64{*successor}}, "", nil, true); e != nil {
						return e
					}
				}
			}
		}
		if s.Role == "agent" && (kind == "transcript.finalized" || kind == "transcript.corrected") {
			if e := f.enqueue(f.pos, p, m, config, dep); e != nil {
				return e
			}
		}
	}
	return f.db.hit("jobs_written")
}
func (d *DB) Claim(ctx context.Context) (Job, error) {
	began := time.Now()
	var j Job
	cursor := "00000000-0000-0000-0000-000000000000"
	if v := d.lastTenant.Load(); v != nil {
		cursor = *v
	}
	e := d.QueryRow(ctx, `with candidate as (select tenant,conversation,id from jobs where model=$1 and state in ('pending','retry','running') and ready<=clock_timestamp() order by (tenant <= $2::uuid),tenant,ready,created,id limit 1 for update skip locked),
 claimed as (update jobs j set state='running',claimed=clock_timestamp(),generation=generation+1,ready=clock_timestamp()+case when $1 like 'gemini-%' then interval '25 seconds' else interval '10 seconds' end from candidate c where j.tenant=c.tenant and j.conversation=c.conversation and j.id=c.id returning j.*)
 select tenant::text,conversation::text,id::text,code,fingerprint,pos,version,generation,speech,coalesce((select left(r.speech->>'text',256) from revisions r where r.tenant=claimed.tenant and r.conversation=claimed.conversation and r.pos=claimed.dependency),'') from claimed join revisions using(tenant,conversation,pos)`, revision(), cursor).Scan(&j.Tenant, &j.Conversation, &j.ID, &j.Code, &j.Fingerprint, &j.Pos, &j.Version, &j.Generation, &j.Speech, &j.Context)
	if e == nil {
		Trace4("claim", j.Tenant, j.Conversation, j.Pos, j.Fingerprint, began)
		tenant := j.Tenant
		d.lastTenant.Store(&tenant)
	}
	return j, e
}
func (j Job) Call(ctx context.Context) (Result, error) {
	defer Trace4("model_request", j.Tenant, j.Conversation, j.Pos, j.Fingerprint, time.Now())
	var r Result
	r.Duration = -1
	b, e := json.Marshal(map[string]any{"schema_version": 1, "configuration": revision(), "language": j.Speech.Lang, "context": j.Context, "tenant_id": j.Tenant, "conversation_id": j.Conversation, "job_id": j.ID, "generation": j.Generation, "fingerprint": j.Fingerprint, "policy": j.Code, "version": j.Version, "utterance_id": j.Speech.ID, "revision": j.Speech.Rev, "role": j.Speech.Role, "text": j.Speech.Text})
	if e != nil {
		return r, e
	}
	url := "http://127.0.0.1:18082/v1/infer"
	if inferenceMode() == "gemini" {
		url = "http://127.0.0.1:18085/v1/infer"
	}
	req, e := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
	if e != nil {
		return r, e
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv("INFERENCE_KEY"))
	req.Header.Set("Content-Type", "application/json")
	timeout := 5 * time.Second
	if inferenceMode() == "gemini" {
		timeout = 20 * time.Second
	}
	cl := http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := cl.Do(req)
	if e != nil {
		return r, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 && inferenceMode() == "gemini" {
		return Result{}, fmt.Errorf("provider status %d: %w", res.StatusCode, map[bool]error{true: Retry, false: Invalid}[res.StatusCode == 429 || res.StatusCode >= 500])
	}
	if res.StatusCode == 429 || res.StatusCode >= 500 {
		return r, Retry
	}
	body, e := io.ReadAll(io.LimitReader(res.Body, 8193))
	if e != nil {
		return r, e
	}
	if res.StatusCode != 200 || len(body) > 8192 || !core.Decode(body, &r) || !j.valid(r) {
		return Result{}, Invalid
	}
	return r, nil
}
func (d *DB) Complete(ctx context.Context, j Job, r Result, failure error) error {
	return pgx.BeginFunc(ctx, d.Pool, func(tx pgx.Tx) error {
		f := fold{ctx: ctx, tx: tx, db: d, t: j.Tenant, id: j.Conversation, pos: j.Pos}
		lockStart := time.Now()
		var m, config string
		if e := f.row("select detection,inference_config from conversations where tenant=$1 and id=$2 for update").Scan(&m, &config); e != nil {
			return e
		}
		d.observe("result_lock", lockStart)
		var dep *int64
		var current bool
		var p engine.Policy
		var fact engine.Fact
		if e := f.row(`select j.state='running' and j.ready>clock_timestamp() and j.generation=$4 and j.fingerprint=$5 and j.model=$6 and h.pos is not null and (j.dependency is null or exists(select from heads x where x.tenant=j.tenant and x.conversation=j.conversation and x.pos=j.dependency)),p.config,e.fact,j.dependency from jobs j join pins using(tenant,conversation,code,version) join policies p using(tenant,code,version) join evidence e using(tenant,conversation,pos,code,version) left join heads h using(tenant,conversation,pos) where j.tenant=$1 and j.conversation=$2 and j.id=$3 and j.pos=$7 and j.code=$8 and j.version=$9 for update of j`, j.ID, j.Generation, j.Fingerprint, revision(), j.Pos, j.Code, j.Version).Scan(&current, &p, &fact, &dep); e != nil {
			return e
		}
		review := strings.HasSuffix(config, "@guard32-reviewed") && inferenceMode() == "gemini"
		if config != revision() && !review {
			return Invalid
		}
		if failure == nil && !j.valid(r) {
			return Invalid
		}
		reason := "accepted"
		if !current {
			reason = "obsolete"
		} else if errors.Is(failure, Invalid) {
			reason = "invalid"
		} else if failure != nil {
			reason = "unavailable"
		}
		Trace4("validation_"+reason, j.Tenant, j.Conversation, j.Pos, j.Fingerprint, lockStart)
		tag, e := tx.Exec(ctx, "insert into outputs(tenant,conversation,id,generation,accepted,body,disposition) values($1,$2,$3,$4,$5,$6,$7) on conflict do nothing", f.t, f.id, j.ID, j.Generation, current && failure == nil, r, reason)
		if e != nil || !current || tag.RowsAffected() == 0 {
			return e
		}
		if e = d.hit("output_written"); e != nil {
			return e
		}
		state := "accepted"
		if failure != nil {
			if j.Generation < 3 && !errors.Is(failure, Invalid) {
				return f.exec("update jobs set state='retry',failure='unavailable',ready=clock_timestamp()+$4::int*interval '250 milliseconds' where tenant=$1 and conversation=$2 and id=$3", j.ID, j.Generation)
			}
			state = "failed"
			r.Label = engine.I
		}
		if e = f.exec("update jobs set state=$4,failure=nullif($5,'accepted') where tenant=$1 and conversation=$2 and id=$3", j.ID, state, reason); e != nil {
			return e
		}
		var anchor string
		if e = f.row("select utterance::text from heads where tenant=$1 and conversation=$2 and pos=$3", j.Pos).Scan(&anchor); e != nil {
			return e
		}
		next := engine.I
		if r.Label == "MATCH" || m == "hybrid" && fact.Result == "MATCH" {
			next = engine.C
		} else if r.Label == "NO_MATCH" {
			next = engine.R
		}
		if m == "hybrid" && fact.Exception != "" && r.Label == "MATCH" {
			next = engine.I
		}
		if strings.Contains(config, "@guard32-") && m == "hybrid" {
			local := engine.Local32(fact, r.Label)
			if review {
				local = engine.FuseReview(fact, "", r.Label, true)
			} else if strings.HasSuffix(config, "-reviewed") && engine.ReviewRouting(fact, local, j.Speech.Text, j.Pos%5 == 0) {
				if e = f.enqueue(j.Pos, p, m, gemini+"@p31", dep); e != nil {
					return e
				}
				if e = f.exec("insert into delivery(tenant,conversation,kind,body) values($1,$2,'review.queued',jsonb_build_object('local_job',$3::text))", j.ID); e != nil {
					return e
				}
			}
			next = map[string]string{"MATCH": engine.C, "NO_MATCH": engine.R, engine.I: engine.I}[local]
		}
		decision := engine.Decision{State: next, Reason: fmt.Sprintf("%s %s %s %s job=%s", m, state, fact.Result, r.Label, j.ID), Refs: []int64{j.Pos}}
		if dep != nil {
			decision.Refs = append(decision.Refs, *dep)
		}
		if e = f.record(p, anchor, decision, "", nil, true); e != nil {
			return e
		}
		return f.exec("insert into delivery(tenant,conversation,kind,body) values($1,$2,'inference.completed',jsonb_build_object('job',$3::text,'status',$4::text))", j.ID, state)
	})
}

// Only immutable classifier inputs are reusable. Never share a receipt or a decision.
type prediction struct {
	label  string
	scores []float64
	until  time.Time
}

func (j Job) cacheKey() [32]byte {
	b, _ := json.Marshal([]any{"schema-1", "raw-pair@fp32-v2", modelName(), j.Tenant, j.Code, j.Version, revision(), j.Speech.Role, j.Speech.Lang, j.Speech.Text, j.Context})
	return sha256.Sum256(b)
}
func (d *DB) Infer(ctx context.Context) {
	memo := make(map[[32]byte]prediction)
	reuse := inferenceMode() == "local_model" && os.Getenv("LOCAL_REUSE") == "1"

	for ctx.Err() == nil {
		claimStart := time.Now()
		j, e := d.Claim(ctx)
		d.observe("claim", claimStart)
		if e == nil {
			var r Result
			if j.Generation > 3 {
				e = Invalid
			} else {
				key := j.cacheKey()
				if hit, ok := memo[key]; reuse && ok && time.Now().Before(hit.until) {
					r = Result{Schema: 1, ID: j.ID, Generation: j.Generation, Fingerprint: j.Fingerprint, Mode: inferenceMode(), Model: modelName(), Revision: revision(), Label: hit.label, Scores: hit.scores, Reused: true}
				} else {
					start := time.Now()
					r, e = j.Call(ctx)
					d.observe("http", start)
					if reuse && e == nil {
						if len(memo) >= 1024 {
							clear(memo)
						}
						memo[key] = prediction{r.Label, r.Scores, time.Now().Add(2 * time.Minute)}
					}
				}
			}
			if d.Complete(ctx, j, r, e) == nil {
				continue
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(150 * time.Millisecond):
		}
	}
}

func (f *fold) enqueue(pos int64, p engine.Policy, m, config string, dep *int64) error {
	var previous int64
	if dep != nil {
		previous = *dep
	}
	fp := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s/%s/%d/%s/%d/%s/%s/%d/v1", f.t, f.id, pos, p.Code, p.Version, m, config, previous))))
	defer Trace4("schedule", f.t, f.id, pos, fp, time.Now())
	if e := f.exec("select pg_advisory_xact_lock(hashtextextended($1::text,31)) where $2::uuid is not null"); e != nil {
		return e
	}
	var full bool
	if e := f.row("select exists(select 1 from jobs where tenant=$1 and $2::uuid is not null and state in ('pending','running','retry') offset 4095)").Scan(&full); e != nil {
		return e
	}
	state := "pending"
	if full {
		state = "failed"
	}
	return f.exec(`insert into jobs(tenant,conversation,pos,code,version,id,model,fingerprint,dependency,state,failure) values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,case when $10='failed' then 'capacity' end) on conflict do nothing`, pos, p.Code, p.Version, uuid.NewString(), config, fp, dep, state)
}
