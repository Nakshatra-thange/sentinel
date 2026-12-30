package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sentinel/internal/api"
	"sentinel/internal/core"
	"sentinel/internal/store"
	"strconv"
	"strings"
	"time"
)

func main() {
	c, e := core.Load()
	if e != nil || !strings.HasPrefix(c.Addr, "127.0.0.1:") {
		log.Fatal("local configuration required")
	}
	d, e := store.Open(context.Background(), c)
	if e != nil {
		log.Fatal("db")
	}
	defer d.Close()
	m := http.NewServeMux()
	a := api.Handler(d)
	for _, k := range []string{"/v1/", "/health", "/ready"} {
		m.Handle(k, a)
	}
	m.HandleFunc("GET /v1/desk", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), c.Request)
		defer cancel()
		key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		t, e := d.Auth(ctx, key)
		if !ok || e != nil {
			http.Error(w, "unauthorized", 401)
			return
		}
		q := r.URL.Query()
		n, _ := strconv.Atoi(q.Get("offset"))
		if n < 0 || n > 1000000 || q.Get("id") != "" && !core.ID(q.Get("id")) {
			http.Error(w, "query", 400)
			return
		}
		rows, e := d.Desk(ctx, t, q, n)
		if e != nil {
			log.Print("desk query failed")
			http.Error(w, "desk", 503)
			return
		}
		x := map[string]any{"items": rows, "tenant": t, "demo": os.Getenv("SENTINEL_PRIVATE_CLUSTER") != ""}
		if q.Get("id") == "" {
			var v json.RawMessage
			e = d.QueryRow(ctx, `select jsonb_build_object('processed',coalesce(sum(processed),0),'active',count(*) filter(where lifecycle='ACTIVE'),
 'pending',(select count(*) from jobs where tenant=$1 and state in ('pending','running','retry')),
 'due',(select count(*) from obligations where tenant=$1 and state='PENDING'),
 'alerts',(select jsonb_object_agg(state,n) from (select state,count(*) n from alerts where tenant=$1 group by state)a),
 'latency',(select jsonb_agg(duration_us) from (select duration_us from processing where tenant=$1 and finished is not null order by finished desc limit 40)b),
 'recent',(select jsonb_agg(v) from (select code,current_state,at,conversation from transitions join decisions using(tenant,conversation,code,n) where tenant=$1 order by n desc limit 8)v))
 from conversations where tenant=$1`, t).Scan(&v)
			if e != nil {
				http.Error(w, "summary", 503)
				return
			}
			x["summary"] = v
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(x)
	})
	m.Handle("/", http.FileServer(http.Dir("frontend/dist")))
	s := http.Server{Addr: c.Addr, ReadHeaderTimeout: c.Connect, ReadTimeout: c.Request, WriteTimeout: c.Request, IdleTimeout: time.Minute, MaxHeaderBytes: 16384, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
		m.ServeHTTP(w, r)
	})}
	log.Fatal(s.ListenAndServe())
}
