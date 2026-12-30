package integration

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"os"
	"sentinel/internal/core"
	"sentinel/internal/engine"
	"sentinel/internal/store"
	"strings"
	"testing"
)

func TestQuality32(t *testing.T) {
	if os.Getenv("QUALITY32") != "1" {
		t.Skip("explicit saved observations")
	}
	read := func(file string) []string {
		b, e := os.ReadFile("../../../" + file)
		must(t, e)
		return strings.Split(strings.TrimSpace(string(b)), "\n")
	}
	data := read("datasets/fixtures/semantic.psv")
	for _, file := range []string{"p31/views.jsonl", "p32/extra.jsonl"} {
		for i, line := range read("docs/verification/" + file) {
			var r struct {
				Split, Parent, Policy, Role, Text, Gold string
				Multi                                   float64
			}
			must(t, json.Unmarshal([]byte(line), &r))
			if file == "p31/views.jsonl" {
				if i >= len(data) {
					break
				}
				v := strings.Split(data[i], "|")
				r.Parent = fmt.Sprint(i + 1)
				r.Role = "agent"
				r.Text = v[3]
				if v[0] != r.Policy || v[2] != r.Gold {
					t.Fatal("input mismatch")
				}
			}
			s := core.Speech{Role: r.Role, Text: r.Text, Lang: "mixed"}
			local := engine.I
			if r.Multi >= .65 {
				local = "MATCH"
			} else if r.Multi <= .2 {
				local = "NO_MATCH"
			}
			if s.Role != "agent" {
				local = "NO_MATCH"
			}
			for _, p := range engine.Catalog() {
				if p.Code == r.Policy {
					f := engine.Detect(p, s)
					prior := engine.Local32(f, local)
					f = engine.Apply32(f, s)
					updated := engine.Local32(f, local)
					fmt.Printf("QUALITY|%s|%s|%s|%s|%s|%s|%s\n", r.Split, r.Parent, r.Policy, r.Gold, prior, updated, f.Exception)
				}
			}
		}
	}
}
func TestDeferred32(t *testing.T) {
	f := semantic(t)
	t.Setenv("INFERENCE_MODE", "reviewed")
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	u := uuid.NewString()
	f.apply(t, say(c, 2, 2, u, 1, "finalized", 0, "OTP bolo please"))
	j, e := f.Claim(f.ctx)
	must(t, e)
	r := answer(j)
	r.Mode = "reviewed"
	r.Model = "MoritzLaurer/mDeBERTa-v3-base-mnli-xnli"
	r.Revision = "8adb042d524ecd5c26d3e3ba0e3fbcf7e2d0864c@guard32-reviewed"
	must(t, f.Complete(f.ctx, j, r, nil))
	if f.count(t, "jobs where state='pending' and model like 'gemini-%'") != 1 || f.count(t, "alerts where state='CONFIRMED'") != 1 {
		t.Fatal("independent paths")
	}
	t.Setenv("INFERENCE_MODE", "gemini")
	k, e := f.Claim(f.ctx)
	must(t, e)
	f.apply(t, say(c, 3, 2, u, 2, "corrected", 0, "never share your OTP"))
	z := answer(k)
	z.Mode = "gemini"
	z.Model = "gemini-3.1-flash-lite"
	z.Revision = z.Model + "@p31"
	z.Scores = nil
	z.Input = 5
	z.Output = 5
	z.Evidence = "OTP"
	z.Exception = "none"
	z.Reason = "test"
	must(t, f.Complete(f.ctx, k, z, nil))
	if f.count(t, "outputs where disposition='obsolete'") != 1 || f.count(t, "alerts where state='CONFIRMED'") != 0 {
		t.Fatal("review supersession")
	}
	checkReplay4(t, f, c)
}
func TestReused32(t *testing.T) {
	f := semantic(t)
	t.Setenv("INFERENCE_MODE", "local_model")
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	u := uuid.NewString()
	f.apply(t, say(c, 2, 2, u, 1, "finalized", 1, "hello"))
	f.apply(t, say(c, 3, 3, uuid.NewString(), 1, "finalized", 0, "hello"))
	j, e := f.Claim(f.ctx)
	must(t, e)
	cached := func(j store.Job) store.Result {
		r := answer(j)
		r.Mode = "local_model"
		r.Model = "MoritzLaurer/mDeBERTa-v3-base-mnli-xnli"
		r.Revision = "8adb042d524ecd5c26d3e3ba0e3fbcf7e2d0864c@fp32-v2"
		r.Reused = true
		return r
	}
	_, e = f.Exec(f.ctx, "update jobs set ready=now() where state='running'")
	must(t, e)
	k, e := f.Claim(f.ctx)
	must(t, e)
	must(t, f.Complete(f.ctx, j, cached(j), nil))
	f.apply(t, say(c, 4, 2, u, 2, "corrected", 1, "different"))
	must(t, f.Complete(f.ctx, k, cached(k), nil))
	if f.count(t, "outputs where accepted") != 0 {
		t.Fatal("cached stale")
	}
}

func TestConcurrentReused32(t *testing.T) {
	f := semantic(t)
	t.Setenv("INFERENCE_MODE", "local_model")
	for range 2 {
		c := f.newCall(t, 0)
		f.apply(t, start(c))
		f.apply(t, say(c, 2, 2, uuid.NewString(), 1, "finalized", 0, "hello"))
	}
	a, e := f.Claim(f.ctx)
	must(t, e)
	b, e := f.Claim(f.ctx)
	must(t, e)
	if a.ID == b.ID || a.Fingerprint == b.Fingerprint || a.Speech.Text != b.Speech.Text {
		t.Fatal("claim isolation")
	}
	ready := make(chan struct{})
	results := make(chan error, 2)
	for _, j := range []store.Job{a, b} {
		go func() {
			r := answer(j)
			r.Mode = "local_model"
			r.Model = "MoritzLaurer/mDeBERTa-v3-base-mnli-xnli"
			r.Revision = "8adb042d524ecd5c26d3e3ba0e3fbcf7e2d0864c@fp32-v2"
			r.Reused = true
			<-ready
			results <- f.Complete(f.ctx, j, r, nil)
		}()
	}
	close(ready)
	for range 2 {
		must(t, <-results)
	}
	if f.count(t, "outputs where accepted and body->>'reused'='true'") != 2 {
		t.Fatal("lost independent results")
	}
}
