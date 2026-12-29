package migration_test

import (
	"os/exec"
	"testing"

	"grindstone/tests/support"
)

// TestPageVersionUpgrade takes a page with content from before there were versions through the migration, its
// rollback with versions, and the migration again.
func TestPageVersionUpgrade(t *testing.T) {
	const migration = "00033_page_versions.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	serve := func(settings ...string) (a identityAdmin, stop func() string) {
		t.Helper()
		addr, _, stop := startServer(t, append(settings, generousLimits...)...)
		return newRoleAdmin(t, addr), stop
	}

	var s pageTeam
	func() {
		a, stop := serve("PAGE_VERSION_INTERVAL=1h")
		defer stop()
		s = a.newPageTeam(t, "version-legacy")
		s.openEditor(t, a.base, s.owner, s.page).save(t, paragraph("written before"))
		s.nameVersion(t, s.owner, s.page, "Lost with the rollback", 201, "")
		apiHTTP(t, a.base, "PATCH", s.path("page-version-settings"), `{"retentionDays":7}`, s.owner, 200, "")
	}()
	rollBack()
	migrate("down")
	for _, table := range []string{"page_versions", "page_replacements", "page_late_updates"} {
		if state.HasTable(t, table) {
			t.Errorf("the rollback left the table %s", table)
		}
	}
	migrate("up")
	migrateAll(t, migration)

	a, _ := serve("PAGE_VERSION_AFTER=1s", "PAGE_VERSION_INTERVAL=1s")
	s.identityAdmin, s.owner = a, a.signIn(t, "version-legacy").AccessToken
	s.requireContent(t, s.page, 1, "written before")
	// What was there gets its first version by itself. Nobody knows any more who wrote it.
	support.Poll(t, liveLimit, "the first version", func() bool { return s.versions(t, s.page, "").Total == 1 })
	s.requireVersions(t, s.page, `automatic "" 1 by : written before`)
	b, _ := apiHTTP(t, a.base, "GET", s.path("page-version-settings"), "", s.owner, 200, "")
	if !sameJSON(t, b, `{"retentionDays":90}`) {
		t.Errorf("the settings are %s, want 90 days", b)
	}
}
