package migration_test

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/alexedwards/argon2id"

	"grindstone/tests/support"
)

// TestAttachmentUpgrade takes workspaces with their roles from before attachments through the
// migration, its rollback with a file in use and the migration again.
func TestAttachmentUpgrade(t *testing.T) {
	state := startUpgrade(t, "admin@example.test", adminPassword)
	files, err := filepath.Glob("migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(files, func(file string) bool { return strings.HasSuffix(file, "_attachments.sql") })
	if at < 1 {
		t.Fatalf("no migration before the one for attachments in %q", files)
	}
	migration := filepath.Base(files[at])
	olderMigrations(t, filepath.Base(files[at-1]))("up")

	const workspaceID, customizedID = "01930000-0000-7000-8000-0000000000c1", "01930000-0000-7000-8000-0000000000c2"
	digest, err := argon2id.CreateHash(managedPassword, argon2id.DefaultParams)
	if err != nil {
		t.Fatal(err)
	}
	owner := support.User{ID: "01930000-0000-7000-8000-0000000000b1", Email: "legacy-owner@people.test", Name: "legacy-owner", PasswordDigest: digest, EmailVerified: true}
	state.InsertUser(t, owner)
	for id, slug := range map[string]string{workspaceID: "legacy", customizedID: "legacy-customized"} {
		state.InsertWorkspace(t, id, slug, owner.ID)
		state.InsertWorkspaceScope(t, id)
		state.MarkPresetsSeeded(t, id)
	}
	working := []string{"list.create", "project.create", "work_item.create", "work_item.view", "workflow.manage", "workspace.update"}
	roles := []struct {
		support.StoredRole
		workspaceID string
		after       []string
	}{
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e1", Name: "Boss", Preset: "owner", Permissions: working}, workspaceID, append([]string{"attachment.create"}, working...)},
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e2", Name: "Admin", Preset: "admin", Permissions: []string{"work_item.create"}}, workspaceID, []string{"attachment.create", "work_item.create"}},
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e3", Name: "Member", Preset: "member", Permissions: []string{"work_item.create"}}, workspaceID, []string{"attachment.create", "work_item.create"}},
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e4", Name: "Guest", Preset: "guest", Permissions: []string{"work_item.create"}}, workspaceID, []string{"work_item.create"}},
		// A custom role is no preset, whatever it grants.
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e5", Name: "Worker", Permissions: []string{"work_item.create"}}, workspaceID, []string{"work_item.create"}},
		// These presets lost work_item.create.
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e6", Name: "Admin", Preset: "admin", Permissions: []string{"workspace.update"}}, customizedID, []string{"workspace.update"}},
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e7", Name: "Member", Preset: "member", Permissions: []string{"work_item.view"}}, customizedID, []string{"work_item.view"}},
	}
	for _, r := range roles {
		state.InsertWorkspaceRole(t, r.workspaceID, r.StoredRole)
	}
	state.AssignRole(t, workspaceID, workspaceID, owner.ID, roles[0].ID)
	// Two roles of the installation.
	state.InsertSystemRole(t, legacyAdminRole, "admin")
	state.ReplaceGrants(t, "admin", "users:read")
	state.InsertRole(t, legacyLabelRole, "label")
	state.ReplaceGrants(t, "label", "users:read")

	migrate := olderMigrations(t, migration)
	requireState := func(when string, migrated bool) {
		t.Helper()
		for _, r := range roles {
			want := r.Permissions
			if migrated {
				want = r.after
			}
			if got := state.RolePermissions(t, r.ID); !slices.Equal(got, want) {
				t.Errorf("%s %s grants %v, want %v", when, r.Name, got, want)
			}
		}
		if admin, _ := state.Role(t, "admin"); slices.Contains(admin.Permissions, "storage:read") != migrated {
			t.Errorf("%s the system role admin grants %v, want storage:read = %t", when, admin.Permissions, migrated)
		}
		if label, _ := state.Role(t, "label"); !slices.Equal(label.Permissions, []string{"users:read"}) {
			t.Errorf("%s the custom role grants %v, want users:read alone", when, label.Permissions)
		}
		for _, table := range []string{"stored_files", "work_item_attachments"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
	}
	migrate("up")
	requireState("after the upgrade", true)

	startStorage(t)
	rollBack := migrateAll(t, migration)
	addr, _, _ := startServer(t, generousLimits...)
	a := identityAdmin{base: "http://" + addr, state: state}
	s := team{identityAdmin: a, w: workspace{ID: workspaceID}, owner: a.signIn(t, "legacy-owner").AccessToken}
	// Work items need the catalogs that the seed brings to an older workspace.
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	w := s.delivery(t, "Delivery")
	p, _ := s.project(t, s.owner, "LEGACY", selects(w.ID), 201, "")
	item := s.newItem(t, s.list(t, p, "List", "").ID, "Existing", "")
	s.attach(t, s.owner, item.ID, "used.txt", "hello")
	s.reserve(t, s.owner, item.ID, "pending.txt", 5, 201, "")
	s.requireAttached(t, s.owner, item.ID, "used.txt")

	rollBack()
	// The former release would not know the permissions in a custom role either.
	state.ReplaceGrants(t, "label", "storage:read", "users:read")
	state.AddGrant(t, roles[4].ID, "attachment.create", "CREATED_BY_ME", "")
	migrate("down")
	requireState("after the rollback", false)
	migrate("up")
	requireState("after the second upgrade", true)
	migrateAll(t, migration)
	s.requireAttached(t, s.owner, item.ID)
	if entries, _ := s.history(t, s.owner, item.ID, "limit=100"); len(entries) != 1 || entries[0].Kind != "created" {
		t.Errorf("the history is %+v, want the creation alone", entries)
	}
	s.attach(t, s.owner, item.ID, "again.txt", "hello")
	s.requireAttached(t, s.owner, item.ID, "again.txt")
}
