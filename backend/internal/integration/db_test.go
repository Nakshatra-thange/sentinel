package integration

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"log/slog"
	"math/rand"
	"net/http/httptest"
	"net/url"
	"os"
	"sentinel/internal/api"
	"sentinel/internal/core"
	"sentinel/internal/store"
	"sentinel/internal/workload"
	"sync"
	"testing"
	"time"
)

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}

type fixture struct {
	*store.DB
	ctx context.Context
	url string
	r   *rand.Rand
}

func setup(t *testing.T) *fixture {
	t.Helper()
	if os.Getenv("INTEGRATION") != "1" {
		t.Skip("requires INTEGRATION=1")
	}
	c, e := core.Load()
	must(t, e)
	slog.SetLogLoggerLevel(c.Level)
	if len(c.Keys) < 2 || c.Workers < 2 {
		t.Fatal("need two tenants and workers")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	root, e := store.Open(ctx, c)
	must(t, e)
	name := "test_" + fmt.Sprintf("%x", uuid.New())
	_, e = root.Exec(ctx, "create schema "+name)
	must(t, e)
	t.Cleanup(func() {
		defer root.Close()
		defer cancel()
		op, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		root.Reset()
		_, e := root.Exec(op, "drop schema "+name+" cascade")
		must(t, e)
	})
	u, e := url.Parse(c.URL)
	must(t, e)
	q := u.Query()
	q.Set("search_path", name)
	u.RawQuery = q.Encode()
	c.URL = u.String()
	d, e := store.Open(ctx, c)
	must(t, e)
	t.Cleanup(d.Close)
	if d.Ready(ctx) == nil {
		t.Fatal("ready before migration")
	}
	must(t, d.Migrate(ctx))
	must(t, d.Migrate(ctx))
	must(t, d.Ready(ctx))
	must(t, d.Seed(ctx))
	s := httptest.NewServer(api.Handler(d))
	t.Cleanup(s.Close)
	return &fixture{d, ctx, s.URL, rand.New(rand.NewSource(1729))}
}
func (f *fixture) session(t *testing.T) (store.Conversation, []core.Event) {
	c, e := f.Create(f.ctx, store.Tenant(0), uuid.NewString(), workload.Fixture(f.r))
	must(t, e)
	return c, workload.Events(f.r, c, 5)
}
func (f *fixture) workers(t *testing.T) func() {
	ctx, cancel := context.WithCancel(f.ctx)
	done := make(chan struct{})
	go func() { defer close(done); f.Run(ctx) }()
	stop := func() {
		cancel()
		select {
		case <-done:
		case <-time.After(f.Cfg.Shutdown):
			t.Fatal("shutdown")
		}
	}
	t.Cleanup(stop)
	return stop
}
func (f *fixture) wait(t *testing.T, check func() bool) {
	t.Helper()
	deadline := time.After(30 * time.Second)
	for !check() {
		select {
		case <-deadline:
			t.Fatal("condition timed out")
		case <-time.After(10 * time.Millisecond):
		}
	}
}
func (f *fixture) count(t *testing.T, s string, args ...any) int {
	t.Helper()
	var n int
	must(t, f.QueryRow(f.ctx, "select count(*) from "+s, args...).Scan(&n))
	return n
}
func TestSchema(t *testing.T) {
	f := setup(t)
	c, events := f.session(t)
	if f.count(t, "tenants") < 2 || f.count(t, "pg_indexes where schemaname=current_schema() and indexname in ('work_status','runnable')") != 2 {
		t.Fatal("migration")
	}
	_, e := f.Accept(f.ctx, events[0])
	must(t, e)
	for _, sql := range []string{"insert into journal select * from journal", "update journal set seq=3", "delete from journal", "insert into processing(tenant,conversation,pos) select '" + store.Tenant(1) + "',conversation,pos from journal", "update conversations set processed=55", "insert into conversations(tenant,id,request_key,spec) values('" + uuid.NewString() + "','" + c.ID + "','" + uuid.NewString() + "','{}')"} {
		if _, e := f.Exec(f.ctx, sql); e == nil {
			t.Fatal(sql)
		}
	}
}
func TestContended(t *testing.T) {
	f := setup(t)
	c, a := f.session(t)
	f.workers(t)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range 40 {
		wg.Go(func() {
			<-start
			b := a[0]
			if i%2 == 1 {
				b.At = "2025-12-31T23:59:59Z"
			}
			_, e := f.Accept(f.ctx, b)
			if e != nil && !errors.Is(e, store.Conflict) {
				t.Error(e)
			}
		})
	}
	close(start)
	wg.Wait()
	if f.count(t, "journal") != 1 {
		t.Fatal("identity")
	}
	for _, i := range []int{4, 3, 1, 2} {
		_, e := f.Accept(f.ctx, a[i])
		must(t, e)
	}
	f.wait(t, func() bool {
		x, e := f.Get(f.ctx, c.Tenant, c.ID)
		must(t, e)
		return x.Processed == 5 && x.State == "DRAINING"
	})
	if f.count(t, "processing where attempts=1 and status='done'") != 5 {
		t.Fatal("effects")
	}
}
func TestOrdering(t *testing.T) {
	f := setup(t)
	c, a := f.session(t)
	for _, i := range []int{4, 0, 2, 3} {
		_, e := f.Accept(f.ctx, a[i])
		must(t, e)
	}
	for range 2 {
		_, e := f.Step(f.ctx)
		must(t, e)
	}
	x, e := f.Get(f.ctx, c.Tenant, c.ID)
	must(t, e)
	if x.Processed != 1 || x.Pending != 3 || x.Ended != nil || x.Health != "BUFFERING" {
		t.Fatal(x)
	}
	b := a[1]
	b.Source = uuid.NewString()
	if _, e = f.Accept(f.ctx, b); !errors.Is(e, store.Invalid) {
		t.Fatal(e)
	}
	b = a[3]
	b.ID = uuid.NewString()
	if _, e = f.Accept(f.ctx, b); !errors.Is(e, store.Conflict) {
		t.Fatal(e)
	}
	_, e = f.Accept(f.ctx, a[1])
	must(t, e)
	f.workers(t)
	f.wait(t, func() bool { x, e = f.Get(f.ctx, c.Tenant, c.ID); must(t, e); return x.State == "CLOSED" })
	if x.Processed != 5 || x.Pending != 0 || !x.Ended.Equal(core.Time(a[4].At)) {
		t.Fatal(x)
	}
}

func TestSkipLockedConversation(t *testing.T) {
	f := setup(t)
	one, a := f.session(t)
	two, b := f.session(t)
	for _, input := range []core.Event{a[0], b[0]} {
		_, e := f.Accept(f.ctx, input)
		must(t, e)
	}
	tx, e := f.Begin(f.ctx)
	must(t, e)
	defer tx.Rollback(f.ctx)
	_, e = tx.Exec(f.ctx, "select 1 from conversations where tenant=$1 and id=$2 for update", one.Tenant, one.ID)
	must(t, e)
	ok, e := f.Step(f.ctx)
	must(t, e)
	x, e := f.Get(f.ctx, two.Tenant, two.ID)
	must(t, e)
	if !ok || x.Processed != 1 {
		t.Fatal("locked neighbor stalled progress")
	}
	must(t, tx.Rollback(f.ctx))
	ok, e = f.Step(f.ctx)
	must(t, e)
	if !ok {
		t.Fatal("released conversation not reclaimed")
	}
}
