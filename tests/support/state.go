package support

import (
	"crypto/sha256"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"grindstone/internal/conf"
	"grindstone/internal/data"
)

// LatestMigration returns the newest migration as `make db-status` names
// it. Call it from the project root.
func LatestMigration(t *testing.T) string {
	t.Helper()
	migrations, err := filepath.Glob("migrations/*.sql")
	if err != nil || len(migrations) == 0 {
		t.Fatalf("no migrations: %v", err)
	}
	return filepath.Base(migrations[len(migrations)-1])
}

func open(t *testing.T, cfg *conf.Config) *sql.DB {
	t.Helper()
	pool, err := data.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	return pool
}

// State reads and adjusts stored records directly, for checks and fixtures
// that public interfaces do not offer.
type State struct{ db *sql.DB }

// OpenState connects to the configured database until t ends.
func OpenState(t *testing.T, cfg *conf.Config) *State {
	t.Helper()
	return &State{db: open(t, cfg)}
}

func (s *State) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := s.db.ExecContext(t.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}

// HoldRow locks the row of table with id, as a slow transaction does. Call
// release to end it.
// It first lets a running worker finish its events, because AwaitBlocked would
// count a delivery that waits for the row as well.
func (s *State) HoldRow(t *testing.T, table, id string) (release func()) {
	t.Helper()
	s.awaitEvents(t)
	return s.HoldRowNow(t, table, id)
}

// HoldSettings locks the settings of the installation as HoldRow does.
func (s *State) HoldSettings(t *testing.T) (release func()) {
	t.Helper()
	s.awaitEvents(t)
	return s.hold(t, "SELECT 1 FROM installation_settings WHERE $1 FOR UPDATE", true)
}

// HoldPageDocument locks what is written on the page as HoldRow does.
func (s *State) HoldPageDocument(t *testing.T, pageID string) (release func()) {
	t.Helper()
	s.awaitEvents(t)
	return s.hold(t, "SELECT 1 FROM page_documents WHERE page_id = $1 FOR UPDATE", pageID)
}

// awaitEvents gives a running worker some time to finish its events.
func (s *State) awaitEvents(t *testing.T) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); s.UnfinishedEvents(t) > 0 && time.Now().Before(deadline); {
		time.Sleep(20 * time.Millisecond)
	}
}

// HoldRowNow is HoldRow while events are still being delivered.
func (s *State) HoldRowNow(t *testing.T, table, id string) (release func()) {
	t.Helper()
	return s.hold(t, "SELECT 1 FROM "+table+" WHERE id = $1 FOR UPDATE", id)
}

// hold is HoldRow for the row that query locks.
func (s *State) hold(t *testing.T, query string, args ...any) (release func()) {
	t.Helper()
	return s.holdLock(t, func(tx *sql.Tx) error {
		var locked int
		return tx.QueryRowContext(t.Context(), query, args...).Scan(&locked)
	})
}

// HoldTable makes everybody wait who reads or writes the table. Call release to end it.
func (s *State) HoldTable(t *testing.T, table string) (release func()) {
	t.Helper()
	return s.holdLock(t, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(t.Context(), "LOCK TABLE "+table+" IN ACCESS EXCLUSIVE MODE")
		return err
	})
}

// holdLock keeps what lock locks until release.
func (s *State) holdLock(t *testing.T, lock func(tx *sql.Tx) error) (release func()) {
	t.Helper()
	tx, err := s.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback() }) // Does nothing after release.
	if err := lock(tx); err != nil {
		t.Fatal(err)
	}
	return func() {
		t.Helper()
		if err := tx.Rollback(); err != nil {
			t.Fatal(err)
		}
	}
}

// HoldInserts makes everybody wait who adds a row to the table, in a transaction with its earlier
// statements done. Call release to let them go on.
func (s *State) HoldInserts(t *testing.T, table string) (release func()) {
	t.Helper()
	s.exec(t, "CREATE OR REPLACE FUNCTION hold_row() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM pg_advisory_xact_lock_shared(4711); RETURN NEW; END $$")
	s.exec(t, "CREATE TRIGGER held_insert BEFORE INSERT ON "+table+" FOR EACH ROW EXECUTE FUNCTION hold_row()")
	end := s.holdLock(t, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(t.Context(), "SELECT pg_advisory_xact_lock(4711)")
		return err
	})
	return func() {
		t.Helper()
		end()
		s.exec(t, "DROP TRIGGER held_insert ON "+table)
	}
}

// AgeRuns makes the events of the automation runs about the work item a day older, as if the
// runs had waited since yesterday.
func (s *State) AgeRuns(t *testing.T, itemID string) {
	t.Helper()
	s.exec(t, "UPDATE automation_runs SET happened_at = happened_at - interval '1 day' WHERE item_id = $1", itemID)
}

