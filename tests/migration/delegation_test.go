package migration_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"grindstone/tests/support"
)

// testDelegation lets a member who may manage and assign roles try to hand out
// more than they hold.
func testDelegation(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "delegating")
	leading := s.role(t, "Leading", all("membership.assign_roles", "membership.invite", "workspace.manage_roles")...)
	updating, inviting, empty := s.role(t, "Updating", all("workspace.update")...), s.role(t, "Inviting", all("membership.invite")...), s.role(t, "Empty")
	leadID, lead := s.member(t, "delegating-lead", leading)
	id, _ := s.member(t, "delegated")

	t.Run("roles", func(t *testing.T) {
		before := s.roles(t)
		apiHTTP(t, a.base, "POST", s.path("roles"), roleBody("Broader", all("workspace.update")), lead, 403, "DELEGATION_EXCEEDED")
		apiHTTP(t, a.base, "POST", s.path("roles"), roleBody("Broader", all("membership.invite", "membership.remove")), lead, 403, "DELEGATION_EXCEEDED")
		for _, source := range []string{"Owner", "Guest", "Updating"} {
			apiHTTP(t, a.base, "POST", s.path("roles/"+before[source].ID+"/duplicate"), `{"name":"Broader"}`, lead, 403, "DELEGATION_EXCEEDED")
		}
		// Nobody holds these two, and the lead holds the third.
		s.edit(t, lead, inviting, `"name":"Broader","grants":`+jsonOf(all("membership.invite", "workspace.update")), 403, "DELEGATION_EXCEEDED")
		s.edit(t, lead, empty, `"grants":`+jsonOf(all("workspace.update")), 403, "DELEGATION_EXCEEDED")
		s.edit(t, lead, leading, `"grants":`+jsonOf(append(all("workspace.update"), leading.Grants...)), 403, "DELEGATION_EXCEEDED")
		if after := s.roles(t); jsonOf(after) != jsonOf(before) {
			t.Errorf("after the refusals the roles are %+v, want %+v", after, before)
		}
		a.requireOwner(t, s.owner, s.w.ID, "delegating")

		// Within their own grants, and for what a role had before, they may.
		b, _ := apiHTTP(t, a.base, "POST", s.path("roles"), roleBody("Within", all("membership.invite")), lead, 201, "")
		within := decoded[workspaceRole](t, b)
		apiHTTP(t, a.base, "POST", s.path("roles/"+leading.ID+"/duplicate"), `{"name":"Second lead"}`, lead, 201, "")
		apiHTTP(t, a.base, "DELETE", s.path("roles/"+within.ID), "", lead, 204, "")
		updating = s.edit(t, lead, updating, `"name":"Updating more","grants":`+jsonOf(all("workspace.update", "membership.invite")), 200, "")
		updating = s.edit(t, lead, updating, `"grants":[]`, 200, "")
		s.edit(t, lead, updating, `"grants":`+jsonOf(all("workspace.update")), 403, "DELEGATION_EXCEEDED")
		updating = s.edit(t, s.owner, updating, `"name":"Updating","grants":`+jsonOf(all("workspace.update")), 200, "")
	})

	t.Run("assignments", func(t *testing.T) {
		before := s.state.ScopedRoles(t, s.w.ID)
		s.replace(t, lead, s.w.ID, id, []workspaceRole{updating}, nil, 403, "DELEGATION_EXCEEDED")
		// Not even the part that they hold is stored.
		s.replace(t, lead, s.w.ID, id, []workspaceRole{inviting, updating}, nil, 403, "DELEGATION_EXCEEDED")
		s.replace(t, lead, s.w.ID, leadID, []workspaceRole{leading, updating}, []workspaceRole{leading}, 403, "DELEGATION_EXCEEDED")
		s.requireHeld(t, before...)
		s.replace(t, lead, s.w.ID, id, []workspaceRole{inviting}, nil, 200, "")
		// Taking away needs no grant of one's own, and keeping is not granting.
		s.replace(t, s.owner, s.w.ID, id, []workspaceRole{updating}, []workspaceRole{inviting}, 200, "")
		s.replace(t, lead, s.w.ID, id, []workspaceRole{updating, inviting}, []workspaceRole{updating}, 200, "")
		s.replace(t, lead, s.w.ID, id, nil, []workspaceRole{updating, inviting}, 200, "")
		s.replace(t, lead, s.w.ID, id, []workspaceRole{updating}, nil, 403, "DELEGATION_EXCEEDED")
	})

	t.Run("a nearer assignment that held access back", func(t *testing.T) {
		project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
		folder := a.state.InsertScope(t, s.w.ID, project, "folder", false)
		held, _ := s.member(t, "held-back", updating)
		s.assign(t, project, held, inviting)
		s.assign(t, folder, held, empty)
		before := s.state.ScopedRoles(t, s.w.ID)
		// Without it the member would inherit workspace.update there.
		s.replace(t, lead, project, held, nil, []workspaceRole{inviting}, 403, "DELEGATION_EXCEEDED")
		s.requireHeld(t, before...)
		// In the folder they would only inherit what the lead holds.
		s.replace(t, lead, folder, held, nil, []workspaceRole{empty}, 200, "")
		s.replace(t, lead, project, held, []workspaceRole{empty}, []workspaceRole{inviting}, 200, "")
		// The owner holds workspace.update in the project.
		s.replace(t, s.owner, project, held, nil, []workspaceRole{empty}, 200, "")
	})

	t.Run("conditions and targets", func(t *testing.T) {
		narrow := s.role(t, "Narrow", all("membership.assign_roles")...)
		for _, g := range []roleGrant{{"work_item.view", "CREATED_BY_ME", ""}, {"work_item.view", "ASSIGNED_TO_ME", ""},
			{"work_item.view_field", "ALL", ""}, {"work_item.edit_field", "ALL", "title"}, {"work_item.transition", "ASSIGNED_TO_ME", "pending:ready"}} {
			a.state.AddGrant(t, narrow.ID, g.Permission, g.Condition, g.Target)
		}
		_, token := s.member(t, "delegating-narrowly", narrow)
		to, _ := s.member(t, "delegated-narrowly")
		for i, c := range []struct {
			grant   roleGrant
			covered bool
		}{
			{roleGrant{"work_item.view", "CREATED_BY_ME", ""}, true},
			{roleGrant{"work_item.view", "ASSIGNED_TO_ME", ""}, true},
			// Two narrow conditions are not everything.
			{roleGrant{"work_item.view", "ALL", ""}, false},
			{roleGrant{"work_item.view_field", "ALL", "title"}, true},
			{roleGrant{"work_item.view_field", "CREATED_BY_ME", "title"}, true},
			{roleGrant{"work_item.edit_field", "ASSIGNED_TO_ME", "title"}, true},
			{roleGrant{"work_item.edit_field", "ALL", "priority"}, false},
			{roleGrant{"work_item.edit_field", "ALL", ""}, false},
			{roleGrant{"work_item.transition", "ASSIGNED_TO_ME", "pending:ready"}, true},
			{roleGrant{"work_item.transition", "CREATED_BY_ME", "pending:ready"}, false},
			{roleGrant{"work_item.transition", "ASSIGNED_TO_ME", "ready:pending"}, false},
		} {
			role := s.role(t, fmt.Sprintf("Narrow %d", i))
			a.state.AddGrant(t, role.ID, c.grant.Permission, c.grant.Condition, c.grant.Target)
			if !c.covered {
				s.replace(t, token, s.w.ID, to, []workspaceRole{role}, nil, 403, "DELEGATION_EXCEEDED")
				continue
			}
			s.replace(t, token, s.w.ID, to, []workspaceRole{role}, nil, 200, "")
			s.replace(t, token, s.w.ID, to, nil, []workspaceRole{role}, 200, "")
		}
	})

	t.Run("a role held where the lead is without access", func(t *testing.T) {
		project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
		restricted := a.state.InsertScope(t, s.w.ID, project, "folder", true)
		insider, _ := s.member(t, "delegated-inside")
		inner := s.role(t, "Inner")
		a.state.AssignRole(t, s.w.ID, restricted, insider, inner.ID)
		before := s.state.ScopedRoles(t, s.w.ID)
		s.edit(t, lead, inner, `"name":"Opened","grants":`+jsonOf(all("membership.invite")), 403, "DELEGATION_EXCEEDED")
		s.requireRole(t, inner)
		s.requireHeld(t, before...)
		s.replace(t, lead, restricted, insider, nil, []workspaceRole{inner}, 404, "NOT_FOUND")
		inner = s.edit(t, lead, inner, `"name":"Renamed inside"`, 200, "")

		// The same role in the open part of the workspace is theirs to change.
		outer := s.role(t, "Outer")
		s.assign(t, project, insider, outer)
		outer = s.edit(t, lead, outer, `"grants":`+jsonOf(all("membership.invite")), 200, "")
		// Unless a nearer assignment takes the grant from them there.
		s.edit(t, s.owner, outer, `"grants":[]`, 200, "")
		outer = s.roles(t)["Outer"]
		s.assign(t, project, leadID, empty)
		s.edit(t, lead, outer, `"grants":`+jsonOf(all("membership.invite")), 403, "DELEGATION_EXCEEDED")
		// Which counts for people who only inherit the role there, too.
		s.replace(t, s.owner, project, insider, nil, []workspaceRole{outer}, 200, "")
		s.assign(t, s.w.ID, insider, outer)
		s.edit(t, lead, outer, `"grants":`+jsonOf(all("membership.invite")), 403, "DELEGATION_EXCEEDED")
		s.replace(t, lead, s.w.ID, insider, []workspaceRole{outer, inviting}, []workspaceRole{outer}, 403, "DELEGATION_EXCEEDED")
		s.requireRole(t, outer)
	})

	t.Run("somebody who manages one folder", func(t *testing.T) {
		folder := a.state.InsertScope(t, s.w.ID, a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false), "folder", false)
		access := s.role(t, "Folder access", all("membership.assign_roles")...)
		managerID, manager := s.member(t, "folder-manager")
		s.assign(t, folder, managerID, access)
		visitor, _ := s.member(t, "folder-visitor")
		s.replace(t, manager, s.w.ID, visitor, []workspaceRole{access}, nil, 403, "AUTH_FORBIDDEN")
		s.replace(t, manager, folder, visitor, []workspaceRole{inviting}, nil, 403, "DELEGATION_EXCEEDED")
		s.replace(t, manager, folder, visitor, []workspaceRole{access}, nil, 200, "")
	})
}

