package migration_test

import (
	"net/http"
	"os/exec"
	"slices"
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
	gate := newStorageGate(t, store)
	t.Setenv("STORAGE_CLEANUP_INTERVAL", "24h")
	addr, _, stop := startServer(t, generousLimits...)
	defer stop()
	a := newRoleAdmin(t, addr)
	s := a.newWorkplace(t, "controlled", "SPACE")
	item := s.newItem(t, s.list.ID, "Private", "")
	first := s.reserve(t, s.owner, item.ID, "before.txt", 5, 201, "")
	a.allowPublic(t, true, 0)
	link := s.publishForm(t, s.owner, s.newForm(t, "Report", "optional"), 200, "")
	form, _ := readPublicForm(t, a.base, link)
	if got := form.FileLimits; got == nil || got.MaxFileBytes != 104857600 || !slices.Contains(got.AllowedTypes, "image/png") {
		t.Fatalf("default public upload policy = %+v", got)
	}
	const policy = `{"maxFileMb":1,"workspaceQuotaMb":1,"allowedTypes":["text/plain"]}`
	apiHTTP(t, a.base, "PUT", "storage/policy", policy, s.owner, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "PUT", "storage/policy", policy, a.token, 200, "")
	form, _ = readPublicForm(t, a.base, link)
	if got := form.FileLimits; got == nil || got.MaxFileBytes != 1048576 || len(got.AllowedTypes) != 1 || got.AllowedTypes[0] != "text/plain" {
		t.Fatalf("updated public upload policy = %+v", got)
	}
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
	held, resume := gate.hold(t, func(r *http.Request) bool { return r.Method == "GET" && r.URL.Query().Has("list-type") })
	defer resume()
	for run := range 2 {
		apiHTTP(t, a.base, "POST", "storage/cleanup", "", a.token, 200, "")
		if run == 0 {
			select {
			case <-held:
			case <-time.After(reclaimLimit):
				t.Fatal("cleanup never started")
			}
			a.checkSweep(t, resume)
		}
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

func (a identityAdmin) checkSweep(t *testing.T, resume func()) {
	t.Helper()
	type job struct {
		ID, Kind            string
		CanRetry, CanCancel bool
		Attempts            []struct{ Result string }
	}
	jobs := func(state string) []job {
		raw, _ := apiHTTP(t, a.base, "GET", "jobs?state="+state, "", a.token, 200, "")
		page := decoded[struct {
			Counts map[string]int
			Items  []job
		}](t, raw)
		if page.Counts[state] != len(page.Items) {
			t.Fatalf("job counts = %+v", page.Counts)
		}
		return page.Items
	}
	var id string
	for _, j := range jobs("processing") {
		if j.Kind == "storage.sweep" && !j.CanRetry && !j.CanCancel && len(j.Attempts) == 1 && j.Attempts[0].Result == "processing" {
			id = j.ID
		}
	}
	if id == "" {
		t.Error("no running sweep in Background Jobs")
		resume()
		return
	}
	raw, _ := apiHTTP(t, a.base, "GET", "system-health", "", a.token, 200, "")
	if decoded[struct{ Processing int }](t, raw).Processing < 1 {
		t.Error("running sweep absent from health")
	}
	apiHTTP(t, a.base, "POST", "jobs/"+id, `{"action":"cancel"}`, a.token, 409, "JOB_CHANGED")
	resume()
	support.Poll(t, reclaimLimit, "completed sweep", func() bool {
		for _, j := range jobs("completed") {
			if j.ID == id && len(j.Attempts) == 1 && j.Attempts[0].Result == "completed" && !j.CanRetry && !j.CanCancel {
				return true
			}
		}
		return false
	})
}
