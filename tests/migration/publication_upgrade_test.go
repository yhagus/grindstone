package migration_test

import (
	"os/exec"
	"slices"
	"testing"
)

// TestPublicationUpgrade takes a workspace with pages from before public sharing through the migration, its rollback
// with a published page, and the migration again.
func TestPublicationUpgrade(t *testing.T) {
	const migration = "00045_publications.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	serve := func() (a identityAdmin, stop func() string) {
		t.Helper()
		addr, _, stop := startServer(t, generousLimits...)
		return newRoleAdmin(t, addr), stop
	}

	var s pageTeam
	var link string
	// roles are IDs by name, and those of another workspace have a prefix.
	roles := map[string]string{}
	func() {
		a, stop := serve()
		defer stop()
		s = a.newPageTeam(t, "publication-legacy")
		a.allowPublic(t, true, 0)
		link = s.publish(t, s.owner, s.page, 200, "")
		s.role(t, "Publisher", all("page.view", "page.publish")...)
		// A preset that lost the permission it is recognized by was customized.
		s.edit(t, s.owner, s.roles(t)["Admin"], `"grants":[{"permission":"page.view","condition":"ALL"}]`, 200, "")
		for name, r := range s.roles(t) {
			roles[name] = r.ID
		}
		for name, r := range a.newTeam(t, "publication-legacy-other").roles(t) {
			roles["Untouched "+name] = r.ID
		}
	}()

	requireMigrated := func(when string, migrated bool, publishers ...string) {
		t.Helper()
		if got := state.HasTable(t, "publications"); got != migrated {
			t.Errorf("%s the table publications exists = %t, want %t", when, got, migrated)
		}
		for name, id := range roles {
			if got, want := slices.Contains(state.RolePermissions(t, id), "page.publish"), slices.Contains(publishers, name); got != want {
				t.Errorf("%s %s holds page.publish = %t, want %t", when, name, got, want)
			}
		}
	}
	rollBack()
	migrate("down")
	requireMigrated("after the rollback", false)
	migrate("up")
	requireMigrated("after the second upgrade", true, "Owner", "Untouched Owner", "Untouched Admin")
	migrateAll(t, migration)

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "publication-legacy").AccessToken
	// An older installation starts private, with its pages unpublished.
	s.requirePublication(t, s.owner, s.page, "may-publish")
	s.requirePublications(t, s.owner, s.page)
	a.allowPublic(t, true, 0)
	requireClosed(t, a.base, link)
	readPublic(t, a.base, s.publish(t, s.owner, s.page, 200, ""))
}
