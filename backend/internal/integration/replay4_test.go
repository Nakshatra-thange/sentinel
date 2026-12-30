package integration

import (
	"context"
	"github.com/google/uuid"
	"net/url"
	"os"
	"os/exec"
	"sentinel/internal/core"
	"sentinel/internal/engine"
	"sentinel/internal/store"
	"sentinel/internal/workload"
	"strings"
	"testing"
	"time"
)

func checkReplay4(t *testing.T, f *fixture, c store.Conversation) string {
	t.Helper()
	var hash string
	for range 2 {
		beg := time.Now()
		x, e := f.Replay(f.ctx, c.Tenant, c.ID, store.Override{Mode: "recorded"})
		must(t, e)
		if x.Status != "matched" || x.Original != x.Rebuilt || hash != "" && hash != x.Rebuilt {
			t.Fatalf("replay %v", x)
		}
		hash = x.Rebuilt
		t.Log("MATCH4", x.Steps, hash, time.Since(beg).Microseconds(), x.Settled)
	}
	return hash
}
func TestRestartChild4(t *testing.T) {
	if os.Getenv("CHILD4") == "" {
		t.Skip("subprocess")
	}
	cfg, e := core.Load()
	must(t, e)
	cfg.URL = os.Getenv("CHILD4")
	d, e := store.Open(t.Context(), cfg)
	must(t, e)
	defer d.Close()
	v, e := d.Replay(t.Context(), store.Tenant(0), os.Getenv("ID4"), store.Override{Mode: "recorded"})
	must(t, e)
	if v.Rebuilt != os.Getenv("HASH4") || v.Status != "matched" {
		t.Fatal(v)
	}
	t.Log("restart", v.Rebuilt)
}
func TestReplay4(t *testing.T) {
	f := setup(t)
	must(t, f.Policies(f.ctx))
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	u := uuid.NewString()
	f.apply(t, say(c, 2, 2, u, 1, "partial", 0, "Your returns are guaranteed"))
	f.apply(t, say(c, 3, 2, u, 2, "revised", 0, "Your returns are not guaranteed"))
	f.apply(t, say(c, 4, 2, u, 3, "finalized", 0, "Your returns are guaranteed"))
	f.apply(t, say(c, 5, 2, u, 4, "corrected", 0, "Your returns are not guaranteed"))
	f.history(t, c, "I1", "PRCR")
	f.apply(t, say(c, 6, 6, uuid.NewString(), 1, "finalized", 0, "you are an idiot"))
	f.history(t, c, "S1", "C")
	p := engine.Catalog()[6]
	p.Version = 2
	p.Terms = []string{"unrelated insult"}
	must(t, f.Publish(f.ctx, c.Tenant, p))
	must(t, f.Activate(f.ctx, c.Tenant, "S1", 2, 1))
	f.apply(t, progress(c, 7, 35))
	f.tick(t)
	f.history(t, c, "I2", "C")
	f.apply(t, say(c, 8, 4, uuid.NewString(), 1, "finalized", 0, "We record this call"))
	f.history(t, c, "I2", "CR")
	window := engine.Catalog()[1]
	window.Seconds = 2
	window.Version = 2
	must(t, f.Publish(f.ctx, c.Tenant, window))
	alt, e := f.Replay(f.ctx, c.Tenant, c.ID, store.Override{Mode: "policy", Code: "I2", Version: 2})
	must(t, e)
	if alt.Window == nil || alt.Window.Before != "SATISFIED" || alt.Window.After != "VIOLATED" {
		t.Fatal(alt)
	}
	t.Log("WINDOW_CHANGE4", alt.Window)
	hash := checkReplay4(t, f, c)
	path := f.url + "/v1/conversations/" + c.ID + "/replays"
	var v store.ReplayResult
	must(t, workload.Call(f.ctx, "POST", path, f.Cfg.Keys[0], "", store.Override{Mode: "policy", Code: "S1", Version: 2}, 200, &v))
	if v.Policies["S1"] != 1 || v.Status != "counterfactual" || len(v.Changes) != 3 {
		t.Fatal(v)
	}
	found := false
	for _, a := range v.Changes {
		if a.Before == "CONFIRMED" && a.After == "RETRACTED" {
			found = true
		}
	}
	if !found {
		t.Fatal(v)
	}
	t.Log("POLICY4", v.Alternative)
	must(t, workload.Call(f.ctx, "POST", path, f.Cfg.Keys[1], "", store.Override{Mode: "recorded"}, 404, nil))
	must(t, workload.Call(f.ctx, "POST", path, f.Cfg.Keys[0], "", store.Override{Mode: "threshold", Code: "I1", Threshold: .9}, 422, nil))
	if checkReplay4(t, f, c) != hash {
		t.Fatal("contamination")
	}
	cmd := exec.CommandContext(f.ctx, os.Args[0], "-test.run=^TestRestartChild4$", "-test.v")
	cmd.Env = append(os.Environ(), "CHILD4="+f.Cfg.URL, "ID4="+c.ID, "HASH4="+hash)
	b, e := cmd.CombinedOutput()
	t.Log(string(b))
	must(t, e)
	f.apply(t, say(c, 10, 10, uuid.NewString(), 1, "finalized", 0, "hello"))
	if f.count(t, "conversations where gap_since is not null") != 1 {
		t.Fatal("gap")
	}
	checkReplay4(t, f, c)
}
func TestThreshold4(t *testing.T) {
	f := semantic(t)
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	f.apply(t, say(c, 2, 2, uuid.NewString(), 1, "finalized", 0, "read that code"))
	j, e := f.Claim(f.ctx)
	must(t, e)
	r := answer(j)
	r.Scores = []float64{.72, .18, .1}
	must(t, f.Complete(f.ctx, j, r, nil))
	x, e := f.Replay(f.ctx, c.Tenant, c.ID, store.Override{Mode: "threshold", Code: "F2", Threshold: .8})
	must(t, e)
	if len(x.Changes) != 1 || x.Changes[0].Before != engine.C || x.Changes[0].After != engine.I {
		t.Fatal(x)
	}
	t.Log("THRESHOLD4", x.Alternative)
	checkReplay4(t, f, c)
	ctx, cancel := context.WithCancel(f.ctx)
	cancel()
	if _, e = f.Replay(ctx, c.Tenant, c.ID, store.Override{Mode: "recorded"}); e == nil {
		t.Fatal("cancel")
	}
}

