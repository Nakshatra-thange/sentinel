package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"os"
	"sentinel/internal/core"
	"sentinel/internal/engine"
	"sentinel/internal/store"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestLiveReview(t *testing.T) {
	if os.Getenv("P31_LIVE") != "gemini" || os.Getenv("INFERENCE_MODE") != "gemini" {
		t.Skip("explicit opt-in")
	}
	data, e := os.ReadFile("../../../datasets/fixtures/semantic.psv")
	must(t, e)
	first, _ := strconv.Atoi(os.Getenv("P31_START"))
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if only := os.Getenv("P32_ONLY"); only != "" && !strings.Contains(","+only+",", fmt.Sprintf(",%d,", i+1)) {
			continue
		}
		if i+1 < first {
			continue
		}
		if !t.Run(fmt.Sprint(i+1), func(t *testing.T) {
			t.Setenv("DETECTION", "semantic")
			f := setup(t)
			must(t, f.Policies(f.ctx))
			v := strings.Split(line, "|")
			_, e := f.Exec(f.ctx, "delete from active_policy where code<>$1", v[0])
			must(t, e)
			c := f.newCall(t, 0)
			f.apply(t, start(c))
			before := time.Now()
			f.apply(t, say(c, 2, 2, uuid.NewString(), 1, "finalized", 0, v[3]))
			j, e := f.Claim(f.ctx)
			must(t, e)
			r, callErr := j.Call(f.ctx)
			must(t, f.Complete(f.ctx, j, r, callErr))
			if callErr != nil && (strings.Contains(callErr.Error(), "503") || strings.Contains(callErr.Error(), "422") || strings.Contains(callErr.Error(), "deadline exceeded")) {
				t.Logf("UNAVAILABLE|%d|%v", i+1, callErr)
				return
			}
			must(t, callErr)
			if f.count(t, "outputs where accepted") != 1 {
				t.Fatal("not accepted")
			}
			raw, e := json.Marshal(r)
			must(t, e)
			fmt.Printf("LIVE|%d|%d|%s\n", i+1, time.Since(before).Milliseconds(), raw)
		}) {
			break
		}
	}
}
func TestReviewFence(t *testing.T) {
	f := semantic(t)
	t.Setenv("INFERENCE_MODE", "gemini")
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	u := uuid.NewString()
	f.apply(t, say(c, 2, 2, u, 1, "finalized", 0, "read that code"))
	j, e := f.Claim(f.ctx)
	must(t, e)
	r := answer(j)
	r.Mode = "gemini"
	r.Model = "gemini-3.1-flash-lite"
	r.Revision = r.Model + "@p31"
	r.Scores = nil
	r.Input = 10
	r.Output = 5
	r.Evidence = "invented"
	r.Exception = "none"
	r.Reason = "synthetic"
	if f.Complete(f.ctx, j, r, nil) != store.Invalid {
		t.Fatal("fabricated quote")
	}
	r.Evidence = "read that code"
	f.apply(t, say(c, 3, 2, u, 2, "corrected", 0, "secure app"))
	must(t, f.Complete(f.ctx, j, r, nil))
	if f.count(t, "outputs where accepted") != 0 || f.count(t, "alerts where state='CONFIRMED'") != 0 {
		t.Fatal("stale review")
	}
}

func TestRecognized31(t *testing.T) {
	if os.Getenv("AUDIO31") == "" {
		t.Skip("explicit audio run")
	}
	f := setup(t)
	must(t, f.Policies(f.ctx))
	for _, file := range strings.Split(os.Getenv("AUDIO31"), ",") {
		data, e := os.ReadFile("../../../docs/verification/p31/" + file + ".jsonl")
		must(t, e)
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			var a struct {
				ID                            int
				Mode, Role, Target, Text, Ref string
			}
			must(t, json.Unmarshal([]byte(line), &a))
			for n, transcript := range []string{a.Ref, a.Text} {
				if os.Getenv("INFERENCE_MODE") == "multiview" {
					if n == 0 || !slices.Contains([]int{1, 2, 9, 17}, a.ID) {
						continue
					}
					t.Setenv("DETECTION", "hybrid")
				}
				c := f.newCall(t, 0)
				f.apply(t, start(c))
				before := time.Now()
				who := 0
				if a.Role == "customer" {
					who = 1
				}
				if strings.TrimSpace(transcript) != "" {
					f.apply(t, say(c, 2, 1, uuid.NewString(), 1, "finalized", who, transcript))
				}
				if os.Getenv("INFERENCE_MODE") == "multiview" {
					for range 4 {
						j, e := f.Claim(f.ctx)
						must(t, e)
						r, e := j.Call(f.ctx)
						must(t, e)
						must(t, f.Complete(f.ctx, j, r, nil))
					}
				}
				elapsed := time.Since(before)
				var alerts string
				must(t, f.QueryRow(f.ctx, "select coalesce(string_agg(code,',' order by code),'-') from alerts where conversation=$1 and state='CONFIRMED'", c.ID).Scan(&alerts))
				if f.count(t, "conversations where id=$1 and coverage is not null", c.ID) != 0 {
					t.Fatal("false progress")
				}
				fmt.Printf("AUDIO|%s|%d|%d|%s|%s|%d\n", a.Mode, a.ID, n, a.Target, alerts, elapsed.Microseconds())
			}
		}
	}
}
func TestPaced31(t *testing.T) {
	if os.Getenv("PACED31") != "1" {
		t.Skip("requires real NLI")
	}
	t.Setenv("DETECTION", "hybrid")
	f := setup(t)
	must(t, f.Policies(f.ctx))
	_, e := f.Exec(f.ctx, "delete from active_policy where code<>'S1'")
	must(t, e)
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	ctx, cancel := context.WithCancel(f.ctx)
	done := make(chan struct{})
	go func() { defer close(done); f.Infer(ctx) }()
	defer func() { cancel(); <-done }()
	f.workers(t)
	begin := time.Now()
	for i := range 80 {
		time.Sleep(time.Until(begin.Add(time.Duration(i) * 100 * time.Millisecond)))
		_, err := f.Accept(f.ctx, say(c, i+2, i+2, uuid.NewString(), 1, "finalized", 0, fmt.Sprintf("Customer service turn number %d", i)))
		must(t, err)
	}
	f.wait(t, func() bool { return f.count(t, "outputs where accepted") == 80 })
	var latency string
	must(t, f.QueryRow(f.ctx, `select percentile_disc(array[.5,.95,.99]) within group(order by round(extract(epoch from pg_xact_commit_timestamp(o.xmin)-j.created)*1000))::text from jobs j join outputs o using(tenant,conversation,id)`).Scan(&latency))
	t.Log("paced n=80 duration", time.Since(begin), "application_ms", latency)
}

