package migration_test

import (
	"os/exec"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

func TestStorageControls(t *testing.T) {
	startUpgrade(t, "admin@example.test", adminPassword)
	olderMigrations(t, "00062_jobs.sql")("up")
	for _, target := range []string{"db-migrate", "db-seed"} {
		if out, err := exec.CommandContext(t.Context(), "make", target).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", target, err, out)
		}
	}
	store := startStorage(t)
	t.Setenv("STORAGE_CLEANUP_INTERVAL", "24h")
	addr, _, stop := startServer(t, generousLimits...)
	defer stop()
	a := newRoleAdmin(t, addr)
	s := a.newWorkplace(t, "controlled", "SPACE")
	item := s.newItem(t, s.list.ID, "Private", "")
	first := s.reserve(t, s.owner, item.ID, "before.txt", 5, 201, "")
	const policy = `{"maxFileMb":1,"workspaceQuotaMb":1,"allowedTypes":["text/plain"]}`
	apiHTTP(t, a.base, "PUT", "storage/policy", policy, s.owner, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "PUT", "storage/policy", policy, a.token, 200, "")
	apiHTTP(t, a.base, "PUT", "storage/policy", `{"maxFileMb":3,"workspaceQuotaMb":5,"allowedTypes":["image/*"]}`, a.token, 400, "VALIDATION_FAILED")
	apiHTTP(t, s.base, "POST", s.path("work-items/"+item.ID+"/attachments"), attachmentBody("photo.png", "image/png", 5), s.owner, 400, "ATTACHMENT_TYPE_NOT_ALLOWED")
	s.reserve(t, s.owner, item.ID, "large.txt", 1048577, 400, "ATTACHMENT_TOO_LARGE")
	s.reserve(t, s.owner, item.ID, "overflow.txt", 1048572, 409, "ATTACHMENT_QUOTA_EXCEEDED")
	expired := s.reserve(t, s.owner, item.ID, "fits.txt", 1048571, 201, "")
	first.send(t, "hello")
	s.confirm(t, s.owner, item.ID, first.ID, 200, "")
	if got := s.attached(t, s.owner, item.ID).Limits; got == nil || got.AvailableBytes != 0 || got.MaxFileBytes != 1048576 || len(got.AllowedTypes) != 1 || got.AllowedTypes[0] != "text/plain" {
		t.Fatalf("unexpected limits %+v", got)
	}
	// Only the manual cleanup runs during this test. Move both reservations
	// beyond the last time a signed upload link could still work.
	a.state.BackdateReservation(t, expired.ID, time.Hour)
	failed := s.reserve(t, s.owner, item.ID, "wrong.txt", 6, 201, "")
	failed.place(t, store, "text/plain", "bad")
	s.confirm(t, s.owner, item.ID, failed.ID, 409, "ATTACHMENT_MISMATCH")
	a.state.BackdateReservation(t, failed.ID, time.Hour)
	r := exportRoute{s.base, s.path("work-item-exports"), s.owner}
	export := r.wait(t, r.request(t, `{"format":"json"}`).ID)
	if export.State != "ready" {
		t.Fatalf("export %s", export.State)
	}
	s.state.ExpireFileExport(t, export.ID)
	deletion := s.discard(t, s.owner, "work_item", item.ID)
	apiHTTP(t, a.base, "POST", "storage/cleanup", "", s.owner, 403, "AUTH_FORBIDDEN")
	before := a.diagnostics(t)
	for _, want := range []string{
		`"failed":{"bytes":6,"files":1}`,
		`"abandoned":{"bytes":1048571,"files":1}`,
		`"expiredExports":1`,
		`"reclaimable":{"bytes":1048577,"files":2}`,
		`"projects":[{"identifier":"SPACE","usedBytes":5,`,
	} {
		if !strings.Contains(before, want) {
			t.Errorf("diagnostics missing %s in %s", want, before)
		}
	}
	for range 2 {
		apiHTTP(t, a.base, "POST", "storage/cleanup", "", a.token, 200, "")
		support.Poll(t, reclaimLimit, "only retained files remain", func() bool {
			after := a.diagnostics(t)
			return strings.Contains(after, `"failed":{"bytes":0,"files":0}`) &&
				strings.Contains(after, `"abandoned":{"bytes":0,"files":0}`) &&
				strings.Contains(after, `"expiredExports":0`) &&
				strings.Contains(after, `"reclaimable":{"bytes":0,"files":0}`) &&
				strings.Contains(after, `"complete":{"bytes":5,"files":1}`)
		})
	}
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireDownload(t, s.owner, item.ID, first.ID, "hello")
}
