package integration

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sentinel/internal/core"
	"sentinel/internal/store"
	"sentinel/internal/workload"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFaultChild4(t *testing.T) {
	role := os.Getenv("CHILD_ROLE4")
	if role == "" {
		t.Skip("subprocess")
	}
	cfg, e := core.Load()
	must(t, e)
	cfg.URL = os.Getenv("CHILD_URL4")
	ctx := t.Context()
	d, e := store.Open(ctx, cfg)
	must(t, e)
	defer d.Close()
	pause := func() { must(t, os.WriteFile(os.Getenv("MARK4"), []byte("ready"), 0600)); time.Sleep(30 * time.Second) }
	switch role {
	case "infer":
		j, e := d.Claim(ctx)
		must(t, e)
		if j.Generation != 1 {
			t.Fatal("unexpected generation")
		}
		pause()
	case "replay":
		for {
			v, e := d.Replay(ctx, store.Tenant(0), os.Getenv("CID4"), store.Override{Mode: "recorded"})
			must(t, e)
			if v.Status != "matched" {
				t.Fatal(v)
			}
			must(t, os.WriteFile(os.Getenv("MARK4"), nil, 0600))
		}
	case "before_commit", "during_deadline":
		d.Hook = func(p string) error {
			if p == role {
				pause()
			}
			return nil
		}
		_, e := d.Step(ctx)
		must(t, e)
	}
}

