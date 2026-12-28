// Command storage prepares the object storage of an installation and shows an operator how it
// is doing. Run it again at any time.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"time"

	"grindstone/internal/biz"
	"grindstone/internal/conf"
	"grindstone/internal/data"
	"grindstone/internal/storage"
)

const usage = `usage: storage init|status`

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	var name string
	var command func(context.Context) error
	switch os.Args[1] {
	case "init":
		name, command = "storage-init", initBucket
	case "status":
		name, command = "storage status", status
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err := command(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, name+" failed:", err)
		os.Exit(1)
	}
}

func initBucket(ctx context.Context) error {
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

// status prints what the diagnostics of the API say, and fails unless the store is ready. An
// error of the database leaves out the cause, which can name the server and its account.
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
		return errors.New("check database connectivity and migrations")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	found, err := storage.NewDiagnostics(cfg, logger, store).Diagnose(ctx)
	if err != nil {
		return errors.New("check database connectivity and migrations")
	}
	printDiagnosis(found)
	if found.Status != biz.StorageReady {
		return fmt.Errorf("the object storage is %s", found.Status)
	}
	return nil
}

func printDiagnosis(d biz.StorageDiagnosis) {
	fmt.Println("Storage:", d.Status)
	for _, line := range []struct {
		name  string
		total biz.FileTotal
	}{{"Complete files", d.Usage.Complete}, {"Pending uploads", d.Usage.Pending}, {"Reclaimable files", d.Usage.Reclaimable}} {
		fmt.Printf("%s: %d (%d bytes)\n", line.name, line.total.Files, line.total.Bytes)
	}
	if d.Limits != nil {
		fmt.Printf("Largest file allowed: %d bytes\n", d.Limits.MaxFileBytes)
		fmt.Printf("Quota per workspace: %d bytes\n", d.Limits.WorkspaceQuotaBytes)
	}
	if len(d.Usage.Largest) == 0 {
		return
	}
	fmt.Println("Workspaces that use most:")
	for _, w := range d.Usage.Largest {
		// Quoted, because members choose the name.
		fmt.Printf("  %s %d bytes %q\n", w.ID, w.UsedBytes, w.Name)
	}
}
