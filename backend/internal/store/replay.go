package store

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"sentinel/internal/core"
	"sentinel/internal/engine"
)

// Only relations and keys in this closed set can be read by a replay.
var replayKeys = map[string]string{
	"conversations": "id", "journal": "pos", "processing": "pos", "pins": "code", "revisions": "pos", "heads": "utterance", "evidence": "pos code", "invalidations": "pos", "obligations": "code", "decisions": "n", "decision_evidence": "n pos", "alerts": "id", "transitions": "id ordinal", "jobs": "id", "outputs": "id generation", "delivery": "n", "neighbors": "utterance",
}

type Override struct {
	Mode      string  `json:"mode"`
	Code      string  `json:"code,omitempty"`
	Version   int     `json:"version,omitempty"`
	Threshold float64 `json:"threshold,omitempty"`
}
type Change struct {
	Code, Anchor, Before, After, Reason string
	Position                            int64
	Evidence                            engine.Fact
}
type WindowChange struct {
	Before, After, Verdict, Reason string
	PreviousDeadline, Deadline     time.Time
	Evidence                       []int64
}
type RecordedStep struct {
	Ordinal                                   int64
	Observed                                  time.Time
	Transaction, Relation, Key, State, Reason string
}
type ReplayResult struct {
	Timeline     []RecordedStep
	SequenceHash string

	Window      *WindowChange
	ModelConfig string

	Run, Status, Engine, Original, Rebuilt, Alternative, Diagnostic string
	Options                                                         Override
	Changes                                                         []Change
	Differences                                                     []string
	Steps                                                           int
	Clock                                                           time.Time
	Settled                                                         bool
	Policies                                                        map[string]int
}
type image map[string]json.RawMessage
type snapshot map[string]image

