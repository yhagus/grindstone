package migration_test

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// workspaceRole is a role as those who manage it see it.
type workspaceRole struct {
	ID, Name, Description, Preset string
	Grants                        []roleGrant
	CreatedAt, UpdatedAt          time.Time
}

type roleGrant struct {
	Permission string `json:"permission"`
	Condition  string `json:"condition"`
	Target     string `json:"target"`
}

// all returns unconditional grants of permissions without a target.
func all(permissions ...string) []roleGrant {
	grants := make([]roleGrant, len(permissions))
	for i, p := range permissions {
		grants[i] = roleGrant{Permission: p, Condition: "ALL"}
	}
	return grants
}

// The grants of the presets, by name.
var (
	guestGrants  = all("comment.create", "folder.view", "page.comment", "page.view", "work_item.view", "work_item.view_field")
	memberGrants = all("approval.request", "attachment.create", "comment.create", "folder.create", "folder.update", "folder.view", "intake.submit", "list.create", "list.update", "page.comment", "page.create", "page.edit", "page.view", "time_entry.create", "work_item.archive", "work_item.create",
		"work_item.edit_field", "work_item.edit_relationships", "work_item.edit_sub_items", "work_item.view", "work_item.view_field")
	adminPresetGrants = all("approval.request", "attachment.create", "automation.manage", "automation.view", "comment.create", "comment.moderate", "cycle.manage", "field.manage", "folder.create", "folder.delete", "folder.update", "folder.view",
		"intake.manage", "intake.publish", "intake.submit", "intake.triage", "intake.view", "list.create", "list.delete", "list.update",
		"membership.assign_roles", "membership.invite", "membership.remove", "module.manage", "page.comment", "page.create", "page.delete", "page.edit", "page.publish", "page.share", "page.view",
		"project.create", "project.delete", "project.update", "recurring_work_item.manage", "time_entry.create", "time_entry.edit_others", "time_entry.view_others", "timesheet.export", "trash.purge", "view.publish", "work_item.archive", "work_item.configure", "work_item.create", "work_item.delete", "work_item.edit_field", "work_item.edit_relationships", "work_item.edit_sub_items", "work_item.export",
		"work_item.view", "work_item.view_field", "workflow.manage", "workspace.update")
	ownerGrants = all("approval.request", "attachment.create", "automation.manage", "automation.view", "comment.create", "comment.moderate", "cycle.manage", "field.manage", "folder.create", "folder.delete", "folder.update", "folder.view",
		"intake.manage", "intake.publish", "intake.submit", "intake.triage", "intake.view", "list.create", "list.delete", "list.update",
		"membership.assign_roles", "membership.invite", "membership.remove", "module.manage", "page.comment", "page.create", "page.delete", "page.edit", "page.publish", "page.share", "page.view",
		"project.create", "project.delete", "project.update", "recurring_work_item.manage", "time_entry.create", "time_entry.edit_others", "time_entry.view_others", "timesheet.export", "trash.purge", "view.publish", "work_item.archive", "work_item.configure", "work_item.create", "work_item.delete", "work_item.edit_field", "work_item.edit_relationships", "work_item.edit_sub_items", "work_item.export",
		"work_item.view", "work_item.view_field", "workflow.manage", "workspace.manage_roles", "workspace.update")
)

// testWorkspaceRoles customizes and assigns roles of workspaces on a server of
// its own.
func testWorkspaceRoles(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("presets", func(t *testing.T) { testPresets(t, a) })
	t.Run("the catalog", func(t *testing.T) { testWorkspaceCatalog(t, a) })
	t.Run("a Developer in two workspaces", func(t *testing.T) { testLocalRoles(t, a) })
	t.Run("editing", func(t *testing.T) { testRoleEditing(t, a) })
	t.Run("refused grants", func(t *testing.T) { testRefusedGrants(t, a) })
	t.Run("deletion", func(t *testing.T) { testRoleDeletion(t, a) })
	t.Run("the installation", func(t *testing.T) { testInstallationBoundary(t, a) })
	t.Run("assignments", func(t *testing.T) { testScopeAssignments(t, a) })
	t.Run("the nearest assignment decides", func(t *testing.T) { testScopeResolution(t, a) })
	t.Run("permissions decide", func(t *testing.T) { testWorkspacePermissions(t, a) })
	t.Run("delegation", func(t *testing.T) { testDelegation(t, a) })
	t.Run("the owner", func(t *testing.T) { testOwnerRecovery(t, a) })
	t.Run("a transfer", func(t *testing.T) { testTransferredPresets(t, a) })
	t.Run("who may read roles", func(t *testing.T) { testReadableRoles(t, a) })
	t.Run("unreachable resources", func(t *testing.T) { testUnreachableResources(t, a) })
	t.Run("the end of a membership", func(t *testing.T) { testEndedAssignments(t, a) })
	t.Run("who may use the operations", func(t *testing.T) { testRoleAuthority(t, a) })
	t.Run("failures midway", func(t *testing.T) { testFailedRoleChanges(t, a) })
	t.Run("audit", func(t *testing.T) { testRoleAudit(t, a) })
	t.Run("races", func(t *testing.T) { testRoleRaces(t, a) })
	t.Run("an actor who is disabled meanwhile", func(t *testing.T) { testDisabledActorRaces(t, a) })
}