// A live producer retries the same events through process and connection loss.
// Only scripts/native.sh's disposable, socket-only database may be restarted.
func TestFault4(t *testing.T) {
	dir := os.Getenv("SENTINEL_PRIVATE_CLUSTER")
	if os.Getenv("FAULT4") != "1" || !strings.HasPrefix(dir, "/tmp/sentinel.") || filepath.Dir(dir) != "/tmp" {
		t.Skip("dedicated native cluster required")
	}
	f := semantic(t)
	var data, listen string
	must(t, f.QueryRow(f.ctx, "select current_setting('data_directory'),current_setting('listen_addresses')").Scan(&data, &listen))
	real, e := filepath.EvalSymlinks(dir + "/db")
	must(t, e)
	actual, e := filepath.EvalSymlinks(data)
	must(t, e)
	if listen != "" || actual != real {
		t.Fatal("not disposable socket cluster")
	}
	_, e = f.Exec(f.ctx, "insert into active_policy select tenant,code,version from policies where code='I2'")
	must(t, e)
	c := f.newCall(t, 0)
	other := f.newCall(t, 1)
	f.apply(t, start(c))
	f.apply(t, start(other))
	f.apply(t, progress(c, 2, 70))
	f.apply(t, say(c, 3, 3, uuid.NewString(), 1, "finalized", 0, "read that code"))
	var retries, posted atomic.Int64
	done := make(chan error, 1)
	go func() {
		for i := 2; i <= 101; i++ {
			a := say(other, i, i, uuid.NewString(), 1, "finalized", 0, "read that code")
			for {
				_, err := f.Accept(f.ctx, a)
				if err == nil {
					break
				}
				if f.ctx.Err() != nil || errors.Is(err, store.Conflict) {
					done <- err
					return
				}
				retries.Add(1)
				time.Sleep(10 * time.Millisecond)
			}
			posted.Add(1)
			time.Sleep(55 * time.Millisecond)
		}
		done <- nil
	}()
	f.wait(t, func() bool { return posted.Load() > 0 })
	kill := func(role string) {
		mark := filepath.Join(t.TempDir(), "pause")
		cmd := exec.CommandContext(f.ctx, os.Args[0], "-test.run=^TestFaultChild4$")
		cmd.Env = append(os.Environ(), "CHILD_URL4="+f.Cfg.URL, "CHILD_ROLE4="+role, "MARK4="+mark, "CID4="+c.ID)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		must(t, cmd.Start())
		defer func() {
			if cmd.ProcessState == nil {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			}
		}()
		f.wait(t, func() bool { _, e := os.Stat(mark); return e == nil })
		must(t, cmd.Process.Kill())
		if cmd.Wait() == nil {
			t.Fatal("missing kill")
		}
		t.Log("KILL4", role, "produced", posted.Load(), "pending", f.count(t, "processing where status<>'done'"))
	}
	kill("before_commit")
	kill("infer")
	kill("replay")
	_, e = f.Exec(f.ctx, "update obligations set eligible=now() where tenant=$1", c.Tenant)
	must(t, e)
	kill("during_deadline")
	if f.count(t, "obligations where fired is not null") != 0 || f.count(t, "jobs where state='running'") != 1 {
		t.Fatal("lost fence")
	}
	begin := time.Now()
	ctl := func(op string) {
		args := []string{"-D", dir + "/db", "-w", op}
		if op == "start" {
			args = append(args, "-l", dir+"/server.log")
		}
		b, e := exec.CommandContext(f.ctx, "pg_ctl", args...).CombinedOutput()
		if e != nil {
			t.Fatal(string(b))
		}
	}
	ctl("stop")
	time.Sleep(350 * time.Millisecond)
	ctl("start")
	f.Reset()
	must(t, f.Ready(f.ctx))
	t.Log("DATABASE4", time.Since(begin), "retries", retries.Load(), "pending", f.count(t, "processing where status<>'done'"))
	stop := f.workers(t)
	defer stop()
	f.wait(t, func() bool { return f.count(t, "obligations where fired is not null") == 1 })
	f.history(t, c, "I2", "C")
	t.Log("TIMER4", time.Since(begin), "produced", posted.Load())
	must(t, <-done)
	drain := time.Now()
	f.wait(t, func() bool { return f.count(t, "processing where status='done'") == 104 })
	t.Log("DRAIN4", time.Since(drain), "jobs", f.count(t, "jobs"))
	for n := 0; n < 101; {
		j, e := f.Claim(f.ctx)
		if errors.Is(e, store.Missing) {
			select {
			case <-time.After(25 * time.Millisecond):
				continue
			case <-f.ctx.Done():
				t.Fatal("timeout")
			}
		}
		must(t, e)
		must(t, f.Complete(f.ctx, j, answer(j), nil))
		must(t, f.Complete(f.ctx, j, answer(j), nil))
		n++
	}
	if f.count(t, "journal") != 104 || f.count(t, "outputs where accepted") != 101 || f.count(t, "jobs where generation=2") != 1 || f.count(t, "transitions where code='F2' and current_state='CONFIRMED'") != 101 || f.count(t, "processing where status='terminal'") != 0 {
		t.Fatal("bad recovery")
	}
	t.Log("RECOVERY4", time.Since(begin), "duplicate attempts", 101, "duplicate effects", 0, "retries", retries.Load())
	checkReplay4(t, f, c)
	checkReplay4(t, f, other)
}
func TestOperations4(t *testing.T) {
	f := semantic(t)
	c := f.newCall(t, 0)
	b := f.newCall(t, 1)
	f.apply(t, start(c))
	f.apply(t, start(b))
	for i := 2; i < 12; i++ {
		f.apply(t, say(c, i, i, uuid.NewString(), 1, "finalized", 0, "read that code"))
	}
	f.apply(t, say(b, 2, 2, uuid.NewString(), 1, "finalized", 0, "private canary"))
	for _, who := range []string{c.Tenant, b.Tenant, c.Tenant} {
		j, e := f.Claim(f.ctx)
		must(t, e)
		if j.Tenant != who {
			t.Fatal("starvation")
		}
		must(t, f.Complete(f.ctx, j, answer(j), nil))
	}
	get := func(key string, status int) string {
		r, e := http.NewRequest("GET", f.url+"/v1/metrics", nil)
		must(t, e)
		r.Header.Set("Authorization", "Bearer "+key)
		v, e := http.DefaultClient.Do(r)
		must(t, e)
		defer v.Body.Close()
		if v.StatusCode != status {
			t.Fatal(v.Status)
		}
		x, e := io.ReadAll(v.Body)
		must(t, e)
		return string(x)
	}
	var health map[string]string
	must(t, workload.Call(f.ctx, "GET", f.url+"/v1/diagnostics", f.Cfg.Keys[1], "", nil, 200, &health))
	if health["database"] != "available" {
		t.Fatal("health")
	}
	get("bad", 401)
	m := get(f.Cfg.Keys[1], 200)
	if !strings.Contains(m, "sentinel_scheduled 1\n") || strings.Contains(m, "canary") || strings.Contains(m, b.ID) {
		t.Fatal("leaked")
	}
	t.Log(m)
	must(t, workload.Call(f.ctx, "POST", f.url+"/v1/conversations/"+c.ID+"/events", f.Cfg.Keys[0], "", say(c, 12, 12, uuid.NewString(), 1, "finalized", 0, "hello"), 202, nil))
}
func TestPressure4(t *testing.T) {
	f := semantic(t)
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	var release []func()
	for range f.Cfg.Pool {
		x, e := f.Acquire(f.ctx)
		must(t, e)
		release = append(release, x.Release)
	}
	ctx, cancel := context.WithTimeout(f.ctx, 50*time.Millisecond)
	defer cancel()
	a := say(c, 2, 2, uuid.NewString(), 1, "finalized", 0, "hello")
	_, e := f.Accept(ctx, a)
	for _, fn := range release {
		fn()
	}
	if !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal("pool bound", e)
	}
	f.apply(t, a)
	if f.count(t, "journal") != 2 {
		t.Fatal("ambiguous commit")
	}
	t.Log("pool timeout 50ms, retry accepted once")
}
