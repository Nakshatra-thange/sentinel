package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"io"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type Config struct {
	Addr, URL                                   string
	Pool, Workers, Attempts, Size               int
	Connect, Request, Poll, Base, Max, Shutdown time.Duration
	Level                                       slog.Level
	Keys                                        []string
}

func Load() (Config, error) {
	c := Config{Addr: os.Getenv("HTTP_ADDR"), URL: os.Getenv("DATABASE_URL"), Keys: strings.Split(os.Getenv("LOCAL_KEYS"), ",")}
	bad := errors.New("invalid configuration")
	host, port, e := net.SplitHostPort(c.Addr)
	n, _ := strconv.Atoi(port)
	if e != nil || !net.ParseIP(host).IsLoopback() || n < 1 || n > 65535 || !strings.HasPrefix(c.URL, "postgres://") || os.Getenv("AUTH_MODE") != "local" {
		return c, bad
	}
	if _, e := pgxpool.ParseConfig(c.URL); e != nil {
		return c, bad
	}
	seen := map[string]bool{}
	for _, k := range c.Keys {
		if len(k) < 24 || seen[k] || strings.ContainsAny(k, " \t\n\r") {
			return c, bad
		}
		seen[k] = true
	}
	for k, v := range map[string]*int{"POOL_SIZE": &c.Pool, "WORKERS": &c.Workers, "MAX_ATTEMPTS": &c.Attempts, "MAX_BODY": &c.Size} {
		*v, e = strconv.Atoi(os.Getenv(k))
		if e != nil || *v < 1 {
			return c, fmt.Errorf("invalid %s", k)
		}
	}
	for k, v := range map[string]*time.Duration{"DB_TIMEOUT": &c.Connect, "HTTP_TIMEOUT": &c.Request, "POLL": &c.Poll, "BACKOFF": &c.Base, "MAX_BACKOFF": &c.Max, "SHUTDOWN": &c.Shutdown} {
		*v, e = time.ParseDuration(os.Getenv(k))
		if e != nil || *v < time.Millisecond || *v > time.Hour {
			return c, fmt.Errorf("invalid %s", k)
		}
	}
	if c.Level.UnmarshalText([]byte(os.Getenv("LOG_LEVEL"))) != nil || c.Workers > c.Pool || c.Pool > 256 || c.Size > 65536 || c.Size < 512 || c.Base > c.Max || c.Attempts > 100 || c.Connect > c.Request || c.Shutdown < c.Request {
		return c, bad
	}
	return c, nil
}
func Backoff(c Config, n int) time.Duration {
	d := c.Base
	for i := 1; i < n && d < c.Max; i++ {
		d *= 2
	}
	return min(d, c.Max)
}

type Participant struct {
	ID   string `json:"id"`
	Role string `json:"role"`
}
type Create struct {
	Source       string        `json:"source_id"`
	Participants []Participant `json:"participants"`
	Categories   []string      `json:"categories"`
}
type Event struct {
	Version      int             `json:"schema_version"`
	ID           string          `json:"event_id"`
	Kind         string          `json:"event_type"`
	Tenant       string          `json:"tenant_id"`
	Conversation string          `json:"conversation_id"`
	Source       string          `json:"source_id"`
	Seq          int64           `json:"sequence_number"`
	At           string          `json:"occurred_at"`
	Payload      json.RawMessage `json:"payload"`
}
type Speech struct {
	ID      string `json:"utterance_id"`
	Rev     int    `json:"revision"`
	Speaker string `json:"participant_id"`
	Role    string `json:"role"`
	Text    string `json:"text"`
	Lang    string `json:"language"`
	Start   string `json:"start_at"`
	End     string `json:"end_at"`
}
type Correction struct {
	Speech
	Replaces int    `json:"replaces_revision"`
	Reason   string `json:"reason"`
}

func (a Event) Transcript() (Speech, bool) {
	if a.Kind == "transcript.corrected" {
		var c Correction
		ok := Decode(a.Payload, &c) && c.Replaces > 0 && c.Replaces < c.Rev && strings.TrimSpace(c.Reason) != "" && len(c.Reason) <= 256 && !strings.ContainsRune(c.Reason, 0)
		return c.Speech, ok
	}
	var s Speech
	ok := Decode(a.Payload, &s)
	return s, ok
}