// rolesOf returns the roles of the workspace by name.
func (a identityAdmin) rolesOf(t *testing.T, token, workspaceID string) map[string]workspaceRole {
	t.Helper()
	b, _ := apiHTTP(t, a.base, "GET", "workspaces/"+workspaceID+"/roles?limit=100", "", token, 200, "")
	page := decoded[pageOf[workspaceRole]](t, b)
	if page.Total != len(page.Items) {
		t.Errorf("list of roles counts %d, want its %d items", page.Total, len(page.Items))
	}
	roles := map[string]workspaceRole{}
	for _, r := range page.Items {
		roles[r.Name] = r
	}
	return roles
}

func requireGrants(t *testing.T, role workspaceRole, want []roleGrant) {
	t.Helper()
	if !slices.Equal(role.Grants, want) {
		t.Errorf("%s grants %v, want %v", role.Name, role.Grants, want)
	}
}

func jsonOf(value any) string {
	b, err := json.Marshal(value)
	if err != nil {
		panic(err) // Test values always encode.
	}
	return string(b)
}

func roleBody(name string, grants []roleGrant) string {
	return `{"name":"` + name + `","grants":` + jsonOf(append([]roleGrant{}, grants...)) + `}`
}

// editBody asks for changes, written as JSON members, of the role as the caller
// last saw it in r.
func editBody(r workspaceRole, changes string) string {
	return strings.TrimSuffix(`{"updatedAt":"`+r.UpdatedAt.Format(time.RFC3339Nano)+`",`+changes, ",") + `}`
}

// team is a workspace whose owner manages its roles.
type team struct {
	identityAdmin
	w     workspace
	owner string // the access token of the owner
}

// newTeam creates a workspace at the address slug for a new owner of that name.
func (a identityAdmin) newTeam(t *testing.T, slug string) team {
	t.Helper()
	a.create(t, slug)
	return team{identityAdmin: a, w: a.newWorkspace(t, slug, slug), owner: a.signIn(t, slug).AccessToken}
}

// member adds a new user called name who holds roles in the whole workspace.
func (s team) member(t *testing.T, name string, roles ...workspaceRole) (id, token string) {
	t.Helper()
	id = s.create(t, name).ID
	s.state.AddMember(t, s.w.ID, id)
	if len(roles) > 0 {
		s.assign(t, s.w.ID, id, roles...)
	}
	return id, s.signIn(t, name).AccessToken
}

func (s team) path(rest string) string { return "workspaces/" + s.w.ID + "/" + rest }

func (s team) roles(t *testing.T) map[string]workspaceRole {
	t.Helper()
	return s.rolesOf(t, s.owner, s.w.ID)
}

// role adds a role as the owner.
func (s team) role(t *testing.T, name string, grants ...roleGrant) workspaceRole {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("roles"), roleBody(name, grants), s.owner, 201, "")
	return decoded[workspaceRole](t, b)
}

// edit changes the role as the owner of token last saw it in r.
func (s team) edit(t *testing.T, token string, r workspaceRole, changes string, status int, code string) workspaceRole {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("roles/"+r.ID), editBody(r, changes), token, status, code)
	return decoded[workspaceRole](t, b)
}

// scopeAssignment is what one user holds at a scope.
type scopeAssignment struct {
	User  struct{ ID, Name, Email string }
	Roles []struct{ ID, Name string }
}

func (a scopeAssignment) names() string {
	var names []string
	for _, r := range a.Roles {
		names = append(names, r.Name)
	}
	return strings.Join(names, ",")
}

// replace makes roles the only ones of the user at the scope, in the name of the
// owner of token, who expects the user to hold expected.
func (s team) replace(t *testing.T, token, scopeID, userID string, roles, expected []workspaceRole, status int, code string) scopeAssignment {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PUT", s.path("scopes/"+scopeID+"/assignments/"+userID), assignmentBody(roles, expected), token, status, code)
	return decoded[scopeAssignment](t, b)
}

// assign gives roles to a user who holds none at the scope, as the owner.
func (s team) assign(t *testing.T, scopeID, userID string, roles ...workspaceRole) {
	t.Helper()
	s.replace(t, s.owner, scopeID, userID, roles, nil, 200, "")
}

func assignmentBody(roles, expected []workspaceRole) string {
	ids := func(roles []workspaceRole) string {
		var list []string
		for _, r := range roles {
			list = append(list, r.ID)
		}
		return jsonList(list)
	}
	return `{"roleIds":` + ids(roles) + `,"expectedRoleIds":` + ids(expected) + `}`
}

// requireHeld requires exactly these assignments in the workspace, each as the
// name of the user, the ID of the scope and the names of the roles.
func (s team) requireHeld(t *testing.T, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := s.state.ScopedRoles(t, s.w.ID); !slices.Equal(got, want) {
		t.Errorf("assignments = %q, want %q", got, want)
	}
}

