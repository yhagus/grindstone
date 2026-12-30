package migration_test

import (
	"os/exec"
	"slices"
	"testing"
)

// TestIntakeUpgrade takes a workspace from before intake through the migration, its rollback with a form
// and a request in use, and the migration again.
func TestIntakeUpgrade(t *testing.T) {
	const migration = "00044_intake.sql"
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
	// roles are IDs by name, and those of another workspace have a prefix.
	roles := map[string]string{}
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "intake-legacy", "OLD")
		severity := s.field(t, "severity", "Severity", "text", "")
		s.enable(t, "lists/"+s.list.ID, activation(severity, true, false, ""))
		f := s.newForm(t, "Former", "none", `{"fieldId":"`+severity.ID+`","label":"How bad"}`)
		s.sendRequest(t, s.owner, f, "Former", "", 201, "")
		s.role(t, "Reviewer", all("folder.view", "intake.view", "intake.submit", "intake.manage")...)
		// Presets that lost these were customized.
		s.edit(t, s.owner, s.roles(t)["Admin"], `"grants":[{"permission":"membership.invite","condition":"ALL"}]`, 200, "")
		s.edit(t, s.owner, s.roles(t)["Member"], `"grants":[{"permission":"folder.view","condition":"ALL"}]`, 200, "")
		for name, r := range s.roles(t) {
			roles[name] = r.ID
		}
		for name, r := range a.newTeam(t, "intake-legacy-other").roles(t) {
			roles["Untouched "+name] = r.ID
		}
	}()

	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"intake_forms", "intake_questions", "intake_requests", "intake_request_attachments"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
	}
	requireHeld := func(when, role string, want ...string) {
		t.Helper()
		held := slices.DeleteFunc(state.RolePermissions(t, roles[role]), func(permission string) bool { return len(permission) < 7 || permission[:7] != "intake." })
		if !slices.Equal(held, append([]string{}, want...)) {
			t.Errorf("%s %s holds %q, want %q", when, role, held, want)
		}
	}
	rollBack()
	migrate("down")
	requireTables("after the rollback", false)
	for name := range roles {
		requireHeld("after the rollback", name)
	}
	migrate("up")
	requireTables("after the second upgrade", true)
	migrateAll(t, migration)
	for name, want := range map[string][]string{"Owner": {"intake.manage", "intake.publish", "intake.submit", "intake.triage", "intake.view"}, "Admin": nil, "Member": nil, "Guest": nil, "Reviewer": nil,
		"Untouched Admin": {"intake.manage", "intake.publish", "intake.submit", "intake.triage", "intake.view"}, "Untouched Member": {"intake.submit"}, "Untouched Guest": nil} {
		requireHeld("after the second upgrade", name, want...)
	}

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "intake-legacy").AccessToken
	// An older project starts without forms and takes requests like a new one.
	s.requireForms(t, s.owner, s.project.ID, "")
	s.sendRequest(t, s.owner, s.newForm(t, "First", "none"), "Hello", "", 201, "")
	s.requireQueue(t, s.owner, "", 1, "Hello through First to List by intake-legacy")
}
