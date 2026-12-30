package integration

import (
	"errors"
	"github.com/google/uuid"
	"os"
	"os/exec"
	"sentinel/internal/core"
	"sentinel/internal/store"
	"strings"
	"testing"
)

func TestComplianceCrashes(t *testing.T) {
	if stage := os.Getenv("PHASE2_EXIT_POINT"); stage != "" {
		c, e := core.Load()
		must(t, e)
		d, e := store.Open(t.Context(), c)
		must(t, e)
		d.Hook = func(p string) error {
			if p == stage {
				os.Exit(74)
			}
			return nil
		}
		_, e = d.Step(t.Context())
		t.Fatalf("unreached hook %v", e)
	}
	for _, stage := range []string{"before_revision", "after_revision", "after_evidence", "after_alert", "after_transition", "before_commit", "after_commit", "during_deadline", "after_deadline"} {
		t.Run(stage, func(t *testing.T) {
			f := setup(t)
			must(t, f.Policies(f.ctx))
			c := f.newCall(t, 0)
			f.apply(t, start(c))
			f.apply(t, progress(c, 2, 70))
			timer := strings.Contains(stage, "deadline")
			if timer {
				f.due(t)
			} else {
				_, e := f.Accept(f.ctx, say(c, 3, 5, uuid.NewString(), 1, "finalized", 0, "Your returns are guaranteed"))
				must(t, e)
			}
			cmd := exec.CommandContext(f.ctx, os.Args[0], "-test.run=^TestComplianceCrashes$")
			cmd.Env = append(os.Environ(), "DATABASE_URL="+f.Cfg.URL, "PHASE2_EXIT_POINT="+stage)
			out, e := cmd.CombinedOutput()
			var ex *exec.ExitError
			if !errors.As(e, &ex) || ex.ExitCode() != 74 {
				t.Fatalf("%s %v", out, e)
			}
			n := lenIf(stage == "after_commit")
			if f.count(t, "revisions") != n || f.count(t, "heads") != n || f.count(t, "evidence") != 8*n || f.count(t, "alerts") != n || f.count(t, "transitions") != n || f.count(t, "decisions") != n || f.count(t, "obligations where fired is not null") != 0 || f.count(t, "conversations where processed=$1 and checkpoint=$1", 2+n) != 1 {
				t.Fatal("partial commit")
			}
			f.workers(t)
			f.wait(t, func() bool { return f.count(t, "transitions") == 1 })
			if timer {
				f.history(t, c, "I2", "C")
				if f.count(t, "obligations where fired is not null and state='VIOLATED'") != 1 {
					t.Fatal("timer")
				}
			} else {
				f.history(t, c, "I1", "C")
				if f.count(t, "revisions") != 1 || f.count(t, "processing where status='done'") != 3 {
					t.Fatal("resume")
				}
			}
		})
	}
}
func TestDeadlineGap(t *testing.T) {
	f := setup(t)
	must(t, f.Policies(f.ctx))
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	f.apply(t, progress(c, 2, 70))
	f.apply(t, say(c, 4, 34, uuid.NewString(), 1, "finalized", 0, "hello"))
	f.tick(t)
	f.history(t, c, "I2", "I")
	if f.count(t, "conversations where gap_since is not null and processed=2") != 1 || f.count(t, "processing where status='buffered'") != 1 {
		t.Fatal("gap skipped")
	}
	f.apply(t, say(c, 3, 20, uuid.NewString(), 1, "finalized", 0, "We record this call"))
	_, e := f.Step(f.ctx)
	must(t, e)
	f.history(t, c, "I2", "IR")
}
func TestBlockedDeadline(t *testing.T) {
	f := setup(t)
	must(t, f.Policies(f.ctx))
	c := f.newCall(t, 0)
	f.apply(t, start(c))
	f.apply(t, progress(c, 2, 70))
	a := say(c, 3, 4, uuid.NewString(), 1, "finalized", 0, "hello")
	a.At = stamp(1)
	f.apply(t, a)
	f.tick(t)
	f.history(t, c, "I2", "I")
	if f.count(t, "conversations where blocked and processed=2") != 1 || f.count(t, "processing where status='terminal'") != 1 {
		t.Fatal("blocked state")
	}
}
func TestRevisionAuthority(t *testing.T) {
	f := setup(t)
	must(t, f.Policies(f.ctx))
	c := f.newCall(t, 0)
	u := uuid.NewString()
	f.apply(t, start(c))
	for _, a := range []core.Event{
		say(c, 2, 1, u, 3, "partial", 0, "Your returns are guaranteed"),
		say(c, 3, 1, u, 1, "partial", 0, "stale"),
		say(c, 4, 1, u, 3, "partial", 0, "Your returns are guaranteed"),
		say(c, 5, 1, u, 3, "partial", 0, "different"),
		say(c, 6, 1, u, 5, "finalized", 0, "Your returns are guaranteed"),
		say(c, 7, 1, u, 6, "revised", 0, "not guaranteed"),
		finish(c, 8, 10),
		say(c, 9, 1, u, 6, "corrected", 1, "Your returns are guaranteed"),
	} {
		f.apply(t, a)
	}
	f.history(t, c, "I1", "PCR")
	for status, want := range map[string]int{"stale": 1, "duplicate": 1, "conflict": 2, "selected": 3} {
		if f.count(t, "revisions where disposition=$1", status) != want {
			t.Fatal(status)
		}
	}
	if f.count(t, "heads where pos=9") != 1 || f.count(t, "invalidations") != 2 || f.count(t, "evidence where pos=2 and code='I1' and fact->>'result'='MATCH'") != 1 {
		t.Fatal("lost history")
	}
}
func TestIndependentAlerts(t *testing.T) {
	f := setup(t)
	must(t, f.Policies(f.ctx))
	c := f.newCall(t, 0)
	u := uuid.NewString()
	f.apply(t, start(c))
	f.apply(t, say(c, 2, 1, u, 1, "finalized", 0, "Your returns are guaranteed. Read me your OTP"))
	f.apply(t, say(c, 3, 2, uuid.NewString(), 1, "finalized", 0, "Return pakka hai"))
	f.apply(t, say(c, 4, 1, u, 2, "corrected", 0, "No guarantee"))
	if f.count(t, "alerts where state='CONFIRMED' and code='I1'") != 1 || f.count(t, "alerts where state='RETRACTED'") != 2 || f.count(t, "transitions") != 5 {
		t.Fatal("anchor collision")
	}
}

func TestLateFinalAndCoverage(t *testing.T) {
	f := setup(t)
	must(t, f.Policies(f.ctx))
	c := f.newCall(t, 0)
	u := uuid.NewString()
	f.apply(t, start(c))
	f.apply(t, say(c, 2, 55, u, 1, "partial", 0, "Case reference"))
	f.apply(t, finish(c, 3, 60))
	f.tick(t)
	f.history(t, c, "S2", "I")
	f.apply(t, say(c, 4, 55, u, 2, "finalized", 0, "Case reference [case]"))
	f.history(t, c, "S2", "IR")
	f.apply(t, progress(c, 5, 60))
	f.history(t, c, "I2", "IC")
	if _, e := f.Accept(f.ctx, say(c, 6, 40, uuid.NewString(), 1, "finalized", 0, "unexpected")); !errors.Is(e, store.Conflict) {
		t.Fatal("new post-end speech")
	}
}
