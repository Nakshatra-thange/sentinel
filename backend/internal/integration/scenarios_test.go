package integration

import (
	"github.com/google/uuid"
	"os"
	"sentinel/internal/engine"
	"sentinel/internal/store"
	"strconv"
	"strings"
	"testing"
)

func TestEngineering(t *testing.T) {
	f := setup(t)
	must(t, f.Policies(f.ctx))
	data, e := os.ReadFile("../../../datasets/fixtures/engineering.psv")
	must(t, e)
	languages := map[string]int{}
	counts := map[string]int{}
	ids := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" || line[0] == '#' {
			continue
		}
		v := strings.Split(line, "|")
		if len(v) != 8 || ids[v[0]] {
			t.Fatal(line)
		}
		ids[v[0]] = true
		code := v[1]
		t.Run(v[0], func(t *testing.T) {
			// Isolate one catalog policy before pinning.
			_, e := f.Exec(f.ctx, "delete from active_policy where tenant=$1", store.Tenant(0))
			must(t, e)
			version := 1
			if v[0] == "guarantee_catalog" {
				p := engine.Catalog()[0]
				p.Context = "catalog_backed"
				p.Version = 2
				version = 2
				must(t, f.Publish(f.ctx, store.Tenant(0), p))
			}
			must(t, f.Activate(f.ctx, store.Tenant(0), code, version, 0))
			c := f.newCall(t, 0)
			f.apply(t, start(c))
			n := 1
			if v[3] != "-" {
				s, e := strconv.Atoi(v[3])
				must(t, e)
				n++
				f.apply(t, progress(c, n, s))
			}
			uids := map[byte]string{}
			revs := map[byte]int{}
			last := 0
			for _, step := range strings.Split(v[4], ";") {
				if step == "T" {
					f.tick(t)
					continue
				}
				n++
				if step[0] == 'E' {
					s, e := strconv.Atoi(step[1:])
					must(t, e)
					f.apply(t, finish(c, n, s))
					continue
				}
				h, text, _ := strings.Cut(step, " ")
				k := len(h) - 3
				s, e := strconv.Atoi(h[:k])
				must(t, e)
				role := strings.IndexByte("acu", h[k])
				kind := map[byte]string{'p': "partial", 'r': "revised", 'f': "finalized", 'k': "corrected"}[h[k+1]]
				id := h[k+2]
				if uids[id] == "" {
					uids[id] = uuid.NewString()
				}
				revs[id]++
				f.apply(t, say(c, n, s, uids[id], revs[id], kind, role, text))
				last = n
			}
			for id, u := range uids {
				if f.count(t, "heads join revisions using(tenant,conversation,utterance,pos) where conversation=$1 and utterance=$2 and revision=$3", c.ID, u, revs[id]) != 1 {
					t.Fatal("authority")
				}
			}
			if f.count(t, "conversations where id=$1 and not blocked and processed=$2 and checkpoint=$2", c.ID, n) != 1 {
				t.Fatal("processing")
			}
			var result string
			must(t, f.QueryRow(f.ctx, "select fact->>'result' from evidence where conversation=$1 and pos=$2 and code=$3", c.ID, last, code).Scan(&result))
			if result != map[string]string{"X": "NOT_APPLICABLE", "M": "MATCH", "N": "NO_MATCH", "I": "INDETERMINATE"}[v[5]] {
				t.Fatal(result, v[5])
			}
			var history string
			must(t, f.QueryRow(f.ctx, "select coalesce(string_agg(left(current_state,1),'' order by n),'') from transitions where conversation=$1 and code=$2", c.ID, code).Scan(&history))
			if history != strings.Trim(v[6], "-") {
				t.Fatalf("history %q want %q", history, v[6])
			}
			if f.count(t, "alerts where conversation=$1", c.ID) != lenIf(v[6] != "-") {
				t.Fatal("identity")
			}
			if f.count(t, "obligations where conversation=$1", c.ID) != lenIf(v[7] != "-") || v[7] != "-" && f.count(t, "obligations where conversation=$1 and state=$2", c.ID, v[7]) != 1 {
				t.Fatal("obligation")
			}
			languages[v[2]]++
			counts[code]++
		})
	}
	t.Log("passed", languages, counts)
	if len(ids) != 80 {
		t.Fatal("missing scenarios")
	}
}
func lenIf(v bool) int {
	if v {
		return 1
	}
	return 0
}