// requireRole requires that the role is stored as want.
func (s team) requireRole(t *testing.T, want workspaceRole) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("roles/"+want.ID), "", s.owner, 200, "")
	if got := decoded[workspaceRole](t, b); !reflect.DeepEqual(got, want) {
		t.Errorf("the role is %+v, want %+v", got, want)
	}
}

// requireManages requires whether the owner of token may assign roles at the
// scope, which an operation on projects and folders can already show. A caller
// without it must have no other permission there, which hides a project or folder.
func (s team) requireManages(t *testing.T, token, scopeID string, want bool) {
	t.Helper()
	status, _, err := tryHTTP(t.Context(), s.base, "GET", s.path("scopes/"+scopeID+"/assignments"), "", token)
	if err != nil {
		t.Fatal(err)
	}
	wanted := 200
	if !want {
		wanted = 404
		if scopeID == s.w.ID {
			wanted = 403
		}
	}
	if status != wanted {
		t.Errorf("reading the assignments at %s = %d, want %d", scopeID, status, wanted)
	}
}

func testPresets(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "presets")
	roles := s.roles(t)
	if len(roles) != 4 {
		t.Errorf("roles = %v, want the 4 presets", roles)
	}
	for name, want := range map[string]struct {
		preset string
		grants []roleGrant
	}{
		"Owner": {"owner", ownerGrants}, "Admin": {"admin", adminPresetGrants},
		"Member": {"member", memberGrants}, "Guest": {"guest", guestGrants},
	} {
		if got := roles[name]; got.Preset != want.preset {
			t.Errorf("%s has the preset %q, want %q", name, got.Preset, want.preset)
		}
		requireGrants(t, roles[name], want.grants)
	}
	s.requireHeld(t, "presets "+s.w.ID+" Owner")
	b, _ := apiHTTP(t, a.base, "GET", s.path("roles?limit=2&page=2"), "", s.owner, 200, "")
	if page := decoded[pageOf[workspaceRole]](t, b); page.Total != 4 || page.Page != 2 || page.Limit != 2 || len(page.Items) != 2 || page.Items[0].Name != "Member" || page.Items[1].Name != "Owner" {
		t.Errorf("second page = %s, want Member and Owner of 4", b)
	}

	t.Run("a second seed leaves customized presets alone", func(t *testing.T) {
		s.edit(t, s.owner, roles["Admin"], `"name":"Lead"`, 200, "")
		s.edit(t, s.owner, roles["Member"], `"grants":`+jsonOf(all("folder.view")), 200, "")
		apiHTTP(t, a.base, "DELETE", s.path("roles/"+roles["Guest"].ID), "", s.owner, 204, "")
		customized := s.roles(t)
		if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
			t.Fatalf("seed: %v\n%s", err, out)
		}
		if got := s.roles(t); !reflect.DeepEqual(got, customized) {
			t.Errorf("after the seed the roles are %+v, want %+v", got, customized)
		}
		if got := customized["Lead"]; len(customized) != 3 || got.Preset != "admin" {
			t.Errorf("roles = %+v, want Owner, Member and Lead, which stays the admin preset", customized)
		}
		requireGrants(t, customized["Member"], all("folder.view"))
		s.requireHeld(t, "presets "+s.w.ID+" Owner")
	})
}

