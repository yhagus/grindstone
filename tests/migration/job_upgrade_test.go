package migration_test

import (
	"os/exec"
	"testing"
	"time"

	"grindstone/tests/support"
)

func TestJobUpgrade(t *testing.T) {
	const id = "12345678-1234-4567-a123-123456789012"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	olderMigrations(t, "00061_webhook_workspace.sql")("up")
	state.QueueJob(t, id)
	const legacy = "12345678-1234-4567-a123-123456789013"
	state.PreviouslyAttemptedJob(t, legacy)
	migrateAll(t, "00062_jobs.sql")
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	addr, _, _ := startServer(t, generousLimits...)
	admin := support.SignIn(t, "http://"+addr, "admin@example.test", adminPassword)
	var jobs struct {
		Counts map[string]int
		Items  []struct {
			ID, State        string
			CanCancel        bool
			PreviousAttempts int
			Attempts         []struct{ Result string }
		}
	}
	support.Poll(t, 20*time.Second, "legacy job claimed again", func() bool {
		admin.Call(t, "GET", "jobs?state=failed", nil, 200, &jobs)
		return jobs.Counts["failed"] == 1
	})
	if len(jobs.Items) != 1 || jobs.Items[0].ID != legacy || jobs.Items[0].PreviousAttempts != 2 || len(jobs.Items[0].Attempts) != 1 || jobs.Items[0].Attempts[0].Result != "decrypt_failed" {
		t.Fatalf("legacy attempt history = %+v", jobs)
	}
	admin.Call(t, "GET", "jobs?state=pending", nil, 200, &jobs)
	if jobs.Counts["pending"] != 1 || len(jobs.Items) != 1 || jobs.Items[0].ID != id || jobs.Items[0].State != "pending" || !jobs.Items[0].CanCancel {
		t.Fatalf("upgraded jobs = %+v", jobs)
	}
}
