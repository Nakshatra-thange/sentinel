// Capture the first demo job, then deliberately return after correction.
package main

import (
	"context"
	"log"
	"os"
	"sentinel/internal/core"
	"sentinel/internal/store"
	"strings"
	"time"
)

func main() {
	root := os.Getenv("SENTINEL_PRIVATE_CLUSTER")
	c, e := core.Load()
	if e != nil || root == "" || !strings.Contains(c.URL, "host="+root+"&") {
		log.Fatal("private cluster only")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	d, e := store.Open(ctx, c)
	if e != nil {
		log.Fatal("db")
	}
	defer d.Close()
	for ctx.Err() == nil {
		j, e := d.Claim(ctx)
		if e != nil {
			time.Sleep(40 * time.Millisecond)
			continue
		}
		r, e := j.Call(ctx)
		if e != nil {
			log.Fatal("model")
		}
		if os.WriteFile(root+"/held", nil, 0600) != nil {
			log.Fatal("signal")
		}
		for ctx.Err() == nil {
			if _, e := os.Stat(root + "/release"); e == nil {
				if d.Complete(ctx, j, r, nil) != nil {
					log.Fatal("complete")
				}
				return
			}
			time.Sleep(30 * time.Millisecond)
		}
	}
	log.Fatal("timeout")
}