func testWorkspaceCatalog(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "catalogued")
	_, member := s.member(t, "catalogued-member")
	b, _ := apiHTTP(t, a.base, "GET", s.path("permissions"), "", member, 200, "")
	type entry struct {
		Name, Group string
		Conditions  []string
		Target      string
		Available   bool
	}
	always, conditional := []string{"ALL"}, []string{"ALL", "CREATED_BY_ME", "ASSIGNED_TO_ME"}
	want := []entry{
		{"workspace.update", "workspace", always, "NONE", true},
		{"workspace.manage_roles", "workspace", always, "NONE", true},
		{"membership.invite", "membership", always, "NONE", true},
		{"membership.remove", "membership", always, "NONE", true},
		{"membership.assign_roles", "membership", always, "NONE", true},
		{"project.create", "project", always, "NONE", true},
		{"project.update", "project", always, "NONE", true},
		{"project.delete", "project", always, "NONE", true},
		{"folder.view", "folder", always, "NONE", true},
		{"folder.create", "folder", always, "NONE", true},
		{"folder.update", "folder", always, "NONE", true},
		{"folder.delete", "folder", always, "NONE", true},
		{"list.create", "list", always, "NONE", true},
		{"list.update", "list", always, "NONE", true},
		{"list.delete", "list", always, "NONE", true},
		{"trash.purge", "trash", always, "NONE", true},
		{"workflow.manage", "workflow", always, "NONE", true},
		{"work_item.configure", "work_item", always, "NONE", true},
		{"field.manage", "field", always, "NONE", true},
		{"cycle.manage", "cycle", always, "NONE", true},
		{"module.manage", "module", always, "NONE", true},
		{"intake.view", "intake", always, "NONE", true},
		{"intake.submit", "intake", always, "NONE", true},
		{"intake.manage", "intake", always, "NONE", true},
		{"intake.triage", "intake", always, "NONE", true},
		{"intake.publish", "intake", always, "NONE", true},
		{"automation.view", "automation", always, "NONE", true},
		{"automation.manage", "automation", always, "NONE", true},
		{"page.view", "page", always, "NONE", true},
		{"page.create", "page", always, "NONE", true},
		{"page.comment", "page", always, "NONE", true},
		{"page.edit", "page", always, "NONE", true},
		{"page.share", "page", always, "NONE", true},
		{"page.delete", "page", always, "NONE", true},
		{"page.publish", "page", always, "NONE", true},
		{"view.publish", "view", always, "NONE", true},
		{"comment.create", "comment", always, "NONE", true},
		{"comment.moderate", "comment", always, "NONE", true},
		{"time_entry.create", "time_entry", always, "NONE", true},
		{"time_entry.view_others", "time_entry", always, "NONE", true},
		{"time_entry.edit_others", "time_entry", always, "NONE", true},
		{"recurring_work_item.manage", "recurring_work_item", always, "NONE", true},
		{"timesheet.export", "timesheet", always, "NONE", true},
		{"work_item.export", "work_item", always, "NONE", true},
		{"attachment.create", "attachment", conditional, "NONE", true},
		{"approval.request", "approval", conditional, "NONE", true},
		{"work_item.view", "work_item", conditional, "NONE", true},
		{"work_item.view_field", "work_item", conditional, "OPTIONAL", true},
		{"work_item.edit_field", "work_item", conditional, "OPTIONAL", true},
		{"work_item.create", "work_item", always, "NONE", true},
		{"work_item.edit_relationships", "work_item", conditional, "NONE", true},
		{"work_item.edit_sub_items", "work_item", conditional, "NONE", true},
		{"work_item.archive", "work_item", conditional, "NONE", true},
		{"work_item.delete", "work_item", conditional, "NONE", true},
		{"work_item.transition", "work_item", conditional, "REQUIRED", true},
	}
	if got := decoded[[]entry](t, b); !reflect.DeepEqual(got, want) {
		t.Errorf("catalog = %s, want %+v", b, want)
	}
}

// testLocalRoles gives one person a role of the same name in two workspaces.
func testLocalRoles(t *testing.T, a identityAdmin) {
	left, right := a.newTeam(t, "developing-left"), a.newTeam(t, "developing-right")
	inviting, updating := left.role(t, "Developer", all("membership.invite")...), right.role(t, "Developer", all("workspace.update")...)
	id, token := left.member(t, "developer", inviting)
	a.state.AddMember(t, right.w.ID, id)
	right.assign(t, right.w.ID, id, updating)
	invitations := func(s team, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.path("invitations"), "", token, status, code)
	}
	invitations(left, 200, "")
	invitations(right, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "PATCH", "workspaces/"+left.w.ID, changeBody(left.w, `"name":"Mine"`), token, 403, "AUTH_FORBIDDEN")
	b, _ := apiHTTP(t, a.base, "PATCH", "workspaces/"+right.w.ID, changeBody(right.w, `"name":"Renamed"`), token, 200, "")
	right.w = decoded[workspace](t, b)

	edited := left.edit(t, left.owner, inviting, `"name":"Engineer","description":"Builds","grants":[]`, 200, "")
	if edited.Name != "Engineer" || edited.Description != "Builds" || len(edited.Grants) != 0 || !edited.UpdatedAt.After(inviting.UpdatedAt) {
		t.Errorf("edited to %+v, want Engineer without grants and a later update", edited)
	}
	// The reduction works on the next request, and the other workspace stays.
	invitations(left, 403, "AUTH_FORBIDDEN")
	right.requireRole(t, updating)
	apiHTTP(t, a.base, "PATCH", "workspaces/"+right.w.ID, changeBody(right.w, `"name":"Renamed again"`), token, 200, "")
	left.requireHeld(t, "developing-left "+left.w.ID+" Owner", "developer "+left.w.ID+" Engineer")
	right.requireHeld(t, "developing-right "+right.w.ID+" Owner", "developer "+right.w.ID+" Developer")
	apiHTTP(t, a.base, "GET", left.path("roles/"+updating.ID), "", left.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "PATCH", left.path("roles/"+updating.ID), editBody(updating, `"name":"Stolen"`), left.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "POST", left.path("roles/"+updating.ID+"/duplicate"), `{"name":"Stolen"}`, left.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "DELETE", left.path("roles/"+updating.ID), "", left.owner, 404, "NOT_FOUND")
}

