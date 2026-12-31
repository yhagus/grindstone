package backup

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/google/uuid"

	"grindstone/internal/conf"
	"grindstone/internal/data"
	"grindstone/internal/storage"
	"grindstone/internal/version"
)

func (r *Repository) Create(ctx context.Context, cfg *conf.Config) (string, error) {
	if err := cfg.ValidateStorage(); err != nil {
		return "", err
	}
	db, err := data.Open(cfg)
	if err != nil {
		return "", err
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return "", errors.New("cannot start PostgreSQL snapshot")
	}
	defer func() { _ = tx.Rollback() }()
	m := Manifest{Format: 1, Application: version.Application, Outbox: r.outbox}
	var snapshot string
	err = tx.QueryRowContext(ctx, `SELECT pg_export_snapshot(), statement_timestamp(),
        (SELECT max(version_id) FROM goose_db_version WHERE is_applied), row_to_json(s)
        FROM installation_settings s`).Scan(&snapshot, &m.RecoveryPoint, &m.Schema, &m.Settings)
	if err != nil {
		return "", errors.New("cannot read recovery point: check migrations and database access")
	}
	if err := checkSchema(m.Schema); err != nil {
		return "", err
	}
	if err := r.checkSource(ctx, tx); err != nil {
		return "", err
	}
	m.RecoveryPoint = m.RecoveryPoint.UTC()
	if err := os.MkdirAll(r.dir, 0700); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(r.dir, ".creating-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	id := uuid.NewString()
	m.Objects, err = r.objects(ctx, tx, storage.New(cfg), dir, id)
	if err != nil {
		return "", err
	}
	m.Database, err = r.dump(ctx, cfg, snapshot, dir, id)
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest"), r.aead.Seal(nil, nil, body, []byte(id)), 0600); err != nil {
		return "", err
	}
	if err := os.Rename(dir, filepath.Join(r.dir, id)); err != nil {
		return "", err
	}
	return id, nil
}

func (r *Repository) dump(ctx context.Context, cfg *conf.Config, snapshot, dir, id string) (Part, error) {
	cmd := exec.CommandContext(ctx, "pg_dump", "--no-password", "--format=custom", "--snapshot="+snapshot)
	env, err := postgresEnv(cfg)
	if err != nil {
		return Part{}, err
	}
	cmd.Env = env
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Part{}, err
	}
	if err := cmd.Start(); err != nil {
		return Part{}, errors.New("cannot start pg_dump: install PostgreSQL 18 client tools")
	}
	part, err := r.seal(dir, id, "database", stdout)
	stdout.Close()
	if err := cmd.Wait(); err != nil {
		return Part{}, errors.New("pg_dump failed: check client version, database access and staging space")
	}
	return part, err
}

// Confirmed keys are immutable. If cleanup wins a race with a read, abort
// rather than publish a snapshot with missing bytes.
func (r *Repository) objects(ctx context.Context, tx *sql.Tx, store *storage.Store, dir, id string) ([]Part, error) {
	rows, err := tx.QueryContext(ctx, `SELECT object_key,size_bytes FROM stored_files WHERE object_key IS NOT NULL
        UNION ALL SELECT object_key,size_bytes FROM timesheet_exports WHERE object_key IS NOT NULL
        UNION ALL SELECT object_key,size_bytes FROM file_exports WHERE object_key IS NOT NULL`)
	if err != nil {
		return nil, errors.New("cannot read object inventory")
	}
	defer rows.Close()
	var parts []Part
	for rows.Next() {
		var key string
		var size int64
		if err := rows.Scan(&key, &size); err != nil {
			return nil, errors.New("invalid object inventory")
		}
		body, media, err := store.OpenObject(ctx, key)
		if err != nil {
			return nil, errors.New("cannot read a referenced object: check RustFS and retry")
		}
		part, err := r.seal(dir, id, objectName(len(parts)), body)
		body.Close()
		if err != nil || part.Size != size {
			return nil, errors.New("cannot copy a complete object: check RustFS and staging space")
		}
		part.Key, part.ContentType = key, media
		parts = append(parts, part)
	}
	if rows.Err() != nil {
		return nil, errors.New("incomplete object inventory")
	}
	return parts, nil
}

func postgresEnv(cfg *conf.Config) ([]string, error) {
	host, port, err := net.SplitHostPort(cfg.DbAddr)
	if err != nil {
		return nil, errors.New("invalid DB_ADDR")
	}
	return []string{"PGHOST=" + host, "PGPORT=" + port, "PGUSER=" + cfg.DbUser, "PGPASSWORD=" + cfg.DbPassword, "PGDATABASE=" + cfg.DbName, "PGSSLMODE=" + cfg.DbSslmode, "HOME=" + os.Getenv("HOME")}, nil
}

func objectName(index int) string { return fmt.Sprintf("object-%d", index) }

// Check every retained ciphertext in the exported snapshot. A key fingerprint
// alone only proves the operator supplied the same key twice.
func (r *Repository) checkSource(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, `SELECT id::text, payload FROM outbox_events WHERE payload IS NOT NULL
		UNION ALL SELECT 'webhook-url:' || id, destination FROM webhooks
		UNION ALL SELECT 'webhook-key:' || id, signing_key FROM webhooks`)
	if err != nil {
		return errors.New("cannot read encrypted records")
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var payload []byte
		if err := rows.Scan(&id, &payload); err != nil {
			return errors.New("invalid encrypted record")
		}
		if !r.source.Authenticates(id, payload) {
			return errors.New("cannot authenticate encrypted records: check OUTBOX_ENCRYPTION_KEY and source integrity")
		}
	}
	if rows.Err() != nil {
		return errors.New("incomplete encrypted record check")
	}
	return nil
}
