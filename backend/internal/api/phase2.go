package api

import (
	"errors"
	"io"
	"net/http"
	"sentinel/internal/core"
	"sentinel/internal/engine"
	"sentinel/internal/store"
	"strconv"
)

var routes = map[string]string{
	"POST /v1/policies":                                    "create",
	"POST /v1/policies/validate":                           "validate",
	"POST /v1/policies/{code}/versions":                    "version",
	"POST /v1/policies/{code}/versions/{version}/activate": "activate",
	"GET /v1/policies":                                     "policies",
	"GET /v1/policies/{code}":                              "policies",
	"GET /v1/conversations/{id}/transcript":                "transcript",
	"GET /v1/conversations/{id}/evidence":                  "evidence",
	"GET /v1/conversations/{id}/obligations":               "obligations",
	"GET /v1/conversations/{id}/alerts":                    "alerts",
	"GET /v1/conversations/{id}/compliance":                "compliance",
	"GET /v1/conversations/{id}/decisions":                 "decisions",
	"GET /v1/alerts/{id}":                                  "alert",
	"GET /v1/alerts/{id}/transitions":                      "transitions",
}

func phase2(d *store.DB, w http.ResponseWriter, r *http.Request, t, kind string) {
	ctx := r.Context()
	fail := func(e error) { n, msg := status(e); failure(w, n, msg) }
	code := r.PathValue("code")
	if r.Method == "POST" {
		b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, int64(min(8192, d.Cfg.Size))))
		if e != nil {
			var large *http.MaxBytesError
			if errors.As(e, &large) {
				failure(w, 413, "too_large")
			} else {
				failure(w, 400, "read")
			}
			return
		}
		if kind == "activate" {
			var in struct {
				Expected *int `json:"expected_active"`
			}
			v, e := strconv.Atoi(r.PathValue("version"))
			if e != nil || v < 1 || v > 1000000 || !core.Decode(b, &in) || in.Expected == nil || *in.Expected < 0 {
				fail(store.Invalid)
				return
			}
			if e = d.Activate(ctx, t, code, v, *in.Expected); e != nil {
				fail(e)
				return
			}
			send(w, 200, map[string]any{"code": code, "active": v})
			return
		}
		var p engine.Policy
		if !core.Decode(b, &p) || !p.Valid() || kind == "version" && (code != p.Code || p.Version < 2) || kind == "create" && p.Version != 1 {
			fail(store.Invalid)
			return
		}
		if kind == "validate" {
			send(w, 200, map[string]bool{"valid": true})
			return
		}
		if e = d.Publish(ctx, t, p); e != nil {
			fail(e)
			return
		}
		send(w, 201, p)
		return
	}
	id := r.PathValue("id")
	if kind == "policies" {
		id = code
	} else if !core.ID(id) {
		failure(w, 400, "invalid_id")
		return
	}
	after, limit, ok := page(r)
	if !ok || after > 10000000 {
		failure(w, 400, "invalid_page")
		return
	}
	items, e := d.View(ctx, t, id, kind, after, limit+1)
	if e != nil {
		fail(e)
		return
	}
	if kind == "alert" || kind == "compliance" {
		if len(items) == 0 {
			fail(store.Missing)
			return
		}
		send(w, 200, items[0])
		return
	}
	if kind == "policies" && id != "" && after == 0 && len(items) == 0 {
		fail(store.Missing)
		return
	}
	var cursor *int64
	if len(items) > limit {
		items = items[:limit]
		after += int64(limit)
		cursor = &after
	}
	send(w, 200, map[string]any{"items": items, "next_cursor": cursor})
}
