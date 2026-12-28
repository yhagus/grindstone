package migration_test

import (
	"os/exec"
	"reflect"
	"slices"
	"testing"

	"github.com/alexedwards/argon2id"

	"grindstone/tests/support"
)

// TestWorkItemUpgrade takes a workspace with customized roles and a project from before
// work items through the migration, its rollback with everything in use and the migration
// again, and then seeds it.
func TestWorkItemUpgrade(t *testing.T) {
	state := startUpgrade(t, "admin@example.test", adminPassword)
	olderMigrations(t, "00016_workflows.sql")("up")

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
	type upgraded struct {
		support.StoredRole
		workspaceID string
		after       []string
	}
	working := []string{"list.create", "project.create", "project.delete", "trash.purge", "work_item.create", "work_item.edit_field", "work_item.edit_relationships", "work_item.edit_sub_items", "work_item.view", "workflow.manage"}
	roles := []upgraded{
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e1", Name: "Boss", Preset: "owner", Permissions: []string{"folder.view", "project.update", "workspace.update"}},
			workspaceID, []string{"field.manage", "folder.view", "project.update", "work_item.archive", "work_item.configure", "work_item.delete", "workspace.update"}},
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e2", Name: "Admin", Preset: "admin", Permissions: []string{"workspace.update"}},
			workspaceID, []string{"field.manage", "work_item.archive", "work_item.configure", "work_item.delete", "workspace.update"}},
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e3", Name: "Member", Preset: "member", Permissions: []string{"work_item.create", "workspace.update"}},
			workspaceID, []string{"work_item.archive", "work_item.create", "workspace.update"}},
		// A custom role is no preset, whatever it grants.
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e4", Name: "Editor", Permissions: []string{"workspace.update"}},
			workspaceID, []string{"workspace.update"}},
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e6", Name: "Worker", Permissions: working}, workspaceID, working},
		// These presets lost workspace.update or work_item.create.
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e7", Name: "Member", Preset: "member", Permissions: []string{"work_item.view"}},
			customizedID, []string{"work_item.view"}},
		{support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e5", Name: "Admin", Preset: "admin", Permissions: []string{"membership.invite"}},
			customizedID, []string{"membership.invite"}},
	}
	for _, r := range roles {
		state.InsertWorkspaceRole(t, r.workspaceID, r.StoredRole)
	}
	state.AssignRole(t, workspaceID, workspaceID, owner.ID, roles[0].ID)
	state.AssignRole(t, workspaceID, workspaceID, owner.ID, roles[4].ID)
	const projectID, listID = "01930000-0000-7000-8000-0000000000d1", "01930000-0000-7000-8000-0000000000d2"
	state.InsertProject(t, workspaceID, projectID, "LEGACY", listID, "Existing")

	const migration = "00017_work_items.sql"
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
		for _, table := range []string{"work_item_types", "work_item_priorities", "project_work_item_types", "project_labels", "custom_fields", "field_activations", "work_items",
			"work_item_assignees", "work_item_labels", "work_item_keys", "work_item_activities", "work_item_field_values", "work_item_displays", "relationship_kinds", "work_item_links", "work_item_drafts", "work_item_templates"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
		if got := state.ProjectNodes(t, projectID); !slices.Equal(got, []string{"list root Existing"}) {
			t.Errorf("%s the project holds %q, want its list", when, got)
		}
	}
	migrate("up")
	requireState("after the upgrade", true)
	serve := func() (s team, stop func() string) {
		t.Helper()
		addr, _, stop := startServer(t, generousLimits...)
		a := identityAdmin{base: "http://" + addr, state: state}
		return team{identityAdmin: a, w: workspace{ID: workspaceID}, owner: a.signIn(t, "legacy-owner").AccessToken}, stop
	}
	// The rollback also has to remove what is in use.
	rollBack := migrateAll(t, migration)
	func() {
		s, stop := serve()
		defer stop()
		used, _ := s.choice(t, typeCatalog, s.owner, `{"name":"Used","color":"#123abc"}`, 201, "")
		s.choice(t, priorityCatalog, s.owner, `{"name":"Used","color":"#123abc"}`, 201, "")
		s.restrictTypes(t, s.owner, projectID, s.offers(t, projectID).UpdatedAt, []string{used.ID}, 200, "")
		s.label(t, s.owner, projectID, `{"name":"Used","color":"#123abc"}`, 201, "")
		started, _ := s.category(t, s.owner, `{"name":"Unstarted","color":"#123abc"}`, 201, "")
		w, _ := s.design(t, s.owner, `{"name":"Used","statuses":[`+newStatus("Open", "#123abc", started.ID)+`]}`, 201, "")
		legacy := s.refreshed(t, project{ID: projectID})
		legacy, _ = s.patch(t, s.owner, legacy, selects(w.ID), 200, "")
		if first := s.newItem(t, listID, "Used", assignment(owner.ID, owner.ID)); first.Key != "LEGACY-1" {
			t.Errorf("the key is %s, want LEGACY-1", first.Key)
		}
		similar, _ := s.kind(t, s.owner, `{"name":"Similar to"}`, 201, "")
		legacyItem := s.foundItems(t, s.owner, "query=LEGACY-1")[0]
		s.link(t, s.owner, s.newItem(t, listID, "Linked", childOf(legacyItem.ID)).ID, similar, "outward", legacyItem.ID, 201, "")
		// The former release knows no identifier without a project.
		purged, _ := s.project(t, s.owner, "PURGED", selects(w.ID), 201, "")
		s.newItem(t, s.list(t, purged, "List", "").ID, "Purged", "")
		s.purge(t, s.owner, s.discard(t, s.owner, "project", purged.ID), 204, "")
		s.patch(t, s.owner, legacy, selects(""), 409, "STATUS_REPLACEMENT_REQUIRED")
		s.enable(t, "projects/"+projectID, activation(s.field(t, "used", "Used", "text", ""), true, true, `"Used"`))
		s.newItem(t, listID, "Filled", "")
		s.display(t, s.owner, workspaceID, defaultDisplay, defaultDisplay)
		s.newDraft(t, s.owner, listID, `"title":"Used"`)
		s.discard(t, s.owner, "work_item", s.newItem(t, listID, "Deleted", childOf(legacyItem.ID)).ID)
		s.template(t, s.owner, "Used", `"projectId":"`+projectID+`"`, 201, "")
	}()
	rollBack()
	// The former release would not know the permissions in a custom role either.
	state.AddGrant(t, roles[3].ID, "work_item.configure", "ALL", "")
	state.AddGrant(t, roles[3].ID, "field.manage", "ALL", "")
	state.AddGrant(t, roles[3].ID, "work_item.archive", "ASSIGNED_TO_ME", "")
	state.AddGrant(t, roles[3].ID, "work_item.delete", "CREATED_BY_ME", "")
	migrate("down")
	requireState("after the rollback", false)
	migrate("up")
	requireState("after the second upgrade", true)
	migrateAll(t, migration)

	s, _ := serve()
	seed := func() {
		t.Helper()
		if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
			t.Fatalf("seed: %v\n%s", err, out)
		}
	}
	if got := s.offers(t, projectID); got.Restricted || len(got.Types)+len(got.Priorities)+len(got.Labels) != 0 {
		t.Errorf("the project offers %+v before the seed, want nothing and no restriction", got)
	}
	s.requireCustomFields(t)
	s.requireFieldsOf(t, s.owner, "lists/"+listID)
	// Somebody can be faster than the seed, which then keeps their type.
	early, _ := s.choice(t, typeCatalog, s.owner, `{"name":"Bug","color":"#123abc"}`, 201, "")
	earlyKind, _ := s.kind(t, s.owner, `{"name":"Blocked by"}`, 201, "")
	// What a transition required before the workspace had kinds can stay as it is.
	unstarted := s.categories(t)[0].ID
	w, _ := s.design(t, s.owner, `{"name":"Requiring","statuses":[`+newStatus("Open", "#123abc", unstarted)+","+newStatus("Done", "#123abc", unstarted)+`]}`, 201, "")
	w, edge := s.draw(t, w, "Open", "Done")
	state.RequireRelationship(t, edge.ID, "blocks")
	w = s.require(t, w, edge, needsBlocking)
	seed()
	types, priorities := s.choices(t, typeCatalog), s.choices(t, priorityCatalog)
	if len(types) != 6 || types[0] != early || !reflect.DeepEqual(unidentified(types[1:]), []workItemChoice{seededTypes[0], seededTypes[2], seededTypes[3], seededTypes[4], seededTypes[5]}) {
		t.Errorf("types = %+v, want the five others after %+v", types, early)
	}
	if !reflect.DeepEqual(unidentified(priorities), seededPriorities) {
		t.Errorf("priorities = %+v, want the five", priorities)
	}
	kinds := s.kinds(t)
	numbered := slices.Clone(seededKinds)
	numbered[0].InverseName = "Blocked by 2"
	if len(kinds) != 5 || kinds[0] != earlyKind || !reflect.DeepEqual(unidentifiedKinds(kinds[1:]), numbered) {
		t.Errorf("the kinds are %+v, want the four with their keys after %+v", kinds, earlyKind)
	}
	s.dropKind(t, s.owner, kinds[1].ID, 409, "RELATIONSHIP_KIND_IN_USE")
	s.require(t, w, edge, needsBlocking, `{"kind":"relationship","key":"depends_on"}`)
	if got := s.offers(t, projectID); !slices.Equal(got.available(), []string{"Bug", "Task", "Feature", "Epic", "Improvement", "Research"}) {
		t.Errorf("the project offers %v, want every type", got.available())
	}
	other := team{identityAdmin: s.identityAdmin, w: workspace{ID: customizedID}, owner: s.owner}
	if got := unidentified(other.choices(t, typeCatalog)); !reflect.DeepEqual(got, seededTypes) {
		t.Errorf("the other workspace has %+v, want the six types", got)
	}
	s.dropChoice(t, priorityCatalog, s.owner, priorities[4].ID, 204, "")
	seed()
	s.requireChoices(t, typeCatalog, types...)
	s.requireChoices(t, priorityCatalog, priorities[:4]...)
	s.requireKinds(t, kinds...)
	if got := unidentifiedKinds(other.kinds(t)); !reflect.DeepEqual(got, seededKinds) {
		t.Errorf("the other workspace has the kinds %+v, want the four", got)
	}
}