// HoldAttempts keeps a worker from recording how its attempt at the only run about the work item ended.
// Call purge to delete the work item instead, and the run with it.
func (s *State) HoldAttempts(t *testing.T, itemID string) (purge func()) {
	t.Helper()
	tx, err := s.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback() }) // Does nothing after purge.
	exec := func(query string) {
		t.Helper()
		if _, err := tx.ExecContext(t.Context(), query, itemID); err != nil {
			t.Fatal(err)
		}
	}
	exec("SELECT 1 FROM automation_run_attempts WHERE run_id = (SELECT id FROM automation_runs WHERE item_id = $1) FOR UPDATE")
	return func() {
		t.Helper()
		exec("DELETE FROM work_items WHERE id = $1")
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
}

// LoseLastAttempt makes the first attempt of the only run about the work item, which failed, the
// last one of its event, as if the worker had been killed in it.
func (s *State) LoseLastAttempt(t *testing.T, eventID, itemID string) {
	t.Helper()
	s.exec(t, "UPDATE automation_run_attempts SET finished_at = NULL, error = '' WHERE run_id = (SELECT id FROM automation_runs WHERE item_id = $1)", itemID)
	s.exec(t, "UPDATE outbox_events SET state = 'processing', attempts = 5, available_at = now(), claimed_until = now() - interval '1 second' WHERE id = $1", eventID)
}

// AwaitBlocked waits until n transactions wait for a lock.
func (s *State) AwaitBlocked(t *testing.T, n int) {
	t.Helper()
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		var blocked int
		err := s.db.QueryRowContext(t.Context(), "SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'").Scan(&blocked)
		if err != nil {
			t.Fatal(err)
		}
		if blocked == n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d transactions wait for a lock, want %d", blocked, n)
		}
	}
}

// BreakProfiles makes the database fail every read of an account's profile,
// the last step of a registration, so it fails after it recorded its mail.
// Call repair to end the fault.
func (s *State) BreakProfiles(t *testing.T) (repair func()) {
	t.Helper()
	s.exec(t, "ALTER TABLE role_permissions RENAME TO hidden_permissions")
	return func() {
		t.Helper()
		s.exec(t, "ALTER TABLE hidden_permissions RENAME TO role_permissions")
	}
}

// FailRows makes the database refuse every row that operation, INSERT or UPDATE,
// writes to table, so a transaction fails there with its earlier statements
// done. Call repair to end the fault.
func (s *State) FailRows(t *testing.T, operation, table string) (repair func()) {
	t.Helper()
	s.exec(t, `CREATE FUNCTION fail_row() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected fault'; END $$`)
	s.exec(t, "CREATE TRIGGER injected_fault BEFORE "+operation+" ON "+table+" FOR EACH ROW EXECUTE FUNCTION fail_row()")
	return func() {
		t.Helper()
		s.exec(t, "DROP FUNCTION fail_row CASCADE")
	}
}

