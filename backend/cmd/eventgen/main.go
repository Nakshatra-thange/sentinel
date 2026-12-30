package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"sentinel/internal/core"
	"sentinel/internal/store"
	"sentinel/internal/workload"
	"time"
)

func main() {
	c, e := core.Load()
	if e != nil {
		panic("invalid configuration")
	}
	o := workload.Options{URL: "http://" + c.Addr, Keys: c.Keys}
	flag.IntVar(&o.Tenants, "tenants", 2, "tenants")
	flag.IntVar(&o.Conversations, "conversations", 20, "total sessions")
	flag.IntVar(&o.Events, "events", 1000, "total before intentional gaps")
	flag.IntVar(&o.Concurrency, "producers", 8, "producer loops")
	flag.IntVar(&o.Retries, "retries", 100, "extra identical requests")
	flag.Int64Var(&o.Seed, "seed", 1729, "change for each run on a persistent database")
	flag.StringVar(&o.Mode, "mode", "normal", "normal retry concurrent conflict reorder gap interrupt")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	r, e := o.Run(ctx)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	fmt.Printf("generated=%d unique_accepted=%d retries=%d conflicts=%d\n", r.Generated, len(r.Samples), r.Retries, r.Conflicts)
	if o.Mode == "interrupt" {
		fmt.Println("Backlog submitted. Restart the stopped worker now.")
	}
	for {
		var processed int64
		for _, v := range r.Conversations {
			var x store.Conversation
			if e = workload.Call(ctx, "GET", o.URL+"/v1/conversations/"+v.ID, c.Keys[index(v.Tenant, o.Tenants)], "", nil, 200, &x); e != nil {
				panic(e)
			}
			processed += x.Processed
		}
		if processed == int64(r.Generated) || o.Mode == "gap" {
			fmt.Printf("processed=%d pending=%d\n", processed, int64(r.Generated)-processed)
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}
func index(t string, n int) int {
	for i := range n {
		if store.Tenant(i) == t {
			return i
		}
	}
	panic("unknown tenant")
}
