package migration_test

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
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
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	p := a.newPageTeam(t, "backup-pages")
	p.nameVersion(t, p.owner, p.page, "Private draft", 201, "")
	p.openEditor(t, a.base, p.owner, p.page).save(t, paragraph("later"))
	s := a.newWorkplace(t, "backup-items", "KEEP")
	item := s.newItem(t, s.list.ID, "Retained", "")
	retained := s.attach(t, s.owner, item.ID, "before.txt", "original private bytes")
	key := a.state.ObjectKey(t, retained.ID)
	s.discard(t, s.owner, "work_item", item.ID)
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
	s.attach(t, s.owner, next.ID, "after.txt", "later bytes")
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

	check := func(want string, fail bool, args ...string) string {
		t.Helper()
		out, err := exec.CommandContext(t.Context(), binary, append([]string{"backup"}, args...)...).CombinedOutput()
		if (err != nil) != fail || !strings.Contains(string(out), want) {
			t.Fatalf("%v: %v %s, want %q", args, err, out, want)
		}
		return string(out)
	}
	if _, err := store.Operator.DeleteObject(t.Context(), &s3.DeleteObjectInput{Bucket: &store.Bucket, Key: &key}); err != nil {
		t.Fatal(err)
	}
	check("referenced object", true, "create")
	if copies, err := os.ReadDir(dir); err != nil || len(copies) != 1 {
		t.Fatal("failed capture left a partial backup")
	}
	t.Setenv("DB_ADDR", "offline.invalid:1")
	listing := check(id, false, "list")
	verified := check("verified", false, "verify", id)
	for _, out := range []string{listing, verified} {
		for _, want := range []string{"recovery=", "application=dev", "schema=", "objects=1"} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q in %q", want, out)
			}
		}
	}

	t.Run("independent keys", func(t *testing.T) {
		t.Setenv("OUTBOX_ENCRYPTION_KEY", strings.Repeat("ac", 32))
		check("incorrect OUTBOX_ENCRYPTION_KEY", true, "verify", id)
		t.Setenv("BACKUP_ENCRYPTION_KEY", strings.Repeat("cb", 32))
		check("incorrect BACKUP_ENCRYPTION_KEY", true, "verify", id)
		t.Setenv("BACKUP_ENCRYPTION_KEY", "")
		check("BACKUP_ENCRYPTION_KEY", true, "verify", id)
	})
	path := filepath.Join(dir, id, "object-0")
	encrypted, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	check("missing or unreadable object-0", true, "verify", id)
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, id, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("object-0", encrypted[:len(encrypted)-1])
	check("corrupt object-0", true, "verify", id)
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
	check("incompatible schema", true, "verify", id)
	write("manifest", manifest)
	check("verified", false, "verify", id)
}
