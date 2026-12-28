package migration_test

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// TestEstimationUpgrade takes a workspace with work items and a custom field called estimate
// from before estimation through the migration, its rollback with everything in use and the
// migration again, and then seeds it.
func TestEstimationUpgrade(t *testing.T) {
	const migration = "00019_estimation.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	before := olderMigrations(t, "00018_saved_views.sql")
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	seed := func() {
		t.Helper()
		if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
			t.Fatalf("seed: %v\n%s", err, out)
		}
	}
	seed()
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
	var tab itemTab
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "estimation-legacy", "OLD")
		effort, taken := s.field(t, "effort", "Effort", "date", ""), s.field(t, "estimate_field", "Taken", "text", "")
		s.enable(t, "projects/"+s.project.ID, activation(effort, true, false, ""), activation(taken, true, false, ""))
		item = s.newItem(t, s.list.ID, "Legacy", `"customFields":{"effort":"2027-03-03","estimate_field":"Kept"}`)
		w, edge := s.draw(t, s.flow, "Pending", "Done")
		s.flow = s.require(t, w, edge, `{"kind":"custom_field","key":"effort"}`)
		template, _ = s.template(t, s.owner, "Legacy", `"projectId":"`+s.project.ID+`","values":{"customFields":{"effort":"2027-03-02"}}`, 201, "")
		draft = s.newDraft(t, s.owner, s.list.ID, `"customFields":{"effort":"2027-03-01"}`)
		s.display(t, s.owner, s.w.ID, `{"presentation":"page","propertyOrder":["effort","status"],"collapsedSections":[]}`, `{"presentation":"page","propertyOrder":["effort","status"],"collapsedSections":[]}`)
		narrow = s.role(t, "Narrow", append(all("folder.view", "work_item.view"), grant("view_field", "ALL", "effort"), grant("edit_field", "ASSIGNED_TO_ME", "effort"))...)
		tab = s.addLegacyView(t, "effort")
		// What the migration has to take back.
		points := s.scales(t)[0]
		s.chooseScale(t, s.project.ID, points.ID)
		s.newItem(t, s.list.ID, "Estimated", estimate(points.value(t, "5")))
		s.require(t, s.flow, edge, `{"kind":"custom_field","key":"effort"}`, `{"kind":"field","key":"estimate"}`)
		s.role(t, "Estimator", append(all("folder.view", "work_item.view"), grant("view_field", "ALL", "estimate"))...)
	}()

	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"estimation_scales", "estimation_values", "work_item_estimates"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
	}
	rollBack()
	migrate("down")
	requireTables("after the rollback", false)
	before("up")
	state.RenameCustomField(t, s.w.ID, "effort", "estimate")
	migrate("up")
	requireTables("after the second upgrade", true)
	migrateAll(t, migration)

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "estimation-legacy").AccessToken
	keys := []string{}
	for _, f := range s.customFields(t, s.owner) {
		keys = append(keys, f.Name+" "+f.Key)
	}
	if !slices.Equal(keys, []string{"Effort estimate_field_2", "Taken estimate_field"}) {
		t.Errorf("the custom fields are %q, want a free key for the one called estimate", keys)
	}
	s.requireValues(t, s.owner, item.ID, map[string]string{"estimate_field_2": `"2027-03-03"`, "estimate_field": `"Kept"`})
	s.requireEstimate(t, s.owner, item.ID, "absent")
	entries, _ := s.history(t, s.owner, item.ID, "limit=1")
	if got := entries[0].describe(); !strings.Contains(got, `estimate_field_2 null to "2027-03-03"`) || strings.Contains(got, "estimate null") {
		t.Errorf("the entry is %s, want the value under the new key", got)
	}
	if got := s.templates(t, s.owner, ""); len(got) != 1 || got[0].ID != template.ID {
		t.Errorf("the templates are %+v, want the one from before", got)
	} else {
		requireTemplateValues(t, got[0], `{"customFields":{"estimate_field_2":"2027-03-02"}}`)
	}
	requireDraftValues(t, s.readDraft(t, s.owner, draft.ID, 200, ""), `{"customFields":{"estimate_field_2":"2027-03-01"}}`)
	s.requireDisplay(t, s.owner, s.w.ID, `{"presentation":"page","propertyOrder":["estimate_field_2","status"],"collapsedSections":[]}`)
	flow := s.reread(t, s.flow)
	if got := withoutIDs(t, flow.Transitions[0].Requirements); len(got) != 1 || got[0].Key != "estimate_field_2" || got[0].Kind != "custom_field" {
		t.Errorf("the transition requires %+v, want the custom field alone", got)
	}
	s.requireRenamedView(t, tab, "estimate_field_2")
	// Nobody gets a right for the new field from a grant for the old one.
	targets := []string{}
	for _, r := range s.roles(t) {
		for _, g := range r.Grants {
			if g.Target != "" && (r.Name == "Narrow" || r.Name == "Estimator") {
				targets = append(targets, r.Name+" "+g.Permission+" "+g.Target)
			}
		}
	}
	slices.Sort(targets)
	if !slices.Equal(targets, []string{"Narrow work_item.edit_field estimate_field_2", "Narrow work_item.view_field estimate_field_2"}) {
		t.Errorf("the roles grant %q, want only the custom field under its new key", targets)
	}
	s.edit(t, s.owner, narrow, `"name":"Stale"`, 409, "ROLE_CHANGED")

	// An older workspace has no scale until the seed, which respects those that came first.
	s.requireScales(t)
	s.scale(t, s.owner, "Hours", "CUSTOM", `[{"label":"Ours"}]`, 201, "")
	seed()
	want := []string{"Hours CUSTOM: Ours", seededScales[0], seededScales[1], seededScales[2], seededScales[4]}
	s.requireScales(t, want...)
	s.dropScale(t, s.owner, s.scales(t)[4].ID, 204, "")
	seed()
	s.requireScales(t, want[:4]...)
	points := s.scales(t)[1]
	s.chooseScale(t, s.project.ID, points.ID)
	s.editItem(t, s.owner, s.readItem(t, s.owner, item.ID), estimate(points.value(t, "3")), 200, "")
	s.requireEstimate(t, s.owner, item.ID, "3")
}
