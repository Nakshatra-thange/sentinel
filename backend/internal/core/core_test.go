package core_test

import (
	"github.com/google/uuid"
	"math/rand"
	"sentinel/internal/core"
	"sentinel/internal/store"
	"sentinel/internal/workload"
	"testing"
	"time"
)

func TestConfig(t *testing.T) {
	for k, v := range map[string]string{"HTTP_ADDR": "127.0.0.1:8080", "DATABASE_URL": "postgres://localhost/test", "AUTH_MODE": "local", "LOCAL_KEYS": "test-key-only-test-key-only", "POOL_SIZE": "5", "WORKERS": "2", "MAX_ATTEMPTS": "3", "MAX_BODY": "4096", "DB_TIMEOUT": "1s", "HTTP_TIMEOUT": "3s", "POLL": "5ms", "BACKOFF": "10ms", "MAX_BACKOFF": "1s", "SHUTDOWN": "5s", "LOG_LEVEL": "warn"} {
		t.Setenv(k, v)
	}
	c, e := core.Load()
	if e != nil {
		t.Fatal(e)
	}
	if core.Backoff(c, 2) != 20*time.Millisecond || core.Backoff(c, 20) != time.Second || store.Failure(store.Retry, 3, 3) != "terminal" || store.Failure(store.Invalid, 1, 3) != "terminal" || store.Failure(store.Retry, 1, 3) != "retry" {
		t.Fatal("retry")
	}
	for k, v := range map[string]string{"HTTP_ADDR": "0.0.0.0:1234", "DATABASE_URL": "", "AUTH_MODE": "", "LOCAL_KEYS": "", "POOL_SIZE": "1", "WORKERS": "0", "MAX_ATTEMPTS": "0", "MAX_BODY": "999999", "POLL": "0s", "BACKOFF": "2s", "SHUTDOWN": "1s", "LOG_LEVEL": "bad"} {
		t.Run(k, func(t *testing.T) {
			t.Setenv(k, v)
			if _, e := core.Load(); e == nil {
				t.Fatal("accepted invalid setting")
			}
		})
	}
}
func TestWire(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	c := store.Conversation{ID: uuid.NewString(), Tenant: store.Tenant(0), Create: workload.Fixture(r)}
	events := workload.Events(r, c, 5)
	for _, a := range events {
		if !a.Valid() {
			t.Fatal(a.Kind)
		}
	}
	for _, change := range []func(*core.Event){
		func(a *core.Event) { a.Seq = 1 }, func(a *core.Event) { a.Version = 2 }, func(a *core.Event) { a.ID = "abc" }, func(a *core.Event) { a.At = "bad" }, func(a *core.Event) { a.Kind = "future" },
	} {
		a := events[1]
		change(&a)
		if a.Valid() {
			t.Fatal("accepted bad envelope")
		}
	}
	for _, s := range []string{`{"role":"x","role":"x"}`, `{"Role":"x"}`, `{"unknown":1}`, `{"role":null}`} {
		if core.Decode([]byte(s), new(core.Participant)) {
			t.Fatal(s)
		}
	}
	for _, change := range []func(*core.Speech){func(p *core.Speech) { p.Rev = 0 }, func(p *core.Speech) { p.Text = "" }, func(p *core.Speech) { p.Role = "superuser" }, func(p *core.Speech) { p.End = "2020-01-01T00:00:00Z" }} {
		a := events[1]
		var p core.Speech
		if !core.Decode(a.Payload, &p) {
			t.Fatal("fixture")
		}
		change(&p)
		a.Payload = workload.Body(p)
		if a.Valid() {
			t.Fatal("speech")
		}
	}
}
func TestLifecycle(t *testing.T) {
	for _, x := range []struct {
		s, k, want string
		valid      bool
	}{{"CREATED", "conversation.started", "ACTIVE", true}, {"ACTIVE", "conversation.started", "", false}, {"CREATED", "transcript.partial", "", false}, {"ACTIVE", "conversation.ended", "DRAINING", true}, {"CLOSED", "conversation.ended", "", false}, {"DRAINING", "transcript.finalized", "", false}} {
		s, v := core.Transition(x.s, x.k)
		if v != x.valid || v && s != x.want {
			t.Fatal(x)
		}
	}
}
