package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"os"
	"runtime"
	"sentinel/internal/core"
	"sentinel/internal/store"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Open-loop schedule. Preserve planned timestamps even if all producers are busy.
func TestScale4(t *testing.T) {
	mode := os.Getenv("SCALE4")
	if mode == "" {
		t.Skip("explicit scale test")
	}
	sizes := []int{10, 50, 100, 250, 500, 1000}
	rounds := 4
	if os.Getenv("SOAK4") == "1" {
		sizes = []int{100}
		rounds = 40
	}
	for _, n := range sizes {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			semantic := mode == "fixture" || mode == "local_model"
			if semantic {
				t.Setenv("DETECTION", "hybrid")
			} else {
				t.Setenv("DETECTION", "deterministic")
			}
			f := setup(t)
			must(t, f.Policies(f.ctx))
			_, e := f.Exec(f.ctx, "delete from active_policy where code<>'S1'")
			must(t, e)
			var recorded []string
			if mode == "recorded" {
				b, e := os.ReadFile("../../../docs/verification/p31/sarvam2.jsonl")
				must(t, e)
				for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
					var r struct{ Text string }
					must(t, json.Unmarshal([]byte(l), &r))
					recorded = append(recorded, r.Text)
				}
			}
			calls := make([]store.Conversation, n)
			for i := range n {
				calls[i] = f.newCall(t, i%2)
			}
			stop := f.workers(t)
			defer stop()
			for _, c := range calls {
				_, e := f.Accept(f.ctx, start(c))
				must(t, e)
			}
			f.wait(t, func() bool { return f.count(t, "processing where status='done'") == n })
			if semantic {
				ctx, cancel := context.WithCancel(f.ctx)
				done := make(chan struct{})
				go func() { defer close(done); f.Infer(ctx) }()
				defer func() { cancel(); <-done }()
			}
			type item struct {
				event core.Event
				due   time.Duration
			}
			var plan []item
			ids := make([]string, n)
			for wave := range rounds {
				for i, c := range calls {
					k := "finalized"
					rev := 1
					at := wave + 2
					if wave%4 == 0 {
						k = "partial"
					}
					if wave%4 == 1 {
						at--
						rev = 2
					}
					if wave%4 == 2 && i%5 == 0 {
						k = "corrected"
						rev = 3
						at -= 2
					}
					if rev == 1 {
						ids[i] = uuid.NewString()
					}
					role := 1
					if (i/2)%10 == 0 {
						role = 0
					}
					text := fmt.Sprintf("Service request %d turn %d", i, wave)
					if mode == "recorded" {
						text = recorded[(i+wave)%len(recorded)]
						role = 0
					}
					plan = append(plan, item{say(c, wave+2, at, ids[i], rev, k, role, text), time.Second * time.Duration(len(plan)) / time.Duration(n)})
				}
			}
			var accepted, failed, peakLag atomic.Int64
			var wg sync.WaitGroup
			queue := make(chan item, 128)
			beg := time.Now()
			for range 8 {
				wg.Go(func() {
					for x := range queue {
						lag := (time.Since(beg) - x.due).Microseconds()
						for old := peakLag.Load(); lag > old && !peakLag.CompareAndSwap(old, lag); old = peakLag.Load() {
						}
						if _, err := f.Accept(f.ctx, x.event); err != nil {
							failed.Add(1)
						} else {
							accepted.Add(1)
						}
					}
				})
			}
			for i, x := range plan {
				time.Sleep(time.Until(beg.Add(x.due)))
				queue <- x
				if (i+1)%n == 0 {
					var m runtime.MemStats
					runtime.ReadMemStats(&m)
					t.Log("WINDOW4", mode, n, (i+1)/n, accepted.Load(), f.count(t, "processing where status='done'")-n, f.count(t, "jobs where state in ('pending','running','retry')"), m.HeapAlloc, runtime.NumGoroutine(), f.Stat().TotalConns())
				}
			}
			close(queue)
			wg.Wait()
			post := time.Since(beg)
			f.wait(t, func() bool { return f.count(t, "processing where status='done'") == n+int(accepted.Load()) })
			fold := time.Since(beg)
			if semantic {
				f.wait(t, func() bool { return f.count(t, "jobs where state in ('pending','running','retry')") == 0 })
			}
			total := time.Since(beg)
			var gap string
			must(t, f.QueryRow(f.ctx, `select percentile_disc(array[.5,.95,.99]) within group(order by round(extract(epoch from pg_xact_commit_timestamp(p.xmin)-j.received)*1000,3))::text from journal j join processing p using(tenant,conversation,pos) where j.pos>1`).Scan(&gap))
			t.Log("SCALE4", mode, n, len(plan), accepted.Load(), failed.Load(), post.Milliseconds(), fold.Milliseconds(), total.Milliseconds(), peakLag.Load(), gap, f.count(t, "jobs"), f.count(t, "outputs where accepted"), f.count(t, "jobs where state='failed'"), f.count(t, "jobs where state='superseded'"))
			if failed.Load() > 0 || f.count(t, "jobs where state='failed'") != 0 || f.count(t, "journal") != n+len(plan) {
				t.Fatal("unserved work")
			}
		})
	}
}