func testRoleEditing(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "editing-roles")
	guest := s.roles(t)["Guest"]

	b, _ := apiHTTP(t, a.base, "POST", s.path("roles/"+guest.ID+"/duplicate"), `{"name":" Reviewer "}`, s.owner, 201, "")
	reviewer := decoded[workspaceRole](t, b)
	if reviewer.ID == guest.ID || reviewer.Name != "Reviewer" || reviewer.Preset != "" {
		t.Errorf("duplicated to %+v, want the custom role Reviewer", reviewer)
	}
	requireGrants(t, reviewer, guestGrants)
	// What the copy holds already can stay, reduced or with something new.
	changed := s.edit(t, s.owner, reviewer, `"grants":`+jsonOf(append(all("membership.invite", "page.view", "membership.invite"), roleGrant{"work_item.view_field", "ALL", ""})), 200, "")
	requireGrants(t, changed, all("membership.invite", "page.view", "work_item.view_field"))
	s.requireRole(t, guest)
	s.requireRole(t, changed)

	t.Run("a stale edit", func(t *testing.T) {
		s.edit(t, s.owner, reviewer, `"name":"Late"`, 409, "ROLE_CHANGED")
		s.edit(t, s.owner, reviewer, `"grants":[]`, 409, "ROLE_CHANGED")
		s.requireRole(t, changed)
		b, _ := apiHTTP(t, a.base, "PATCH", s.path("roles/"+reviewer.ID), `{"name":"Blind"}`, s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, "updatedAt")
	})
	t.Run("a taken name", func(t *testing.T) {
		apiHTTP(t, a.base, "POST", s.path("roles"), roleBody("Guest", nil), s.owner, 409, "ROLE_NAME_TAKEN")
		apiHTTP(t, a.base, "POST", s.path("roles/"+guest.ID+"/duplicate"), `{"name":"Guest"}`, s.owner, 409, "ROLE_NAME_TAKEN")
		s.edit(t, s.owner, changed, `"name":"Guest","grants":[]`, 409, "ROLE_NAME_TAKEN")
		s.requireRole(t, changed)
		if got := len(s.roles(t)); got != 5 {
			t.Errorf("%d roles, want 5", got)
		}
	})
	t.Run("limits", func(t *testing.T) {
		many := make([]roleGrant, 1001)
		for i := range many {
			many[i] = roleGrant{"work_item.view_field", "ALL", fmt.Sprintf("field-%d", i)}
		}
		for body, field := range map[string]string{
			roleBody("Many", many):                      "grants",
			roleBody(" ", nil):                          "name",
			roleBody(strings.Repeat("n", 101), nil):     "name",
			`{"name":"No grants"}`:                      "grants",
			`{"name":"Scoped","grants":[],"preset":""}`: "preset",
		} {
			b, _ := apiHTTP(t, a.base, "POST", s.path("roles"), body, s.owner, 400, "VALIDATION_FAILED")
			requireField(t, b, field)
		}
	})
}

func testRefusedGrants(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "refusing-grants")
	guest := s.roles(t)["Guest"]
	for _, unknown := range []roleGrant{
		{"workspace.fly", "ALL", ""},
		{"users:read", "ALL", ""},
		{"page.fly", "ALL", ""},
		{"page.view", "CREATED_BY_ME", ""},
		{"workspace.update", "CREATED_BY_ME", ""},
		{"workspace.update", "SOMETIMES", ""},
		{"workspace.update", "", ""},
		{"workspace.update", "ALL", "name"},
		{"work_item.view_field", "ALL", "a:b"},
		{"work_item.transition", "ALL", ""},
		{"work_item.transition", "ALL", "pending"},
		// No workflow has these edges.
		{"work_item.transition", "ALL", "pending:ready"},
		{"work_item.transition", "ALL", unknownID + ":" + unknownID},
	} {
		b, _ := apiHTTP(t, a.base, "POST", s.path("roles"), roleBody("Unknown", []roleGrant{unknown}), s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, "grants")
	}
	s.requireRole(t, guest)
	if got := len(s.roles(t)); got != 4 {
		t.Errorf("%d roles, want the 4 presets", got)
	}
}

func testRoleDeletion(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "deleting-roles")
	folder := a.state.InsertScope(t, s.w.ID, a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false), "folder", false)
	role := s.role(t, "Passing", all("membership.invite")...)
	id, _ := s.member(t, "deleting-holder")
	s.assign(t, folder, id, role)
	apiHTTP(t, a.base, "DELETE", s.path("roles/"+role.ID), "", s.owner, 409, "ROLE_IN_USE")
	s.requireRole(t, role)
	s.requireHeld(t, "deleting-roles "+s.w.ID+" Owner", "deleting-holder "+folder+" Passing")
	s.replace(t, s.owner, folder, id, nil, []workspaceRole{role}, 200, "")
	apiHTTP(t, a.base, "DELETE", s.path("roles/"+strings.ToUpper(role.ID)), "", s.owner, 204, "")
	apiHTTP(t, a.base, "DELETE", s.path("roles/"+role.ID), "", s.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.path("roles/"+role.ID), "", s.owner, 404, "NOT_FOUND")
}