// testOwnerRecovery shows what the owner can do whatever roles say, and that no
// role makes anyone the owner.
func testOwnerRecovery(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "recovering")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	owner := s.roles(t)["Owner"]
	colleague, token := s.member(t, "recovering-colleague")

	t.Run("without roles", func(t *testing.T) {
		s.replace(t, s.owner, s.w.ID, s.w.OwnerID, nil, []workspaceRole{owner}, 200, "")
		rename := func(status int, code string) {
			t.Helper()
			b, _ := apiHTTP(t, a.base, "PATCH", "workspaces/"+s.w.ID, changeBody(s.w, `"name":"Recovered"`), s.owner, status, code)
			if status == 200 {
				s.w = decoded[workspace](t, b)
			}
		}
		rename(403, "AUTH_FORBIDDEN")
		apiHTTP(t, a.base, "GET", s.path("invitations"), "", s.owner, 403, "AUTH_FORBIDDEN")
		apiHTTP(t, a.base, "POST", s.path("invitations"), `{"email":"recovered@people.test"}`, s.owner, 403, "AUTH_FORBIDDEN")
		apiHTTP(t, a.base, "DELETE", s.path("members/"+colleague), "", s.owner, 403, "AUTH_FORBIDDEN")
		// The recovery ends at the workspace itself.
		s.requireManages(t, s.owner, s.w.ID, true)
		s.requireManages(t, s.owner, project, false)
		s.replace(t, s.owner, project, s.w.OwnerID, []workspaceRole{owner}, nil, 404, "NOT_FOUND")

		// They hold none of these grants and can hand them out all the same.
		apiHTTP(t, a.base, "POST", s.path("roles/"+owner.ID+"/duplicate"), `{"name":"Spare"}`, s.owner, 201, "")
		s.role(t, "Another spare", all("workspace.update")...)
		s.assign(t, s.w.ID, s.w.OwnerID, owner)
		rename(200, "")
		s.requireManages(t, s.owner, project, true)
	})

	t.Run("a role called Owner", func(t *testing.T) {
		s.assign(t, s.w.ID, colleague, owner)
		renamed := s.edit(t, s.owner, owner, `"name":"Boss"`, 200, "")
		imposter := s.role(t, "Owner", all("workspace.update")...)
		s.replace(t, s.owner, s.w.ID, colleague, []workspaceRole{renamed, imposter}, []workspaceRole{owner}, 200, "")
		a.requireOwner(t, token, s.w.ID, "recovering")
		a.transfer(t, token, s.w.ID, colleague, 403, "AUTH_FORBIDDEN")
		apiHTTP(t, a.base, "DELETE", s.path("members/"+s.w.OwnerID), "", token, 409, "WORKSPACE_OWNER_PROTECTED")
		// Taking every role from the owner takes nothing from the ownership.
		s.replace(t, token, s.w.ID, s.w.OwnerID, nil, []workspaceRole{renamed}, 200, "")
		a.requireOwner(t, token, s.w.ID, "recovering")
		s.assign(t, s.w.ID, s.w.OwnerID, renamed)
	})
}

