package integration

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"sentinel/internal/api"
	"sentinel/internal/core"
	"sentinel/internal/engine"
	"sentinel/internal/store"
	"sentinel/internal/workload"
	"strings"
	"sync"
	"testing"
	"time"
)

func semantic(t *testing.T) *fixture {
	t.Setenv("INFERENCE_MODE", "fixture")
	t.Setenv("DETECTION", "hybrid")
	f := setup(t)
	must(t, f.Policies(f.ctx))
	_, e := f.Exec(f.ctx, "delete from active_policy where code<>'F2'")
	must(t, e)
	return f
}
func answer(j store.Job) store.Result {
	return store.Result{Schema: 1, ID: j.ID, Generation: j.Generation, Fingerprint: j.Fingerprint, Mode: "fixture", Model: "synthetic", Revision: "fixture-v1", Label: "MATCH", Scores: []float64{1, 0, 0}}
}
func TestFences(t *testing.T) {
	f := semantic(t)
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	u := uuid.NewString()
	f.apply(t, say(c, 2, 2, u, 1, "finalized", 0, "hello"))
	j, e := f.Claim(f.ctx)
	must(t, e)
	f.apply(t, say(c, 3, 2, u, 2, "corrected", 0, "no"))
	must(t, f.Complete(f.ctx, j, answer(j), nil))
	j, e = f.Claim(f.ctx)
	must(t, e)
	_, e = f.Exec(f.ctx, "update jobs set ready=now() where state='running'")
	must(t, e)
	k, e := f.Claim(f.ctx)
	must(t, e)
	must(t, f.Complete(f.ctx, j, answer(j), nil))
	if f.count(t, "alerts") != 0 {
		t.Fatal("stale applied")
	}
	must(t, f.Complete(f.ctx, k, answer(k), nil))
	must(t, f.Complete(f.ctx, k, answer(k), nil))
	if f.count(t, "outputs where accepted") != 1 || f.count(t, "outputs where not accepted") != 2 {
		t.Fatal("fence")
	}
	checkReplay4(t, f, c)
}
func TestContextFence(t *testing.T) {
	f := semantic(t)
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	u := uuid.NewString()
	f.apply(t, say(c, 2, 2, u, 1, "finalized", 1, "verified"))
	f.apply(t, say(c, 3, 3, uuid.NewString(), 1, "finalized", 0, "can you read that"))
	j, e := f.Claim(f.ctx)
	must(t, e)
	f.apply(t, say(c, 4, 2, u, 2, "corrected", 1, "not verified"))
	must(t, f.Complete(f.ctx, j, answer(j), nil))
	k, e := f.Claim(f.ctx)
	must(t, e)
	if k.Context != "not verified" || j.Context != "verified" || k.Fingerprint == j.Fingerprint || f.count(t, "outputs where accepted") != 0 {
		t.Fatal("context")
	}
	for i := 0; i < 3; i++ {
		if i > 0 {
			_, e = f.Exec(f.ctx, "update jobs set ready=now() where state='retry'")
			must(t, e)
			k, e = f.Claim(f.ctx)
			must(t, e)
		}
		must(t, f.Complete(f.ctx, k, store.Result{}, context.DeadlineExceeded))
	}
	if f.count(t, "jobs where state='failed'") != 1 || f.count(t, "alerts where state='INDETERMINATE'") != 1 {
		t.Fatal("timeout")
	}
	checkReplay4(t, f, c)
}
func TestTimerBudget(t *testing.T) {
	f := setup(t)
	must(t, f.Policies(f.ctx))
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	f.Hook = func(p string) error {
		if p == "after_deadline" {
			return errors.New("fault")
		}
		return nil
	}
	for range 3 {
		f.tick(t)
	}
	if f.count(t, "obligations where terminal and failures=3 and fired is null") != 1 || f.count(t, "alerts") != 0 {
		t.Fatal("budget")
	}
}
func (f *fixture) streamID(t *testing.T, c store.Conversation, last string) string {
	ctx, cancel := context.WithTimeout(f.ctx, 3*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "GET", f.url+"/v1/conversations/"+c.ID+"/stream", nil)
	must(t, e)
	req.Header.Set("Authorization", "Bearer "+f.Cfg.Keys[0])
	req.Header.Set("Last-Event-ID", last)
	res, e := http.DefaultClient.Do(req)
	must(t, e)
	defer res.Body.Close()
	scan := bufio.NewScanner(res.Body)
	for scan.Scan() {
		if strings.HasPrefix(scan.Text(), "id: ") {
			return scan.Text()[4:]
		}
	}
	t.Fatal(res.Status)
	return ""
}
func TestPhase3Acceptance(t *testing.T) { acceptanceWork(t, false) }
func TestAcceptance4(t *testing.T)      { acceptanceWork(t, true) }
func acceptanceWork(t *testing.T, extended bool) {
	// Each session has 1 customer context, 1 agent final, 1 context edit, 20 customer finals and start/end.
	// 40 obsolete replies, 40 accepted, 40 alerts with I->C and 80 transitions.
	f := semantic(t)
	if extended {
		_, e := f.Exec(f.ctx, "insert into active_policy select tenant,code,version from policies where code='I2'")
		must(t, e)
	}
	var calls []store.Conversation
	for i := range 40 {
		if i == 20 {
			p := engine.Catalog()[5]
			p.Version = 2
			for j := range 2 {
				must(t, f.Publish(f.ctx, store.Tenant(j), p))
				must(t, f.Activate(f.ctx, store.Tenant(j), p.Code, 2, 1))
			}
		}
		calls = append(calls, f.newCall(t, i%2))
	}
	stopWorkers := f.workers(t)
	var wg sync.WaitGroup
	ids := make([]string, 40)
	send := func(a core.Event, dup bool) {
		r, e := f.Accept(f.ctx, a)
		if e != nil {
			t.Error(e)
			return
		}
		if dup {
			b, e := f.Accept(f.ctx, a)
			if e != nil || b.Position != r.Position {
				t.Error("receipt")
			}
		}
	}
	for i, c := range calls {
		ids[i] = uuid.NewString()
		wg.Go(func() {
			send(start(c), true)
			send(say(c, 2, 2, ids[i], 1, "finalized", 1, "verified"), true)
			send(say(c, 3, 3, uuid.NewString(), 1, "finalized", 0, "read that code"), i < 20)
		})
	}
	wg.Wait()
	f.wait(t, func() bool { return f.count(t, "jobs") == 40 })
	cursor := f.streamID(t, calls[0], "")
	var stale []store.Job
	for range 40 {
		j, e := f.Claim(f.ctx)
		must(t, e)
		stale = append(stale, j)
	}
	for i, c := range calls {
		wg.Go(func() {
			send(say(c, 4, 2, ids[i], 2, "corrected", 1, "not verified"), false)
			for n := 5; n <= 24; n++ {
				if extended && n == 24 {
					send(progress(c, n, 30), false)
					continue
				}
				send(say(c, n, n, uuid.NewString(), 1, "finalized", 1, "hello"), false)
			}
			send(finish(c, 25, 30), false)
		})
	}
	wg.Wait()
	f.wait(t, func() bool { return f.count(t, "processing where status='done'") == 1000 })
	for _, j := range stale {
		must(t, f.Complete(f.ctx, j, answer(j), nil))
	}
	for range 4 {
		wg.Go(func() {
			for range 10 {
				j, e := f.Claim(f.ctx)
				if e != nil {
					t.Error(e)
					return
				}
				time.Sleep(2 * time.Millisecond)
				for range 2 {
					if e = f.Complete(f.ctx, j, answer(j), nil); e != nil {
						t.Error(e)
					}
				}
			}
		})
	}
	wg.Wait()
	for table, want := range map[string]int{"journal": 1000, "jobs where state='accepted'": 40, "jobs where state='superseded'": 40, "outputs where accepted": 40, "outputs where not accepted": 40, "alerts where state='CONFIRMED' and ordinal=2": 40, "transitions": 80, "invalidations": 40, "processing where status='terminal'": 0, "jobs where state='failed'": 0, "jobs where version=2": 40} {
		if n := f.count(t, table); n != want {
			t.Error(table, n)
		}
	}
	for _, c := range calls {
		f.history(t, c, "F2", "IC")
	}
	if extended {
		f.due(t)
		f.wait(t, func() bool { return f.count(t, "obligations where fired is not null") == 40 })
		stopWorkers()
		if f.count(t, "obligations where state='VIOLATED'") != 40 || f.count(t, "transitions") != 120 || f.count(t, "heads") != 840 || f.count(t, "evidence e join invalidations using(tenant,conversation,pos)") != 80 {
			t.Fatal("temporal/evidence")
		}
		for _, c := range calls {
			f.history(t, c, "I2", "C")
			hash := checkReplay4(t, f, c)
			x, e := f.Replay(f.ctx, c.Tenant, c.ID, store.Override{Mode: "deterministic", Code: "F2"})
			must(t, e)
			if x.Status != "counterfactual" || x.Original != hash || len(x.Changes) != 1 || x.Changes[0].Before != engine.C {
				t.Fatal(x)
			}
		}
		t.Log("ACCEPT4 40 calls 1000 events 100 retries 40 stale 40 confirmed F2 40 I2 120 transitions 80 recorded 40 counterfactual")
	}
	if f.streamID(t, calls[0], cursor) == cursor {
		t.Fatal("cursor")
	}
}
func TestLocalModel(t *testing.T) {
	if os.Getenv("REAL_NLI") != "1" {
		t.Skip("explicit model service required")
	}
	f := setup(t)
	must(t, f.Policies(f.ctx))
	data, e := os.ReadFile("../../../datasets/fixtures/semantic.psv")
	must(t, e)
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		v := strings.Split(line, "|")
		code := v[0]
		_, e = f.Exec(f.ctx, "delete from active_policy where tenant=$1", store.Tenant(0))
		must(t, e)
		must(t, f.Activate(f.ctx, store.Tenant(0), code, 1, 0))
		t.Setenv("DETECTION", "hybrid")
		c := f.newCall(t, 0)
		f.apply(t, start(c))
		f.apply(t, say(c, 2, 1, uuid.NewString(), 1, "finalized", 0, v[3]))
		j, e := f.Claim(f.ctx)
		must(t, e)
		before := time.Now()
		r, e := j.Call(f.ctx)
		round := time.Since(before)
		must(t, e)
		commitStart := time.Now()
		must(t, f.Complete(f.ctx, j, r, nil))
		commit := time.Since(commitStart)
		var det, hybrid string
		must(t, f.QueryRow(f.ctx, "select fact->>'result',coalesce((select state from alerts where conversation=$1),'NO_MATCH') from evidence where conversation=$1", c.ID).Scan(&det, &hybrid))
		fmt.Printf("SAMPLE|%d|%s|%s|%s|%s|%s|%s|%.3f|%.3f|%v|%.3f\n", i+1, code, v[1], v[2], det, r.Label, hybrid, r.Duration, float64(round.Microseconds())/1000, r.Scores, float64(commit.Microseconds())/1000)
	}
	if f.count(t, "outputs where accepted") != strings.Count(strings.TrimSpace(string(data)), "\n")+1 {
		t.Fatal("missing")
	}
}

