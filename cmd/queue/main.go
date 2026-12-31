// Command queue shows an operator whether background work gets done.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"grindstone/internal/conf"
	"grindstone/internal/data"
)

const usage = `usage: queue status`

func main() {
	if len(os.Args) != 2 || os.Args[1] != "status" {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := status(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "queue status failed:", err)
		os.Exit(1)
	}
}

// status prints whether a consumer runs and what the events wait for. Its
// errors leave out the cause, which can name the server and its account.
func status(ctx context.Context) error {
	cfg, err := conf.Load()
	if err != nil {
		return err
	}
	pool, err := data.Open(cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	store, err := data.NewStore(pool, nil)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	backlog, err := store.OutboxBacklog(ctx, now)
	if err != nil {
		return errors.New("check database connectivity and migrations")
	}
	hosts, err := data.ConsumerHosts(data.RedisServerOf(cfg))
	if err != nil {
		return errors.New("check Redis connectivity")
	}
	consumer := "stopped"
	if len(hosts) > 0 {
		consumer = "running"
	}
	fmt.Println("Consumer:", consumer)
	fmt.Println("Due now:", backlog.Due)
	if backlog.Due > 0 {
		fmt.Println("Oldest due for:", now.Sub(backlog.OldestDue).Round(time.Second))
	}
	fmt.Println("Waiting for a retry:", backlog.Retrying)
	fmt.Println("Handed to the queue:", backlog.Queued)
	fmt.Println("Being handled:", backlog.Processing)
	fmt.Println("Failed in the last 7 days:", backlog.Failed)
	return nil
}
