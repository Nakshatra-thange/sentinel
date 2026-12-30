package api

import (
	"context"
	"net/http"
	"sentinel/internal/store"
	"strings"
	"time"
)

var probeClient = &http.Client{Timeout: 300 * time.Millisecond, Transport: &http.Transport{MaxConnsPerHost: 1, IdleConnTimeout: time.Second}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// Absence of overdue work is not proof that another process is alive.
func diagnostics(w http.ResponseWriter, r *http.Request, d *store.DB, t string) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	text, e := d.Metrics4(ctx, t)
	if e != nil {
		failure(w, 503, "database")
		return
	}
	nonzero := func(k string) bool { return !strings.Contains(text, "sentinel_"+k+" 0\n") }
	statuses := map[string]string{"api": "ready", "database": "available", "conversation": "no_observed_stall", "deadline": "no_overdue_work", "model": "unavailable", "inference": "no_observed_stall", "sse": "available", "replay": "available"}
	if nonzero("processing_stalled") {
		statuses["conversation"] = "aged_backlog"
	}
	if nonzero("blocked") || nonzero("gaps") {
		statuses["conversation"] = "blocked_or_gap"
	}
	if nonzero("overdue") || nonzero("deadline_failures") {
		statuses["deadline"] = "degraded"
	}
	if nonzero("saturated") || nonzero("expired") || nonzero("failed") {
		statuses["inference"] = "degraded"
	}
	if len(streams) >= cap(streams) {
		statuses["sse"] = "saturated"
	}
	if store.ReplayBusy() {
		statuses["replay"] = "busy"
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://127.0.0.1:18082/ready", nil)
	if res, err := probeClient.Do(req); err == nil {
		res.Body.Close()
		if res.StatusCode == 200 {
			statuses["model"] = "ready"
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	send(w, 200, statuses)
}