// testOwnerLimit shows that the owner is exempt from the limit only for what
// people gain through the scope of the whole workspace. It needs a server where
// every permission is available.
func testOwnerLimit(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "limiting")
	owner := s.roles(t)["Owner"]
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	restricted := a.state.InsertScope(t, s.w.ID, project, "folder", true)
	managing, viewing := all("membership.assign_roles"), []roleGrant{grant("view", "ALL", "")}
	// refused lets the owner try both grants on a role.
	refused := func(t *testing.T, r workspaceRole) {
		t.Helper()
		held := s.state.ScopedRoles(t, s.w.ID)
		for _, grants := range [][]roleGrant{managing, viewing} {
			s.edit(t, s.owner, r, `"name":"Broader","grants":`+jsonOf(grants), 403, "DELEGATION_EXCEEDED")
		}
		s.requireRole(t, r)
		s.requireHeld(t, held...)
		a.requireOwner(t, s.owner, s.w.ID, "limiting")
	}

	t.Run("a role held in a restricted folder", func(t *testing.T) {
		id, token := s.member(t, "limiting-insider")
		inside := s.role(t, "Inside")
		a.state.AssignRole(t, s.w.ID, restricted, id, inside.ID)
		item := a.state.InsertFixtureItem(t, s.w.ID, restricted, s.w.OwnerID)
		refused(t, inside)
		// Holding it in the whole workspace as well does not open the folder.
		s.assign(t, s.w.ID, id, inside)
		refused(t, inside)
		apiHTTP(t, a.base, "GET", s.itemPath(item), "", token, 404, "NOT_FOUND")
		s.requireManages(t, token, restricted, false)
	})
	t.Run("the owner holds the role there", func(t *testing.T) {
		folder := a.state.InsertScope(t, s.w.ID, project, "folder", true)
		own := s.role(t, "Own")
		a.state.AssignRole(t, s.w.ID, folder, s.w.OwnerID, own.ID)
		item := a.state.InsertFixtureItem(t, s.w.ID, folder, s.w.OwnerID)
		refused(t, own)
		apiHTTP(t, a.base, "GET", s.itemPath(item), "", s.owner, 404, "NOT_FOUND")
		s.requireManages(t, s.owner, folder, false)
	})
	t.Run("the owner holds the grants there", func(t *testing.T) {
		folder := a.state.InsertScope(t, s.w.ID, project, "folder", true)
		id, token := s.member(t, "limiting-covered")
		covered := s.role(t, "Covered")
		a.state.AssignRole(t, s.w.ID, folder, id, covered.ID)
		a.state.AssignRole(t, s.w.ID, folder, s.w.OwnerID, owner.ID)
		s.edit(t, s.owner, covered, `"grants":`+jsonOf(managing), 200, "")
		s.requireManages(t, token, folder, true)
	})

	assigning, updating, empty := s.role(t, "Assigning", managing...), s.role(t, "Updating", all("workspace.update")...), s.role(t, "Empty")
	invited := s.role(t, "Invited")
	s.confer(t, s.owner, "limiting-invited", 201, "", conferred{project, []workspaceRole{invited}})
	// From here on the owner holds membership.assign_roles in the project and
	// nothing in the whole workspace.
	s.assign(t, project, s.w.OwnerID, assigning)
	s.replace(t, s.owner, s.w.ID, s.w.OwnerID, nil, []workspaceRole{owner}, 200, "")

	t.Run("a role held only in the whole workspace", func(t *testing.T) {
		id, token := s.member(t, "limiting-member")
		wide := s.role(t, "Wide")
		s.assign(t, s.w.ID, id, wide)
		item := a.state.InsertFixtureItem(t, s.w.ID, project, s.w.OwnerID)
		s.edit(t, s.owner, wide, `"grants":`+jsonOf(append(slices.Clone(managing), viewing...)), 200, "")
		apiHTTP(t, a.base, "GET", s.itemPath(item), "", token, 200, "")
	})
	t.Run("a role of an invitation into the project", func(t *testing.T) {
		s.edit(t, s.owner, invited, `"grants":`+jsonOf(viewing), 403, "DELEGATION_EXCEEDED")
		s.requireRole(t, invited)
	})
	t.Run("assignments and proposals", func(t *testing.T) {
		id, _ := s.member(t, "limiting-assigned")
		propose := func(scopeID string, r workspaceRole, status int, code string) {
			t.Helper()
			apiHTTP(t, a.base, "POST", s.path("members/"+id+"/effective-permissions"), proposalBody("project", project, scopeID, r), s.owner, status, code)
		}
		propose(project, updating, 403, "DELEGATION_EXCEEDED")
		s.replace(t, s.owner, project, id, []workspaceRole{updating}, nil, 403, "DELEGATION_EXCEEDED")
		propose(s.w.ID, updating, 200, "")
		s.assign(t, s.w.ID, id, updating)
		s.assign(t, project, id, empty)
		// Without the nearer assignment the one in the whole workspace would decide.
		s.replace(t, s.owner, project, id, nil, []workspaceRole{empty}, 403, "DELEGATION_EXCEEDED")
		propose(project, empty, 200, "")
	})
	t.Run("recovery through a new role", func(t *testing.T) {
		fresh := s.role(t, "Fresh", all("workspace.update", "membership.invite")...)
		s.assign(t, s.w.ID, s.w.OwnerID, fresh)
		apiHTTP(t, a.base, "GET", s.path("invitations"), "", s.owner, 200, "")
		apiHTTP(t, a.base, "PATCH", "workspaces/"+s.w.ID, changeBody(s.w, `"name":"Recovered"`), s.owner, 200, "")
	})
}

