package integration

import (
	"fmt"
	"github.com/google/uuid"
	"sentinel/internal/core"
	"sentinel/internal/engine"
	"sentinel/internal/store"
	"sentinel/internal/workload"
	"slices"
	"sync"
	"testing"
	"time"
)

func stamp(s int) string { return time.Date(2042, 1, 1, 0, 0, s, 0, time.UTC).Format(time.RFC3339) }
func (f *fixture) newCall(t *testing.T, i int) store.Conversation {
	spec := workload.Fixture(f.r)
	spec.Categories = []string{"support", "insurance", "finance"}
	spec.Participants = append(spec.Participants, core.Participant{ID: workload.ID(f.r), Role: "customer"}, core.Participant{ID: workload.ID(f.r), Role: "unknown"})
	c, e := f.Create(f.ctx, store.Tenant(i), uuid.NewString(), spec)
	must(t, e)
	return c
}
func event(c store.Conversation, n int, kind string, at int, v any) core.Event {
	return core.Event{ID: uuid.NewString(), Conversation: c.ID, Tenant: c.Tenant, Source: c.Source, Version: 1, Kind: kind, Seq: int64(n), At: stamp(at), Payload: workload.Body(v)}
}
func start(c store.Conversation) core.Event {
	return event(c, 1, "conversation.started", 0, core.Start{Participants: c.Participants})
}
func progress(c store.Conversation, n, s int) core.Event {
	return event(c, n, "conversation.progress", s, core.Progress{Through: stamp(s)})
}
func finish(c store.Conversation, n, s int) core.Event {
	return event(c, n, "conversation.ended", s, core.End{Through: stamp(s), Reason: "normal"})
}
func say(c store.Conversation, n, s int, u string, rev int, kind string, who int, text string) core.Event {
	p := core.Speech{ID: u, Rev: rev, Speaker: c.Participants[who].ID, Role: c.Participants[who].Role, Text: text, Start: stamp(s), End: stamp(s), Lang: "mixed"}
	var payload any = p
	if kind == "corrected" {
		payload = core.Correction{Speech: p, Replaces: rev - 1, Reason: "synthetic review"}
	}
	return event(c, n, "transcript."+kind, max(n, s), payload)
}
func (f *fixture) apply(t *testing.T, a core.Event) {
	t.Helper()
	if !a.Valid() {
		t.Fatalf("invalid input %s", a.Kind)
	}
	_, e := f.Accept(f.ctx, a)
	must(t, e)
	ok, e := f.Step(f.ctx)
	must(t, e)
	if !ok {
		t.Fatal("not applied")
	}
}
func (f *fixture) due(t *testing.T) {
	_, e := f.Exec(f.ctx, "update obligations set eligible=clock_timestamp() where fired is null")
	must(t, e)
}
func (f *fixture) tick(t *testing.T) {
	f.due(t)
	ok, e := f.Step(f.ctx)
	must(t, e)
	if !ok {
		t.Fatal("missing timer")
	}
}
func (f *fixture) history(t *testing.T, c store.Conversation, code, want string) {
	t.Helper()
	var got string
	must(t, f.QueryRow(f.ctx, "select coalesce(string_agg(left(current_state,1),'' order by ordinal),'') from transitions where tenant=$1 and conversation=$2 and code=$3", c.Tenant, c.ID, code).Scan(&got))
	if got != want {
		t.Fatalf("%s history=%q want %q", code, got, want)
	}
}
func TestPhase2Acceptance(t *testing.T) {
	f := setup(t)
	if f.Cfg.Workers < 4 {
		t.Fatal("requires four workers")
	}
	must(t, f.Policies(f.ctx))
	// Independent expected histories per cohort. No reducer or detector generates the oracle.
	manifest := [][4]string{{"PR", "", "", ""}, {"PRC", "C", "C", "C"}, {"PRC", "", "", "C"}, {"PR", "I", "I", "I"}}
	var calls []store.Conversation
	for i := range 40 {
		if i == 20 {
			for j := range 2 {
				p := engine.Catalog()[0]
				p.Version = 2
				p.Severity = "medium"
				must(t, f.Publish(f.ctx, store.Tenant(j), p))
				must(t, f.Activate(f.ctx, store.Tenant(j), "I1", 2, 1))
			}
		}
		calls = append(calls, f.newCall(t, (i/4)%2))
	}
	samples := map[string][]int64{}
	var measurements sync.Mutex
	f.Observe = func(stage string, d time.Duration) {
		measurements.Lock()
		defer measurements.Unlock()
		samples[stage] = append(samples[stage], d.Nanoseconds())
	}
	stop := f.workers(t)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var latencies []int64
	retries := 0
	begin := time.Now()
	for w := range 8 {
		wg.Go(func() {
			for i := w; i < 40; i += 8 {
				c := calls[i]
				g := i % 4
				u := uuid.NewString()
				cov := 70
				if g == 3 {
					cov = 1
				}
				events := []core.Event{start(c), progress(c, 2, cov), say(c, 3, 3, u, 1, "partial", 0, "Your returns are guaranteed"), say(c, 4, 3, u, 2, "revised", 0, "Your returns are not guaranteed"), say(c, 5, 3, u, 3, "finalized", 0, "No guarantee")}
				correction := "No guarantee"
				if g == 1 || g == 2 {
					correction = "Return toh pakka hai, sir"
				}
				events = append(events, say(c, 6, 3, u, 4, "corrected", 0, correction))
				for n := 7; n <= 24; n++ {
					text := "Thank you"
					s := n
					switch n {
					case 7:
						if g == 0 || g == 2 {
							text = "Identity verified"
						}
					case 8:
						text = "Your balance is [amount]"
					case 9:
						text = "Verification complete"
					case 10:
						if g == 0 || g == 2 {
							text = "We record this call"
						}
					case 11:
						s = 60
						if g == 0 {
							text = "Case reference [case]"
						}
					}
					events = append(events, say(c, n, s, uuid.NewString(), 1, "finalized", 0, text))
				}
				events = append(events, finish(c, 25, 70))
				url := f.url + "/v1/conversations/" + c.ID + "/events"
				for j, a := range events {
					post := func() (store.Receipt, error) {
						var v store.Receipt
						e := workload.Call(f.ctx, "POST", url, f.Cfg.Keys[(i/4)%2], "", a, 202, &v)
						return v, e
					}
					at := time.Now()
					v, e := post()
					us := time.Since(at).Microseconds()
					if e != nil || v.ID != a.ID {
						t.Errorf("admission %v", e)
						return
					}
					duplicate := j < 2 || j == 2 && i < 20
					if duplicate {
						b, e := post()
						if e != nil || b != v {
							t.Errorf("retry %v", e)
							return
						}
					}
					mu.Lock()
					latencies = append(latencies, us)
					if duplicate {
						retries++
					}
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	if t.Failed() {
		return
	}
	submit := time.Since(begin)
	pending := f.count(t, "processing where status<>'done'")
	f.wait(t, func() bool { return f.count(t, "processing where status='done'") == 1000 })
	duration := time.Since(begin)
	f.due(t)
	f.wait(t, func() bool { return f.count(t, "obligations where fired is not null") == 80 })
	stop()
	if retries != 100 || len(latencies) != 1000 {
		t.Fatal("submissions")
	}
	for i, c := range calls {
		for j, code := range []string{"I1", "F1", "I2", "S2"} {
			h := manifest[i%4][j]
			f.history(t, c, code, h)
			if h != "" && f.count(t, "alerts where tenant=$1 and conversation=$2 and code=$3 and left(state,1)=$4 and ordinal=$5", c.Tenant, c.ID, code, h[len(h)-1:], len(h)) != 1 {
				t.Fatal("state", i, code)
			}
			if j >= 2 {
				want := map[string]string{"": "SATISFIED", "C": "VIOLATED", "I": "INDETERMINATE"}[h]
				if f.count(t, "obligations where tenant=$1 and conversation=$2 and code=$3 and state=$4", c.Tenant, c.ID, code, want) != 1 {
					t.Fatal(i, code, want)
				}
			}
		}
		if f.count(t, "pins where tenant=$1 and conversation=$2 and code='I1' and version=$3", c.Tenant, c.ID, 1+i/20) != 1 || f.count(t, "heads join revisions using(tenant,conversation,pos,utterance) where tenant=$1 and conversation=$2 and final and ((pos=6 and revision=4) or (pos between 7 and 24 and revision=1))", c.Tenant, c.ID) != 19 {
			t.Fatal("bad head or pin", i)
		}
	}
	for table, want := range map[string]int{"journal": 1000, "processing where status='done' and attempts=1": 1000, "processing where status='terminal'": 0, "conversations where processed=25 and checkpoint=25 and not blocked": 40, "heads": 760, "revisions": 880, "invalidations": 120, "evidence": 7040, "evidence join invalidations using(tenant,conversation,pos)": 960, "alerts": 110, "transitions": 170, "alerts where state='CONFIRMED'": 60, "alerts where state='RETRACTED'": 20, "alerts where state='INDETERMINATE'": 30, "obligations": 80, "decision_evidence join invalidations using(tenant,conversation,pos) where code='I1'": 120, "decision_evidence join invalidations using(tenant,conversation,pos) join transitions using(tenant,conversation,code,n) where code='I1'": 80} {
		if got := f.count(t, table); got != want {
			t.Errorf("%s=%d want %d", table, got, want)
		}
	}
	for i := range 2 {
		if f.count(t, "journal where tenant=$1 and body->>'tenant_id'=$1::uuid::text", store.Tenant(i)) != 500 {
			t.Fatal("tenant isolation")
		}
	}
	for name, data := range samples {
		slices.Sort(data)
		n := len(data)
		t.Logf("%s n=%d ns %d/%d/%d", name, n, data[(n*50-1)/100], data[(n*95-1)/100], data[(n*99-1)/100])
	}
	slices.Sort(latencies)
	t.Logf("1000 unique, %d retries, pending after POST %d, submit %v, drain %v, throughput %.1f/s, http_us %d/%d/%d", retries, pending, submit, duration, 1000/duration.Seconds(), latencies[499], latencies[949], latencies[989])
	for _, metric := range []struct{ name, expr, from string }{
		{"fold", "duration_us", "processing"}, {"correction", "duration_us", "processing where pos=6"}, {"lateness", "extract(epoch from fired-eligible)*1000000", "obligations"},
		{"receipt", "extract(epoch from finished-received)*1000000", "journal join processing using(tenant,conversation,pos)"},
		{"commit", "extract(epoch from pg_xact_commit_timestamp(p.xmin)-pg_xact_commit_timestamp(j.xmin))*1000000", "journal j join processing p using(tenant,conversation,pos)"},
	} {
		var tracking bool
		must(t, f.QueryRow(f.ctx, "select current_setting('track_commit_timestamp')='on'").Scan(&tracking))
		if metric.name == "commit" && !tracking {
			continue
		}
		var n int
		var values string
		must(t, f.QueryRow(f.ctx, fmt.Sprintf("select count(*),percentile_disc(array[.5,.95,.99]) within group(order by round(%s))::text from %s", metric.expr, metric.from)).Scan(&n, &values))
		t.Log(metric.name, n, values)
	}
}
