package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"sentinel/internal/api"
	"sentinel/internal/core"
	"sentinel/internal/store"
	"syscall"
	"time"
)

func run() error {
	c, e := core.Load()
	if e != nil || len(os.Args) != 2 {
		return errors.New("configuration")
	}
	mode := os.Args[1]
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: c.Level})).With("service", mode))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	d, e := store.Open(ctx, c)
	if e != nil {
		return e
	}
	defer d.Close()
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-done:
			return
		case <-ctx.Done():
		}
		select {
		case <-done:
		case <-time.After(c.Shutdown):
			os.Exit(2)
		}
	}()
	op, cancel := context.WithTimeout(ctx, c.Request)
	defer cancel()
	switch mode {
	case "migrate":
		return d.Migrate(op)
	case "policies":
		return d.Policies(op)
	case "seed":
		return d.Seed(op)
	case "api":
		return api.Serve(ctx, d)
	case "infer":
		if len(os.Getenv("INFERENCE_KEY")) < 24 {
			return errors.New("key")
		}
		d.Infer(ctx)
		return nil
	case "worker":
		if e = d.Ready(op); e != nil {
			return e
		}
		d.Run(ctx)
		return nil
	}
	return errors.New("mode")
}
func main() {
	if run() != nil {
		slog.Error("command failed", "category", "configuration, schema or runtime")
		os.Exit(1)
	}
}