func testTransferredPresets(t *testing.T, a identityAdmin) {
	t.Run("move with the ownership", func(t *testing.T) {
		s := a.newTeam(t, "handing-over")
		project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
		roles := s.roles(t)
		owner, guest, extra := s.edit(t, s.owner, roles["Owner"], `"name":"Boss"`, 200, ""), roles["Guest"], s.role(t, "Extra")
		heir, heirToken := s.member(t, "handing-heir", guest)
		s.assign(t, project, s.w.OwnerID, owner)
		s.replace(t, s.owner, s.w.ID, s.w.OwnerID, []workspaceRole{owner, extra}, []workspaceRole{owner}, 200, "")
		a.transfer(t, s.owner, s.w.ID, heir, 200, "")
		s.requireHeld(t, "handing-heir "+s.w.ID+" Boss+Guest", "handing-over "+s.w.ID+" Extra+Member", "handing-over "+project+" Boss")
		apiHTTP(t, a.base, "POST", s.path("roles"), roleBody("Late", nil), s.owner, 403, "AUTH_FORBIDDEN")
		apiHTTP(t, a.base, "GET", s.path("invitations"), "", heirToken, 200, "")
	})
	t.Run("without a preset for members", func(t *testing.T) {
		s := a.newTeam(t, "handing-memberless")
		apiHTTP(t, a.base, "DELETE", s.path("roles/"+s.roles(t)["Member"].ID), "", s.owner, 204, "")
		// A role of that name is not the preset.
		s.role(t, "Member")
		heir, _ := s.member(t, "handing-memberless-heir")
		a.transfer(t, s.owner, s.w.ID, heir, 200, "")
		s.requireHeld(t, "handing-memberless-heir "+s.w.ID+" Owner")
	})
	t.Run("without a preset for owners", func(t *testing.T) {
		s := a.newTeam(t, "handing-ownerless")
		owner, admin := s.roles(t)["Owner"], s.roles(t)["Admin"]
		s.replace(t, s.owner, s.w.ID, s.w.OwnerID, []workspaceRole{admin}, []workspaceRole{owner}, 200, "")
		apiHTTP(t, a.base, "DELETE", s.path("roles/"+owner.ID), "", s.owner, 204, "")
		heir, heirToken := s.member(t, "handing-ownerless-heir")
		a.transfer(t, s.owner, s.w.ID, heir, 200, "")
		s.requireHeld(t, "handing-ownerless "+s.w.ID+" Admin")
		s.requireManages(t, heirToken, s.w.ID, true)
	})
}

