package migration_test

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"grindstone/tests/support"
)

// The inventory must belong to just this bucket, so use a database of its own.
func TestBackup(t *testing.T) {
	t.Chdir("../..")
	binary := filepath.Join(t.TempDir(), "grindstone")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "./cmd/grindstone").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for key, value := range support.StartDatabase(t).Env {
		t.Setenv(key, value)
	}
	backupRedis(t)
	t.Setenv("APP_ENV", "test")
	t.Setenv("JWT_SECRET", "test-only-generated-project-migration-suite")
	t.Setenv("OUTBOX_ENCRYPTION_KEY", "fff80767a763047985c08028be3f4c7a488a049aee555e67d098934c15933163")
	t.Setenv("SEED_ADMIN_EMAIL", "admin@example.test")
	t.Setenv("SEED_ADMIN_PASSWORD", adminPassword)
	if out, err := exec.CommandContext(t.Context(), "make", "db-migrate", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	store := startStorage(t)
	gate := newStorageGate(t, store)
	addr, _, stop := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	p := a.newPageTeam(t, "backup-pages")
	p.openEditor(t, a.base, p.owner, p.page).save(t, paragraph("first draft"))
	p.nameVersion(t, p.owner, p.page, "Private draft", 201, "")
	p.openEditor(t, a.base, p.owner, p.page).save(t, paragraph("later"))
	s := a.newWorkplace(t, "backup-items", "KEEP")
	item := s.newItem(t, s.list.ID, "Retained", "")
	retained := s.attach(t, s.owner, item.ID, "before.txt", "original private bytes")
	key := a.state.ObjectKey(t, retained.ID)
	deleted := s.discard(t, s.owner, "work_item", item.ID)
	closed := s.active(t, s.project.ID, s.newItem(t, s.list.ID, "At closure", ""))
	s.closeCycle(t, s.owner, s.project.ID, closed, "", 200, "")
	uid, viewer := s.member(t, "backup-viewer", s.roles(t)["Member"])
	s.member(t, "backup-denied")
	s.newItem(t, s.list.ID, "Delivered", assignment("", uid))
	completed := s.assignmentJob(t, "completed", "", 1)
	s.requireInbox(t, viewer, "all", "assigned_item by backup-items on KEEP-3: created assignees")
	stop()
	api, _, _, _ := startRoleProcess(t, "", []string{"api"}, generousLimits...)
	s.base = "http://" + api
	old := s.signIn(t, "backup-items")
	s.newItem(t, s.list.ID, "Pending", assignment("", uid))
	pending := s.assignmentJob(t, "pending", "", 0)
	s.requireInbox(t, viewer, "all", "assigned_item by backup-items on KEEP-3: created assignees")
	dir := t.TempDir()
	t.Setenv("BACKUP_DIR", dir)
	t.Setenv("BACKUP_ENCRYPTION_KEY", "c351d11ca132d35194a269313e1b4652f3eba8a2b48cfa375bb0c99b7fcbcb6e")
	held, resume := gate.hold(t, func(r *http.Request) bool { return r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/"+key) })
	var output bytes.Buffer
	cmd := exec.CommandContext(t.Context(), binary, "backup", "create")
	cmd.Stdout, cmd.Stderr = &output, &output
	done := make(chan error, 1)
	go func() { done <- cmd.Run() }()
	select {
	case <-held:
	case err := <-done:
		t.Fatalf("create ended before copying files: %v %s", err, output.String())
	case <-time.After(30 * time.Second):
		t.Fatal("backup did not reach storage")
	}
	next := s.newItem(t, s.list.ID, "Concurrent", "")
	later := s.attach(t, s.owner, next.ID, "after.txt", "later bytes")
	resume()
	if err := <-done; err != nil {
		t.Fatalf("create: %v %s", err, output.String())
	}
	id := strings.TrimSpace(output.String())
	entries, err := os.ReadDir(filepath.Join(dir, id))
	if err != nil || len(entries) != 3 {
		t.Fatalf("want encrypted manifest, database and one retained object, got %v %v", entries, err)
	}
	for _, entry := range entries {
		body, err := os.ReadFile(filepath.Join(dir, id, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		for _, secret := range []string{"original private bytes", "Private draft", "PGDMP", "invitation_only", adminPassword, os.Getenv("OUTBOX_ENCRYPTION_KEY"), os.Getenv("BACKUP_ENCRYPTION_KEY")} {
			if bytes.Contains(body, []byte(secret)) {
				t.Fatal("plaintext in backup")
			}
		}
	}

	check := func(t *testing.T, want string, fail bool, args ...string) string {
		t.Helper()
		out, err := exec.CommandContext(t.Context(), binary, append([]string{"backup"}, args...)...).CombinedOutput()
		if (err != nil) != fail || !strings.Contains(string(out), want) {
			t.Fatalf("%v: %v %s, want %q", args, err, out, want)
		}
		return string(out)
	}
	t.Run("rotation", func(t *testing.T) {
		local, remote := t.TempDir(), t.TempDir()
		t.Setenv("BACKUP_DIR", local)
		t.Setenv("BACKUP_REMOTE_DIR", remote)
		t.Setenv("BACKUP_RETENTION", "24h")
		first := strings.TrimSpace(check(t, "", false, "rotate"))
		t.Run("offline verification", func(t *testing.T) {
			t.Setenv("DB_ADDR", "offline.invalid:1")
			t.Setenv("BACKUP_DIR", remote)
			check(t, "objects=2", false, "verify", first)
			parts, err := os.ReadDir(filepath.Join(remote, first))
			if err != nil || len(parts) != 4 {
				t.Fatalf("want only the manifest, database and two objects, got %v %v", parts, err)
			}
			t.Setenv("BACKUP_ENCRYPTION_KEY", "")
			check(t, "BACKUP_ENCRYPTION_KEY", true, "verify", first)
		})
		t.Run("wrong source key cannot replace a good copy", func(t *testing.T) {
			t.Setenv("OUTBOX_ENCRYPTION_KEY", "fa490e51c1538cda50f88e78334c211ff49b7bae44f976fed9ea19ad1d98c926")
			t.Setenv("BACKUP_RETENTION", "1ns")
			check(t, "OUTBOX_ENCRYPTION_KEY", true, "rotate")
			for _, repository := range []string{local, remote} {
				t.Setenv("BACKUP_DIR", repository)
				if listing := check(t, first, false, "list"); strings.Count(listing, "recovery=") != 1 {
					t.Fatalf("rotation changed the repository: %s", listing)
				}
			}
		})
		second := strings.TrimSpace(check(t, "", false, "rotate"))
		t.Setenv("BACKUP_RETENTION", "1ns")
		retry := strings.TrimSpace(check(t, "", false, "create"))
		t.Run("missing mount", func(t *testing.T) {
			missing := filepath.Join(t.TempDir(), "offline")
			t.Setenv("BACKUP_REMOTE_DIR", missing)
			check(t, "BACKUP_REMOTE_DIR", true, "transfer", retry)
			if _, err := os.Stat(missing); !os.IsNotExist(err) {
				t.Fatal("created a fallback repository")
			}
			t.Setenv("BACKUP_REMOTE_DIR", local)
			check(t, "BACKUP_REMOTE_DIR", true, "transfer", retry)
		})
		// Limit writes only in the transfer process. The PostgreSQL dump exceeds
		// this limit, so the destination runs out of space during the copy.
		cmd := exec.CommandContext(t.Context(), "sh", "-c", `ulimit -f 32 || exit 2; exec "$@"`, "sh", binary, "backup", "transfer", retry)
		if out, err := cmd.CombinedOutput(); err == nil || !bytes.Contains(out, []byte("database")) {
			t.Fatalf("expected interrupted database transfer: %v %s", err, out)
		}
		check(t, "verified", false, "verify", first)
		check(t, "verified", false, "verify", second)
		t.Run("preserved", func(t *testing.T) {
			t.Setenv("BACKUP_DIR", remote)
			check(t, "verified", false, "verify", first)
			check(t, "verified", false, "verify", second)
			if strings.Contains(check(t, first, false, "list"), retry) {
				t.Fatal("published interrupted copy")
			}
		})
		check(t, retry, false, "transfer", retry)
		for _, dir := range []string{local, remote} {
			t.Setenv("BACKUP_DIR", dir)
			check(t, "verified", false, "verify", retry)
			if listing := check(t, retry, false, "list"); strings.Count(listing, "recovery=") != 1 {
				t.Fatalf("expected only the newly verified recovery point, got %s", listing)
			}
		}
	})
	if _, err := store.Operator.DeleteObject(t.Context(), &s3.DeleteObjectInput{Bucket: &store.Bucket, Key: &key}); err != nil {
		t.Fatal(err)
	}
	check(t, "referenced object", true, "create")
	if copies, err := os.ReadDir(dir); err != nil || len(copies) != 1 {
		t.Fatal("failed capture left a partial backup")
	}
	source := os.Getenv("DB_ADDR")
	t.Setenv("DB_ADDR", "offline.invalid:1")
	listing := check(t, id, false, "list")
	verified := check(t, "verified", false, "verify", id)
	for _, out := range []string{listing, verified} {
		for _, want := range []string{"recovery=", "application=dev", "schema=", "objects=1"} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q in %q", want, out)
			}
		}
	}

	t.Run("independent keys", func(t *testing.T) {
		t.Setenv("OUTBOX_ENCRYPTION_KEY", "")
		check(t, "OUTBOX_ENCRYPTION_KEY", true, "restore", id)
		t.Setenv("OUTBOX_ENCRYPTION_KEY", "fa490e51c1538cda50f88e78334c211ff49b7bae44f976fed9ea19ad1d98c926")
		check(t, "incorrect OUTBOX_ENCRYPTION_KEY", true, "verify", id)
		check(t, "incorrect OUTBOX_ENCRYPTION_KEY", true, "restore", id)
		t.Setenv("BACKUP_ENCRYPTION_KEY", strings.Repeat("cb", 32))
		check(t, "incorrect BACKUP_ENCRYPTION_KEY", true, "verify", id)
		t.Setenv("BACKUP_ENCRYPTION_KEY", "")
		check(t, "BACKUP_ENCRYPTION_KEY", true, "verify", id)
		check(t, "BACKUP_ENCRYPTION_KEY", true, "restore", id)
	})
	path := filepath.Join(dir, id, "object-0")
	encrypted, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	check(t, "missing or unreadable object-0", true, "verify", id)
	check(t, "missing or unreadable object-0", true, "restore", id)
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, id, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("object-0", encrypted[:len(encrypted)-1])
	check(t, "corrupt object-0", true, "verify", id)
	check(t, "corrupt object-0", true, "restore", id)
	write("object-0", encrypted)

	// Inspect the portable manifest independently of the command and simulate
	// a well-authenticated archive from an unsupported future schema.
	manifest, err := os.ReadFile(filepath.Join(dir, id, "manifest"))
	if err != nil {
		t.Fatal(err)
	}
	secret, err := hex.DecodeString(os.Getenv("BACKUP_ENCRYPTION_KEY"))
	if err != nil {
		t.Fatal(err)
	}
	block, err := aes.NewCipher(secret)
	if err != nil {
		t.Fatal(err)
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := aead.Open(nil, nil, manifest, []byte(id))
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(plain, &fields); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(fields["Settings"], []byte(`"registration_mode":"invitation_only"`)) {
		t.Fatal("missing registration policy")
	}
	for _, name := range []string{"JWT_SECRET", "DB_PASSWORD", "STORAGE_ACCESS_KEY", "STORAGE_SECRET_KEY", "OUTBOX_ENCRYPTION_KEY", "BACKUP_ENCRYPTION_KEY", "SEED_ADMIN_PASSWORD"} {
		if bytes.Contains(plain, []byte(os.Getenv(name))) {
			t.Fatalf("manifest disclosed %s", name)
		}
	}
	fields["Schema"] = json.RawMessage("999999")
	incompatible, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	write("manifest", aead.Seal(nil, nil, incompatible, []byte(id)))
	check(t, "incompatible schema", true, "verify", id)
	check(t, "incompatible schema", true, "restore", id)
	write("manifest", []byte("broken"))
	check(t, "corrupt manifest", true, "restore", id)
	write("manifest", manifest)
	check(t, "verified", false, "verify", id)
	t.Setenv("DB_ADDR", source)
	check(t, "nonempty database", true, "restore", id)
	for key, value := range support.StartDatabase(t).Env {
		t.Setenv(key, value)
	}
	check(t, "nonempty bucket", true, "restore", id)
	s.requireDownload(t, s.owner, next.ID, later.ID, "later bytes")
	startStorage(t)
	check(t, "nonempty Redis", true, "restore", id)
	backupRedis(t)
	result := check(t, "restored", false, "restore", id)
	t.Log(result)
	if !strings.Contains(result, strings.TrimSpace(strings.TrimPrefix(verified, "verified "))) || !strings.Contains(result, "elapsed=") {
		t.Fatal("missing restore report")
	}
	check(t, "nonempty database", true, "restore", id)
	restored, _, _ := startServer(t, generousLimits...)
	recovered := newRoleAdmin(t, restored)
	authHTTP(t, recovered.base, "GET", "me", "", old.AccessToken, 401, "AUTH_UNAUTHENTICATED")
	authHTTP(t, recovered.base, "POST", "refresh", `{"refreshToken":"`+old.RefreshToken+`"}`, "", 401, "AUTH_INVALID_REFRESH_TOKEN")
	requireAdmission(t, recovered.base, recovered.token, invitationOnly, `{"registrationMode":"invitation_only","localSignInEnabled":true}`)
	s.identityAdmin, p.identityAdmin = recovered, recovered
	p.owner = recovered.signIn(t, "backup-pages").AccessToken
	p.requireVersions(t, p.page, `named "Private draft" 1 by backup-pages: first draft`)
	s.owner = recovered.signIn(t, "backup-items").AccessToken
	s.requireResults(t, s.owner, s.project.ID, closed, "At closure Pending/Unstarted/not_started []")
	apiHTTP(t, s.base, "GET", s.path("work-items/"+next.ID), "", s.owner, 404, "NOT_FOUND")
	s.restore(t, s.owner, deleted, "", 204, "")
	denied := recovered.signIn(t, "backup-denied").AccessToken
	s.downloadLink(t, denied, item.ID, retained.ID, 404, "NOT_FOUND")
	response, body := s.downloadLink(t, s.owner, item.ID, retained.ID, 200, "").get(t)
	sum := sha256.Sum256([]byte(body))
	if response.StatusCode != 200 || hex.EncodeToString(sum[:]) != "8723ec4c26762bf9a5c033268c77006efb820991e9f3f50c6a6d39b8b6ed98bc" {
		t.Fatal("retained file checksum mismatch")
	}
	viewer = recovered.signIn(t, "backup-viewer").AccessToken
	s.assignmentJob(t, "completed", pending, 1)
	s.assignmentJob(t, "completed", completed, 1)
	s.requireInbox(t, viewer, "all", "assigned_item by backup-items on KEEP-4: created assignees", "assigned_item by backup-items on KEEP-3: created assignees")
}

// The most recent work item change at each checkpoint is the assignment.
// Follow those same job IDs after restore to catch even a deduplicated replay.
func (s team) assignmentJob(t *testing.T, state, id string, attempts int) string {
	t.Helper()
	var found string
	support.Poll(t, 30*time.Second, "an assignment job to become "+state, func() bool {
		b, _ := apiHTTP(t, s.base, "GET", "jobs", "", s.token, 200, "")
		page := decoded[struct {
			Items []struct {
				ID, Kind, State string
				Attempts        []struct{ Result string }
			}
		}](t, b)
		for _, job := range page.Items {
			if job.Kind != "work_item.changed" || id != "" && id != job.ID {
				continue
			}
			if job.State != state {
				return false
			}
			if len(job.Attempts) != attempts || attempts == 1 && job.Attempts[0].Result != "completed" {
				t.Fatalf("unexpected %s job attempts: %+v", state, job.Attempts)
			}
			found = job.ID
			return true
		}
		return false
	})
	return found
}

func backupRedis(t *testing.T) {
	t.Helper()
	redis, err := tc.Run(t.Context(), support.Image(t, "redis"), tc.WithExposedPorts("6379/tcp"), tc.WithWaitStrategy(wait.ForLog("Ready to accept connections")))
	tc.CleanupContainer(t, redis)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, err := redis.Endpoint(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("REDIS_ADDR", endpoint)
}
