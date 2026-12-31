package schema_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"grindstone/internal/conf"
	"grindstone/internal/data"
	"grindstone/tests/support"
)

func TestReset(t *testing.T) {
	startProject(t)
	// The seed announces its writes. Keep them from a Redis of this machine.
	t.Setenv("REDIS_ADDR", support.FreeAddr(t))
	t.Setenv("SEED_ADMIN_EMAIL", "admin@example.test")
	t.Setenv("SEED_ADMIN_PASSWORD", "test-admin-secret")

	// The project's role owns its database and nothing else on the server.
	neighbour := connect(t)
	execute(t, neighbour, "CREATE TABLE neighbours (name text); INSERT INTO neighbours VALUES ('kept')")
	execute(t, neighbour, "CREATE ROLE developer LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD 'developer-secret'")
	execute(t, neighbour, "CREATE DATABASE development OWNER developer")
	t.Setenv("DB_USER", "developer")
	t.Setenv("DB_PASSWORD", "developer-secret")
	t.Setenv("DB_NAME", "development")
	t.Setenv("APP_ENV", "development")
	db := connect(t)

	// A migration whose Down section is not written yet must not block a reset.
	run(t, true, "make", "db-create", "NAME=lifecycle_probe")
	write(t, created(t, "lifecycle_probe"), upSQL, placeholder)
	run(t, true, "make", "db-migrate")
	execute(t, db, `INSERT INTO users(id, email, name, password_digest)
		VALUES ('01930000-0000-7000-8000-000000000001', 'before@example.test', 'Before', 'none')`)
	execute(t, db, `CREATE TYPE scratch_state AS ENUM ('open');
		CREATE TABLE scratch (state scratch_state);
		CREATE FUNCTION scratch_total() RETURNS bigint LANGUAGE sql AS 'SELECT count(*) FROM scratch'`)
	execute(t, db, "CREATE SCHEMA notes; CREATE TABLE notes.entries (body text); INSERT INTO notes.entries VALUES ('kept')")

	const users = "SELECT string_agg(email, ',' ORDER BY email) FROM users"
	// A seed after a refused reset would add the administrator to the users.
	refuseReset := func(t *testing.T, advice ...string) {
		t.Helper()
		out := run(t, false, "make", "db-reset")
		for _, text := range append(advice, "nothing was removed") {
			if !strings.Contains(out, text) {
				t.Errorf("the refused reset does not say %q: %s", text, out)
			}
		}
		expect(t, db, users, "before@example.test")
		expect(t, db, "SELECT count(*)::text FROM scratch", "0")
		expect(t, db, "SELECT body FROM notes.entries", "kept")
	}

	const command = "docker compose exec app make db-reset"
	t.Run("without APP_ENV", func(t *testing.T) {
		// Setenv restores the variable after the subtest.
		t.Setenv("APP_ENV", "")
		if err := os.Unsetenv("APP_ENV"); err != nil {
			t.Fatal(err)
		}
		refuseReset(t, command)
	})
	t.Run("in production", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		refuseReset(t, command)
	})
	t.Run("unfinished migration", func(t *testing.T) {
		run(t, true, "make", "db-create", "NAME=lifecycle_probe_next")
		next := created(t, "lifecycle_probe_next")
		refuseReset(t, next, replacePlaceholder)
		if err := os.Remove(next); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("used by another schema", func(t *testing.T) {
		execute(t, db, "CREATE VIEW notes.people AS SELECT email FROM public.users")
		refuseReset(t, "notes.people")
		expect(t, db, "SELECT email FROM notes.people", "before@example.test")
		execute(t, db, "DROP VIEW notes.people")
	})
	t.Run("locked table", func(t *testing.T) {
		reader, err := db.BeginTx(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = reader.Rollback() }()
		expect(t, reader, users, "before@example.test")
		refuseReset(t, "locked")
		expect(t, reader, users, "before@example.test")
	})
	if t.Failed() {
		return
	}

	// The development server keeps its connections open during a reset.
	server, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	expect(t, server, users, "before@example.test")
	run(t, true, "make", "db-reset")
	expect(t, server, "SELECT string_agg(email || ' ' || identity_type, ',') FROM users JOIN user_identities ON user_id = users.id",
		"admin@example.test administrator")
	expect(t, db, users, "admin@example.test")
	expect(t, db, "SELECT concat(to_regclass('scratch'), to_regtype('scratch_state'), to_regproc('scratch_total'))", "")

	migrations, err := filepath.Glob("migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	var applied strings.Builder
	for _, path := range migrations {
		applied.WriteString("applied " + filepath.Base(path) + "\n")
	}
	if got := status(t); got != applied.String() {
		t.Errorf("status after the reset:\n%s\nwant:\n%s", got, applied.String())
	}
	if !probeExists(t) {
		t.Error("the reset did not apply the newest migration")
	}

	expect(t, db, "SELECT body FROM notes.entries", "kept")
	expect(t, neighbour, "SELECT name FROM neighbours", "kept")
	// Other roles reach the new schema as they do in a new database.
	expect(t, db, "SELECT concat(nspowner::regrole, ' ', nspacl) FROM pg_namespace WHERE nspname = 'public'",
		"pg_database_owner {pg_database_owner=UC/pg_database_owner,=U/pg_database_owner}")
}

// connect opens the database that the environment names until t ends.
func connect(t *testing.T) *sql.DB {
	t.Helper()
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	db, err := data.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func execute(t *testing.T, db *sql.DB, statements string) {
	t.Helper()
	if _, err := db.ExecContext(t.Context(), statements); err != nil {
		t.Fatal(err)
	}
}

// expect checks the one value that query selects. NULL counts as empty.
func expect(t *testing.T, db interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}, query, want string) {
	t.Helper()
	var got sql.NullString
	if err := db.QueryRowContext(t.Context(), query).Scan(&got); err != nil {
		t.Errorf("%s: %v", query, err)
		return
	}
	if got.String != want {
		t.Errorf("%s = %q, want %q", query, got.String, want)
	}
}