// LatestOutboxEvent returns the ID of the outbox event recorded last. IDs
// are UUIDv7, so they sort in recording order.
func (s *State) LatestOutboxEvent(t *testing.T) string {
	t.Helper()
	var id string
	if err := s.db.QueryRowContext(t.Context(), "SELECT id FROM outbox_events ORDER BY id DESC LIMIT 1").Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// LatestEventOf is LatestOutboxEvent among those of one kind.
func (s *State) LatestEventOf(t *testing.T, kind string) string {
	t.Helper()
	var id string
	if err := s.db.QueryRowContext(t.Context(), "SELECT id FROM outbox_events WHERE kind = $1 ORDER BY id DESC LIMIT 1", kind).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func split(list sql.NullString) []string {
	if !list.Valid || list.String == "" {
		return nil
	}
	return strings.Split(list.String, ",")
}

// InsertSystemRole stores a system role, as the seed does.
func (s *State) InsertSystemRole(t *testing.T, id, name string) {
	t.Helper()
	s.exec(t, "INSERT INTO roles(id, name, is_system) VALUES ($1, $2, true)", id, name)
}

// InsertAccountBeforeIdentities stores u with its roles and a session that
// refreshToken continues, in the schema before 00008_user_identities.sql.
func (s *State) InsertAccountBeforeIdentities(t *testing.T, u User, refreshToken string) {
	t.Helper()
	s.exec(t, "INSERT INTO users(id, email, name, password_digest, email_verified) VALUES ($1, $2, $3, $4, $5)",
		u.ID, u.Email, u.Name, u.PasswordDigest, u.EmailVerified)
	for _, role := range u.RoleIDs {
		s.exec(t, "INSERT INTO user_roles(user_id, role_id) VALUES ($1, $2)", u.ID, role)
	}
	digest := sha256.Sum256([]byte(refreshToken))
	s.exec(t, `INSERT INTO sessions(id, user_id, created_at, last_used_at, expires_at, refresh_digest)
		VALUES (gen_random_uuid(), $1, now(), now(), now() + interval '1 day', $2)`, u.ID, digest[:])
}

// Identities lists the user's identities in name order, a disabled one with
// the suffix " disabled".
func (s *State) Identities(t *testing.T, userID string) []string {
	t.Helper()
	var list sql.NullString
	err := s.db.QueryRowContext(t.Context(), `SELECT string_agg(identity_type || CASE WHEN enabled THEN '' ELSE ' disabled' END, ',' ORDER BY identity_type)
		FROM user_identities WHERE user_id = $1`, userID).Scan(&list)
	if err != nil {
		t.Fatal(err)
	}
	return split(list)
}

// SetIdentityEnabled enables or disables an identity the user holds.
func (s *State) SetIdentityEnabled(t *testing.T, userID, identity string, enabled bool) {
	t.Helper()
	s.exec(t, "UPDATE user_identities SET enabled = $1 WHERE user_id = $2 AND identity_type = $3", enabled, userID, identity)
}

// PermitIdentities makes provider an enabled sign-in provider that permits
// exactly identities. No product code signs in through a provider other than
// "local", so tests continue the sessions that InsertProviderSession stores.
func (s *State) PermitIdentities(t *testing.T, provider string, identities ...string) {
	t.Helper()
	s.exec(t, "INSERT INTO sign_in_providers(provider) VALUES ($1) ON CONFLICT DO NOTHING", provider)
	s.exec(t, "DELETE FROM sign_in_provider_identities WHERE provider = $1", provider)
	for _, identity := range identities {
		s.exec(t, "INSERT INTO sign_in_provider_identities(provider, identity_type) VALUES ($1, $2)", provider, identity)
	}
}

// SetProviderEnabled enables or disables a sign-in provider.
func (s *State) SetProviderEnabled(t *testing.T, provider string, enabled bool) {
	t.Helper()
	s.exec(t, "UPDATE sign_in_providers SET enabled = $1 WHERE provider = $2", enabled, provider)
}

// LinkProvider records that provider knows the user as subject.
func (s *State) LinkProvider(t *testing.T, provider, subject, userID string) {
	t.Helper()
	s.exec(t, "INSERT INTO user_provider_links(provider, subject, user_id) VALUES ($1, $2, $3)", provider, subject, userID)
}

// InsertProviderSession stores a day-long session of the user through
// provider, without an active identity. Enter it by refreshing refreshToken.
func (s *State) InsertProviderSession(t *testing.T, provider, userID, refreshToken string) {
	t.Helper()
	digest := sha256.Sum256([]byte(refreshToken))
	s.exec(t, `INSERT INTO sessions(id, user_id, provider, created_at, last_used_at, expires_at, refresh_digest)
		VALUES (gen_random_uuid(), $1, $2, now(), now(), now() + interval '1 day', $3)`, userID, provider, digest[:])
}

// CheckWebhookWorkspace exercises the schema boundary directly. The API never
// lets the caller supply a different workspace for a delivery or its attempts.
func (s *State) CheckWebhookWorkspace(t *testing.T, otherID string) {
	t.Helper()
	for table, statement := range map[string]string{
		"webhook_events": `INSERT INTO webhook_events(workspace_id,webhook_id,event_group,resource_id,action)
 SELECT $1,webhook_id,event_group,resource_id,action FROM webhook_events`,
		"webhook_attempts": `INSERT INTO webhook_attempts(workspace_id,event_id,manual)
 SELECT $1,event_id,manual FROM webhook_attempts`,
	} {
		tx, err := s.db.BeginTx(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		_, err = tx.ExecContext(t.Context(), statement, otherID)
		_ = tx.Rollback()
		if err == nil || !strings.Contains(err.Error(), "SQLSTATE 23503") {
			t.Errorf("%s should reject another workspace with a foreign key violation, got %v", table, err)
		}
	}
}

// QueueJob leaves a handed-off event without a Redis task, as after a queue
// outage. The dispatcher waits five minutes before handing it off again.
func (s *State) QueueJob(t *testing.T, id string) {
	s.exec(t, `INSERT INTO outbox_events (id,kind,payload,state,available_at,queued_at,created_at,updated_at)
		VALUES ($1,'verify_email','opaque','queued',now(),now(),now(),now())`, id)
}

// PreviouslyAttemptedJob leaves an opaque event due for its third claim.
func (s *State) PreviouslyAttemptedJob(t *testing.T, id string) {
	s.exec(t, `INSERT INTO outbox_events (id,kind,payload,state,attempts,available_at,created_at,updated_at)
 VALUES ($1,'verify_email','opaque','pending',2,now(),now(),now())`, id)
}