func testEndedAssignments(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "ending"), a.newTeam(t, "ending-elsewhere")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	admin := s.roles(t)["Admin"]
	id, token := s.member(t, "ended", admin)
	a.state.AddMember(t, other.w.ID, id)
	other.assign(t, other.w.ID, id, other.roles(t)["Guest"])
	for name, end := range map[string]func(t *testing.T){
		"leaving": func(t *testing.T) { apiHTTP(t, a.base, "POST", s.path("leave"), "", token, 204, "") },
		"removal": func(t *testing.T) { apiHTTP(t, a.base, "DELETE", s.path("members/"+id), "", s.owner, 204, "") },
	} {
		t.Run(name, func(t *testing.T) {
			s.assign(t, project, id, admin)
			apiHTTP(t, a.base, "GET", s.path("roles"), "", token, 200, "")
			end(t)
			s.requireHeld(t, "ending "+s.w.ID+" Owner")
			apiHTTP(t, a.base, "GET", s.path("roles"), "", token, 404, "NOT_FOUND")
			a.accept(t, token, a.invite(t, s.owner, s.w.ID, "ended").ID, 200, "")
			s.requireHeld(t, "ending "+s.w.ID+" Owner")
			apiHTTP(t, a.base, "GET", s.path("roles"), "", token, 403, "AUTH_FORBIDDEN")
			s.requireManages(t, token, project, false)
			other.requireHeld(t, "ended "+other.w.ID+" Guest", "ending-elsewhere "+other.w.ID+" Owner")
			s.assign(t, s.w.ID, id, admin)
		})
	}
	t.Run("deletion of the account", func(t *testing.T) {
		apiHTTP(t, a.base, "DELETE", "users/"+id, "", a.token, 204, "")
		s.requireHeld(t, "ending "+s.w.ID+" Owner")
		other.requireHeld(t, "ending-elsewhere "+other.w.ID+" Owner")
	})
}

func testRoleAuthority(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "authorizing")
	guest := s.roles(t)["Guest"]
	id, member := s.member(t, "authorized-member", guest)
	a.create(t, "authorized-stranger")
	stranger := a.signIn(t, "authorized-stranger").AccessToken
	both := a.dual(t, "authorized-both")
	a.state.AddMember(t, s.w.ID, both.ID)
	s.assign(t, s.w.ID, both.ID, s.roles(t)["Owner"])
	undecided := a.signIn(t, "authorized-both").AccessToken
	administrator := selected(t, a.base, a.signIn(t, "authorized-both").AccessToken, "administrator").AccessToken
	before, held := s.roles(t), s.state.ScopedRoles(t, s.w.ID)

	type call struct{ method, path, body string }
	calls := func(workspaceID string) []call {
		roles, scope := "workspaces/"+workspaceID+"/roles", "workspaces/"+workspaceID+"/scopes/"+workspaceID+"/assignments"
		return []call{
			{"GET", "workspaces/" + workspaceID + "/permissions", ""},
			{"GET", roles, ""},
			{"GET", roles + "/" + guest.ID, ""},
			{"POST", roles, roleBody("Intruding", nil)},
			{"POST", roles + "/" + guest.ID + "/duplicate", `{"name":"Intruding"}`},
			{"PATCH", roles + "/" + guest.ID, editBody(guest, `"name":"Intruding"`)},
			{"DELETE", roles + "/" + guest.ID, ""},
			{"GET", scope, ""},
			{"PUT", scope + "/" + id, assignmentBody(nil, []workspaceRole{guest})},
		}
	}
	b, _ := apiHTTP(t, a.base, "GET", "workspaces/"+unknownID, "", stranger, 404, "NOT_FOUND")
	missing := string(b)
	for _, workspaceID := range []string{s.w.ID, unknownID} {
		for _, c := range calls(workspaceID) {
			b, _ := apiHTTP(t, a.base, c.method, c.path, c.body, stranger, 404, "NOT_FOUND")
			if string(b) != missing {
				t.Errorf("%s %s answers %s, want %s", c.method, c.path, b, missing)
			}
		}
	}
	for i, c := range calls(s.w.ID) {
		// Every member can read the catalog.
		if i > 0 {
			apiHTTP(t, a.base, c.method, c.path, c.body, member, 403, "AUTH_FORBIDDEN")
		}
		apiHTTP(t, a.base, c.method, c.path, c.body, administrator, 403, "AUTH_FORBIDDEN")
		apiHTTP(t, a.base, c.method, c.path, c.body, undecided, 403, "AUTH_IDENTITY_REQUIRED")
		apiHTTP(t, a.base, c.method, c.path, c.body, "", 401, "AUTH_UNAUTHENTICATED")
	}
	apiHTTP(t, a.base, "GET", s.path("roles/guest"), "", s.owner, 400, "BAD_REQUEST")
	if after := s.roles(t); jsonOf(after) != jsonOf(before) {
		t.Errorf("after the refusals the roles are %+v, want %+v", after, before)
	}
	s.requireHeld(t, held...)
	a.requireOwner(t, s.owner, s.w.ID, "authorizing")
}

