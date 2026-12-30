package integration

import (
	"sentinel/internal/store"
	"sentinel/internal/workload"
	"slices"
	"testing"
	"time"
)

func TestAcceptance(t *testing.T) {
	f := setup(t)
	stop := f.workers(t)
	o := workload.Options{URL: f.url, Keys: f.Cfg.Keys, Mode: "retry", Tenants: 2, Conversations: 20, Events: 1000, Concurrency: 8, Retries: 100, Seed: 1729}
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
}
func TestExtraWorkloads(t *testing.T) {
	for _, mode := range []string{"conflict", "concurrent", "gap", "reorder", "interrupt"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			if mode != "interrupt" {
				f.workers(t)
			}
			o := workload.Options{URL: f.url, Keys: f.Cfg.Keys, Mode: mode, Tenants: 2, Conversations: 4, Events: 20, Concurrency: 4, Retries: 4, Seed: 42}
			r, e := o.Run(f.ctx)
			must(t, e)
			if mode == "interrupt" {
				if f.count(t, "processing where status='pending'") != 20 {
					t.Fatal("backlog")
				}
				f.workers(t)
			}
			if mode == "conflict" && r.Conflicts != 4 {
				t.Fatal("conflicts")
			}
			want := 20
			if mode == "gap" {
				want = 4
			}
			f.wait(t, func() bool { return f.count(t, "processing where status='done'") == want })
			if mode == "gap" {
				f.wait(t, func() bool {
					return f.count(t, "conversations where gap_since<clock_timestamp()-interval '2 seconds' and processed=1") == 4
				})
			}
			if f.count(t, "journal") != r.Generated || f.count(t, "processing where status='terminal'") != 0 {
				t.Fatal(mode)
			}
		})
	}
}
