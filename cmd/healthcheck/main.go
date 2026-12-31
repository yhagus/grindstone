// Command healthcheck asks a running container about its own health, for the
// Compose healthchecks and for an operator. The production image has no shell or
// HTTP client that could. It exits with 0 when the answer is yes.
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"time"

	"grindstone/internal/conf"
	"grindstone/internal/data"
)

const usage = `usage: healthcheck ready|live|worker
  ready   the API of this container can serve requests
  live    the API of this container runs, whatever its dependencies do
  worker  the worker of this container takes jobs and reaches its dependencies`

// timeout is longer than the two seconds that /readyz gives the dependencies.
const timeout = 4 * time.Second

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := run(ctx, os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("ok")
}

func run(ctx context.Context, check string) error {
	cfg, err := conf.Load()
	if err != nil {
		return err
	}
	switch check {
	case "ready":
		return probe(ctx, cfg.HttpAddr, "/readyz")
	case "live":
		return probe(ctx, cfg.HttpAddr, "/livez")
	case "worker":
		return worker(ctx, cfg)
	default:
		return errors.New(usage)
	}
}

// probe requires the server that listens on addr in this container to answer 200.
func probe(ctx context.Context, addr, path string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if ip, err := netip.ParseAddr(host); host == "" || err == nil && ip.IsUnspecified() {
		host = "127.0.0.1"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort(host, port)+path, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answers %s", path, res.Status)
	}
	return nil
}

// worker looks for the consumer of this container among those that report to
// Redis. A process that hangs stops reporting.
func worker(ctx context.Context, cfg *conf.Config) error {
	pool, err := data.Open(cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	if pool.PingContext(ctx) != nil {
		return errors.New("cannot reach the database")
	}
	hosts, err := data.ConsumerHosts(data.RedisServerOf(cfg))
	if err != nil {
		return errors.New("cannot reach Redis")
	}
	self, err := os.Hostname()
	if err != nil {
		return err
	}
	if !slices.Contains(hosts, self) {
		return errors.New("the worker takes no jobs")
	}
	return nil
}
