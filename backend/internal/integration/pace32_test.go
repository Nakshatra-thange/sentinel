package integration

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"os"
	"strconv"
	"testing"
	"time"
)

func TestRate32(t *testing.T) {
	rate, _ := strconv.Atoi(os.Getenv("RATE32"))
	if rate < 1 || rate > 30 {
		t.Skip("explicit rate")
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
	seconds := 40
	if os.Getenv("LONG32") == "1" {
		seconds = 65
	}
	n := rate * seconds
	for i := range n {
		time.Sleep(time.Until(begin.Add(time.Second * time.Duration(i) / time.Duration(rate))))
		_, err := f.Accept(f.ctx, say(c, i+2, i+2, uuid.NewString(), 1, "finalized", 0, fmt.Sprintf("Please check service request number %d", i)))
		must(t, err)
		if (i+1)%rate == 0 {
			t.Log("BACKLOG", i+1, i+1-f.count(t, "outputs where accepted"))
		}
	}
	f.wait(t, func() bool { return f.count(t, "outputs where accepted") == n })
	var trace string
	must(t, f.QueryRow(f.ctx, `select json_agg(json_build_array(round(extract(epoch from j.created-a.received)*1000,3),round(extract(epoch from j.claimed-j.created)*1000,3),round(extract(epoch from pg_xact_commit_timestamp(o.xmin)-j.created)*1000,3),round(extract(epoch from pg_xact_commit_timestamp(o.xmin)-a.received)*1000,3),o.body->'duration_ms',round(extract(epoch from j.created)*1000,3),round(extract(epoch from j.claimed)*1000,3)) order by j.created)::text from jobs j join outputs o using(tenant,conversation,id) join journal a using(tenant,conversation,pos) where o.accepted`).Scan(&trace))
	t.Log("TRACE31", trace)
	t.Log("DRAIN", time.Since(begin), f.count(t, "jobs where state<>'accepted'"))
}
