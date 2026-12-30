package workload

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"io"
	"math/rand"
	"net/http"
	"sentinel/internal/core"
	"sentinel/internal/store"
	"slices"
	"sync"
	"time"
)

type Options struct {
	Diversity                                            string
	URL, Mode                                            string
	Keys                                                 []string
	Tenants, Conversations, Events, Concurrency, Retries int
	Seed                                                 int64
}
type Sample struct {
	Request core.Event
	Receipt store.Receipt
	Latency time.Duration
}
type Result struct {
	Generated, Retries, Conflicts int
	Samples                       []Sample
	Conversations                 []store.Conversation
}

func ID(r *rand.Rand) string {
	b := make([]byte, 16)
	_, _ = r.Read(b)
	b[6] = b[6]&15 | 64
	b[8] = b[8]&63 | 128
	return uuid.UUID(b).String()
}
func Body(v any) json.RawMessage {
	b, e := json.Marshal(v)
	if e != nil {
		panic(e)
	}
	return b
}
func Fixture(r *rand.Rand) core.Create {
	return core.Create{Source: ID(r), Categories: []string{"support"}, Participants: []core.Participant{{ID: ID(r), Role: "agent"}}}
}
func Events(r *rand.Rand, c store.Conversation, n int) []core.Event {
	out := make([]core.Event, n)
	var u string
	for i := range out {
		at := time.Date(2026, 1, 1, 0, 0, i, 0, time.UTC).Format(time.RFC3339)
		a := core.Event{Tenant: c.Tenant, Conversation: c.ID, Source: c.Source, Seq: int64(i + 1), ID: ID(r), Version: 1, At: at}
		switch i {
		case 0:
			a.Kind = "conversation.started"
			a.Payload = Body(core.Start{Participants: c.Participants})
		case n - 1:
			a.Kind = "conversation.ended"
			a.Payload = Body(core.End{Through: at, Reason: "normal"})
		default:
			rev := (i-1)%3 + 1
			if rev == 1 {
				u = ID(r)
			}
			a.Kind = []string{"transcript.partial", "transcript.revised", "transcript.finalized"}[rev-1]
			if i == n-2 {
				a.Kind = "transcript.finalized"
			}
			a.Payload = Body(core.Speech{ID: u, Rev: rev, Speaker: c.Participants[0].ID, Role: "agent", Lang: "en", Text: fmt.Sprintf("Synthetic turn %d", i), Start: at, End: at})
		}
		out[i] = a
	}
	return out
}
func Call(ctx context.Context, method, url, key, creation string, body any, want int, out any) error {
	req, e := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(Body(body)))
	if e != nil {
		return e
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", creation)
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != want {
		return fmt.Errorf("expected %d got %d", want, res.StatusCode)
	}
	if out == nil {
		_, e = io.Copy(io.Discard, res.Body)
		return e
	}
	return json.NewDecoder(res.Body).Decode(out)
}
func (o Options) Run(ctx context.Context) (Result, error) {
	var result Result
	if o.Tenants < 1 || o.Tenants > len(o.Keys) || o.Conversations < o.Tenants || o.Conversations > 10000 || o.Events < 3*o.Conversations || o.Events > 1000000 || o.Concurrency < 1 || o.Concurrency > 128 || o.Retries < 0 || o.Retries > 100000 || !slices.Contains([]string{"normal", "retry", "concurrent", "conflict", "reorder", "gap", "interrupt"}, o.Mode) {
		return result, errors.New("invalid workload")
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	var first error
	jobs := make(chan int, o.Conversations)
	for i := range o.Conversations {
		jobs <- i
	}
	close(jobs)
	run := func(i int) error {
		r := rand.New(rand.NewSource(o.Seed + int64(i)*100003))
		key := o.Keys[i%o.Tenants]
		var c store.Conversation
		if e := Call(ctx, "POST", o.URL+"/v1/conversations", key, uuid.NewString(), Fixture(r), 201, &c); e != nil {
			return e
		}
		url := o.URL + "/v1/conversations/" + c.ID + "/events"
		n := o.Events / o.Conversations
		if i < o.Events%o.Conversations {
			n++
		}
		events := Events(r, c, n)
		if o.Diversity == "unique" || o.Diversity == "mixed" && i >= o.Conversations/2 {
			for index, a := range events {
				if a.Kind == "transcript.finalized" {
					speech, ok := a.Transcript()
					if !ok {
						return fmt.Errorf("fixture")
					}
					speech.Text += fmt.Sprintf(" session %d", i)
					events[index].Payload = Body(speech)
				}
			}
		}
		if o.Mode == "reorder" {
			events[0], events[n-1] = events[n-1], events[0]
		}
		if o.Mode == "gap" {
			events = append(events[:1], events[2:]...)
		}
		mu.Lock()
		result.Conversations = append(result.Conversations, c)
		result.Generated += len(events)
		mu.Unlock()
		post := func(a core.Event) (store.Receipt, time.Duration, error) {
			var v store.Receipt
			start := time.Now()
			e := Call(ctx, "POST", url, key, "", a, 202, &v)
			return v, time.Since(start), e
		}
		for j, a := range events {
			copies := o.Retries / o.Conversations
			if i < o.Retries%o.Conversations {
				copies++
			}
			count := copies / len(events)
			if j < copies%len(events) {
				count++
			}
			type reply struct {
				v store.Receipt
				e error
			}
			ch := make(chan reply, 1)
			parallel := o.Mode == "concurrent" && count > 0
			if parallel {
				go func() { v, _, e := post(a); ch <- reply{v, e} }()
			}
			v, elapsed, e := post(a)
			if e != nil {
				return e
			}
			if v.ID != a.ID || v.Position != int64(j+1) {
				return errors.New("unexpected receipt")
			}
			for k := 0; k < count; k++ {
				var b store.Receipt
				if parallel && k == 0 {
					x := <-ch
					b, e = x.v, x.e
				} else {
					b, _, e = post(a)
				}
				if e != nil || b != v {
					return errors.New("retry receipt mismatch")
				}
			}
			mu.Lock()
			result.Samples = append(result.Samples, Sample{a, v, elapsed})
			result.Retries += count
			mu.Unlock()
			if o.Mode == "conflict" && j == 0 {
				bad := a
				bad.At = "2025-12-31T23:59:59Z"
				if e = Call(ctx, "POST", url, key, "", bad, 409, nil); e != nil {
					return e
				}
				mu.Lock()
				result.Conflicts++
				mu.Unlock()
			}
		}
		return nil
	}
	for range o.Concurrency {
		wg.Go(func() {
			for i := range jobs {
				if e := run(i); e != nil {
					mu.Lock()
					if first == nil {
						first = e
					}
					mu.Unlock()
					return
				}
			}
		})
	}
	wg.Wait()
	return result, first
}
