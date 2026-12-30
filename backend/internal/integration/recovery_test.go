package integration

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sentinel/internal/core"
	"sentinel/internal/store"
	"sentinel/internal/workload"
	"strings"
	"testing"
)

func TestCrashWindows(t *testing.T) {
	if point := os.Getenv("SENTINEL_CRASH_CHILD"); point != "" {
		c, e := core.Load()
		must(t, e)
		ctx := t.Context()
		d, e := store.Open(ctx, c)
		must(t, e)
		d.Hook = func(s string) error {
			if s == point {
				os.Exit(71)
			}
			return nil
		}
		if strings.HasSuffix(point, "accept") {
			var a core.Event
			must(t, json.Unmarshal([]byte(os.Getenv("TEST_EVENT")), &a))
			_, e = d.Accept(ctx, a)
		} else {
			_, e = d.Step(ctx)
		}
		t.Fatalf("hook not reached %v", e)
	}
	for _, p := range []string{"before_accept", "after_accept", "before_fold", "before_commit", "after_commit"} {
		t.Run(p, func(t *testing.T) {
			f := setup(t)
			c, a := f.session(t)
			if !strings.HasSuffix(p, "accept") {
				_, e := f.Accept(f.ctx, a[0])
				must(t, e)
			}
			cmd := exec.CommandContext(f.ctx, os.Args[0], "-test.run=^TestCrashWindows$")
			cmd.Env = append(os.Environ(), "DATABASE_URL="+f.Cfg.URL, "SENTINEL_CRASH_CHILD="+p, "TEST_EVENT="+string(workload.Body(a[0])))
			out, e := cmd.CombinedOutput()
			var ex *exec.ExitError
			if !errors.As(e, &ex) || ex.ExitCode() != 71 {
				t.Fatalf("%v %s", e, out)
			}
			want := 1
			if p == "before_accept" {
				want = 0
			}
			if f.count(t, "journal") != want || f.count(t, "processing") != want {
				t.Fatal("admission")
			}
			x, e := f.Get(f.ctx, c.Tenant, c.ID)
			must(t, e)
			done := 0
			if p == "after_commit" {
				done = 1
			}
			if x.Processed != int64(done) || x.Checkpoint != int64(done) || f.count(t, "processing where status='done'") != done {
				t.Fatal("partial effect", x)
			}
			_, e = f.Accept(f.ctx, a[0])
			must(t, e)
			f.workers(t)
			f.wait(t, func() bool { return f.count(t, "processing where status='done' and attempts=1") == 1 })
			if f.count(t, "journal") != 1 {
				t.Fatal("duplicate")
			}
		})
	}
}
func TestRetryAndPoison(t *testing.T) {
	f := setup(t)
	c, a := f.session(t)
	for _, b := range a[:2] {
		_, e := f.Accept(f.ctx, b)
		must(t, e)
	}
	f.Hook = func(s string) error {
		if s == "before_fold" {
			return store.Retry
		}
		return nil
	}
	for i := 1; i <= f.Cfg.Attempts; i++ {
		worked, e := f.Step(f.ctx)
		must(t, e)
		if !worked {
			t.Fatal("no retry")
		}
		if i < f.Cfg.Attempts {
			if f.count(t, "processing where status='retry' and eligible>clock_timestamp() and attempts=$1", i) != 1 {
				t.Fatal("backoff")
			}
			_, e = f.Exec(f.ctx, "update conversations set wake=clock_timestamp()")
			must(t, e)
		}
	}
	f.Hook = nil
	x, e := f.Get(f.ctx, c.Tenant, c.ID)
	must(t, e)
	if x.Health != "BLOCKED" || x.Processed != 0 || f.count(t, "processing where status='terminal'") != 1 {
		t.Fatal(x)
	}
	if ok, e := f.Step(f.ctx); ok || e != nil {
		t.Fatal("terminal loop")
	}
	_, b := f.session(t)
	b[1].At = "2024-01-01T00:00:00Z"
	for _, v := range b[:3] {
		_, e := f.Accept(f.ctx, v)
		must(t, e)
	}
	for range 2 {
		_, e = f.Step(f.ctx)
		must(t, e)
	}
	if f.count(t, "processing where reason='invalid_lifecycle' and status='terminal' and attempts=1") != 1 {
		t.Fatal("invalid lifecycle")
	}
}
func TestCancellation(t *testing.T) {
	f := setup(t)
	c, a := f.session(t)
	_, e := f.Accept(f.ctx, a[0])
	must(t, e)
	ctx, cancel := context.WithCancel(f.ctx)
	defer cancel()
	f.Hook = func(p string) error {
		if p == "before_commit" {
			cancel()
			return ctx.Err()
		}
		return nil
	}
	if _, e = f.Step(ctx); e == nil {
		t.Fatal("cancelled commit")
	}
	x, e := f.Get(f.ctx, c.Tenant, c.ID)
	must(t, e)
	if x.Processed != 0 || x.State != "CREATED" {
		t.Fatal(x)
	}
	f.Hook = nil
	stop := f.workers(t)
	f.wait(t, func() bool { return f.count(t, "processing where status='done'") == 1 })
	stop()
}
func TestDatabaseOutage(t *testing.T) {
	dir := os.Getenv("SENTINEL_PRIVATE_CLUSTER")
	if !strings.HasPrefix(dir, "/tmp/sentinel.") || filepath.Dir(dir) != "/tmp" {
		t.Skip("requires scripts/native.sh private cluster")
	}
	f := setup(t)
	c, a := f.session(t)
	var path string
	must(t, f.QueryRow(f.ctx, "show data_directory").Scan(&path))
	real, e := filepath.EvalSymlinks(dir + "/db")
	must(t, e)
	server, e := filepath.EvalSymlinks(path)
	must(t, e)
	if real != server {
		t.Fatal("refuse unrelated cluster")
	}
	_, e = f.Accept(f.ctx, a[0])
	must(t, e)
	ctl := func(args ...string) {
		t.Helper()
		cmd := exec.Command("pg_ctl", append([]string{"-D", real, "-w"}, args...)...)
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("%v %s", e, out)
		}
	}
	ctl("-m", "fast", "stop")
	stopped := true
	defer func() {
		if stopped {
			ctl("-l", dir+"/server.log", "start")
		}
	}()
	f.workers(t)
	call := func(method, p string, v any, n int) {
		must(t, workload.Call(f.ctx, method, f.url+p, f.Cfg.Keys[0], "", v, n, nil))
	}
	call("GET", "/ready", nil, 503)
	call("GET", "/health", nil, 200)
	call("POST", "/v1/conversations/"+c.ID+"/events", a[1], 503)
	ctl("-l", dir+"/server.log", "start")
	stopped = false
	call("GET", "/ready", nil, 200)
	f.wait(t, func() bool { return f.count(t, "processing where status='done'") == 1 })
	if f.count(t, "journal") != 1 {
		t.Fatal("false ack")
	}
	call("POST", "/v1/conversations/"+c.ID+"/events", a[1], 202)
	f.wait(t, func() bool { return f.count(t, "processing where status='done'") == 2 })
}

func TestAbortedTransactionRetry(t *testing.T) {
	f := setup(t)
	c, a := f.session(t)
	_, e := f.Accept(f.ctx, a[0])
	must(t, e)
	_, e = f.Exec(f.ctx, `create function abort_projection() returns trigger language plpgsql as $$
begin if new.processed>old.processed then raise exception 'injected contention' using errcode='40001'; end if;return new;end $$;
create trigger aborted before update on conversations for each row execute function abort_projection()`)
	must(t, e)
	_, e = f.Step(f.ctx)
	must(t, e)
	x, e := f.Get(f.ctx, c.Tenant, c.ID)
	must(t, e)
	if x.State != "CREATED" || x.Processed != 0 || x.Health != "RETRY" || f.count(t, "processing where attempts=1 and status='retry'") != 1 {
		t.Fatal(x)
	}
	_, e = f.Exec(f.ctx, "drop trigger aborted on conversations")
	must(t, e)
	f.workers(t)
	f.wait(t, func() bool { return f.count(t, "processing where attempts=2 and status='done'") == 1 })
}
