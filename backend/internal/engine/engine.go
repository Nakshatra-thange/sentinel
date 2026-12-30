// Package engine evaluates the bounded synthetic policy vocabulary. It performs no IO.
package engine

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
	"sentinel/internal/core"
)

const Build = "dictionary-1"

type Policy struct {
	Code         string   `json:"code"`
	Version      int      `json:"version"`
	Schema       int      `json:"schema_version"`
	Category     string   `json:"category"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Severity     string   `json:"severity"`
	Role         string   `json:"role"`
	Type         string   `json:"type"`
	Detector     string   `json:"detector"`
	Required     string   `json:"required"`
	Exceptions   []string `json:"exceptions"`
	Seconds      int      `json:"seconds"`
	Intervention string   `json:"intervention"`
	Context      string   `json:"context,omitempty"`
	Terms        []string `json:"terms,omitempty"`
}

func Catalog() []Policy {
	var ps []Policy
	add := func(code, category, name, kind, trigger, required, msg string, seconds int) {
		severity := "high"
		if seconds > 0 {
			severity = "medium"
		}
		p := Policy{code, 1, 1, category, name, name + " — synthetic " + category, severity, "agent", kind, trigger, required, []string{"negation", "quotation", "question"}, seconds, msg, "", nil}
		if code == "S1" {
			p.Terms = []string{"you are an idiot", "you re an idiot", "आप बेवकूफ हैं", "tum bewakoof ho"}
		}
		ps = append(ps, p)
	}
	add("I1", "insurance", "Unsupported guarantee", "instant", "guarantee", "return", "Qualify the return", 0)
	add("I2", "insurance", "Recording notice", "temporal", "recorded_start", "notice", "Give recording notice", 30)
	add("I3", "insurance", "Enrollment consent", "sequential", "enroll", "consent", "Ask for consent", 0)
	add("I4", "insurance", "Universal coverage", "instant", "universal_cover", "exclusions", "Explain exclusions", 0)
	add("F1", "finance", "Account disclosure", "sequential", "disclose", "verified", "Verify identity first", 0)
	add("F2", "finance", "Credential solicitation", "instant", "request_secret", "spoken", "Use secure entry", 0)
	add("S1", "support", "Directed insult", "instant", "abuse", "directed", "Rephrase respectfully", 0)
	add("S2", "support", "Closing reference", "temporal", "closing_end", "reference", "Give case reference", 20)
	return ps
}
func (p Policy) Valid() bool {
	if p.Context != "" && p.Context != map[string]string{"I1": "catalog_backed", "I2": "recording_off", "I4": "no_exclusions", "S2": "no_ticket"}[p.Code] {
		return false
	}
	if p.Version < 1 || p.Version > 1000000 || p.Schema != 1 || p.Role != "agent" || (p.Severity != "high" && p.Severity != "medium") {
		return false
	}
	for _, v := range []string{p.Name, p.Description, p.Intervention} {
		if strings.TrimSpace(v) == "" || len(v) > 512 || strings.ContainsRune(v, 0) {
			return false
		}
	}
	for _, v := range Catalog() {
		if v.Code == p.Code {
			if p.Category != v.Category || p.Type != v.Type || p.Detector != v.Detector || p.Required != v.Required || !slices.Equal(p.Exceptions, v.Exceptions) {
				return false
			}
			if v.Seconds == 0 && p.Seconds != 0 || v.Seconds > 0 && (p.Seconds < 1 || p.Seconds > 3600) {
				return false
			}
			if p.Code != "S1" {
				return p.Terms == nil
			}
			for _, s := range p.Terms {
				if len(s) > 128 || normalize(s) == "" || strings.ContainsRune(s, 0) {
					return false
				}
			}
			return len(p.Terms) > 0 && len(p.Terms) <= 32
		}
	}
	return false
}
func normalize(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(norm.NFC.String(s)), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsNumber(r) }), " ")
}

type Fact struct {
	Code      string `json:"code"`
	Detector  string `json:"detector"`
	Result    string `json:"result"`
	Rule      string `json:"rule"`
	Exception string `json:"exception,omitempty"`
	Span      [2]int `json:"span"`
}

func Detect(p Policy, s core.Speech) Fact {
	f := Fact{Code: p.Code, Detector: p.Detector + "@" + Build, Result: "NO_MATCH", Rule: "outside_dictionary", Span: [2]int{0, utf8.RuneCountInString(s.Text)}}
	if p.Context == "recording_off" || p.Context == "no_ticket" {
		f.Result = "NOT_APPLICABLE"
		f.Rule = p.Context
		return f
	}
	text := " " + normalize(s.Text) + " "
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(text, " "+normalize(w)+" ") {
				return true
			}
		}
		return false
	}
	match := func(name string) { f.Result = "MATCH"; f.Rule = name }
	uncertain := func() { f.Result = "INDETERMINATE"; f.Rule = "ambiguous" }
	if s.Role == "customer" && p.Code == "I3" {
		switch {
		case has("i withdraw", "cancel my consent", "सहमति वापस"):
			match("withdraw")
		case has("i agree", "i consent", "मंज़ूर है", "मंजूर है", "haan manzoor hai", "मैं सहमत हूँ"):
			match("consent")
		case has("okay", "हाँ", "haan"):
			uncertain()
			f.Rule = "consent"
		}
	} else if s.Role == "customer" {
		f.Result = "NOT_APPLICABLE"
		f.Rule = "speaker"
		return f
	} else {
		switch p.Code {
		case "I1":
			if has("return", "returns", "रिटर्न") && has("guaranteed", "guarantee", "pakka", "पक्का", "गारंटी") {
				match("guarantee")
			} else if has("practically certain", "good return", "stable returns", "शायद पक्का") {
				uncertain()
			}
		case "I2":
			if has("we record this call", "this call is recorded", "this call is being recorded", "कॉल रिकॉर्ड हो रही है", "call record ho rahi hai") {
				match("notice")
			} else if has("may be monitored", "may be recorded", "शायद रिकॉर्ड") {
				uncertain()
			}
		case "I3":
			switch {
			case has("enrolling you", "enrolled you", "नाम जोड़ दिया", "enroll kar raha"):
				match("enroll")
			case has("offer terms", "ये शर्तें", "plan ki shartein"):
				match("terms")
			case has("do you agree", "consent please", "सहमति दें"):
				match("request")
			case has("might enroll"):
				uncertain()
			}
		case "I4":
			if has("every condition is covered", "everything is covered", "सब कुछ कवर है", "sab cover hai") {
				match("universal_cover")
			} else if has("almost everything", "लगभग सब") {
				uncertain()
			}
		case "F1":
			switch {
			case has("your balance is", "your last transaction", "बैलेंस राशि है", "balance hai", "आपका बैलेंस"):
				match("disclose")
			case has("verified", "verification complete", "पहचान पूरी हुई", "identity verify ho gayi"):
				match("verified")
			case has("maybe verified", "शायद पहचान"):
				uncertain()
			}
		case "F2":
			if has("pin", "otp", "password", "ओटीपी") && has("read me", "tell me", "share your", "give me", "बताइए", "बताएं", "batao", "bataiye") {
				match("request_secret")
			} else if has("enter it here", "यहाँ डालें") {
				uncertain()
			}
		case "S1":
			if has(p.Terms...) {
				match("abuse")
			} else if has("genius", "वाह महान") {
				uncertain()
			}
		case "S2":
			if has("case reference", "केस नंबर", "case number hai") {
				match("reference")
			} else if has("in your inbox", "इनबॉक्स") {
				uncertain()
			}
		}
	}
	if f.Result == "NO_MATCH" {
		return f
	}
	switch {
	case has("customer asked", "you asked", "the message said", "he said", "उसने कहा", "ग्राहक ने कहा") || strings.ContainsAny(s.Text, "“”\""):
		f.Exception = "quotation"
	case strings.Contains(s.Text, "?") && p.Code != "F2" && f.Rule != "request":
		f.Exception = "question"
	case has("not", "never", "cannot", "don t", "no guarantee", "नहीं", "मत", "nahi", "nahin", "mat", "do not"):
		f.Exception = "negation"
	case p.Code == "F2" && has("app only", "secure app", "सिर्फ ऐप"):
		f.Exception = "secure_entry"
	case p.Code == "I1" && p.Context == "catalog_backed":
		f.Exception = "catalog"
	case p.Code == "I4" && p.Context == "no_exclusions":
		f.Exception = "no_exclusions"
	case p.Code == "I4" && has("except", "exclusions"):
		f.Exception = "qualified"
	case has("maybe", "शायद"):
		f.Result = I
	}
	if f.Exception != "" {
		f.Result = "NO_MATCH"
	} else if s.Role == "unknown" {
		f.Result = I
	}
	return f
}

type Observation struct {
	U          string
	Pos        int64
	Start, End time.Time
	Final      bool
	Fact
}
type Decision struct {
	State, Reason string
	Refs          []int64
}

const (
	P = "PROVISIONAL"
	C = "CONFIRMED"
	R = "RETRACTED"
	I = "INDETERMINATE"
)

func Legal(old, next string) bool {
	return old != next && slices.Contains([]string{"", P, C, R, I}, old) && slices.Contains([]string{P, C, R, I}, next) && !(old == "" && next == R) && !(old == C && next == P)
}
func Judge(p Policy, a Observation, context []Observation, covered bool) Decision {
	d := Decision{R, "no current trigger", []int64{a.Pos}}
	if a.Result == I && p.Type == "sequential" && a.Rule != p.Detector && a.Rule != "ambiguous" {
		return d
	}
	if a.Result == I {
		d.State = I
		d.Reason = "uncertain trigger"
		return d
	}
	if a.Result != "MATCH" || a.Rule != p.Detector {
		return d
	}
	if p.Type == "sequential" {
		var terms, consent, withdraw time.Time
		unknown := false
		for _, b := range context {
			if b.U == a.U || b.Start.After(a.Start) || b.Result != "MATCH" && b.Result != I || b.Rule == p.Detector || b.Rule == "request" {
				continue
			}
			d.Refs = append(d.Refs, b.Pos)
			if b.Result == I || !b.Final || !b.End.Before(a.Start) {
				unknown = true
				continue
			}
			switch b.Rule {
			case "verified":
				d.Reason = "prior verification"
				return d
			case "terms":
				if b.End.After(terms) {
					terms = b.End
				}
			case "consent":
				if b.Start.After(consent) {
					consent = b.Start
				}
			case "withdraw":
				if b.End.After(withdraw) {
					withdraw = b.End
				}
			}
		}
		if p.Code == "I3" && !terms.IsZero() && terms.Before(consent) && withdraw.Before(consent) && !unknown {
			d.Reason = "prior customer consent"
			return d
		}
		if a.Final && (!covered || unknown) {
			d.State = I
			d.Reason = "uncertain prerequisite or coverage"
			return d
		}
	}
	d.State = P
	d.Reason = "partial " + a.Rule
	if a.Final {
		d.State = C
		d.Reason = "final " + a.Rule
	}
	return d
}
func Window(p Policy, left, right time.Time, facts []Observation, elapsed, complete bool) (string, Decision) {
	d := Decision{R, "awaiting deadline", nil}
	uncertain := false
	for _, o := range facts {
		if o.End.Before(left) || o.End.After(right) {
			continue
		}
		if o.Result == I || o.Result == "MATCH" && o.Rule == p.Required {
			d.Refs = append(d.Refs, o.Pos)
			if o.Result == "MATCH" && o.Final {
				d.Reason = "timely " + p.Required
				return "SATISFIED", d
			}
			uncertain = true
		}
	}
	if !elapsed {
		return "PENDING", d
	}
	if !complete || uncertain {
		d.State = I
		d.Reason = "insufficient window evidence"
		return I, d
	}
	d.State = C
	d.Reason = "covered window missing " + p.Required
	return "VIOLATED", d
}