func key4(table string, r image) string {
	k := table
	for _, col := range strings.Fields(replayKeys[table]) {
		k += "/" + string(r[col])
	}
	return k
}
func field(r image, k string) string     { return strings.Trim(string(r[k]), "\"") }
func decode4[T any](r image, k string) T { var x T; _ = json.Unmarshal(r[k], &x); return x }
func digest4(x any) string {
	b, e := json.Marshal(x)
	if e != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

const maxChanges4 = 32768

var replaySlots = make(chan struct{}, 1)

func (d *DB) Replay(ctx context.Context, tenant, id string, o Override) (out ReplayResult, err error) {
	out = ReplayResult{Run: uuid.NewString(), Engine: "row-fold-4.1", Options: o, Status: "failed", Policies: map[string]int{}}
	select {
	case replaySlots <- struct{}{}:
		defer func() { <-replaySlots }()
	default:
		out.Diagnostic = "busy"
		return out, Retry
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err = pgx.BeginTxFunc(ctx, d.Pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, "set local timezone='UTC'; set local statement_timeout='3s'"); e != nil {
			return e
		}
		var exists bool
		if e := tx.QueryRow(ctx, "select exists(select from conversations where tenant=$1 and id=$2)", tenant, id).Scan(&exists); e != nil {
			return e
		}
		if !exists {
			return Missing
		}
		rows, e := tx.Query(ctx, "select relation,operation,image,observed,ordinal,xid::text from replay_changes where tenant=$1 and conversation=$2 order by ordinal limit $3", tenant, id, maxChanges4+1)
		if e != nil {
			return e
		}
		defer rows.Close()
		state := snapshot{}
		origin := false
		size := 0
		for rows.Next() {
			var table, op, transaction string
			var ordinal int64
			var raw []byte
			if e = rows.Scan(&table, &op, &raw, &out.Clock, &ordinal, &transaction); e != nil {
				return e
			}
			out.Steps++
			size += len(raw)
			if size > 16<<20 || out.Steps > maxChanges4 {
				out.Diagnostic = "history limit"
				return Invalid
			}
			var r image
			if json.Unmarshal(raw, &r) != nil || replayKeys[table] == "" || field(r, "tenant") != tenant {
				return Invalid
			}
			if table == "conversations" && op == "INSERT" {
				origin = true
			}
			k := key4(table, r)
			if field(r, "conversation") != id && !(table == "conversations" && field(r, "id") == id) {
				return Invalid
			}
			if col := map[string]string{"outputs": "disposition", "transitions": "current_state", "jobs": "state", "decisions": "verdict", "obligations": "state", "revisions": "disposition", "processing": "status", "delivery": "kind", "invalidations": "successor", "heads": "pos"}[table]; col != "" {
				out.Timeline = append(out.Timeline, RecordedStep{ordinal, out.Clock, transaction, table, k, field(r, col), decode4[string](r, "reason")})
			}
			if op == "DELETE" {
				delete(state, k)
			} else {
				state[k] = r
			}
		}
		if e = rows.Err(); e != nil {
			return e
		}
		out.SequenceHash = digest4(out.Timeline)
		if !origin {
			out.Status = "blocked"
			if out.Steps > 0 {
				out.Status = "partial"
			}
			out.Diagnostic = "no recorded creation, historical projection only"
			return nil
		}
		live := snapshot{}
		for table := range replayKeys {
			col := "conversation"
			if table == "conversations" {
				col = "id"
			}
			rs, e := tx.Query(ctx, "select to_jsonb(x) from "+table+" x where tenant=$1 and "+col+"=$2 limit $3", tenant, id, maxChanges4+1)
			if e != nil {
				return e
			}
			for rs.Next() {
				var raw []byte
				if e = rs.Scan(&raw); e != nil {
					rs.Close()
					return e
				}
				size += len(raw)
				if size > 32<<20 {
					rs.Close()
					out.Diagnostic = "snapshot limit"
					return Invalid
				}
				var r image
				if e = json.Unmarshal(raw, &r); e != nil {
					rs.Close()
					return e
				}
				live[key4(table, r)] = r
				if len(live) > maxChanges4 {
					rs.Close()
					return Invalid
				}
			}
			if e = rs.Err(); e != nil {
				return e
			}
		}
		out.Original = digest4(live)
		out.Rebuilt = digest4(state)
		if out.Original == "" || out.Original != out.Rebuilt {
			out.Status = "mismatch"
			for k, r := range live {
				for col, v := range r {
					if string(state[k][col]) != string(v) {
						out.Differences = append(out.Differences, k+"."+col)
					}
				}
			}
			for k := range state {
				if live[k] == nil {
					out.Differences = append(out.Differences, k)
				}
			}
			slices.Sort(out.Differences)
			return nil
		}
		for k, r := range state {
			if strings.HasPrefix(k, "pins/") {
				out.Policies[field(r, "code")] = decode4[int](r, "version")
			}
		}
		out.Settled = settled4(state, id)
		out.ModelConfig = field(state["conversations/\""+id+"\""], "inference_config")
		var actual bool
		if e = tx.QueryRow(ctx, "select settled from ("+views["compliance"]+") x", tenant, id).Scan(&actual); e != nil {
			return e
		}
		if actual != out.Settled {
			out.Status = "mismatch"
			out.Differences = []string{"settled"}
			return nil
		}
		if o.Mode == "recorded" && o == (Override{Mode: "recorded"}) {
			out.Status = "matched"
			return nil
		}
		if e = out.simulate(ctx, tx, state, tenant, id); e != nil {
			return e
		}
		out.Status = "counterfactual"
		return nil
	})
	if err != nil && out.Diagnostic == "" {
		out.Diagnostic = "invalid override or incomplete input"
		if !errors.Is(err, Invalid) {
			out.Diagnostic = "snapshot unavailable"
		}
	}
	return
}

