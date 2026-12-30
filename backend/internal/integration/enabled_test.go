package integration

import (
	"context"
	"os"
	"sentinel/internal/store"
	"sentinel/internal/workload"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestEnabledModel(t *testing.T) {
	if os.Getenv("REAL_NLI") != "1" {
		t.Skip("explicit local model")
	}
	t.Setenv("DETECTION", "hybrid")
	f := setup(t)
	var mu sync.Mutex
	stages := map[string][]int64{}
	f.Observe = func(stage string, elapsed time.Duration) {
		mu.Lock()
		defer mu.Unlock()
		stages[stage] = append(stages[stage], elapsed.Microseconds())
	}
	must(t, f.Policies(f.ctx))
	_, e0 := f.Exec(f.ctx, "delete from active_policy where code<>'S1'")
	must(t, e0)
	ctx, cancel := context.WithCancel(f.ctx)
	done := make(chan struct{})
	go func() { defer close(done); f.Infer(ctx) }()
	defer func() { cancel(); <-done }()
	stop := f.workers(t)
	o := workload.Options{Diversity: os.Getenv("DIVERSITY32"), URL: f.url, Keys: f.Cfg.Keys, Mode: "retry", Tenants: 2, Conversations: 20, Events: 1000, Concurrency: 8, Retries: 100, Seed: 1729}
	begin := time.Now()
	r, e := o.Run(f.ctx)
	must(t, e)
	sent := time.Since(begin)
	pending := f.count(t, "processing where status<>'done'")
	if r.Generated != 1000 || r.Retries != 100 || len(r.Samples) != 1000 || len(r.Conversations) != 20 {
		t.Fatal("workload")
	}
	f.wait(t, func() bool { return f.count(t, "processing where status='done'") == 1000 })
	drained := time.Since(begin)
	if f.count(t, "journal") != 1000 || f.count(t, "processing") != 1000 || f.count(t, "processing where attempts<>1 or status<>'done'") != 0 {
		t.Fatal("effects")
	}
	seen := map[string]bool{}
	var latency []int64
	for _, s := range r.Samples {
		if seen[s.Request.ID] || s.Receipt.Position != s.Request.Seq {
			t.Fatal("identity")
		}
		seen[s.Request.ID] = true
		latency = append(latency, s.Latency.Microseconds())
	}
	for i := range 2 {
		if f.count(t, "journal where tenant=$1", store.Tenant(i)) != 500 {
			t.Fatal("tenant split")
		}
	}
	for _, c := range r.Conversations {
		x, e := f.Get(f.ctx, c.Tenant, c.ID)
		must(t, e)
		if x.State != "DRAINING" && x.State != "CLOSED" || x.Health != "OK" || x.Pending != 0 || x.Processed != 50 || x.Checkpoint != 50 || x.Started == nil || x.Ended == nil || x.Started.UTC().Format(time.RFC3339) != "2026-01-01T00:00:00Z" || x.Ended.UTC().Format(time.RFC3339) != "2026-01-01T00:00:49Z" {
			t.Fatal(x)
		}
		if f.count(t, "journal where tenant=$1 and conversation=$2 and pos=seq and body->>'source_id'=$3", c.Tenant, c.ID, c.Source) != 50 {
			t.Fatal("journal association")
		}
	}
	f.wait(t, func() bool {
		return f.count(t, "conversations where lifecycle='CLOSED' and processed=50 and not blocked") == 20
	})
	stop()
	t.Logf("unique=1000 retries=100 journal=1000 done=1000 duplicate_effects=0 failures=0 closed=20/20 tenants=500+500 pending_after_posts=%d pending_final=0", pending)
	slices.Sort(latency)
	t.Logf("http_us=%d/%d/%d unique/s=%.2f drain/s=%.2f submit=%v drain=%v", latency[499], latency[949], latency[989], 1000/sent.Seconds(), 1000/drained.Seconds(), sent, drained)
	var fold, total string
	must(t, f.QueryRow(f.ctx, `select percentile_disc(array[.5,.95,.99]) within group(order by duration_us)::text,percentile_disc(array[.5,.95,.99]) within group(order by round(extract(epoch from finished-received)*1000000))::text from journal join processing using(tenant,conversation,pos)`).Scan(&fold, &total))
	var tracking bool
	must(t, f.QueryRow(f.ctx, "select current_setting('track_commit_timestamp')='on'").Scan(&tracking))
	if tracking {
		var commits string
		must(t, f.QueryRow(f.ctx, `select percentile_disc(array[.5,.95,.99]) within group(order by round(extract(epoch from pg_xact_commit_timestamp(p.xmin)-pg_xact_commit_timestamp(j.xmin))*1000000))::text from journal j join processing p using(tenant,conversation,pos)`).Scan(&commits))
		t.Log("commit_to_commit_us", commits)
	}
	t.Log("fold_us", fold, "receipt_to_finished_us", total)
	t.Log("pending at event drain and closure", f.count(t, "jobs where state<>'accepted'"))
	for f.count(t, "jobs where state='accepted'") != 320 {
		if time.Since(begin) > 60*time.Second || f.count(t, "jobs where state='failed'") != 0 {
			t.Fatal("model backlog")
		}
		time.Sleep(50 * time.Millisecond)
	}
	var q string
	must(t, f.QueryRow(f.ctx, "select percentile_disc(array[.5,.95,.99]) within group(order by round(extract(epoch from claimed-created)*1000))::text from jobs").Scan(&q))
	t.Log("320 jobs drained", time.Since(begin), "queue_ms", q)
	if os.Getenv("PROFILE31") == "1" {
		var trace string
		must(t, f.QueryRow(f.ctx, `select json_agg(json_build_array(
 round(extract(epoch from j.created-a.received)*1000,3),
 round(extract(epoch from j.claimed-j.created)*1000,3),
 round(extract(epoch from pg_xact_commit_timestamp(o.xmin)-j.created)*1000,3),
 round(extract(epoch from pg_xact_commit_timestamp(o.xmin)-a.received)*1000,3),
 o.body->'duration_ms',round(extract(epoch from j.created)*1000,3),round(extract(epoch from j.claimed)*1000,3)) order by j.created)::text
 from jobs j join outputs o using(tenant,conversation,id) join journal a using(tenant,conversation,pos) where o.accepted`).Scan(&trace))
		t.Log("TRACE31", trace)
		t.Log("pool_wait", f.Stat().AcquireDuration(), "empty", f.Stat().EmptyAcquireCount())
	}
	mu.Lock()
	defer mu.Unlock()
	for k, v := range stages {
		slices.Sort(v)
		n := len(v)
		t.Logf("%s n=%d us=%d/%d/%d", k, n, v[(n*50-1)/100], v[(n*95-1)/100], v[(n*99-1)/100])
	}
	t.Log("queries including schema and polling", f.Queries.Load())
}
