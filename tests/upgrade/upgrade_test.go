// Package upgrade_test takes a disposable PostgreSQL 16 installation through
// the documented backup and restore into the version the Compose files pin.
package upgrade_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

const (
	databasePassword = "test-pg-secret"
	adminEmail       = "admin@acme.internal"
	adminPassword    = "test-admin-secret"
	memberEmail      = "ada@acme.internal"
	memberPassword   = "correct-horse"
)

// records is what the installation saved before the upgrade.
type records struct {
	Admin, Member support.User
	EventID       string
	Event         support.OutboxEvent
}

// TestUpgrade runs one operator's story in order: each part starts from the
// installation the part before it left.
func TestUpgrade(t *testing.T) {
	setup(t)
	old := newInstallation(t, `
services:
    postgres:
        image: postgres:16-alpine
        environment:
            POSTGRES_DB: starter
            POSTGRES_PASSWORD: ${DB_PASSWORD}
            POSTGRES_USER: starter
        ports: ["127.0.0.1::5432"]
        healthcheck:
            interval: 1s
            retries: 60
            test: pg_isready -h 127.0.0.1 -U starter
`)
	old.up(t)
	saved := save(t)
	source := old.volume(t)
	backup := filepath.Join(t.TempDir(), "backup")

	t.Run("backup refuses a running source", func(t *testing.T) {
		out := run(t, false, "make", "db-backup", "FROM="+source, "BACKUP="+backup)
		requireText(t, out, "stop it")
		requireAbsent(t, backup)
	})

	old.compose(t, true, "stop")
	untouched := fingerprint(t, source)

	t.Run("backup refuses what is not a PostgreSQL 16 location", func(t *testing.T) {
		missing := old.project + "-missing"
		requireText(t, run(t, false, "make", "db-backup", "FROM="+missing, "BACKUP="+backup), missing)
		// Docker creates a volume that a container names, which would leave the
		// operator with an empty one under the mistyped name.
		run(t, false, "docker", "volume", "inspect", missing)
		requireText(t, run(t, false, "make", "db-backup", "FROM="+t.TempDir(), "BACKUP="+backup), "no PostgreSQL 16 data")
		requireAbsent(t, backup)
	})

	out := run(t, true, "make", "db-backup", "FROM="+source, "BACKUP="+backup)
	requireNoSecrets(t, out)
	if got := fingerprint(t, source); got != untouched {
		t.Fatal("the backup changed the source")
	}
	t.Run("backup is private and never replaced", func(t *testing.T) {
		info, err := os.Stat(backup)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o700 {
			t.Errorf("backup directory has mode %v, want 0700", info.Mode().Perm())
		}
		requireText(t, run(t, false, "make", "db-backup", "FROM="+source, "BACKUP="+backup), "exists")
	})

	// The location a deployment configures, and the default named volume.
	target := dataDirectory(t)
	upgraded := newInstallation(t, extended)
	defaultVolume := upgraded.project + "_postgres-data"

	t.Run("failed upgrade leaves the source and an empty target", func(t *testing.T) {
		cut := copyBackup(t, backup)
		dump := filepath.Join(cut, "database.dump")
		info, err := os.Stat(dump)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(dump, info.Size()*3/4); err != nil {
			t.Fatal(err)
		}
		out := run(t, false, "make", "db-restore", "BACKUP="+cut, "TO="+target)
		requireText(t, out, "pg_restore: error")
		requireNoSecrets(t, out)
		requireEmpty(t, target)

		// A restore that succeeds with other content than the source had.
		altered := copyBackup(t, backup)
		contents := filepath.Join(altered, "contents.txt")
		body, err := os.ReadFile(contents)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(contents, []byte(strings.Replace(string(body), "outbox_events|1|", "outbox_events|2|", 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		requireText(t, run(t, false, "make", "db-restore", "BACKUP="+altered, "TO="+target), "differs from the source")
		requireEmpty(t, target)
		run(t, false, "make", "db-restore", "BACKUP="+altered, "TO="+defaultVolume)
		run(t, false, "docker", "volume", "inspect", defaultVolume)

		if got := fingerprint(t, source); got != untouched {
			t.Fatal("the failed upgrade changed the source")
		}
	})

	t.Run("source still serves after the failed upgrade", func(t *testing.T) {
		old.up(t)
		requireRecords(t, saved)
		old.compose(t, true, "stop")
	})

	t.Run("a location with PostgreSQL 16 data does not start", func(t *testing.T) {
		t.Setenv("POSTGRES_DATA", source)
		// Compose only knows declared volumes, as an operator would declare it.
		wrong := newInstallation(t, extended+"    "+source+":\n        external: true\n")
		wrong.compose(t, false, "up", "-d", "--wait")
		requireText(t, wrong.compose(t, true, "logs", "postgres"), "there appears to be PostgreSQL data in")
		old.up(t)
		requireRecords(t, saved)
		old.compose(t, true, "stop")
	})

	t.Setenv("POSTGRES_DATA", target)
	requireNoSecrets(t, run(t, true, "make", "db-restore", "BACKUP="+backup, "TO="+target))
	upgraded.up(t)

	t.Run("upgraded database has the saved records", func(t *testing.T) {
		requireText(t, upgraded.compose(t, true, "exec", "-T", "postgres", "postgres", "--version"), "(PostgreSQL) 18.")
		requireMigrated(t)
		requireRecords(t, saved)
	})

	t.Run("restore refuses a location with data", func(t *testing.T) {
		requireText(t, run(t, false, "make", "db-restore", "BACKUP="+backup, "TO="+target), "is not empty")
		requireRecords(t, saved)
	})

	t.Run("container replacement and server restarts keep everything", func(t *testing.T) {
		schema := upgraded.schema(t)
		upgraded.compose(t, true, "down")
		upgraded.up(t)
		requireRecords(t, saved) // Starts the server.
		requireRecords(t, saved) // Starts it again.
		requireMigrated(t)
		if got := upgraded.schema(t); got != schema {
			t.Errorf("schema after the restarts:\n%s\nwant:\n%s", got, schema)
		}
		upgraded.compose(t, true, "down")
	})

	t.Run("default volume", func(t *testing.T) {
		t.Setenv("POSTGRES_DATA", "")
		run(t, true, "make", "db-restore", "BACKUP="+backup, "TO="+defaultVolume)
		upgraded.up(t)
		requireRecords(t, saved)
		upgraded.compose(t, true, "down")
		upgraded.up(t)
		requireRecords(t, saved)
	})
}

// save migrates and seeds the running installation, registers a member whose
// verification mail stays pending, and returns what is stored.
func save(t *testing.T) records {
	t.Helper()
	run(t, true, "make", "db-migrate")
	run(t, true, "make", "db-seed")
	server := startAPI(t)
	defer server.stop()
	support.OpenRegistration(t, "http://"+server.addr, adminEmail, adminPassword)
	server.post(t, "register", `{"email":"`+memberEmail+`","password":"`+memberPassword+`","name":"Ada"}`, 201)
	state := openState(t)
	id := state.LatestOutboxEvent(t)
	got := stored(t, state, id)
	if got.Event.State != "pending" || len(got.Event.Payload) == 0 {
		t.Fatalf("fixture has event %+v, want one pending with its content", got.Event)
	}
	return got
}

// requireRecords fails unless both original sign-ins behave as before and the
// accounts and the pending event are stored exactly as saved.
func requireRecords(t *testing.T, saved records) {
	t.Helper()
	server := startAPI(t)
	defer server.stop()
	if id, identity := server.login(t, adminEmail, adminPassword); id != saved.Admin.ID || identity != "administrator" {
		t.Errorf("administrator signed in as %s with identity %q, want %s with administrator", id, identity, saved.Admin.ID)
	}
	// Right password, unverified address: its mail is the pending event.
	server.post(t, "login", `{"email":"`+memberEmail+`","password":"`+memberPassword+`"}`, 403)
	if got := stored(t, openState(t), saved.EventID); !reflect.DeepEqual(got, saved) {
		t.Errorf("stored records:\n%+v\nwant:\n%+v", got, saved)
	}
}

func stored(t *testing.T, state *support.State, eventID string) records {
	t.Helper()
	admin, okAdmin := state.User(t, adminEmail)
	member, okMember := state.User(t, memberEmail)
	event, okEvent := state.OutboxEvent(t, eventID)
	if !okAdmin || !okMember || !okEvent {
		t.Fatalf("stored: administrator %t, member %t, event %t, want all", okAdmin, okMember, okEvent)
	}
	event.AvailableAt, event.UpdatedAt = event.AvailableAt.In(time.UTC), event.UpdatedAt.In(time.UTC)
	return records{Admin: admin, Member: member, EventID: eventID, Event: event}
}

func openState(t *testing.T) *support.State {
	t.Helper()
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	return support.OpenState(t, cfg)
}

// requireMigrated fails unless every migration is applied.
func requireMigrated(t *testing.T) {
	t.Helper()
	out := run(t, true, "make", "db-status")
	requireText(t, out, "applied "+support.LatestMigration(t))
	if strings.Contains(out, "pending ") {
		t.Errorf("migrations are pending:\n%s", out)
	}
}
