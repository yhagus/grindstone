package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"time"

	"grindstone/internal/biz"
	"grindstone/internal/conf"
	"grindstone/internal/data"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := conf.Load()
	if err != nil {
		return err
	}
	if err := cfg.ValidateSeed(); err != nil {
		return err
	}
	pool, err := data.Open(cfg)
	if err != nil {
		return errors.New("check database configuration")
	}
	defer pool.Close()
	cache := data.OpenRedis(data.RedisServerOf(cfg))
	defer cache.Close()
	// People may be watching a workspace that receives its presets now. Without Redis, or
	// without a server that listens, the seed works all the same.
	publisher := data.NewPublisher(cache, slog.Default())
	defer publisher.Close()
	store, err := data.NewStore(pool, publisher)
	if err != nil {
		return errors.New("cannot open database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := biz.Seed(ctx, store, cfg.SeedAdminEmail, cfg.SeedAdminPassword); err != nil {
		return errors.New("seed failed: check migrations, database connectivity and administrator credentials")
	}
	if err := biz.SeedWorkspaces(ctx, store, biz.NewWorkspaceCatalog()); err != nil {
		return fmt.Errorf("seed workspaces: %w", err)
	}
	return nil
}
