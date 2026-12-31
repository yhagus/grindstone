// Command grindstone manages installation backups.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"grindstone/internal/backup"
	"grindstone/internal/conf"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) < 2 || args[0] != "backup" {
		return errUsage
	}
	if len(args) == 2 && (args[1] == "create" || args[1] == "rotate") {
		cfg, err := conf.Load()
		if err != nil {
			return err
		}
		repo, err := repository(cfg.OutboxEncryptionKey)
		if err != nil {
			return err
		}
		id, err := repo.Create(ctx, cfg)
		if err != nil {
			return err
		}
		if args[1] == "rotate" {
			return transfer(repo, id)
		}
		fmt.Println(id)
		return nil
	}
	repo, err := repository(os.Getenv("OUTBOX_ENCRYPTION_KEY"))
	if err != nil {
		return err
	}
	switch {
	case len(args) == 3 && args[1] == "transfer":
		return transfer(repo, args[2])
	case len(args) == 2 && args[1] == "list":
		ids, err := repo.List()
		if err != nil {
			return err
		}
		var failures error
		for _, id := range ids {
			m, err := repo.Inspect(id)
			if err != nil {
				failures = errors.Join(failures, fmt.Errorf("%s: %w", id, err))
				continue
			}
			describe(id, m)
		}
		return failures
	case len(args) == 3 && args[1] == "restore":
		started := time.Now()
		cfg, err := conf.Load()
		if err != nil {
			return err
		}
		m, err := repo.Restore(ctx, cfg, args[2])
		if err != nil {
			return err
		}
		fmt.Printf("restored elapsed=%s ", time.Since(started))
		describe(args[2], m)
		return nil
	case len(args) == 3 && args[1] == "verify":
		m, err := repo.Verify(args[2])
		if err != nil {
			return err
		}
		fmt.Print("verified ")
		describe(args[2], m)
		return nil
	default:
		return errUsage
	}
}

var errUsage = errors.New("usage: grindstone backup create|rotate|transfer ID|list|verify ID|restore ID")

func transfer(repo *backup.Repository, id string) error {
	retention, err := time.ParseDuration(os.Getenv("BACKUP_RETENTION"))
	if err != nil || retention <= 0 {
		return fmt.Errorf("transfer %s: set a positive BACKUP_RETENTION such as 720h", id)
	}
	if err := repo.Transfer(id, os.Getenv("BACKUP_REMOTE_DIR"), retention); err != nil {
		return fmt.Errorf("transfer %s: %w", id, err)
	}
	fmt.Println(id)
	return nil
}

func repository(outbox string) (*backup.Repository, error) {
	return backup.New(os.Getenv("BACKUP_DIR"), os.Getenv("BACKUP_ENCRYPTION_KEY"), outbox)
}

func describe(id string, m backup.Manifest) {
	fmt.Printf("%s recovery=%s application=%s schema=%d objects=%d\n", id, m.RecoveryPoint.Format(time.RFC3339Nano), m.Application, m.Schema, len(m.Objects))
}
