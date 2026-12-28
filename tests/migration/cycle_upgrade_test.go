package migration_test

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// TestCycleUpgrade takes a workspace with work items and a custom field called cycles from
// before cycles through the migration, its rollback with everything in use and the migration
// again.
func TestCycleUpgrade(t *testing.T) {
	const migration = "00019_cycles.sql"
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

	// The field lives everywhere that something can name it.
	var s workplace
	var item workItem
	var template itemTemplate
	var draft itemDraft
	var narrow workspaceRole
	// roles are IDs by name, and Untouched is the Admin of another workspace.
	roles := map[string]string{}
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "cycle-legacy", "OLD")
		rounds, taken := s.field(t, "rounds", "Rounds", "text", ""), s.field(t, "cycles_field", "Taken", "text", "")
		s.enable(t, "projects/"+s.project.ID, activation(rounds, true, false, ""), activation(taken, true, false, ""))
		item = s.newItem(t, s.list.ID, "Legacy", `"customFields":{"rounds":"Three","cycles_field":"Kept"}`)
		w, edge := s.draw(t, s.flow, "Pending", "Done")
		s.flow = s.require(t, w, edge, `{"kind":"custom_field","key":"rounds"}`)
		template, _ = s.template(t, s.owner, "Legacy", `"projectId":"`+s.project.ID+`","values":{"customFields":{"rounds":"Two"}}`, 201, "")
		draft = s.newDraft(t, s.owner, s.list.ID, `"customFields":{"rounds":"One"}`)
		s.display(t, s.owner, s.w.ID, `{"presentation":"page","propertyOrder":["rounds","status"],"collapsedSections":[]}`, `{"presentation":"page","propertyOrder":["rounds","status"],"collapsedSections":[]}`)
		narrow = s.role(t, "Narrow", append(all("folder.view", "work_item.view"), grant("view_field", "ALL", "rounds"), grant("edit_field", "ASSIGNED_TO_ME", "rounds"))...)
		// What the migration has to take back.
		s.allowParallel(t, s.owner, s.project.ID, true, 200, "")
		c := s.newCycle(t, s.project.ID, "Former", "2027-01-01", "2027-01-31")
		s.commit(t, s.owner, s.project.ID, c, itemIDs(item), 200, "")
		s.startCycle(t, s.owner, s.project.ID, c.ID, 200, "")
		s.role(t, "Planner", append(all("folder.view", "work_item.view", "cycle.manage"), grant("view_field", "ALL", "cycles"))...)
		// A preset that lost workspace.update was customized.
		s.edit(t, s.owner, s.roles(t)["Admin"], `"grants":[{"permission":"membership.invite","condition":"ALL"}]`, 200, "")
		for name, r := range s.roles(t) {
			roles[name] = r.ID
		}
		roles["Untouched"] = a.newTeam(t, "cycle-legacy-other").roles(t)["Admin"].ID
	}()

	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"cycles", "cycle_memberships"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
	}
	rollBack()
	migrate("down")
	requireTables("after the rollback", false)
	for _, name := range []string{"Owner", "Planner", "Untouched"} {
		if held := state.RolePermissions(t, roles[name]); len(held) == 0 || slices.Contains(held, "cycle.manage") {
			t.Errorf("after the rollback %s holds %q, want no right for cycles", name, held)
		}
	}
	state.RenameCustomField(t, s.w.ID, "rounds", "cycles")
	migrate("up")
	requireTables("after the second upgrade", true)
	migrateAll(t, migration)
	for name, want := range map[string]bool{"Owner": true, "Untouched": true, "Admin": false, "Member": false, "Guest": false, "Planner": false} {
		if held := state.RolePermissions(t, roles[name]); slices.Contains(held, "cycle.manage") != want {
			t.Errorf("%s holds %q, want cycle.manage = %t", name, held, want)
		}
	}

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "cycle-legacy").AccessToken
	keys := []string{}
	for _, f := range s.customFields(t, s.owner) {
		keys = append(keys, f.Name+" "+f.Key)
	}
	if !slices.Equal(keys, []string{"Rounds cycles_field_2", "Taken cycles_field"}) {
		t.Errorf("the custom fields are %q, want a free key for the one called cycles", keys)
	}
	s.requireValues(t, s.owner, item.ID, map[string]string{"cycles_field_2": `"Three"`, "cycles_field": `"Kept"`})
	item = s.requireCycled(t, s.owner, item.ID, "")
	entries, _ := s.history(t, s.owner, item.ID, "limit=100")
	if got := entries[len(entries)-1].describe(); !strings.Contains(got, `cycles_field_2 null to "Three"`) || strings.Contains(got, "cycles null") {
		t.Errorf("the entry is %s, want the value under the new key", got)
	}
	if got := s.templates(t, s.owner, ""); len(got) != 1 || got[0].ID != template.ID {
		t.Errorf("the templates are %+v, want the one from before", got)
	} else {
		requireTemplateValues(t, got[0], `{"customFields":{"cycles_field_2":"Two"}}`)
	}
	requireDraftValues(t, s.readDraft(t, s.owner, draft.ID, 200, ""), `{"customFields":{"cycles_field_2":"One"}}`)
	s.requireDisplay(t, s.owner, s.w.ID, `{"presentation":"page","propertyOrder":["cycles_field_2","status"],"collapsedSections":[]}`)
	flow := s.reread(t, s.flow)
	if got := withoutIDs(t, flow.Transitions[0].Requirements); len(got) != 1 || got[0].Key != "cycles_field_2" || got[0].Kind != "custom_field" {
		t.Errorf("the transition requires %+v, want the custom field", got)
	}
	// Nobody gets a right for the new field from a grant for the old one.
	targets := []string{}
	for _, r := range s.roles(t) {
		for _, g := range r.Grants {
			if g.Target != "" && (r.Name == "Narrow" || r.Name == "Planner") {
				targets = append(targets, r.Name+" "+g.Permission+" "+g.Target)
			}
		}
	}
	slices.Sort(targets)
	if !slices.Equal(targets, []string{"Narrow work_item.edit_field cycles_field_2", "Narrow work_item.view_field cycles_field_2"}) {
		t.Errorf("the roles grant %q, want only the custom field under its new key", targets)
	}
	s.edit(t, s.owner, narrow, `"name":"Stale"`, 409, "ROLE_CHANGED")

	// An older project starts without cycles and without parallel ones.
	s.requireCycles(t, s.owner, s.project.ID)
	if s.cycleSettings(t, s.owner, s.project.ID).AllowsParallelCycles {
		t.Error("an older project allows parallel cycles")
	}
	c := s.newCycle(t, s.project.ID, "First", "2027-01-01", "2027-01-31")
	s.commit(t, s.owner, s.project.ID, c, itemIDs(item), 200, "")
	s.startCycle(t, s.owner, s.project.ID, c.ID, 200, "")
	s.requireCycled(t, s.owner, item.ID, "First ACTIVE")
}
