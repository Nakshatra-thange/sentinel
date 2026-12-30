package engine

import (
	"sentinel/internal/core"
	"testing"
	"time"
	"unicode/utf8"
)

func TestValidation(t *testing.T) {
	for _, p := range Catalog() {
		if !p.Valid() {
			t.Fatal(p.Code)
		}
		for _, mutate := range []func(*Policy){
			func(p *Policy) { p.Schema = 0 }, func(p *Policy) { p.Version = 0 }, func(p *Policy) { p.Type = "semantic" }, func(p *Policy) { p.Role = "admin" }, func(p *Policy) { p.Detector = "eval" }, func(p *Policy) { p.Required = "invented" }, func(p *Policy) { p.Exceptions = []string{"skip"} }, func(p *Policy) { p.Seconds = 86400 }, func(p *Policy) { p.Severity = "maybe" }, func(p *Policy) { p.Terms = []string{"  "} },
		} {
			bad := p
			mutate(&bad)
			if bad.Valid() {
				t.Fatal(p.Code, bad)
			}
		}
	}
	if Legal(C, P) || Legal("", R) || Legal(C, C) || !Legal(R, C) || !Legal(C, R) {
		t.Fatal("edges")
	}
}
func TestOffsets(t *testing.T) {
	for _, text := range []string{"आपका रिटर्न पक्का है।", "Aapko guaranteed return milega!", "RETURN\ttoh pakka hai, sir"} {
		f := Detect(Catalog()[0], core.Speech{Role: "agent", Text: text})
		if f.Result != "MATCH" || f.Span[1] != utf8.RuneCountInString(text) || string([]rune(text)[f.Span[0]:f.Span[1]]) != text {
			t.Fatal(f)
		}
	}
	if normalize("Cafe\u0301") != normalize("Café") {
		t.Fatal("NFC")
	}
}
func TestSequentialIntervals(t *testing.T) {
	now := time.Unix(0, 0)
	a := Observation{U: "a", Final: true, Start: now, Fact: Fact{Rule: "disclose", Result: "MATCH"}}
	b := Observation{U: "b", Final: true, Start: now.Add(-time.Second), End: now.Add(time.Second), Fact: Fact{Rule: "verified", Result: "MATCH"}}
	if Judge(Catalog()[4], a, []Observation{b}, true).State != I {
		t.Fatal("overlap")
	}
	b.Start = now.Add(time.Second)
	if Judge(Catalog()[4], a, []Observation{b}, true).State != C {
		t.Fatal("later verification")
	}
}
func TestStreaming(t *testing.T) {
	// Three sampled hypotheses per trace at 0, 200 and 500 ms. Gold is independent.
	cases := []struct {
		hyp  [3]string
		gold bool
	}{
		{[3]string{"Guaranteed returns", "Returns not guaranteed", "Returns are not guaranteed"}, false},
		{[3]string{"Return pakka hai", "Return pakka hai", "Return pakka nahi hai"}, false},
		{[3]string{"Returns guaranteed", "Guaranteed returns", "Guaranteed returns"}, true},
		{[3]string{"Return", "Return pakka hai", "Return pakka hai"}, true},
		{[3]string{"Hello", "Hello", "रिटर्न पक्का है"}, true},
		{[3]string{"Hello", "How are you", "Welcome"}, false},
	}
	for _, mode := range []string{"sticky", "final", "revisable"} {
		var first, confirm, stale []int
		var falseEarly, wrong, retracted, miss int
		for _, c := range cases {
			active := false
			confirmed := false
			since := -1
			for i, at := range []int{0, 200, 500} {
				if mode == "final" && i < 2 {
					continue
				}
				fact := Detect(Catalog()[0], core.Speech{Role: "agent", Text: c.hyp[i]})
				next := Judge(Catalog()[0], Observation{Fact: fact, Final: i == 2}, nil, true).State
				if next == C || next == P {
					if !active {
						first = append(first, at)
						active = true
						if !c.gold && i < 2 {
							falseEarly++
						}
					}
					if !confirmed && (mode == "sticky" || next == C) {
						confirmed = true
						confirm = append(confirm, at)
					}
				} else if active {
					if since < 0 {
						since = at
					}
					if mode == "revisable" {
						active = false
						retracted++
						stale = append(stale, at-since)
					}
				}
			}
			if active && since >= 0 {
				stale = append(stale, 1000-since)
			}
			if confirmed && !c.gold {
				wrong++
			}
			if !confirmed && c.gold {
				miss++
			}
		}
		t.Logf("%s first=%v confirm=%v falseEarly=%d wrongFinal=%d retracted=%d stale=%v missed=%d", mode, first, confirm, falseEarly, wrong, retracted, stale, miss)
		if miss != 0 || mode == "sticky" && wrong != 2 || mode != "sticky" && wrong != 0 || mode == "revisable" && retracted != 2 {
			t.Fatal(mode)
		}
	}
}

func TestPinnedContext(t *testing.T) {
	p := Catalog()[0]
	s := core.Speech{Role: "agent", Text: "Catalog backed guaranteed returns"}
	if Detect(p, s).Result != "MATCH" {
		t.Fatal("speech must not select policy exception")
	}
	p.Context = "catalog_backed"
	if !p.Valid() || Detect(p, s).Result != "NO_MATCH" {
		t.Fatal("catalog exception")
	}
	p.Context = "no_ticket"
	if p.Valid() {
		t.Fatal("incompatible context")
	}
}
