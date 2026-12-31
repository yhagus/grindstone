package backup

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"grindstone/internal/conf"
	"grindstone/internal/data"
	"grindstone/internal/storage"
)

// Restore requires an isolated, offline target. It never drops existing
// relations, overwrites objects or flushes Redis.
func (r *Repository) Restore(ctx context.Context, cfg *conf.Config, id string) (Manifest, error) {
	m, err := r.Verify(id)
	if err != nil {
		return Manifest{}, err
	}
	if err := cfg.ValidateStorage(); err != nil {
		return Manifest{}, err
	}
	db, err := data.Open(cfg)
	if err != nil {
		return Manifest{}, err
	}
	defer db.Close()
	store := storage.New(cfg)
	if err := checkTarget(ctx, cfg, db, store); err != nil {
		return Manifest{}, err
	}
	if err := r.importDatabase(ctx, cfg, id, m.Database); err != nil {
		return Manifest{}, err
	}
	if err := reconcile(ctx, db, m); err != nil {
		return Manifest{}, err
	}
	for i, part := range m.Objects {
		if err := r.restoreObject(ctx, store, id, objectName(i), part); err != nil {
			return Manifest{}, fmt.Errorf("restore %s: %w", objectName(i), err)
		}
	}
	return m, nil
}

func checkTarget(ctx context.Context, cfg *conf.Config, db *sql.DB, store *storage.Store) error {
	var used bool
	err := db.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname !~ '^pg_' AND n.nspname <> 'information_schema'
		UNION ALL SELECT FROM pg_namespace WHERE nspname !~ '^pg_' AND nspname NOT IN ('public', 'information_schema')
		UNION ALL SELECT FROM pg_largeobject_metadata)`).Scan(&used)
	if err != nil {
		return errors.New("cannot inspect target database")
	}
	if used {
		return errors.New("nonempty database: provision a new database without migrations")
	}
	objects, next, err := store.List(ctx, "", "")
	if err != nil {
		return errors.New("cannot inspect target bucket: check storage initialization")
	}
	if len(objects) > 0 || next != "" {
		return errors.New("nonempty bucket: provision a new private bucket")
	}
	cache := data.OpenRedis(data.RedisServerOf(cfg))
	defer cache.Close()
	empty, err := cache.Empty(ctx)
	if err != nil {
		return errors.New("cannot inspect target Redis")
	}
	if !empty {
		return errors.New("nonempty Redis: provision a new instance")
	}
	if err := store.CheckPrivate(ctx); err != nil {
		return errors.New("cannot confirm target bucket privacy")
	}
	return nil
}

func (r *Repository) importDatabase(ctx context.Context, cfg *conf.Config, id string, part Part) error {
	// pg_restore accepts connection strings in --dbname. Keep its destination
	// identical to the database we inspected.
	if strings.Contains(cfg.DbName, "=") || strings.Contains(cfg.DbName, "://") {
		return errors.New("restore requires a plain database name")
	}
	cmd := exec.CommandContext(ctx, "pg_restore", "--no-password", "--no-owner", "--no-privileges", "--single-transaction", "--dbname="+cfg.DbName)
	env, err := postgresEnv(cfg)
	if err != nil {
		return err
	}
	cmd.Env = env
	input, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return errors.New("cannot start pg_restore: install PostgreSQL 18 client tools")
	}
	copyErr := r.copyPart(id, "database", part, input)
	input.Close()
	if err := cmd.Wait(); err != nil {
		return errors.New("pg_restore failed: check client version, database access and available space")
	}
	return copyErr
}

func reconcile(ctx context.Context, db *sql.DB, m Manifest) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return errors.New("cannot start reconciliation")
	}
	defer func() { _ = tx.Rollback() }()
	var matched bool
	err = tx.QueryRowContext(ctx, `SELECT
		(SELECT max(version_id) FROM goose_db_version WHERE is_applied) = $1
		AND to_jsonb(s) = $2::jsonb FROM installation_settings s`, m.Schema, string(m.Settings)).Scan(&matched)
	if err != nil || !matched {
		return errors.New("restored schema or settings do not match the manifest")
	}
	// No handoff or lease from the source can survive a clean Redis.
	// Leave scheduled retries and all terminal events untouched.
	_, err = tx.ExecContext(ctx, `UPDATE sessions SET revoked_at = now(), refresh_digest = NULL
		WHERE revoked_at IS NULL;
		UPDATE outbox_events SET state = 'pending',
			last_error = CASE WHEN state = 'processing' THEN 'lost' ELSE last_error END,
			queued_at = NULL, claim_token = NULL, claimed_until = NULL, updated_at = now()
		WHERE state IN ('queued', 'processing');
		UPDATE maintenance_attempts SET result = 'lost', finished_at = least(deadline, now())
		WHERE finished_at IS NULL`)
	if err != nil || tx.Commit() != nil {
		return errors.New("failed to reconcile sessions and pending work")
	}
	return nil
}

func (r *Repository) restoreObject(ctx context.Context, store *storage.Store, id, name string, p Part) error {
	// A single object can be several GiB. Give the SDK a seekable file,
	// unlinked before writing any plaintext.
	file, err := os.CreateTemp("", "grindstone-restore-*")
	if err != nil {
		return err
	}
	defer file.Close()
	if err := os.Remove(file.Name()); err != nil {
		return err
	}
	if err := r.copyPart(id, name, p, file); err != nil {
		return err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if err := store.RestoreObject(ctx, p.Key, p.ContentType, file); err != nil {
		return errors.New("cannot write object to empty bucket")
	}
	body, media, err := store.OpenObject(ctx, p.Key)
	if err != nil {
		return errors.New("cannot read back restored object")
	}
	defer body.Close()
	hash := sha256.New()
	size, err := io.Copy(hash, body)
	if err != nil || size != p.Size || media != p.ContentType || hex.EncodeToString(hash.Sum(nil)) != p.SHA256 {
		return errors.New("object verification failed")
	}
	return nil
}
