package migration_test

import (
	"os/exec"
	"testing"
)

func TestGeneralSettingsUpgrade(t *testing.T) {
	startUpgrade(t, "admin@example.test", adminPassword)
	olderMigrations(t, "00063_storage_policy.sql")("up")
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	migrateAll(t, "00064_general_settings.sql")
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	const defaults = `{"emailNotifications":true,"pushNotifications":true,"trashDays":30,"versionDays":90}`
	const changed = `{"emailNotifications":true,"pushNotifications":false,"trashDays":1,"versionDays":3650}`
	require := func(want string) {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", "settings/general", "", a.token, 200, "")
		if !sameJSON(t, b, want) {
			t.Fatalf("settings = %s, want %s", b, want)
		}
	}
	require(defaults)
	seen := a.audited(t)
	apiHTTP(t, a.base, "PUT", "settings/general", changed, a.token, 200, "")
	apiHTTP(t, a.base, "PUT", "settings/general", `{"emailNotifications":false,"pushNotifications":true,"trashDays":2,"versionDays":3651}`, a.token, 400, "VALIDATION_FAILED")
	require(changed)
	requireAudit(t, a, seen, "settings.general_update", `success general {"trash_days": 1, "version_days": 3650, "push_notifications": false, "email_notifications": true}`)
}
