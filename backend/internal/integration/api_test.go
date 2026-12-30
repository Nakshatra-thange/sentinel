package integration

import (
	"bytes"
	"encoding/json"
	"github.com/google/uuid"
	"io"
	"net/http"
	"sentinel/internal/store"
	"sentinel/internal/workload"
	"strings"
	"testing"
)

func TestHTTP(t *testing.T) {
	f := setup(t)
	k, b := f.Cfg.Keys[0], f.Cfg.Keys[1]
	id := uuid.NewString()
	call := func(method, path, key string, body []byte, want int) []byte {
		t.Helper()
		req, e := http.NewRequestWithContext(f.ctx, method, f.url+path, bytes.NewReader(body))
		must(t, e)
		if key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
		req.Header.Set("Idempotency-Key", id)
		res, e := http.DefaultClient.Do(req)
		must(t, e)
		defer res.Body.Close()
		v, e := io.ReadAll(res.Body)
		must(t, e)
		if res.StatusCode != want || !json.Valid(v) {
			t.Fatalf("%d %s", res.StatusCode, v)
		}
		return v
	}
	base := "/v1/conversations"
	for _, s := range []string{"", "wrong"} {
		call("POST", base, s, nil, 401)
	}
	call("GET", "/ready", "", nil, 200)
	call("GET", "/health", "", nil, 200)
	spec := workload.Body(workload.Fixture(f.r))
	v := call("POST", base, k, spec, 201)
	if !bytes.Equal(v, call("POST", base, k, spec, 201)) {
		t.Fatal("creation retry")
	}
	call("POST", base, k, workload.Body(workload.Fixture(f.r)), 409)
	var c store.Conversation
	must(t, json.Unmarshal(v, &c))
	path := base + "/" + c.ID
	events := path + "/events"
	call("GET", path, b, nil, 404)
	call("GET", events, b, nil, 404)
	call("GET", path, k, nil, 200)
	a := workload.Events(f.r, c, 5)
	start := workload.Body(a[0])
	call("POST", events, b, start, 404)
	foreign := a[0]
	foreign.Tenant = store.Tenant(1)
	call("POST", events, b, workload.Body(foreign), 404)
	call("POST", events, k, []byte("{"), 400)
	call("POST", events, k, bytes.Repeat([]byte("x"), f.Cfg.Size+1), 413)
	bad := a[0]
	bad.Version = 2
	call("POST", events, k, workload.Body(bad), 422)
	bad = a[0]
	bad.Payload = []byte("{}")
	call("POST", events, k, workload.Body(bad), 422)
	bad = a[1]
	bad.Kind = "unknown"
	call("POST", events, k, workload.Body(bad), 422)
	receipt := call("POST", events, k, start, 202)
	var m map[string]any
	must(t, json.Unmarshal(start, &m))
	if !bytes.Equal(receipt, call("POST", events, k, workload.Body(m), 202)) {
		t.Fatal("equivalence")
	}
	bad = a[0]
	bad.At = "2025-01-01T00:00:00Z"
	call("POST", events, k, workload.Body(bad), 409)
	call("POST", events, k, workload.Body(a[1]), 202)
	call("GET", events+"?cursor=-1", k, nil, 400)
	p := string(call("GET", events+"?limit=1", k, nil, 200))
	if !strings.Contains(p, a[0].ID) || !strings.Contains(p, a[0].At) || strings.Contains(p, a[1].ID) || !strings.Contains(p, "\"next_cursor\":1") {
		t.Fatal(p)
	}
	p = string(call("GET", events+"?cursor=1", k, nil, 200))
	if !strings.Contains(p, a[1].ID) || strings.Contains(p, a[0].ID) {
		t.Fatal(p)
	}
}