// testFailedRoleChanges lets the database fail each change after its first
// statements, which must not stay behind.
func testFailedRoleChanges(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "failing")
	guest, owner := s.roles(t)["Guest"], s.roles(t)["Owner"]
	id, _ := s.member(t, "failing-member", guest)
	a.create(t, "failing-founder")
	before, held, records := s.roles(t), s.state.ScopedRoles(t, s.w.ID), a.state.WorkspaceRows(t)
	for _, c := range []struct{ name, table, method, path, body, token string }{
		{"a new workspace, at its presets", "role_permissions", "POST", "workspaces", workspaceBody("failed", "failing-founder"), a.token},
		{"a new workspace, at its owner's role", "user_roles", "POST", "workspaces", workspaceBody("failed", "failing-founder"), a.token},
		{"a new role", "role_permissions", "POST", s.path("roles"), roleBody("Failed", all("workspace.update")), s.owner},
		{"a duplicate", "role_permissions", "POST", s.path("roles/" + guest.ID + "/duplicate"), `{"name":"Failed"}`, s.owner},
		{"an edit", "role_permissions", "PATCH", s.path("roles/" + guest.ID), editBody(guest, `"name":"Failed","grants":`+jsonOf(all("folder.view"))), s.owner},
		{"an assignment", "user_roles", "PUT", s.path("scopes/" + s.w.ID + "/assignments/" + id), assignmentBody([]workspaceRole{owner}, []workspaceRole{guest}), s.owner},
		{"a transfer", "user_roles", "POST", s.path("transfer-ownership"), successorBody(id), s.owner},
	} {
		t.Run(c.name, func(t *testing.T) {
			repair := a.state.FailRows(t, "INSERT", c.table)
			status, _, err := tryHTTP(t.Context(), a.base, c.method, c.path, c.body, c.token)
			repair()
			if err != nil || status != 500 {
				t.Errorf("status %d, want 500: %v", status, err)
			}
			if after := s.roles(t); jsonOf(after) != jsonOf(before) {
				t.Errorf("after the failure the roles are %+v, want %+v", after, before)
			}
			s.requireHeld(t, held...)
			a.requireOwner(t, s.owner, s.w.ID, "failing")
			if after := a.state.WorkspaceRows(t); after != records {
				t.Errorf("after the failure the records are %+v, want %+v", after, records)
			}
		})
	}
	a.newWorkspace(t, "failed", "failing-founder")
	want := support.WorkspaceRows{Workspaces: records.Workspaces + 1, Memberships: records.Memberships + 1, Slugs: records.Slugs + 1}
	if after := a.state.WorkspaceRows(t); after != want {
		t.Errorf("without the fault the records are %+v, want %+v", after, want)
	}
}