type Start struct {
	Participants []Participant `json:"participants"`
}
type End struct {
	Through string `json:"through"`
	Reason  string `json:"reason"`
}
type Progress struct {
	Through string `json:"through"`
}

func ID(s string) bool {
	u, e := uuid.Parse(s)
	return e == nil && u.String() == s && u.Version() == 4 && u.Variant() == uuid.RFC4122
}
func Time(s string) time.Time {
	t, e := time.Parse(time.RFC3339Nano, s)
	if e != nil || !strings.HasSuffix(s, "Z") || len(s) > 27 || t.Year() < 1 || len(s) < 20 || s[13] != ':' || strings.Contains(s, ",") {
		return time.Time{}
	}
	return t
}
func role(s string) bool { return s == "agent" || s == "customer" || s == "unknown" }
func roster(ps []Participant) bool {
	m := map[string]bool{}
	for _, p := range ps {
		if !ID(p.ID) || !role(p.Role) || m[p.ID] {
			return false
		}
		m[p.ID] = true
	}
	return len(ps) > 0 && len(ps) <= 16
}
func (c Create) Valid() bool {
	m := map[string]bool{}
	for _, s := range c.Categories {
		if m[s] || (s != "insurance" && s != "finance" && s != "support") {
			return false
		}
		m[s] = true
	}
	return len(m) > 0 && ID(c.Source) && roster(c.Participants)
}

// Require exact lower-case keys, unique names and bounded nesting even in raw payloads.
func walk(d *json.Decoder, n int) bool {
	if n > 12 {
		return false
	}
	v, e := d.Token()
	if e != nil || v == nil {
		return false
	}
	if v == json.Delim('{') || v == json.Delim('[') {
		seen := map[string]bool{}
		for d.More() {
			if v == json.Delim('{') {
				k, e := d.Token()
				s, ok := k.(string)
				if e != nil || !ok || seen[s] || strings.ToLower(s) != s {
					return false
				}
				seen[s] = true
			}
			if !walk(d, n+1) {
				return false
			}
		}
		_, e = d.Token()
		return e == nil
	}
	return true
}
func Decode(b []byte, v any) bool {
	if !utf8.Valid(b) || !walk(json.NewDecoder(bytes.NewReader(b)), 0) {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v) == nil && d.Decode(new(any)) == io.EOF
}
func (a Event) Valid() bool {
	t := Time(a.At)
	if a.Version != 1 || !ID(a.ID) || !ID(a.Conversation) || !ID(a.Source) || !ID(a.Tenant) || a.Seq < 1 || a.Seq > 9007199254740991 || t.IsZero() || (a.Seq == 1) != (a.Kind == "conversation.started") {
		return false
	}
	switch a.Kind {
	case "conversation.started":
		var p Start
		return Decode(a.Payload, &p) && roster(p.Participants)
	case "conversation.ended":
		var p End
		if !Decode(a.Payload, &p) {
			return false
		}
		u := Time(p.Through)
		return !u.IsZero() && !u.After(t) && (p.Reason == "drop" || p.Reason == "normal" && u.Equal(t))
	case "conversation.progress":
		var p Progress
		return Decode(a.Payload, &p) && !Time(p.Through).IsZero() && !Time(p.Through).After(t)
	case "transcript.partial", "transcript.revised", "transcript.finalized", "transcript.corrected":
		p, ok := a.Transcript()
		if !ok {
			return false
		}
		return ID(p.ID) && ID(p.Speaker) && role(p.Role) && p.Rev > 0 && p.Rev <= 9007199254740991 && (p.Lang == "en" || p.Lang == "hi" || p.Lang == "mixed" || p.Lang == "unknown") && len(p.Text) <= 8192 && strings.TrimSpace(p.Text) != "" && !strings.ContainsRune(p.Text, 0) && !Time(p.Start).IsZero() && !Time(p.End).Before(Time(p.Start))
	}
	return false
}
func Transition(state, kind string) (string, bool) {
	switch kind {
	case "conversation.started":
		return "ACTIVE", state == "CREATED"
	case "conversation.ended":
		return "DRAINING", state == "ACTIVE" || state == "INCOMPLETE"
	case "transcript.corrected":
		return state, state != "CREATED"
	case "conversation.progress", "transcript.partial", "transcript.revised", "transcript.finalized":
		return "ACTIVE", state == "ACTIVE" || state == "INCOMPLETE"
	}
	return state, false
}