func TestLegacy4(t *testing.T) {
	f := setup(t)
	// A second schema starts at the exact 003 schema shared by 3 and 3.2.
	schema := "up_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	_, e := f.Exec(f.ctx, "create schema "+schema)
	must(t, e)
	defer func() { _, e := f.Exec(f.ctx, "drop schema "+schema+" cascade"); must(t, e) }()
	u, e := url.Parse(f.Cfg.URL)
	must(t, e)
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	cfg := f.Cfg
	cfg.URL = u.String()
	d, e := store.Open(f.ctx, cfg)
	must(t, e)
	defer d.Close()
	for _, v := range []string{"001", "002", "003"} {
		b, e := os.ReadFile("../store/" + v + ".sql")
		must(t, e)
		_, e = d.Exec(f.ctx, string(b))
		must(t, e)
	}
	must(t, d.Seed(f.ctx))
	must(t, d.Policies(f.ctx))
	c, e := d.Create(f.ctx, store.Tenant(0), uuid.NewString(), workload.Fixture(f.r))
	must(t, e)
	a := start(c)
	receipt, e := d.Accept(f.ctx, a)
	must(t, e)
	must(t, d.Migrate(f.ctx))
	must(t, d.Migrate(f.ctx))
	again, e := d.Accept(f.ctx, a)
	must(t, e)
	if !receipt.Received.Equal(again.Received) {
		t.Fatal("legacy change")
	}
	v, e := d.Replay(f.ctx, c.Tenant, c.ID, store.Override{Mode: "recorded"})
	must(t, e)
	if v.Status != "blocked" {
		t.Fatal("invented origin")
	}
	_, e = d.Step(f.ctx)
	must(t, e)
	v, e = d.Replay(f.ctx, c.Tenant, c.ID, store.Override{Mode: "recorded"})
	must(t, e)
	if v.Status != "partial" {
		t.Fatal("missing historical gap")
	}
}

func TestEarlier4(t *testing.T) {
	f := setup(t)
	must(t, f.Policies(f.ctx))
	t.Setenv("INFERENCE_MODE", "targeted")
	t.Setenv("DETECTION", "hybrid")
	_, e := f.Exec(f.ctx, "delete from active_policy where code<>'I4'")
	must(t, e)
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	f.apply(t, say(c, 2, 2, uuid.NewString(), 1, "finalized", 0, "Your investment will double."))
	j, e := f.Claim(f.ctx)
	must(t, e)
	r := answer(j)
	r.Mode = "targeted"
	r.Model = "MoritzLaurer/mDeBERTa-v3-base-mnli-xnli"
	r.Revision = "8adb042d524ecd5c26d3e3ba0e3fbcf7e2d0864c@guard32-targeted"
	must(t, f.Complete(f.ctx, j, r, nil))
	v, e := f.Replay(f.ctx, c.Tenant, c.ID, store.Override{Mode: "earlier_hybrid", Code: "I4"})
	must(t, e)
	if len(v.Changes) != 1 || v.Changes[0].After != engine.C || v.Changes[0].Before != engine.R {
		t.Fatal("expected cross-policy match in earlier hybrid")
	}
	if f.count(t, "alerts") != 0 {
		t.Fatal("counterfactual published")
	}
	checkReplay4(t, f, c)
}

func TestReplayLimit4(t *testing.T) {
	f := setup(t)
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	// Simulate oversized history in a disposable schema. No live projection writes.
	_, e := f.Exec(f.ctx, `insert into replay_changes(tenant,conversation,relation,operation,image)
 select tenant,conversation,relation,operation,image from replay_changes cross join generate_series(1,32769) where relation='processing' limit 32769`)
	must(t, e)
	v, e := f.Replay(f.ctx, c.Tenant, c.ID, store.Override{Mode: "recorded"})
	if e != store.Invalid || v.Diagnostic != "history limit" || v.Status != "failed" {
		t.Fatal("expected bounded failure", v.Status, v.Diagnostic, e)
	}
	if f.count(t, "processing where status='done'") != 1 || f.count(t, "journal") != 1 {
		t.Fatal("operational mutation")
	}
}