// testInstallationBoundary changes the roles of the installation and those of a
// workspace for the same person. Neither change reaches the other kind.
func testInstallationBoundary(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "bounded")
	// The names mean something to the installation only.
	admin, user := s.role(t, "admin", all("membership.invite")...), s.role(t, "user")
	id, token := s.member(t, "bounded-member", admin, user)
	b, _ := apiHTTP(t, a.base, "POST", "roles", `{"name":"bounded-label","permissions":[]}`, a.token, 201, "")
	label := decoded[account](t, b).ID
	assignments := []string{"bounded " + s.w.ID + " Owner", "bounded-member " + s.w.ID + " admin+user"}
	installation := func(want string) {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", "users/"+id, "", a.token, 200, "")
		if got := decoded[account](t, b); got.held() != want || len(got.Permissions) != 0 && want != "administrator[bounded-label] staff[]" {
			t.Errorf("the member holds %s with %v, want %s", got.held(), got.Permissions, want)
		}
	}
	installation("staff[]")

	t.Run("changes of the installation", func(t *testing.T) {
		for _, change := range []struct{ path, body, held string }{
			{"users/" + id, `{"roleIds":["` + label + `"]}`, "staff[bounded-label]"},
			{"roles/" + label, `{"permissions":["users:read"]}`, "administrator[bounded-label] staff[]"},
			{"roles/" + label, `{"permissions":[]}`, "staff[bounded-label]"},
			{"users/" + id, `{"roleIds":[]}`, "staff[]"},
		} {
			apiHTTP(t, a.base, "PATCH", change.path, change.body, a.token, 200, "")
			installation(change.held)
			s.requireHeld(t, assignments...)
			s.requireRole(t, admin)
		}
		apiHTTP(t, a.base, "GET", s.path("invitations"), "", token, 200, "")
	})
	t.Run("changes of the workspace", func(t *testing.T) {
		apiHTTP(t, a.base, "PATCH", "users/"+id, `{"roleIds":["`+label+`"]}`, a.token, 200, "")
		s.edit(t, s.owner, user, `"grants":`+jsonOf(all("workspace.update")), 200, "")
		installation("staff[bounded-label]")
		s.replace(t, s.owner, s.w.ID, id, nil, []workspaceRole{admin, user}, 200, "")
		installation("staff[bounded-label]")
		s.assign(t, s.w.ID, id, admin)
	})
	t.Run("roles of a workspace are unknown to the installation", func(t *testing.T) {
		b, _ := apiHTTP(t, a.base, "PATCH", "users/"+id, `{"roleIds":["`+admin.ID+`"]}`, a.token, 400, "VALIDATION_FAILED")
		requireField(t, b, "roleIds")
		apiHTTP(t, a.base, "GET", "roles/"+admin.ID, "", a.token, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "PATCH", "roles/"+admin.ID, `{"permissions":["users:read"]}`, a.token, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "DELETE", "roles/"+admin.ID, "", a.token, 404, "NOT_FOUND")
		b, _ = apiHTTP(t, a.base, "GET", "roles", "", a.token, 200, "")
		for _, r := range decoded[[]struct{ ID, Name string }](t, b) {
			if r.ID == admin.ID || r.ID == user.ID || r.Name == "Owner" {
				t.Errorf("the installation lists the role %s of a workspace", r.Name)
			}
		}
		// A name of a workspace stays free for the installation.
		apiHTTP(t, a.base, "POST", "roles", `{"name":"bounded-local","permissions":[]}`, a.token, 201, "")
		s.role(t, "bounded-local")
	})
	t.Run("registration, seed and roles of the installation in a workspace", func(t *testing.T) {
		if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
			t.Fatalf("seed: %v\n%s", err, out)
		}
		if got, _ := a.state.Role(t, "admin"); got.ID != a.adminRole {
			t.Errorf("the seed uses the role %s as admin, want %s", got.ID, a.adminRole)
		}
		s.requireRole(t, admin)
		// It is the system role that visitors receive, not one of that name.
		apiHTTP(t, a.base, "PUT", "settings/admission", openToAll, a.token, 200, "")
		defer apiHTTP(t, a.base, "PUT", "settings/admission", invitationOnly, a.token, 200, "")
		b, _ := authHTTP(t, a.base, "POST", "register", `{"email":"bounded-visitor@people.test","password":"`+managedPassword+`","name":"Visitor"}`, "", 201, "")
		if got := decoded[account](t, b).held(); got != "staff[user]" {
			t.Errorf("a visitor holds %s, want staff[user]", got)
		}
		b, _ = apiHTTP(t, a.base, "PUT", s.path("scopes/"+s.w.ID+"/assignments/"+id), `{"roleIds":["`+label+`"],"expectedRoleIds":["`+admin.ID+`"]}`, s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, "roleIds")
	})
}

