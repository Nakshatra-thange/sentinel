package store

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"runtime/metrics"
	"sort"
	"strings"
	"sync"
	"time"
)

type counters4 struct {
	mu      sync.Mutex
	tenants map[string]map[string]int64
}

// Keys are fixed at call sites. Tenant comes from the authenticated store.
func (d *DB) Count4(t, k string, n int64) {
	d.ops.mu.Lock()
	defer d.ops.mu.Unlock()
	if d.ops.tenants == nil {
		d.ops.tenants = map[string]map[string]int64{}
	}
	if d.ops.tenants[t] == nil {
		d.ops.tenants[t] = map[string]int64{}
	}
	d.ops.tenants[t][k] += n
}
func Trace4(stage, t, c string, pos int64, job string, start time.Time) {
	if os.Getenv("TRACE4") != "1" {
		return
	}
	b, _ := json.Marshal(map[string]any{"span": stage, "trace": fmt.Sprintf("%x", sha256.Sum256([]byte(t+"/"+c)))[:32], "position": pos, "link": job, "started_us": start.UnixMicro(), "duration_us": time.Since(start).Microseconds()})
	fmt.Fprintln(os.Stderr, string(b))
}

const gauges4 = `
select jsonb_build_object('accepted_events',count(*),'pending_events',count(*) filter(where status<>'done'),'processed_events',count(*) filter(where status='done'),'oldest_pending_seconds',coalesce(max(extract(epoch from now()-received)) filter(where status<>'done'),0),'processing_us_sum',coalesce(sum(duration_us),0)) from processing join journal using(tenant,conversation,pos) where tenant=$1
union all select jsonb_build_object('blocked',count(*) filter(where blocked),'gaps',count(*) filter(where gap_since is not null)) from conversations where tenant=$1
union all select jsonb_build_object('scheduled',count(*),'running',count(*) filter(where state='running'),'queued',count(*) filter(where state in ('pending','running','retry')),'completed',count(*) filter(where state='accepted'),'failed',count(*) filter(where state='failed'),'superseded',count(*) filter(where state='superseded'),'expired',count(*) filter(where state='running' and ready<now()),'retry_attempts',coalesce(sum(greatest(0,generation-1)),0),'pending_review',count(*) filter(where state in ('pending','running','retry') and model like 'gemini-%'),'queue_age_seconds',coalesce(max(extract(epoch from now()-created)) filter(where state in ('pending','running','retry')),0),'capacity_failures',count(*) filter(where failure='capacity')) from jobs where tenant=$1
union all select jsonb_build_object('stale',count(*) filter(where disposition='obsolete'),'reuse',count(*) filter(where body->>'reused'='true'),'model_responses',count(*) filter(where body->>'reused' is null and body->>'result' in ('MATCH','NO_MATCH','INDETERMINATE')),'model_ms_sum',coalesce(sum(greatest((body->>'duration_ms')::numeric,0)),0)) from outputs where tenant=$1
union all select jsonb_build_object('confirmed',count(*) filter(where state='CONFIRMED'),'provisional',count(*) filter(where state='PROVISIONAL'),'indeterminate',count(*) filter(where state='INDETERMINATE'),'retracted',count(*) filter(where state='RETRACTED')) from alerts where tenant=$1
union all select jsonb_build_object('pending_obligations',count(*) filter(where state='PENDING'),'deadline_failures',count(*) filter(where terminal),'overdue',count(*) filter(where fired is null and eligible<now()),'deadline_late_seconds',coalesce(max(extract(epoch from coalesce(fired,now())-eligible)),0)) from obligations where tenant=$1`

func (d *DB) Metrics4(ctx context.Context, t string) (string, error) {
	rows, e := d.Query(ctx, gauges4, t)
	if e != nil {
		return "", e
	}
	defer rows.Close()
	m := map[string]float64{}
	for rows.Next() {
		var v map[string]float64
		if e = rows.Scan(&v); e != nil {
			return "", e
		}
		for k, x := range v {
			m[k] = x
		}
	}
	if rows.Err() != nil {
		return "", rows.Err()
	}
	if m["oldest_pending_seconds"] > 2 {
		m["processing_stalled"] = 1
	} else {
		m["processing_stalled"] = 0
	}
	if m["queued"] >= 4096 || m["queue_age_seconds"] > 2 {
		m["saturated"] = 1
	} else {
		m["saturated"] = 0
	}
	d.ops.mu.Lock()
	for k, n := range d.ops.tenants[t] {
		m[k] = float64(n)
	}
	d.ops.mu.Unlock()
	m["goroutines"] = float64(runtime.NumGoroutine())
	m["connections"] = float64(d.Stat().TotalConns())
	m["pool_wait_seconds"] = d.Stat().EmptyAcquireWaitTime().Seconds()
	samples := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}, {Name: "/cpu/classes/total:cpu-seconds"}, {Name: "/cpu/classes/idle:cpu-seconds"}}
	metrics.Read(samples)
	m["heap_bytes"] = float64(samples[0].Value.Uint64())
	m["runtime_busy_seconds"] = samples[1].Value.Float64() - samples[2].Value.Float64()
	keys := []string{}
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&out, "sentinel_%s %g\n", k, m[k])
	}
	return out.String(), nil
}