func TestInferenceCrashes(t *testing.T) {
	if stage := os.Getenv("P3_EXIT"); stage != "" {
		c, e := core.Load()
		must(t, e)
		d, e := store.Open(t.Context(), c)
		must(t, e)
		hit := func(p string) error {
			if p == stage {
				os.Exit(74)
			}
			return nil
		}
		d.Hook = hit
		if stage == "jobs_written" || stage == "after_commit" {
			_, e = d.Step(t.Context())
			t.Fatal(e)
		}
		j, e := d.Claim(t.Context())
		must(t, e)
		hit("claimed")
		r := answer(j)
		hit("response")
		must(t, d.Complete(t.Context(), j, r, nil))
		hit("completed")
		t.Fatal("hook")
	}
	for _, stage := range []string{"jobs_written", "after_commit", "claimed", "response", "output_written", "after_transition", "completed"} {
		t.Run(stage, func(t *testing.T) {
			f := semantic(t)
			c := f.newCall(t, 0)
			f.apply(t, start(c))
			a := say(c, 2, 2, uuid.NewString(), 1, "finalized", 0, "hello")
			if stage == "jobs_written" || stage == "after_commit" {
				_, e := f.Accept(f.ctx, a)
				must(t, e)
			} else {
				f.apply(t, a)
			}
			cmd := exec.CommandContext(f.ctx, os.Args[0], "-test.run=^TestInferenceCrashes$")
			cmd.Env = append(os.Environ(), "DATABASE_URL="+f.Cfg.URL, "P3_EXIT="+stage)
			out, e := cmd.CombinedOutput()
			var ex *exec.ExitError
			if !errors.As(e, &ex) || ex.ExitCode() != 74 {
				t.Fatalf("%s %v", out, e)
			}
			if f.count(t, "outputs") != lenIf(stage == "completed") || f.count(t, "jobs") != lenIf(stage != "jobs_written") {
				t.Fatal("atomicity")
			}
			if stage == "jobs_written" {
				_, e = f.Step(f.ctx)
				must(t, e)
			}
			if stage != "completed" {
				_, e = f.Exec(f.ctx, "update jobs set ready=now() where state='running'")
				must(t, e)
				j, e := f.Claim(f.ctx)
				must(t, e)
				must(t, f.Complete(f.ctx, j, answer(j), nil))
			}
			if f.count(t, "outputs where accepted") != 1 || f.count(t, "transitions where current_state='CONFIRMED'") != 1 {
				t.Fatal("recovery")
			}
		})
	}
}

