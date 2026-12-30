package integration

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sentinel/internal/store"
	"sync/atomic"
	"testing"
	"time"
)

// Explicit standalone test. Bind only the project's fixed loopback inference address.
func TestService4(t *testing.T) {
	if os.Getenv("SERVICE4") != "1" {
		t.Skip("dedicated port required")
	}
	f := semantic(t)
	t.Setenv("INFERENCE_KEY", uuid.NewString())
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	addr := "127.0.0.1:18082"
	listener, e := net.Listen("tcp", addr)
	must(t, e)
	srv := http.Server{ReadHeaderTimeout: time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		_, _ = w.Write([]byte(`{"result":"MATCH"}`))
	})}
	go func() { _ = srv.Serve(listener) }()
	defer srv.Close()
	f.apply(t, say(c, 2, 2, uuid.NewString(), 1, "finalized", 0, "read that code"))
	j, e := f.Claim(f.ctx)
	must(t, e)
	v, err := j.Call(f.ctx)
	if !errors.Is(err, store.Invalid) {
		t.Fatal("malformed response accepted")
	}
	must(t, f.Complete(f.ctx, j, v, err))
	must(t, srv.Close())
	if f.count(t, "jobs where state='failed'") != 1 {
		t.Fatal("invalid response not visible")
	}
	launch := func() *exec.Cmd {
		cmd := exec.CommandContext(f.ctx, "../../../.audioenv/bin/python", "-m", "uvicorn", "service:app", "--app-dir", "../../../inference", "--host", "127.0.0.1", "--port", "18082", "--no-access-log")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		must(t, cmd.Start())
		t.Cleanup(func() {
			if cmd.ProcessState == nil {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			}
		})
		client := http.Client{Timeout: time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		f.wait(t, func() bool {
			r, e := client.Get("http://" + addr + "/ready")
			if e != nil {
				return false
			}
			r.Body.Close()
			return r.StatusCode == 200
		})
		return cmd
	}
	cmd := launch()
	stop := f.workers(t)
	defer stop()
	producer := make(chan error, 1)
	var count atomic.Int64
	go func() {
		for i := 3; i <= 102; i++ {
			_, err := f.Accept(f.ctx, say(c, i, i, uuid.NewString(), 1, "finalized", 0, "read that code"))
			if err != nil {
				producer <- err
				return
			}
			count.Add(1)
			time.Sleep(35 * time.Millisecond)
		}
		producer <- nil
	}()
	f.wait(t, func() bool { return f.count(t, "jobs where state='pending'") >= 3 })
	failed, e := f.Claim(f.ctx)
	must(t, e)
	must(t, cmd.Process.Kill())
	_ = cmd.Wait()
	beg := time.Now()
	r, err := failed.Call(f.ctx)
	if err == nil {
		t.Fatal("expected offline")
	}
	must(t, f.Complete(f.ctx, failed, r, err))
	launch()
	t.Log("RESTART4", time.Since(beg), count.Load(), f.count(t, "jobs where state in ('pending','retry')"))
	ctx, cancel := context.WithCancel(f.ctx)
	done := make(chan struct{})
	go func() { defer close(done); f.Infer(ctx) }()
	defer func() { cancel(); <-done }()
	must(t, <-producer)
	end := time.Now()
	f.wait(t, func() bool { return f.count(t, "outputs where accepted") == 100 })
	if f.count(t, "jobs where generation=2 and state='accepted'") != 1 || f.count(t, "alerts where state='CONFIRMED'") != 100 || f.count(t, "jobs where state='failed'") != 1 || f.count(t, "journal") != 102 {
		t.Fatal("wrong effects")
	}
	t.Log("SERVICE4", time.Since(end), time.Since(beg), "1 malformed terminal, 1 retry, 100 accepted")
	checkReplay4(t, f, c)
}
