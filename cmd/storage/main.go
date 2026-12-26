// Command storage prepares the object storage of an installation. Run it again
// at any time.
package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"time"

	"grindstone/internal/conf"
	"grindstone/internal/storage"
)

const usage = `usage: storage init`

func main() {
	if len(os.Args) != 2 || os.Args[1] != "init" {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "storage-init failed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := conf.Load()
	if err != nil {
		return err
	}
	if err := cfg.ValidateStorage(); err != nil {
		return err
	}
	// The browser sends the origin of the frontend, without any path.
	app, err := url.Parse(cfg.WebAppUrl)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	origin := app.Scheme + "://" + app.Host
	originSet, err := storage.New(cfg).InitBucket(ctx, origin)
	if err != nil {
		return err
	}
	fmt.Printf("The bucket %s is private.\n", cfg.StorageBucket)
	if !originSet {
		fmt.Fprintf(os.Stderr, "Warning: the store does not support cross-origin rules for a bucket. Unless you allow the origin %s in the store itself, browsers cannot transfer files.\n", origin)
	}
	return nil
}
