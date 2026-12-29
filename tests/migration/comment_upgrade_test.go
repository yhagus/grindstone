package migration_test

import (
	"os/exec"
	"slices"
	"testing"
)

// TestCommentUpgrade takes a workspace with work items from before comments through the
// migration, its rollback with a discussion and the migration again.
func TestCommentUpgrade(t *testing.T) {
	const migration = "00024_comments.sql"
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

	var s workplace
	var item workItem
	// roles are IDs by name, and Untouched is the Admin of another workspace.
	roles := map[string]string{}
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "comment-legacy", "OLD")
		item = s.newItem(t, s.list.ID, "Ship", `"description":"Plain & simple"`)
		root := s.said(t, s.owner, item.ID, "", "root")
		s.said(t, s.owner, item.ID, root.ID, "reply")
		s.react(t, s.owner, "PUT", item.ID, root.ID, "heart", 200, "")
		s.mark(t, s.owner, "PUT", "resolution", item.ID, root.ID, 200, "")
		s.role(t, "Warden", all("folder.view", "work_item.view", "comment.moderate")...)
		// A preset that lost workspace.update was customized.
		s.edit(t, s.owner, s.roles(t)["Admin"], `"grants":[{"permission":"membership.invite","condition":"ALL"}]`, 200, "")
		for name, r := range s.roles(t) {
			roles[name] = r.ID
		}
		roles["Untouched"] = a.newTeam(t, "comment-legacy-other").roles(t)["Admin"].ID
	}()

	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"work_item_comments", "comment_reactions"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
	}
	rollBack()
	migrate("down")
	requireTables("after the rollback", false)
	for name, id := range roles {
		if held := state.RolePermissions(t, id); len(held) == 0 || slices.Contains(held, "comment.moderate") {
			t.Errorf("after the rollback %s holds %q, want no right to moderate", name, held)
		}
	}
	migrate("up")
	requireTables("after the second upgrade", true)
	migrateAll(t, migration)
	for name, want := range map[string]bool{"Owner": true, "Untouched": true, "Admin": false, "Member": false, "Guest": false, "Warden": false} {
		if held := state.RolePermissions(t, roles[name]); slices.Contains(held, "comment.moderate") != want {
			t.Errorf("%s holds %q, want comment.moderate = %t", name, held, want)
		}
	}

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "comment-legacy").AccessToken
	if got := s.readItem(t, s.owner, item.ID); *got.Description != "Plain & simple" {
		t.Errorf("the description is %q, want it as it was", *got.Description)
	}
	// The former discussion is gone, with what the history told about it.
	s.requireThreads(t, s.owner, item.ID)
	if entries, _ := s.history(t, s.owner, item.ID, "limit=100"); len(entries) != 1 || entries[0].Kind != "created" {
		t.Errorf("the history is %+v, want only the creation", entries)
	}
	root := s.said(t, s.owner, item.ID, "", "root")
	s.mark(t, s.owner, "PUT", "pin", item.ID, root.ID, 200, "")
	s.requireThreads(t, s.owner, item.ID, "root pinned")
}