// Replay of real observations for comparison only. This test never calls a provider.
func TestCompare31(t *testing.T) {
	if os.Getenv("COMPARE31") != "1" {
		t.Skip("requires saved measurements")
	}
	data, e := os.ReadFile("../../../datasets/fixtures/semantic.psv")
	must(t, e)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	input, e := os.ReadFile("../../../docs/verification/p31/matched.jsonl")
	must(t, e)
	for i, line := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		var item struct {
			ID     int
			Multi  float64
			Review string
		}
		must(t, json.Unmarshal([]byte(line), &item))
		if item.ID != i+1 {
			t.Fatal("identity")
		}
		v := strings.Split(lines[i], "|")
		for _, p := range engine.Catalog() {
			if p.Code != v[0] {
				continue
			}
			f := engine.Detect(p, core.Speech{Text: v[3], Role: "agent", Lang: "mixed"})
			local := engine.I
			if item.Multi >= .65 {
				local = "MATCH"
			} else if item.Multi <= .20 {
				local = "NO_MATCH"
			}
			hybrid := engine.FuseReview(f, local, "", false)
			if f.Exception != "" && local == "MATCH" {
				hybrid = engine.I
			}
			route := engine.ReviewRouting(f, local, v[3], i%5 == 0)
			fmt.Printf("COMPARE|%d|%s|%s|%t|%s\n", item.ID, f.Result, hybrid, route, engine.FuseReview(f, local, item.Review, route))
		}
	}
}

func TestServiceRecovery31(t *testing.T) {
	dir := os.Getenv("RECOVERY31")
	if dir == "" {
		t.Skip("requires controlled service")
	}
	f := setup(t)
	must(t, f.Policies(f.ctx))
	t.Setenv("DETECTION", "hybrid")
	_, e := f.Exec(f.ctx, "delete from active_policy where code<>'I1'")
	must(t, e)
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	f.apply(t, say(c, 2, 2, uuid.NewString(), 1, "finalized", 0, "Your returns are guaranteed."))
	j, e := f.Claim(f.ctx)
	must(t, e)
	signal := func(name string) { must(t, os.WriteFile(dir+"/"+name, nil, 0600)) }
	wait := func(name string) { f.wait(t, func() bool { _, e := os.Stat(dir + "/" + name); return e == nil }) }
	signal("claimed")
	wait("offline")
	r, e := j.Call(f.ctx)
	if e == nil {
		t.Fatal("service still available")
	}
	must(t, f.Complete(f.ctx, j, r, e))
	if f.count(t, "jobs where state='retry'") != 1 {
		t.Fatal("missing durable retry")
	}
	signal("retry")
	wait("online")
	k, e := f.Claim(f.ctx)
	must(t, e)
	if j.ID != k.ID || k.Generation != 2 {
		t.Fatal("recovery claim")
	}
	r, e = k.Call(f.ctx)
	must(t, e)
	must(t, f.Complete(f.ctx, k, r, nil))
	if f.count(t, "outputs where accepted") != 1 || f.count(t, "transitions where current_state='CONFIRMED'") != 1 {
		t.Fatal("duplicate")
	}
	t.Log("same job recovered generation 2, one winner, one confirmation")
}
func TestReviewTimeout31(t *testing.T) {
	f := semantic(t)
	t.Setenv("INFERENCE_MODE", "gemini")
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	f.apply(t, say(c, 2, 2, uuid.NewString(), 1, "finalized", 0, "read that code"))
	for range 3 {
		j, e := f.Claim(f.ctx)
		must(t, e)
		must(t, f.Complete(f.ctx, j, store.Result{}, context.DeadlineExceeded))
		_, e = f.Exec(f.ctx, "update jobs set ready=now() where state='retry'")
		must(t, e)
	}
	f.apply(t, say(c, 3, 3, uuid.NewString(), 1, "finalized", 0, "Please tell me your password"))
	if f.count(t, "jobs where state='failed'") != 1 || f.count(t, "alerts where state='INDETERMINATE'") != 1 || f.count(t, "alerts where state='CONFIRMED'") != 1 {
		t.Fatal("failure handling")
	}
}
