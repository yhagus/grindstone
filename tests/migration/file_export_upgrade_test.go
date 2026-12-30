package migration_test

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// TestFileExportUpgrade exercises a populated installation, rollback with a
// generated file, and another upgrade without promoting customized roles.
func TestFileExportUpgrade(t *testing.T) {
	const migration = "00052_file_exports.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	startStorage(t)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	addr, _, stop := startServer(t, generousLimits...)
	s := newRoleAdmin(t, addr).newWorkplace(t, "export-legacy", "OLD")
	s.newItem(t, s.list.ID, "Before the upgrade", "")
	roles := s.roles(t)
	s.edit(t, s.owner, roles["Admin"], `"grants":[{"permission":"work_item.view","condition":"ALL"}]`, 200, "")
	custom := s.role(t, "Custom", all("workspace.update", "work_item.export")...)
	r := exportRoute{s.base, s.path("work-item-exports"), s.owner}
	r.file(t, `{"format":"json"}`)
	stop()
	rollBack()
	migrate("down")
	if state.HasTable(t, "file_exports") || state.HasTable(t, "file_export_contents") || state.CountEvents(t, "export.generate") != 0 {
		t.Error("rollback left file metadata or work in the queue")
	}
	for _, id := range []string{roles["Owner"].ID, custom.ID, s.adminRole} {
		grants := state.RolePermissions(t, id)
		if slices.Contains(grants, "work_item.export") || slices.Contains(grants, "audit:export") {
			t.Errorf("rollback left new grants in %q", grants)
		}
	}
	migrate("up")
	if !slices.Contains(state.RolePermissions(t, s.adminRole), "audit:export") || !slices.Contains(state.RolePermissions(t, roles["Owner"].ID), "work_item.export") {
		t.Error("upgrade did not equip the administrator and owner")
	}
	for _, id := range []string{roles["Admin"].ID, roles["Member"].ID, custom.ID} {
		if slices.Contains(state.RolePermissions(t, id), "work_item.export") {
			t.Errorf("upgrade promoted %s", id)
		}
	}
	migrateAll(t, migration)
	addr, _, _ = startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	r.base, r.token = a.base, a.signIn(t, "export-legacy").AccessToken
	if len(r.history(t)) != 0 {
		t.Error("rollback left a history")
	}
	_, body := r.file(t, `{"format":"json"}`)
	if !strings.Contains(body, `"title":"Before the upgrade"`) {
		t.Errorf("missing legacy item in %s", body)
	}
}