func settled4(s snapshot, id string) bool {
	c := s["conversations/\""+id+"\""]
	if field(c, "lifecycle") != "CLOSED" || field(c, "ended") == "null" || field(c, "coverage") == "null" || decode4[time.Time](c, "coverage").Before(decode4[time.Time](c, "ended")) || field(c, "conflict") != "false" || field(c, "blocked") != "false" || field(c, "accepted") != field(c, "processed") {
		return false
	}
	pinned := false
	for k, r := range s {
		switch strings.SplitN(k, "/", 2)[0] {
		case "pins":
			pinned = true
		case "obligations":
			if field(r, "fired") == "null" || field(r, "state") == engine.I {
				return false
			}
		case "jobs":
			if !slices.Contains([]string{"accepted", "superseded"}, field(r, "state")) {
				return false
			}
		case "alerts":
			if slices.Contains([]string{engine.I, engine.P}, field(r, "state")) {
				return false
			}
		}
	}
	return pinned
}

// A counterfactual is a final-head sensitivity analysis, never a historical transition.
func (out *ReplayResult) simulate(ctx context.Context, tx pgx.Tx, s snapshot, tenant, id string) error {
	o := out.Options
	version, ok := out.Policies[o.Code]
	if !ok {
		return Invalid
	}
	switch o.Mode {
	case "policy":
		if o.Version <= 0 || o.Version == version || o.Threshold != 0 {
			return Invalid
		}
		version = o.Version
	case "threshold":
		if !(o.Threshold > .2 && o.Threshold <= 1) || o.Version != 0 {
			return Invalid
		}
	case "deterministic", "earlier_hybrid":
		if o.Version != 0 || o.Threshold != 0 {
			return Invalid
		}
	default:
		return Invalid
	}
	var p engine.Policy
	if e := tx.QueryRow(ctx, "select config from policies where tenant=$1 and code=$2 and version=$3", tenant, o.Code, version).Scan(&p); e != nil {
		return e
	}
	if p.Type == "temporal" && o.Mode == "policy" {
		return out.window4(p, s, id)
	}
	if p.Type != "instant" {
		out.Diagnostic = "only instant policy changes supported"
		return Invalid
	}
	c := s["conversations/\""+id+"\""]
	cfg := field(c, "inference_config")
	prior := map[string]string{}
	scores := map[int64]Result{}
	for k, r := range s {
		if strings.HasPrefix(k, "alerts/") && field(r, "code") == o.Code {
			prior[field(r, "anchor")] = field(r, "state")
		}
		if strings.HasPrefix(k, "outputs/") && field(r, "accepted") == "true" {
			j := s["jobs/"+string(r["id"])]
			if field(j, "code") != o.Code || field(j, "model") != cfg || field(j, "state") != "accepted" {
				continue
			}
			pos := decode4[int64](j, "pos")
			if dep := field(j, "dependency"); dep != "null" && s["invalidations/"+dep] != nil {
				continue
			}
			r0 := decode4[Result](r, "body")
			if r0.Revision == cfg && r0.Fingerprint == field(j, "fingerprint") && len(r0.Scores) == 3 {
				scores[pos] = r0
			}
		}
	}
	if o.Mode == "earlier_hybrid" {
		if !strings.HasSuffix(cfg, "@guard32-targeted") || field(c, "detection") != "hybrid" {
			out.Diagnostic = "requires compatible targeted multiview scores"
			return Invalid
		}
		o.Threshold = .65
	}
	if (o.Mode == "threshold" || o.Mode == "earlier_hybrid") && (strings.Contains(cfg, "gemini") || strings.HasSuffix(cfg, "-reviewed") || len(scores) == 0) {
		out.Diagnostic = "compatible local scores required"
		return Invalid
	}
	for k, h := range s {
		if !strings.HasPrefix(k, "heads/") {
			continue
		}
		r := s["revisions/"+field(h, "pos")]
		speech := decode4[core.Speech](r, "speech")
		pos := decode4[int64](h, "pos")
		fact := engine.Detect(p, speech)
		if o.Mode != "earlier_hybrid" && strings.Contains(cfg, "@guard32-") {
			fact = engine.Apply32(fact, speech)
		}
		final := field(r, "final") == "true"
		decision := engine.Judge(p, engine.Observation{U: speech.ID, Pos: pos, Final: final, Fact: fact}, nil, true)
		if (o.Mode == "threshold" || o.Mode == "earlier_hybrid") && final && speech.Role == "agent" {
			v, found := scores[pos]
			if !found {
				decision.State = engine.I
				decision.Reason = "additional inference required"
			} else {
				label := engine.I
				if v.Scores[0] >= o.Threshold {
					label = "MATCH"
				} else if v.Scores[0] <= .2 {
					label = "NO_MATCH"
				}
				if field(c, "detection") == "hybrid" {
					label = engine.Local32(fact, label)
				}
				decision.State = map[string]string{"MATCH": engine.C, "NO_MATCH": engine.R, engine.I: engine.I}[label]
				decision.Reason = "recorded score"
			}
		}
		old := prior[speech.ID]
		if old == "" {
			old = engine.R
		}
		if old != decision.State || o.Mode == "policy" {
			out.Changes = append(out.Changes, Change{o.Code, speech.ID, old, decision.State, decision.Reason, pos, fact})
		}
	}
	slices.SortFunc(out.Changes, func(a, b Change) int { return strings.Compare(a.Anchor, b.Anchor) })
	out.Alternative = digest4([]any{out.Rebuilt, o, p, out.Changes})
	return nil
}

