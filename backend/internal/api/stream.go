package api

import (
	"fmt"
	"net/http"
	"sentinel/internal/store"
	"strconv"
	"time"
)

var streams = make(chan struct{}, 64)

func stream(d *store.DB, w http.ResponseWriter, r *http.Request, t, id string) {
	ctx := r.Context()
	select {
	case streams <- struct{}{}:
		defer func() { <-streams }()
	default:
		failure(w, 429, "stream_limit")
		return
	}
	began := time.Now()
	d.Count4(t, "sse_active", 1)
	defer d.Count4(t, "sse_active", -1)
	var cursor, head int64
	if v := r.Header.Get("Last-Event-ID"); v != "" {
		n, e := strconv.ParseInt(v, 10, 64)
		if e != nil || n < 0 {
			failure(w, 400, "cursor")
			return
		}
		cursor = n
		d.Count4(t, "sse_reconnect_total", 1)
	}
	if _, e := d.Get(ctx, t, id); e != nil {
		code, msg := status(e)
		failure(w, code, msg)
		return
	}
	if e := d.QueryRow(ctx, "select coalesce(max(n),0) from delivery where tenant=$1 and conversation=$2", t, id).Scan(&head); e != nil {
		failure(w, 503, "database")
		return
	}
	if cursor > head {
		failure(w, 409, "future_cursor")
		return
	}
	if cursor > 0 {
		var ok bool
		if d.QueryRow(ctx, "select exists(select from delivery where tenant=$1 and conversation=$2 and n=$3)", t, id, cursor).Scan(&ok) != nil || !ok {
			failure(w, 410, "unknown_cursor")
			return
		}
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	ctrl := http.NewResponseController(w)
	heartbeat := time.Now()
	for {
		rows, e := d.Query(ctx, "select n,kind,body::text from delivery where tenant=$1 and conversation=$2 and n>$3 order by n limit 32", t, id, cursor)
		if e != nil {
			return
		}
		var frames []string
		last := cursor
		for rows.Next() {
			var k, b string
			if rows.Scan(&cursor, &k, &b) != nil {
				rows.Close()
				return
			}
			frames = append(frames, fmt.Sprintf("id: %d\nevent: %s\ndata: %s\n\n", cursor, k, b))
		}
		rows.Close()
		if rows.Err() != nil {
			return
		}
		if !time.Now().Before(heartbeat) {
			frames = append(frames, ": alive\n\n")
			heartbeat = time.Now().Add(5 * time.Second)
		}
		if len(frames) > 0 {
			if ctrl.SetWriteDeadline(time.Now().Add(2*time.Second)) != nil {
				return
			}
			for _, frame := range frames {
				if _, e = fmt.Fprint(w, frame); e != nil {
					d.Count4(t, "sse_write_errors_total", 1)
					return
				}
			}
			if ctrl.Flush() != nil {
				d.Count4(t, "sse_write_errors_total", 1)
				return
			}
			if cursor > last {
				store.Trace4("sse_flush", t, id, 0, fmt.Sprint(cursor), began)
				d.Count4(t, "sse_flush_us_sum", time.Since(began).Microseconds())
				began = time.Now()
			}
		}
		if len(frames) >= 32 {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(100 * time.Millisecond):
		}
	}
}