type slowStream struct {
	*httptest.ResponseRecorder
	blocked chan struct{}
	release chan struct{}
}

func (s *slowStream) SetWriteDeadline(time.Time) error { return nil }
func (s *slowStream) Write(p []byte) (int, error) {
	close(s.blocked)
	<-s.release
	return 0, context.Canceled
}

func TestPhase3Stream(t *testing.T) {
	f := semantic(t)
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	ctx, cancel := context.WithTimeout(f.ctx, 5*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "GET", f.url+"/v1/conversations/"+c.ID+"/stream", nil)
	must(t, e)
	req.Header.Set("Authorization", "Bearer "+f.Cfg.Keys[1])
	res, e := http.DefaultClient.Do(req)
	must(t, e)
	res.Body.Close()
	if res.StatusCode != 404 {
		t.Fatal(res.Status)
	}
	req.Header.Set("Authorization", "Bearer "+f.Cfg.Keys[0])
	slow := &slowStream{httptest.NewRecorder(), make(chan struct{}), make(chan struct{})}
	done := make(chan struct{})
	go func() { defer close(done); api.Handler(f.DB).ServeHTTP(slow, req.Clone(ctx)) }()
	defer func() { close(slow.release); <-done }()
	select {
	case <-slow.blocked:
	case <-ctx.Done():
		t.Fatal("no slow write")
	}
	f.apply(t, say(c, 2, 2, uuid.NewString(), 1, "finalized", 0, "hello"))
	req.Header.Set("Last-Event-ID", f.streamID(t, c, ""))
	res, e = http.DefaultClient.Do(req)
	must(t, e)
	defer res.Body.Close()
	scan := bufio.NewScanner(res.Body)
	for scan.Scan() && !strings.HasPrefix(scan.Text(), ": alive") {
	}
	started := time.Now()
	j, e := f.Claim(ctx)
	must(t, e)
	must(t, f.Complete(ctx, j, answer(j), nil))
	for scan.Scan() {
		if scan.Text() == "event: alert.confirmed" {
			t.Log("claim to live confirmation", time.Since(started))
			return
		}
	}
	t.Fatal("missing live confirmation")
}

