// Command collaboration serves the collaborative editing prototype. It keeps
// no state of its own, so several can run on one PostgreSQL and Redis.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"grindstone/prototypes/collaboration/internal/api"
	"grindstone/prototypes/collaboration/internal/live"
	"grindstone/prototypes/collaboration/internal/store"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	check, err := time.ParseDuration(cmp.Or(os.Getenv("CHECK_INTERVAL"), "5s"))
	if err != nil || check <= 0 {
		return fmt.Errorf("CHECK_INTERVAL is not a positive duration: %q", os.Getenv("CHECK_INTERVAL"))
	}
	compactAfter, err := strconv.ParseInt(cmp.Or(os.Getenv("COMPACT_AFTER"), "500"), 10, 64)
	if err != nil || compactAfter < 1 {
		return fmt.Errorf("COMPACT_AFTER is not a positive number: %q", os.Getenv("COMPACT_AFTER"))
	}
	origin := cmp.Or(os.Getenv("ALLOWED_ORIGIN"), "http://localhost:3000")

	documents, err := store.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer documents.Close()
	if os.Getenv("DEMO") == "true" {
		if err := documents.PutDemo(ctx); err != nil {
			return err
		}
	}
	client := redis.NewClient(&redis.Options{Addr: cmp.Or(os.Getenv("REDIS_ADDR"), "127.0.0.1:6379")})
	defer client.Close()

	hub := live.NewHub(ctx, documents, client, live.Options{
		Check:        check,
		CompactAfter: compactAfter,
		// Only browsers send an origin. The token decides for everyone.
		AllowOrigin: func(r *http.Request) bool {
			sent := r.Header.Get("Origin")
			return sent == "" || sent == origin
		},
	}, log)

	listener, err := net.Listen("tcp", cmp.Or(os.Getenv("ADDR"), "127.0.0.1:8090"))
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	server := &http.Server{
		Handler:           api.New(documents, hub, origin, log),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	log.Info("server started", "address", listener.Addr().String())

	select {
	case err = <-served:
		stop()
	case <-ctx.Done():
		timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err = server.Shutdown(timeout)
	}
	hub.Wait()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