func testScopeAssignments(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "assigning"), a.newTeam(t, "assigning-elsewhere")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	folder, sibling := a.state.InsertScope(t, s.w.ID, project, "folder", false), a.state.InsertScope(t, s.w.ID, project, "folder", false)
	foreign := a.state.InsertScope(t, other.w.ID, other.w.ID, "project", false)
	roles := s.roles(t)
	member, guest, admin := roles["Member"], roles["Guest"], roles["Admin"]
	id, _ := s.member(t, "assigned", member)
	colleague, _ := s.member(t, "assigned-colleague", guest)
	a.state.AddMember(t, other.w.ID, id)
	other.assign(t, other.w.ID, id, other.roles(t)["Guest"])
	s.assign(t, project, id, guest)
	s.assign(t, folder, id, admin, guest)
	s.assign(t, sibling, id, member)
	s.assign(t, folder, colleague, guest)

	got := s.replace(t, s.owner, strings.ToUpper(folder), strings.ToUpper(id), []workspaceRole{member}, []workspaceRole{guest, admin}, 200, "")
	if got.User.ID != id || got.User.Name != "assigned" || got.User.Email != "assigned@people.test" || got.names() != "Member" || got.Roles[0].ID != member.ID {
		t.Errorf("replaced to %+v, want assigned with Member", got)
	}
	want := []string{
		"assigning " + s.w.ID + " Owner", "assigned-colleague " + s.w.ID + " Guest", "assigned-colleague " + folder + " Guest",
		"assigned " + s.w.ID + " Member", "assigned " + project + " Guest", "assigned " + folder + " Member", "assigned " + sibling + " Member",
	}
	s.requireHeld(t, want...)
	other.requireHeld(t, "assigning-elsewhere "+other.w.ID+" Owner", "assigned "+other.w.ID+" Guest")

	t.Run("the list", func(t *testing.T) {
		b, _ := apiHTTP(t, a.base, "GET", s.path("scopes/"+folder+"/assignments?limit=1&page=2"), "", s.owner, 200, "")
		page := decoded[pageOf[scopeAssignment]](t, b)
		if page.Total != 2 || page.Page != 2 || page.Limit != 1 || len(page.Items) != 1 || page.Items[0].User.ID != colleague || page.Items[0].names() != "Guest" {
			t.Errorf("second page = %s, want the colleague with Guest of 2", b)
		}
	})
	t.Run("refusals change nothing", func(t *testing.T) {
		stranger := a.create(t, "assigned-stranger").ID
		held := []workspaceRole{member}
		for _, expected := range [][]workspaceRole{nil, {guest}, {member, guest}} {
			s.replace(t, s.owner, folder, id, []workspaceRole{guest}, expected, 409, "ASSIGNMENTS_CHANGED")
		}
		b, _ := apiHTTP(t, a.base, "PUT", s.path("scopes/"+folder+"/assignments/"+id), assignmentBody([]workspaceRole{guest, other.roles(t)["Guest"]}, held), s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, "roleIds")
		s.replace(t, s.owner, folder, stranger, []workspaceRole{guest}, nil, 404, "NOT_FOUND")
		s.replace(t, s.owner, folder, unknownID, []workspaceRole{guest}, nil, 404, "NOT_FOUND")
		s.replace(t, s.owner, unknownID, id, []workspaceRole{guest}, nil, 404, "NOT_FOUND")
		s.replace(t, s.owner, foreign, id, []workspaceRole{guest}, nil, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "GET", s.path("scopes/"+foreign+"/assignments"), "", s.owner, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "GET", s.path("scopes/nowhere/assignments"), "", s.owner, 400, "BAD_REQUEST")
		for body, field := range map[string]string{
			`{"expectedRoleIds":[]}`: "roleIds", `{"roleIds":[]}`: "expectedRoleIds",
			`{"roleIds":["Guest"],"expectedRoleIds":[]}`:                   "roleIds",
			assignmentBody(slices.Repeat([]workspaceRole{guest}, 51), nil): "roleIds",
		} {
			b, _ := apiHTTP(t, a.base, "PUT", s.path("scopes/"+folder+"/assignments/"+id), body, s.owner, 400, "VALIDATION_FAILED")
			var failure struct{ Details []struct{ Field string } }
			if failure = decoded[struct{ Details []struct{ Field string } }](t, b); len(failure.Details) != 1 || failure.Details[0].Field != field {
				t.Errorf("%s fails with %s, want only field %s", body, b, field)
			}
		}
		s.requireHeld(t, want...)
	})
	t.Run("removal", func(t *testing.T) {
		if got := s.replace(t, s.owner, folder, id, nil, []workspaceRole{member}, 200, ""); got.User.ID != id || len(got.Roles) != 0 {
			t.Errorf("removed to %+v, want the user without roles", got)
		}
		s.requireHeld(t, slices.DeleteFunc(slices.Clone(want), func(held string) bool { return held == "assigned "+folder+" Member" })...)
	})
}