// Project a changed deadline against the recorded evidence horizon. An unobserved
// later deadline stays pending, even if it has expired on the replay machine.
func (out *ReplayResult) window4(p engine.Policy, s snapshot, id string) error {
	c := s["conversations/\""+id+"\""]
	old := s["obligations/\""+p.Code+"\""]
	if old == nil {
		return Invalid
	}
	left := decode4[time.Time](c, "started")
	end := decode4[time.Time](c, "ended")
	right := left.Add(time.Duration(p.Seconds) * time.Second)
	if p.Code == "S2" {
		if end.IsZero() {
			return Invalid
		}
		right = end
		left = end.Add(-time.Duration(p.Seconds) * time.Second)
	} else if !end.IsZero() && end.Before(right) {
		right = end
	}
	previous := decode4[time.Time](old, "deadline")
	complete := field(c, "conflict") == "false" && field(c, "blocked") == "false" && field(c, "accepted") == field(c, "processed") && !decode4[time.Time](c, "coverage").Before(right) && !(field(c, "dropped") == "true" && end.Equal(right))
	elapsed := field(old, "fired") != "null" && !right.After(previous)
	var obs []engine.Observation
	for k, h := range s {
		if strings.HasPrefix(k, "heads/") {
			r := s["revisions/"+field(h, "pos")]
			speech := decode4[core.Speech](r, "speech")
			final := field(r, "final") == "true"
			complete = complete && final
			obs = append(obs, engine.Observation{U: speech.ID, Pos: decode4[int64](h, "pos"), Start: core.Time(speech.Start), End: core.Time(speech.End), Final: final, Fact: engine.Detect(p, speech)})
		}
	}
	slices.SortFunc(obs, func(a, b engine.Observation) int { return int(a.Pos - b.Pos) })
	after, decision := engine.Window(p, left, right, obs, elapsed, complete)
	if p.Context == "recording_off" || p.Context == "no_ticket" {
		after = "NOT_APPLICABLE"
		decision = engine.Decision{State: engine.R, Reason: "policy exception"}
	}
	out.Window = &WindowChange{field(old, "state"), after, decision.State, decision.Reason, previous, right, decision.Refs}
	out.Alternative = digest4([]any{out.Rebuilt, out.Options, p, out.Window})
	return nil
}

func ReplayBusy() bool { return len(replaySlots) == cap(replaySlots) }