func testRoleAudit(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "recording-roles")
	guest := s.roles(t)["Guest"]
	id, member := s.member(t, "recorded-roles")
	seen := a.audited(t)

	created := s.role(t, "Recorded", all("membership.invite")...)
	apiHTTP(t, a.base, "POST", s.path("roles"), roleBody("Refused", nil), member, 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "workspace.role_create",
		"success "+s.w.ID+` {"name": "Recorded", "grants": ["membership.invite ALL"], "role_id": "`+created.ID+`"}`,
		"failure AUTH_FORBIDDEN "+s.w.ID+` {"name": "Refused", "grants": []}`)

	b, _ := apiHTTP(t, a.base, "POST", s.path("roles/"+guest.ID+"/duplicate"), `{"name":"Copied"}`, s.owner, 201, "")
	copied := decoded[workspaceRole](t, b)
	requireAudit(t, a, seen, "workspace.role_duplicate",
		"success "+s.w.ID+` {"name": "Copied", "role_id": "`+copied.ID+`", "source_role_id": "`+guest.ID+`"}`)

	s.edit(t, s.owner, created, `"description":"Seen","grants":[]`, 200, "")
	s.edit(t, s.owner, created, `"name":"Late"`, 409, "ROLE_CHANGED")
	requireAudit(t, a, seen, "workspace.role_update",
		"success "+s.w.ID+` {"grants": [], "role_id": "`+created.ID+`", "description_changed": true}`,
		"failure ROLE_CHANGED "+s.w.ID+` {"name": "Late", "role_id": "`+created.ID+`"}`)

	s.assign(t, s.w.ID, id, created)
	s.replace(t, s.owner, s.w.ID, id, []workspaceRole{guest}, nil, 409, "ASSIGNMENTS_CHANGED")
	s.replace(t, member, s.w.ID, id, []workspaceRole{guest}, []workspaceRole{created}, 403, "AUTH_FORBIDDEN")
	change := `"scope_id": "` + s.w.ID + `"}`
	requireAudit(t, a, seen, "workspace.assignments_replace",
		"success "+s.w.ID+` {"after": ["`+created.ID+`"], "before": [], "user_id": "`+id+`", `+change,
		"failure ASSIGNMENTS_CHANGED "+s.w.ID+` {"after": ["`+guest.ID+`"], "before": ["`+created.ID+`"], "user_id": "`+id+`", `+change,
		"failure AUTH_FORBIDDEN "+s.w.ID+` {"after": ["`+guest.ID+`"], "user_id": "`+id+`", `+change)

	apiHTTP(t, a.base, "DELETE", s.path("roles/"+created.ID), "", s.owner, 409, "ROLE_IN_USE")
	apiHTTP(t, a.base, "DELETE", s.path("roles/"+copied.ID), "", s.owner, 204, "")
	requireAudit(t, a, seen, "workspace.role_delete",
		"failure ROLE_IN_USE "+s.w.ID+` {"role_id": "`+created.ID+`"}`,
		"success "+s.w.ID+` {"role_id": "`+copied.ID+`"}`)
}

// testRoleRaces makes two changes wait for the workspace, so that the second
// one decides on what the first one left.
func testRoleRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "racing-roles")
	guest := s.roles(t)["Guest"]
	type change struct {
		method, path, body, token string
		want                      int
	}
	inOrder := func(t *testing.T, changes ...change) {
		t.Helper()
		release := a.state.HoldRow(t, "workspaces", s.w.ID)
		results := make(chan string, len(changes))
		for i, c := range changes {
			go func() {
				status, _, err := tryHTTP(t.Context(), a.base, c.method, c.path, c.body, c.token)
				if err != nil || status != c.want {
					results <- fmt.Sprintf("%s %s = %d, want %d: %v", c.method, c.path, status, c.want, err)
					return
				}
				results <- ""
			}()
			a.state.AwaitBlocked(t, i+1)
		}
		release()
		for range changes {
			if problem := <-results; problem != "" {
				t.Error(problem)
			}
		}
	}
	edit := func(r workspaceRole, changes, token string, want int) change {
		return change{"PATCH", s.path("roles/" + r.ID), editBody(r, changes), token, want}
	}
	assign := func(id string, roles, expected []workspaceRole, want int) change {
		return change{"PUT", s.path("scopes/" + s.w.ID + "/assignments/" + id), assignmentBody(roles, expected), s.owner, want}
	}
	remove := func(r workspaceRole, want int) change {
		return change{"DELETE", s.path("roles/" + r.ID), "", s.owner, want}
	}

	t.Run("two edits from the same state", func(t *testing.T) {
		r := s.role(t, "Edited twice")
		inOrder(t, edit(r, `"description":"First"`, s.owner, 200), edit(r, `"description":"Second"`, s.owner, 409))
		if got := s.roles(t)["Edited twice"].Description; got != "First" {
			t.Errorf("the description is %q, want First", got)
		}
	})
	t.Run("two assignments from the same state", func(t *testing.T) {
		id, _ := s.member(t, "raced-twice")
		one, two := s.role(t, "Raced one"), s.role(t, "Raced two")
		inOrder(t, assign(id, []workspaceRole{one}, nil, 200), assign(id, []workspaceRole{two}, nil, 409))
		if got := s.state.ScopedRoles(t, s.w.ID); !slices.Contains(got, "raced-twice "+s.w.ID+" Raced one") {
			t.Errorf("assignments = %q, want Raced one for raced-twice", got)
		}
	})
	t.Run("a deletion and an assignment", func(t *testing.T) {
		id, _ := s.member(t, "raced-deletion")
		r := s.role(t, "Deleted first")
		inOrder(t, remove(r, 204), assign(id, []workspaceRole{r}, nil, 400))
		r = s.role(t, "Assigned first")
		inOrder(t, assign(id, []workspaceRole{r}, nil, 200), remove(r, 409))
	})
	t.Run("a manager who loses the permission meanwhile", func(t *testing.T) {
		managing := s.role(t, "Managing", all("workspace.manage_roles", "membership.invite")...)
		_, token := s.member(t, "raced-manager", managing)
		inOrder(t, edit(managing, `"grants":`+jsonOf(all("workspace.manage_roles")), s.owner, 200),
			change{"POST", s.path("roles"), roleBody("Too late", all("membership.invite")), token, 403})
		managing = s.roles(t)["Managing"]
		inOrder(t, edit(managing, `"grants":[]`, s.owner, 200), change{"POST", s.path("roles"), roleBody("Too late", nil), token, 403})
		if _, found := s.roles(t)["Too late"]; found {
			t.Error("the role of a former manager is stored")
		}
	})
	t.Run("a member who leaves and an assignment", func(t *testing.T) {
		id, token := s.member(t, "raced-leaving")
		inOrder(t, change{"POST", s.path("leave"), "", token, 204}, assign(id, []workspaceRole{guest}, nil, 404))
		if got := s.state.ScopedRoles(t, s.w.ID); slices.ContainsFunc(got, func(held string) bool { return strings.HasPrefix(held, "raced-leaving ") }) {
			t.Errorf("assignments = %q, want none for a former member", got)
		}
	})
}