// testScopeResolution reads the assignments at scopes, which needs
// membership.assign_roles there.
func testScopeResolution(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "resolving")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	folder := a.state.InsertScope(t, s.w.ID, project, "folder", false)
	deeper := a.state.InsertScope(t, s.w.ID, folder, "folder", false)
	restricted := a.state.InsertScope(t, s.w.ID, folder, "folder", true)
	inside := a.state.InsertScope(t, s.w.ID, restricted, "folder", false)
	sibling := a.state.InsertScope(t, s.w.ID, project, "folder", false)
	manager := s.role(t, "Manager", all("membership.assign_roles")...)
	inviter, empty := s.role(t, "Inviter", all("membership.invite")...), s.role(t, "Empty")
	id, token := s.member(t, "resolved", manager)
	expect := func(t *testing.T, want map[string]bool) {
		t.Helper()
		for name, scope := range map[string]string{"workspace": s.w.ID, "project": project, "folder": folder,
			"deeper": deeper, "restricted": restricted, "inside": inside, "sibling": sibling} {
			t.Run(name, func(t *testing.T) { s.requireManages(t, token, scope, want[name]) })
		}
	}

	t.Run("inherited down to a restricted folder", func(t *testing.T) {
		expect(t, map[string]bool{"workspace": true, "project": true, "folder": true, "deeper": true, "sibling": true})
	})
	t.Run("a nearer role replaces the inherited one", func(t *testing.T) {
		s.assign(t, folder, id, inviter)
		expect(t, map[string]bool{"workspace": true, "project": true, "sibling": true})
	})
	t.Run("roles of one scope combine", func(t *testing.T) {
		s.replace(t, s.owner, folder, id, []workspaceRole{inviter, manager, empty}, []workspaceRole{inviter}, 200, "")
		expect(t, map[string]bool{"workspace": true, "project": true, "folder": true, "deeper": true, "sibling": true})
	})
	t.Run("a role without grants denies", func(t *testing.T) {
		s.replace(t, s.owner, project, id, []workspaceRole{empty}, nil, 200, "")
		expect(t, map[string]bool{"workspace": true, "folder": true, "deeper": true})
	})
	t.Run("an assignment inside a restricted folder", func(t *testing.T) {
		a.state.AssignRole(t, s.w.ID, restricted, id, manager.ID)
		expect(t, map[string]bool{"workspace": true, "folder": true, "deeper": true, "restricted": true, "inside": true})
	})
	t.Run("nothing at all", func(t *testing.T) {
		_, stranger := s.member(t, "resolved-to-nothing")
		for _, scope := range []string{s.w.ID, project, inside} {
			s.requireManages(t, stranger, scope, false)
		}
	})
}

// testWorkspacePermissions gives each permission alone to a member, who can then
// do what only the owner could, and nothing else.
func testWorkspacePermissions(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "permitting")
	target, _ := s.member(t, "permitted-target")
	open := a.invite(t, s.owner, s.w.ID, "permitted-awaited")
	type call struct{ permission, method, path, body string }
	calls := []call{
		{"workspace.update", "PATCH", "", ""},
		{"membership.invite", "GET", "/invitations", ""},
		{"membership.invite", "POST", "/invitations", `{"email":"permitted-new@people.test"}`},
		{"membership.invite", "DELETE", "/invitations/" + open.ID, ""},
		{"membership.remove", "DELETE", "/members/" + target, ""},
		{"membership.assign_roles", "GET", "/scopes/" + s.w.ID + "/assignments", ""},
		{"workspace.manage_roles", "POST", "/roles", roleBody("Permitted", nil)},
		{"project.create", "POST", "/projects", `{"name":"Permitted","identifier":"PERMIT","leadId":""}`},
		{"workflow.manage", "POST", "/status-categories", `{"name":"Permitted","color":"#0091ff"}`},
		{"workflow.manage", "POST", "/workflows", `{"name":"Permitted"}`},
		{"work_item.configure", "POST", "/work-item-types", `{"name":"Permitted","color":"#0091ff"}`},
		{"work_item.configure", "POST", "/work-item-priorities", `{"name":"Permitted","color":"#0091ff"}`},
		{"work_item.configure", "POST", "/estimation-scales", `{"name":"Permitted","kind":"T_SHIRT","values":[{"label":"S"}]}`},
		{"field.manage", "POST", "/custom-fields", `{"key":"permitted","name":"Permitted","type":"text"}`},
		{"nothing", "POST", "/transfer-ownership", successorBody(target)},
	}
	for _, permission := range []string{"workspace.update", "membership.invite", "membership.remove", "membership.assign_roles", "workspace.manage_roles", "project.create", "workflow.manage", "work_item.configure", "field.manage"} {
		t.Run(permission, func(t *testing.T) {
			name := "permitted-" + strings.NewReplacer(".", "-", "_", "-").Replace(permission)
			_, token := s.member(t, name, s.role(t, permission, all(permission)...))
			// First what is refused, then what succeeds and may change the rest.
			for _, allowed := range []bool{false, true} {
				for _, c := range calls {
					if (c.permission == permission) != allowed {
						continue
					}
					if c.method == "PATCH" {
						c.body = changeBody(s.w, `"name":"Permitted"`)
					}
					status, _, err := tryHTTP(t.Context(), a.base, c.method, "workspaces/"+s.w.ID+c.path, c.body, token)
					if err != nil && allowed && status != 200 {
						t.Fatal(err)
					}
					if allowed != (status/100 == 2) || !allowed && status != 403 {
						t.Errorf("%s %s = %d, want allowed %t", c.method, c.path, status, allowed)
					}
				}
			}
			status := 403
			if slices.Contains([]string{"membership.invite", "membership.assign_roles", "workspace.manage_roles"}, permission) {
				status = 200
			}
			if got, _, err := tryHTTP(t.Context(), a.base, "GET", s.path("roles"), "", token); err != nil || got != status {
				t.Errorf("listing roles = %d, want %d: %v", got, status, err)
			}
		})
	}
}
