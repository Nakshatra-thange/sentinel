package integration

import (
	"github.com/google/uuid"
	"os"
	"runtime"
	"sentinel/internal/workload"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestProfile4(t *testing.T) {
	if os.Getenv("P4") != "1" {
		t.Skip("profile")
	}
	f := setup(t)
	must(t, f.Policies(f.ctx))
	var mu sync.Mutex
	samples := map[string][]int64{}
	f.Observe = func(k string, d time.Duration) {
		mu.Lock()
		defer mu.Unlock()
		samples[k] = append(samples[k], d.Microseconds())
	}
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	q := f.Queries.Load()
	start := time.Now()
	stop := f.workers(t)
	o := workload.Options{URL: f.url, Keys: f.Cfg.Keys, Mode: "retry", Tenants: 2, Conversations: 20, Events: 1000, Concurrency: 8, Retries: 100, Seed: 1729}
	r, e := o.Run(f.ctx)
	must(t, e)
	sent := time.Since(start)
	f.wait(t, func() bool { return f.count(t, "processing where status='done'") == 1000 })
	elapsed := time.Since(start)
	stop()
	runtime.ReadMemStats(&b)
	for _, s := range r.Samples {
		f.Observe("http", s.Latency)
	}
	t.Logf("BENCH4 offered=1100 accepted=1000 seconds=%.4f accepted_s=%.1f done_s=%.1f sql_event=%.2f alloc_event=%d bytes_event=%d gc=%d wait_ms=%v goroutines=%d", elapsed.Seconds(), 1000/sent.Seconds(), 1000/elapsed.Seconds(), float64(f.Queries.Load()-q)/1000, (b.Mallocs-a.Mallocs)/1000, (b.TotalAlloc-a.TotalAlloc)/1000, b.NumGC-a.NumGC, f.Stat().AcquireDuration().Milliseconds(), runtime.NumGoroutine())
	for k, x := range samples {
		sort.Slice(x, func(i, j int) bool { return x[i] < x[j] })
		n := len(x)
		t.Log("STAGE4", k, n, x[(n-1)/2], x[(95*n-1)/100], x[(99*n-1)/100])
	}
	var gap string
	must(t, f.QueryRow(f.ctx, "select percentile_disc(array[.5,.95,.99]) within group(order by round(extract(epoch from pg_xact_commit_timestamp(p.xmin)-j.received)*1000,3))::text from journal j join processing p using(tenant,conversation,pos)").Scan(&gap))
	t.Log("receipt_commit_ms", gap)
	for _, sql := range []string{"select config from pins join policies using(tenant,code,version) where tenant=$1 and conversation=$2 order by code", "select * from evidence where tenant=$1 and conversation=$2 and relevant", "select * from processing where tenant=$1 and conversation=$2 and status='pending'"} {
		c := r.Conversations[0]
		rows, e := f.Query(f.ctx, "explain (analyze,buffers) "+sql, c.Tenant, c.ID)
		must(t, e)
		for rows.Next() {
			var line string
			must(t, rows.Scan(&line))
			t.Log(strings.TrimSpace(line))
		}
		must(t, rows.Err())
	}
}
func TestCorrect4(t *testing.T) {
	if os.Getenv("P4") != "1" {
		t.Skip("profile")
	}
	for _, n := range []int{8, 32, 128} {
		f := setup(t)
		must(t, f.Policies(f.ctx))
		c := f.newCall(t, 0)
		f.apply(t, start(c))
		u := uuid.NewString()
		f.apply(t, say(c, 2, 2, u, 1, "finalized", 0, "Your returns are guaranteed."))
		for i := 3; i <= n; i++ {
			f.apply(t, say(c, i, i, uuid.NewString(), 1, "finalized", 0, "hello"))
		}
		for i := 1; i <= 5; i++ {
			q := f.Queries.Load()
			beg := time.Now()
			f.apply(t, say(c, n+i, 2, u, i+1, "corrected", 0, "Your returns are not guaranteed."))
			t.Log("CORRECT4", n, i, time.Since(beg).Microseconds(), f.Queries.Load()-q)
		}
		f.history(t, c, "I1", "CR")
	}
}

// All later disclosures depend on the first verification. Keep model work pending.
func TestDense4(t *testing.T) {
	if os.Getenv("P4") != "1" {
		t.Skip("dense sensitivity sweep")
	}
	t.Setenv("DETECTION", "hybrid")
	t.Setenv("INFERENCE_MODE", "fixture")
	for _, n := range []int{8, 32, 128} {
		f := setup(t)
		must(t, f.Policies(f.ctx))
		_, e := f.Exec(f.ctx, "delete from active_policy where code not in ('I2','F1','F2')")
		must(t, e)
		for range n/8 - 1 {
			other := f.newCall(t, 1)
			f.apply(t, start(other))
		}
		c := f.newCall(t, 0)
		f.apply(t, start(c))
		f.apply(t, progress(c, 2, 200))
		u := uuid.NewString()
		f.apply(t, say(c, 3, 3, u, 1, "finalized", 0, "identity verified"))
		for i := 4; i < 4+n; i++ {
			f.apply(t, say(c, i, i, uuid.NewString(), 1, "finalized", 0, "Your balance is zero"))
		}
		if f.count(t, "alerts where code='F1'") != 0 {
			t.Fatal("verified context")
		}
		for j := 0; j < 5; j++ {
			if j == 0 && os.Getenv("DENSE_IDLE_TEST") == "1" {
				_, err := f.Exec(f.ctx, "update conversations set wake=clock_timestamp() where tenant=$1", "00000000-0000-4000-8000-000000000002")
				must(t, err)
			}
			text := "welcome"
			want := "CONFIRMED"
			if j%2 == 1 {
				text = "identity verified"
				want = "RETRACTED"
			}
			q := f.Queries.Load()
			beg := time.Now()
			f.apply(t, say(c, n+4+j, 3, u, j+2, "corrected", 0, text))
			elapsed := time.Since(beg)
			delta := f.Queries.Load() - q
			// A suspended host can make the other calls' idle wakeups due.
			// Step services one parent. Check this call's actual frontier before
			// asserting its exact effects. Exclude the probe from normal timing.
			for extra := 0; ; extra++ {
				if f.count(t, "conversations where tenant=$1 and id=$2 and processed=$3", c.Tenant, c.ID, n+4+j) == 1 {
					break
				}
				if extra >= n/8 {
					t.Fatal("dense correction frontier did not advance")
				}
				worked, err := f.Step(f.ctx)
				must(t, err)
				if !worked {
					t.Fatal("missing pending dense work")
				}
				t.Log("intervening worker step, exclude this sample from performance comparisons")
			}
			if f.count(t, "alerts where code='F1' and state=$1", want) != n || f.count(t, "transitions where code='F1'") != n*(j+1) {
				t.Fatal("sequential effects")
			}
			t.Log("DENSE4", n, j+1, elapsed.Microseconds(), delta, f.count(t, "obligations where fired is null"), f.count(t, "jobs where state='pending'"))
		}
		var changes, bytes int
		must(t, f.QueryRow(f.ctx, "select count(*),sum(octet_length(image::text)) from replay_changes where tenant=$1 and conversation=$2", c.Tenant, c.ID).Scan(&changes, &bytes))
		t.Log("LEDGER4", n, changes, bytes)
		checkReplay4(t, f, c)
	}
}
