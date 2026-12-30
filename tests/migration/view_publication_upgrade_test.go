package migration_test

import (
	"os/exec"
	"slices"
	"testing"
)

// TestViewPublicationUpgrade takes a workspace with a published page from before views could be public through the
// migration, its rollback with a published view, and the migration again.
func TestViewPublicationUpgrade(t *testing.T) {
	const migration = "00047_view_publications.sql"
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
	var view itemTab
	var pageLink, viewLink string
	roles := map[string]string{}
	func() {
		a, stop := serve()
		defer stop()
		s = a.newPageTeam(t, "view-publication-legacy")
		a.allowPublic(t, true, 0)
		pageLink = s.publish(t, s.owner, s.page, 200, "")
		view = s.newTab(t, s.owner, "View", `"projectId":"`+s.project.ID+`","visibility":"shared"`)
		viewLink = s.publishTab(t, s.owner, view, 200, "")
		s.withdrawTab(t, s.owner, view, 200, "")
		viewLink = s.publishTab(t, s.owner, view, 200, "")
		s.role(t, "Publisher", all("work_item.view", "view.publish")...)
		// A preset that lost the permission it is recognized by was customized.
		s.edit(t, s.owner, s.roles(t)["Admin"], `"grants":[{"permission":"page.view","condition":"ALL"}]`, 200, "")
		for name, r := range s.roles(t) {
			roles[name] = r.ID
		}
	}()

	requireHolders := func(when string, publishers ...string) {
		t.Helper()
		for name, id := range roles {
			if got, want := slices.Contains(state.RolePermissions(t, id), "view.publish"), slices.Contains(publishers, name); got != want {
				t.Errorf("%s %s holds view.publish = %t, want %t", when, name, got, want)
			}
		}
	}
	rollBack()
	migrate("down")
	requireHolders("after the rollback")
	migrate("up")
	requireHolders("after the second upgrade", "Owner")
	migrateAll(t, migration)

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "view-publication-legacy").AccessToken
	// The page stays public, and no view is.
	a.allowPublic(t, true, 1)
	readPublic(t, a.base, pageLink)
	requireNoView(t, a.base, viewLink)
	s.requireTabPublication(t, s.owner, view, "sharing may-publish")
	s.requireTabPublications(t, s.owner, view)
	readPublicView(t, a.base, s.publishTab(t, s.owner, view, 200, ""))
}