// testDisabledActorRaces lets each change meet the end of the Staff identity of
// the person who makes it. Whichever comes first takes effect wholly.
func testDisabledActorRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "disabling-actors")
	roles := s.roles(t)
	type change struct {
		method, path, body string
		want               int
	}
	// inOrder makes both requests wait for the row, first in front.
	inOrder := func(t *testing.T, table, id string, first, second func() error) {
		t.Helper()
		release := a.state.HoldRow(t, table, id)
		results := make(chan error, 2)
		for i, call := range []func() error{first, second} {
			go func() { results <- call() }()
			a.state.AwaitBlocked(t, i+1)
		}
		release()
		for range 2 {
			if err := <-results; err != nil {
				t.Error(err)
			}
		}
	}
	request := func(t *testing.T, c change, token string, want int) func() error {
		return func() error {
			status, _, err := tryHTTP(t.Context(), a.base, c.method, c.path, c.body, token)
			if err == nil && status != want {
				err = fmt.Errorf("%s %s = %d, want %d", c.method, c.path, status, want)
			}
			return err
		}
	}
	// stored is everything that the changes below could touch.
	stored := func(t *testing.T) string {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", "workspaces/"+s.w.ID, "", s.owner, 200, "")
		s.w = decoded[workspace](t, b)
		return jsonOf([]any{s.w, s.roles(t), s.state.ScopedRoles(t, s.w.ID), s.invitations(t)})
	}
	n := 0
	for _, c := range []struct {
		name string
		// make prepares the change of a target who holds the role.
		make func(t *testing.T, name, target string, r workspaceRole) change
	}{
		{"a new role", func(_ *testing.T, name, _ string, _ workspaceRole) change {
			return change{"POST", s.path("roles"), roleBody("New "+name, nil), 201}
		}},
		{"a duplicate", func(_ *testing.T, name, _ string, r workspaceRole) change {
			return change{"POST", s.path("roles/" + r.ID + "/duplicate"), `{"name":"Copy ` + name + `"}`, 201}
		}},
		{"an edit", func(_ *testing.T, _, _ string, r workspaceRole) change {
			return change{"PATCH", s.path("roles/" + r.ID), editBody(r, `"grants":`+jsonOf(all("workspace.update"))), 200}
		}},
		{"a deletion", func(t *testing.T, name, _ string, _ workspaceRole) change {
			return change{"DELETE", s.path("roles/" + s.role(t, "Unused "+name).ID), "", 204}
		}},
		{"an assignment", func(_ *testing.T, _, target string, r workspaceRole) change {
			return change{"PUT", s.path("scopes/" + s.w.ID + "/assignments/" + target), assignmentBody([]workspaceRole{roles["Admin"]}, []workspaceRole{r}), 200}
		}},
		{"a rename", func(_ *testing.T, name, _ string, _ workspaceRole) change {
			return change{"PATCH", "workspaces/" + s.w.ID, changeBody(s.w, `"name":"Renamed `+name+`"`), 200}
		}},
		{"a removal", func(_ *testing.T, _, target string, _ workspaceRole) change {
			return change{"DELETE", s.path("members/" + target), "", 204}
		}},
		{"an invitation", func(_ *testing.T, name, _ string, _ workspaceRole) change {
			return change{"POST", s.path("invitations"), `{"email":"new-` + name + `@people.test"}`, 201}
		}},
		{"a withdrawal", func(t *testing.T, name, _ string, _ workspaceRole) change {
			return change{"DELETE", s.path("invitations/" + a.invite(t, s.owner, s.w.ID, "open-"+name).ID), "", 204}
		}},
	} {
		for _, changeFirst := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, before the end %t", c.name, changeFirst), func(t *testing.T) {
				n++
				name := fmt.Sprintf("disabled-%d", n)
				actor, token := s.member(t, name, roles["Owner"])
				held := s.role(t, "Held "+name)
				target, _ := s.member(t, name+"-target", held)
				stored(t) // The rename starts from the workspace as it is now.
				made := c.make(t, name, target, held)
				before := stored(t)
				disable := request(t, change{"PUT", "users/" + actor + "/identities/staff", enabledBody(false), 200}, a.token, 200)
				if changeFirst {
					inOrder(t, "workspaces", s.w.ID, request(t, made, token, made.want), disable)
					if stored(t) == before {
						t.Error("the change left no trace")
					}
					return
				}
				inOrder(t, "users", actor, disable, request(t, made, token, 403))
				if after := stored(t); after != before {
					t.Errorf("after the refusal the workspace holds %s, want %s", after, before)
				}
			})
		}
	}
}
