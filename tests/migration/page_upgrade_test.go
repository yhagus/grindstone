package migration_test

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// TestPageUpgrade takes a workspace with its roles from before pages through the migration, its
// rollback with pages also in the Trash, and the migration again.
func TestPageUpgrade(t *testing.T) {
	const migration = "00030_pages.sql"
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

	var s team
	var roles map[string]workspaceRole
	func() {
		a, stop := serve()
		defer stop()
		s = a.newTeam(t, "page-legacy")
		p, _ := s.project(t, s.owner, "OLD", "", 201, "")
		s.folder(t, p, "Docs", "")
		s.role(t, "Developer", all("folder.view", "work_item.view")...)
		roles = s.roles(t)
		// This administrator of the preset was customized.
		s.edit(t, s.owner, roles["Admin"], `"grants":`+jsonOf(all("folder.view", "page.view", "page.create")), 200, "")
		top := s.newPage(t, s.owner, "Top", inProject(p))
		child := s.newPage(t, s.owner, "Child", inPage(top)+`,"visibility":"private"`)
		s.discard(t, s.owner, "page", child.ID)
		s.discard(t, s.owner, "page", s.newPage(t, s.owner, "Other", inProject(p)).ID)
	}()
	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"pages", "page_people", "page_visits"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
	}
	pageGrants := func(when, role, want string) {
		t.Helper()
		var held []string
		for _, permission := range state.RolePermissions(t, roles[role].ID) {
			if strings.HasPrefix(permission, "page.") {
				held = append(held, permission)
			}
		}
		slices.Sort(held)
		if got := strings.Join(held, " "); got != want {
			t.Errorf("%s %s holds %q, want %q", when, role, got, want)
		}
	}
	rollBack()
	migrate("down")
	requireTables("after the rollback", false)
	for role, want := range map[string]string{"Owner": "page.create page.view", "Admin": "page.create page.view", "Member": "page.create page.view", "Guest": "page.view", "Developer": ""} {
		pageGrants("after the rollback", role, want)
	}
	migrate("up")
	requireTables("after the second upgrade", true)
	const every = "page.comment page.create page.delete page.edit page.share page.view"
	for role, want := range map[string]string{"Owner": every, "Admin": "page.create page.edit page.view", "Member": "page.comment page.create page.edit page.view", "Guest": "page.comment page.view", "Developer": ""} {
		pageGrants("after the second upgrade", role, want)
	}
	migrateAll(t, migration)

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "page-legacy").AccessToken
	s.requireTree(t, s.owner, "OLD 1", "  General", "  Docs 0")
	s.requireTrash(t, s.owner)
	s.requirePageTree(t, s.owner)
	p, _ := s.project(t, s.owner, "NEW", "", 201, "")
	s.newPage(t, s.owner, "Written now", inProject(p))
	s.requirePageTree(t, s.owner, "NEW: Written now")
}
