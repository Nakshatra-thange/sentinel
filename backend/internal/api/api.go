package api

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"io"
	"log/slog"
	"net"
	"net/http"
	"sentinel/internal/core"
	"sentinel/internal/store"
	"strconv"
	"strings"
	"time"
)

func send(w http.ResponseWriter, n int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(n)
	if json.NewEncoder(w).Encode(v) != nil {
		slog.Warn("response lost", "category", "write")
	}
}
func failure(w http.ResponseWriter, n int, code string) {
	send(w, n, map[string]any{"code": code, "message": http.StatusText(n), "trace_id": w.Header().Get("X-Request-ID"), "retryable": n == 503})
}
func status(e error) (int, string) {
	switch {
	case errors.Is(e, store.Missing):
		return 404, "not_found"
	case errors.Is(e, store.Conflict):
		return 409, "conflict"
	case errors.Is(e, store.Expired):
		return 410, "expired"
	case errors.Is(e, store.Invalid):
		return 422, "invalid_payload"
	default:
		return 503, "storage_unavailable"
	}
}
func page(r *http.Request) (int64, int, bool) {
	q := r.URL.Query()
	var after int64
	limit := 50
	var e error
	if q.Has("cursor") {
		after, e = strconv.ParseInt(q.Get("cursor"), 10, 64)
		if e != nil || after < 0 {
			return 0, 0, false
		}
	}
	if q.Has("limit") {
		limit, e = strconv.Atoi(q.Get("limit"))
	}
	return after, limit, e == nil && limit > 0 && limit <= 100
}
func Handler(d *store.DB) http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { send(w, 200, map[string]string{"status": "ok"}) })
	m.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		if d.Ready(r.Context()) != nil {
			failure(w, 503, "not_ready")
			return
		}
		send(w, 200, map[string]string{"status": "ok"})
	})
	handler := func(w http.ResponseWriter, r *http.Request) {
		arrival := time.Now()
		ctx := r.Context()
		key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || len(key) > 512 {
			failure(w, 401, "unauthorized")
			return
		}
		t, e := d.Auth(ctx, key)
		if errors.Is(e, store.Missing) {
			failure(w, 401, "unauthorized")
			return
		}
		reply := func(n int, v any, err error) {
			if err != nil {
				code, msg := status(err)
				failure(w, code, msg)
				return
			}
			send(w, n, v)
		}
		if e != nil {
			reply(0, nil, e)
			return
		}
		if r.Pattern == "GET /v1/diagnostics" {
			diagnostics(w, r, d, t)
			return
		}
		if r.Pattern == "GET /v1/metrics" {
			b, e := d.Metrics4(ctx, t)
			if e != nil {
				failure(w, 503, "database")
				return
			}
			w.Header().Set("Content-Type", "text/plain; version=0.0.4")
			w.Header().Set("Cache-Control", "no-store")
			io.WriteString(w, b)
			return
		}
		if kind, ok := routes[r.Pattern]; ok {
			phase2(d, w, r, t, kind)
			return
		}
		id := r.PathValue("id")
		if id != "" && !core.ID(id) {
			failure(w, 400, "invalid_id")
			return
		}
		if r.Pattern == "POST /v1/conversations/{id}/replays" {
			var o store.Override
			b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024))
			if err != nil || !core.Decode(b, &o) {
				failure(w, 400, "invalid_override")
				return
			}
			beg := time.Now()
			v, err := d.Replay(ctx, t, id, o)
			d.Count4(t, "replays_total", 1)
			d.Count4(t, "replay_us_sum", time.Since(beg).Microseconds())
			if err != nil || v.Status == "blocked" || v.Status == "partial" {
				d.Count4(t, "replay_failed_total", 1)
			}
			if v.Status == "mismatch" {
				d.Count4(t, "mismatch_total", 1)
			}
			switch {
			case errors.Is(err, store.Missing):
				failure(w, 404, "not_found")
			case errors.Is(err, store.Invalid):
				send(w, 422, v)
			case err != nil:
				send(w, 503, v)
			default:
				send(w, 200, v)
			}
			return
		}
		if r.Pattern == "GET /v1/conversations/{id}/stream" {
			stream(d, w, r, t, id)
			return
		}
		log := slog.With("tenant", t, "conversation", id, "request_id", w.Header().Get("X-Request-ID"))
		if r.Method == "GET" || r.Method == "HEAD" {
			if strings.HasSuffix(r.URL.Path, "/events") {
				after, limit, ok := page(r)
				if !ok {
					failure(w, 400, "invalid_page")
					return
				}
				items, e := d.List(ctx, t, id, after, limit+1)
				var cursor *int64
				if len(items) > limit {
					items = items[:limit]
					cursor = &items[limit-1].Position
				}
				reply(200, map[string]any{"items": items, "next_cursor": cursor}, e)
				return
			}
			c, e := d.Get(ctx, t, id)
			reply(200, c, e)
			return
		}
		b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, int64(d.Cfg.Size)))
		if e != nil {
			var large *http.MaxBytesError
			if errors.As(e, &large) {
				failure(w, 413, "too_large")
			} else {
				failure(w, 400, "read")
			}
			return
		}
		if !json.Valid(b) {
			failure(w, 400, "invalid_json")
			return
		}
		if id == "" {
			var s core.Create
			k := r.Header.Get("Idempotency-Key")
			if !core.ID(k) || !core.Decode(b, &s) || !s.Valid() {
				failure(w, 422, "invalid_create")
				return
			}
			c, e := d.Create(ctx, t, k, s)
			reply(201, c, e)
			return
		}
		var a core.Event
		if !core.Decode(b, &a) || !a.Valid() {
			failure(w, 422, "invalid_event")
			return
		}
		if a.Tenant != t || a.Conversation != id {
			failure(w, 404, "not_found")
			return
		}
		v, e := d.Accept(ctx, a)
		store.Trace4("http_ingest", t, id, v.Position, "", arrival)
		if e == nil {
			log.Debug("accepted", "event", a.ID, "type", a.Kind)
		}
		reply(202, v, e)
	}
	for _, s := range []string{"POST /v1/conversations", "GET /v1/conversations/{id}", "POST /v1/conversations/{id}/events", "GET /v1/conversations/{id}/events"} {
		m.HandleFunc(s, handler)
	}
	m.HandleFunc("GET /v1/conversations/{id}/stream", handler)
	m.HandleFunc("POST /v1/conversations/{id}/replays", handler)
	m.HandleFunc("GET /v1/metrics", handler)
	m.HandleFunc("GET /v1/diagnostics", handler)
	for path := range routes {
		m.HandleFunc(path, handler)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		timeout := d.Cfg.Request
		if strings.HasSuffix(r.URL.Path, "/stream") {
			timeout = time.Minute
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		id := uuid.NewString()
		w.Header().Set("X-Request-ID", id)
		start := time.Now()
		m.ServeHTTP(w, r.WithContext(ctx))
		slog.Info("request", "request_id", id, "duration", time.Since(start), "method", r.Method)
	})
}
func Serve(ctx context.Context, d *store.DB) error {
	s := http.Server{BaseContext: func(net.Listener) context.Context { return ctx }, Addr: d.Cfg.Addr, Handler: Handler(d), ReadHeaderTimeout: d.Cfg.Connect, ReadTimeout: d.Cfg.Request, WriteTimeout: d.Cfg.Request, IdleTimeout: d.Cfg.Shutdown, MaxHeaderBytes: 16384}
	ch := make(chan error, 1)
	go func() { ch <- s.ListenAndServe() }()
	select {
	case e := <-ch:
		return e
	case <-ctx.Done():
	}
	stop, cancel := context.WithTimeout(context.Background(), d.Cfg.Shutdown)
	defer cancel()
	if e := s.Shutdown(stop); e != nil {
		_ = s.Close()
		return e
	}
	return nil
}