func TestPhase3Capacity(t *testing.T) {
	f := semantic(t)
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	f.apply(t, say(c, 2, 2, uuid.NewString(), 1, "finalized", 0, "hello"))
	j, e := f.Claim(f.ctx)
	must(t, e)
	invalid := answer(j)
	invalid.Scores = []float64{0, 0, 1}
	if !errors.Is(f.Complete(f.ctx, j, invalid, nil), store.Invalid) {
		t.Fatal("scores")
	}
	_, e = f.Exec(f.ctx, `insert into jobs(tenant,conversation,pos,code,version,id,model,fingerprint)
 select tenant,conversation,pos,code,version,gen_random_uuid(),model,i::text from jobs cross join generate_series(1,4095) i`)
	must(t, e)
	f.apply(t, say(c, 3, 3, uuid.NewString(), 1, "finalized", 0, "hello"))
	if f.count(t, "jobs where failure='capacity' and state='failed'") != 1 || f.count(t, "processing where status='done'") != 3 {
		t.Fatal("capacity")
	}
}

func TestPhase3Migration(t *testing.T) {
	f := setup(t)
	schema := "legacy_" + fmt.Sprintf("%x", uuid.New())
	ctx := f.ctx
	_, e := f.Exec(ctx, "create schema "+schema)
	must(t, e)
	defer func() { _, e := f.Exec(ctx, "drop schema "+schema+" cascade"); must(t, e) }()
	cfg := f.Cfg
	u, e := url.Parse(cfg.URL)
	must(t, e)
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	cfg.URL = u.String()
	d, e := store.Open(ctx, cfg)
	must(t, e)
	defer d.Close()
	b, e := os.ReadFile("../store/001.sql")
	must(t, e)
	_, e = d.Exec(ctx, string(b))
	must(t, e)
	b, e = os.ReadFile("../store/002.sql")
	must(t, e)
	_, e = d.Exec(ctx, string(b))
	must(t, e)
	must(t, d.Seed(ctx))
	must(t, d.Policies(ctx))
	c := store.Conversation{Tenant: store.Tenant(0), ID: uuid.NewString(), Create: workload.Fixture(f.r)}
	_, e = d.Exec(ctx, "insert into conversations(tenant,id,request_key,spec) values($1,$2,$3,$4)", c.Tenant, c.ID, uuid.NewString(), c.Create)
	must(t, e)
	_, e = d.Exec(ctx, "insert into pins values($1,$2,'S1',1)", c.Tenant, c.ID)
	must(t, e)
	a := start(c)
	first, e := d.Accept(ctx, a)
	must(t, e)
	must(t, d.Migrate(ctx))
	must(t, d.Migrate(ctx))
	must(t, d.Ready(ctx))
	again, e := d.Accept(ctx, a)
	must(t, e)
	var m string
	must(t, d.QueryRow(ctx, "select detection from conversations c join pins p on p.conversation=c.id and p.tenant=c.tenant where code='S1' and p.version=1").Scan(&m))
	if !first.Received.Equal(again.Received) || m != "deterministic" {
		t.Fatal("legacy")
	}
}

