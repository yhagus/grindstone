package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/pressly/goose/v3"

	"grindstone/internal/conf"
	"grindstone/internal/data"
)

const usage = `usage: migrate up|down|status|reset
       migrate create NAME`

func main() {
	args := os.Args[1:]
	var err error
	switch {
	case len(args) == 2 && args[0] == "create":
		err = create(args[1])
	case len(args) == 1 && (args[0] == "up" || args[0] == "down" || args[0] == "status"):
		err = run(context.Background(), args[0])
	case len(args) == 1 && args[0] == "reset":
		err = reset(context.Background())
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run executes command against the configured database. It reports an
// unfinished migration and a refused reset as they are and hides other database
// errors, which can name the server and its account.
func run(ctx context.Context, command string) error {
	cfg, err := conf.Load()
	if err != nil {
		return err
	}
	err = migrate(ctx, cfg, command)
	if unfinished, ok := errors.AsType[*unfinishedError](err); ok {
		return unfinished
	}
	if refused, ok := errors.AsType[refusedError](err); ok {
		return refused
	}
	if err != nil {
		return errors.New("migration failed: check " + databaseName + " connectivity, credentials and migration files")
	}
	return nil
}

func migrate(ctx context.Context, cfg *conf.Config, command string) error {
	db, err := data.Open(cfg)
	if err != nil {
		return err
	}
	defer db.Close()
	direction := directionUp
	if command == "down" {
		direction = directionDown
	}
	migrations := finishedFS{os.DirFS(migrationsDir), direction}
	provider, err := goose.NewProvider(dialect, db, migrations)
	if err != nil {
		return err
	}
	switch command {
	case "up":
		_, err = provider.Up(ctx)
	case "down":
		_, err = provider.Down(ctx)
	case "status":
		history, err := provider.Status(ctx)
		if err != nil {
			return err
		}
		for _, entry := range history {
			fmt.Println(entry.State, entry.Source.Path)
		}
	case "reset":
		// Up would find an unfinished migration only after the data is gone.
		if err := migrations.check(provider.ListSources()); err != nil {
			return refusedError(err.Error())
		}
		if err := emptySchema(ctx, db); err != nil {
			return err
		}
		fmt.Println("Removed everything in the schema public. Applying every migration.")
		_, err = provider.Up(ctx)
	}
	return err
}