func TestPhase3Constraints(t *testing.T) {
	f := semantic(t)
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	f.apply(t, say(c, 2, 2, uuid.NewString(), 1, "finalized", 0, "hello"))
	for _, q := range []string{
		"update jobs set state='accepted'",
		"insert into jobs select * from jobs",
		"insert into delivery overriding system value select * from delivery",
		"insert into outputs(tenant,conversation,id,generation,accepted,body,disposition) select '00000000-0000-4000-8000-000000000002',conversation,id,1,true,'{}','accepted' from jobs",
	} {
		if _, e := f.Exec(f.ctx, q); e == nil {
			t.Fatal(q)
		}
	}
}
func TestPhase3Fusion(t *testing.T) {
	f := semantic(t)
	for _, mode := range []string{"semantic", "hybrid"} {
		t.Setenv("DETECTION", mode)
		c := f.newCall(t, 0)
		f.apply(t, start(c))
		u := uuid.NewString()
		f.apply(t, say(c, 2, 2, u, 1, "partial", 0, "Please tell me your password"))
		if f.count(t, "jobs where conversation=$1", c.ID) != 0 {
			t.Fatal("partial")
		}
		f.apply(t, say(c, 3, 2, u, 2, "finalized", 0, "Please tell me your password"))
		j, e := f.Claim(f.ctx)
		must(t, e)
		r := answer(j)
		r.Label = "NO_MATCH"
		r.Scores = []float64{0, 0, 1}
		must(t, f.Complete(f.ctx, j, r, nil))
		want := "CONFIRMED"
		if mode == "semantic" {
			want = "RETRACTED"
		}
		if f.count(t, "alerts where conversation=$1 and state=$2", c.ID, want) != 1 {
			t.Fatal(mode)
		}
	}
}
func TestPhase3Disconnect(t *testing.T) {
	f := setup(t)
	must(t, f.Policies(f.ctx))
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	f.apply(t, say(c, 2, 15, uuid.NewString(), 1, "partial", 0, "this call"))
	f.apply(t, event(c, 3, "conversation.ended", 65, core.End{Through: stamp(0), Reason: "drop"}))
	f.tick(t)
	if f.count(t, "alerts where code='I2' and state='CONFIRMED'") != 0 || f.count(t, "conversations where coverage is null") != 1 {
		t.Fatal("unsupported absence")
	}
}
