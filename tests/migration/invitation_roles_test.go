package migration_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// workspaceInvitation is an invitation as those who manage it see it.
type workspaceInvitation struct {
	invitation
	Assignments []struct {
		Scope struct{ ID, Kind string }
		Roles []struct{ ID, Name string }
	}
}

// confers lists the assignments, each as the kind and ID of the scope and the
// names of the roles.
func (i workspaceInvitation) confers() []string {
	list := []string{}
	for _, a := range i.Assignments {
		var names []string
		for _, r := range a.Roles {
			names = append(names, r.Name)
		}
		list = append(list, a.Scope.Kind+" "+a.Scope.ID+" "+strings.Join(names, "+"))
	}
	return list
}

// conferred is what an invitation is to confer at one scope.
type conferred struct {
	scopeID string
	roles   []workspaceRole
}

func conferringBody(name string, assignments ...conferred) string {
	var list []string
	for _, a := range assignments {
		var ids []string
		for _, r := range a.roles {
			ids = append(ids, r.ID)
		}
		list = append(list, `{"scopeId":"`+a.scopeID+`","roleIds":`+jsonList(ids)+`}`)
	}
	return `{"email":"` + name + `@people.test","assignments":[` + strings.Join(list, ",") + `]}`
}

// confer invites the user that identityAdmin.create would call name, in the
// name of the owner of token.
func (s team) confer(t *testing.T, token, name string, status int, code string, assignments ...conferred) workspaceInvitation {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("invitations"), conferringBody(name, assignments...), token, status, code)
	return decoded[workspaceInvitation](t, b)
}

func (s team) invitations(t *testing.T) []workspaceInvitation {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("invitations?limit=100"), "", s.owner, 200, "")
	return decoded[pageOf[workspaceInvitation]](t, b).Items
}

// requireNoSuccess requires that no event after the first seen ones tells of a
// success.
func (s team) requireNoSuccess(t *testing.T, seen int) {
	t.Helper()
	for _, e := range s.state.AuditEvents(t, time.Time{})[seen:] {
		if e.Outcome == "success" {
			t.Errorf("audited the success of %s with %s", e.Action, e.Details)
		}
	}
}

// testInvitedRoles invites people with roles, on a server with fixture items
// where every permission is available.
func testInvitedRoles(t *testing.T) {
	addr, _, _ := startTaggedServer(t, "resourcefixture", generousLimits...)
	a := newRoleAdmin(t, addr)
	a.state.CreateFixtureItems(t)
	t.Run("conferred on acceptance", func(t *testing.T) { testConferredRoles(t, a) })
	t.Run("a current member", func(t *testing.T) { testConferredOnMember(t, a) })
	t.Run("who may name roles", func(t *testing.T) { testConferringAuthority(t, a) })
	t.Run("a manager of assigned items", func(t *testing.T) { testNarrowManager(t, a) })
	t.Run("a nearer assignment of the manager", func(t *testing.T) { testConferredScopes(t, a) })
	t.Run("changes of a role", func(t *testing.T) { testInvitedHolders(t, a) })
	t.Run("a proposed assignment", func(t *testing.T) { testProposedAssignment(t, a) })
	t.Run("refused proposals", func(t *testing.T) { testRefusedProposals(t, a) })
	t.Run("failures midway", func(t *testing.T) { testFailedConferring(t, a) })
	t.Run("audit", func(t *testing.T) { testConferringAudit(t, a) })
	t.Run("races", func(t *testing.T) { testConferringRaces(t, a) })
}

func testConferredRoles(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "conferring")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	folder := a.state.InsertScope(t, s.w.ID, project, "folder", true)
	a.state.AssignRole(t, s.w.ID, folder, s.w.OwnerID, s.roles(t)["Owner"].ID)
	guest, member, qa := s.roles(t)["Guest"], s.roles(t)["Member"], s.role(t, "QA")
	owner := "conferring " + s.w.ID + " Owner"
	inside := "conferring " + folder + " Owner"

	t.Run("at several scopes", func(t *testing.T) {
		a.create(t, "conferred")
		token := a.signIn(t, "conferred").AccessToken
		sent := s.confer(t, s.owner, "conferred", 201, "", conferred{folder, []workspaceRole{member}},
			conferred{strings.ToUpper(s.w.ID), []workspaceRole{qa, guest}})
		want := []string{"workspace " + s.w.ID + " Guest+QA", "folder " + folder + " Member"}
		if got := sent.confers(); !slices.Equal(got, want) {
			t.Errorf("issued with %q, want %q", got, want)
		}
		if got := s.invitations(t)[0]; got.ID != sent.ID || !slices.Equal(got.confers(), want) {
			t.Errorf("listed %s with %q, want %s with %q", got.ID, got.confers(), sent.ID, want)
		}
		s.requireHeld(t, owner, inside)
		a.accept(t, token, sent.ID, 200, "")
		s.requireHeld(t, owner, inside, "conferred "+s.w.ID+" Guest+QA", "conferred "+folder+" Member")
		if got := s.invitations(t)[0]; got.Status != "accepted" || !slices.Equal(got.confers(), want) {
			t.Errorf("after the acceptance it is %s with %q, want accepted with %q", got.Status, got.confers(), want)
		}
	})
	held := s.state.ScopedRoles(t, s.w.ID)

	t.Run("without roles", func(t *testing.T) {
		a.create(t, "conferred-nothing")
		token := a.signIn(t, "conferred-nothing").AccessToken
		sent := a.invite(t, s.owner, s.w.ID, "conferred-nothing")
		if got := s.invitations(t)[0]; got.ID != sent.ID || got.Assignments == nil || len(got.Assignments) != 0 {
			t.Errorf("listed %+v, want an empty list of assignments", got)
		}
		a.accept(t, token, sent.ID, 200, "")
		s.requireHeld(t, held...)
	})
	t.Run("replaced and withdrawn", func(t *testing.T) {
		a.create(t, "conferred-again")
		token := a.signIn(t, "conferred-again").AccessToken
		first := s.confer(t, s.owner, "conferred-again", 201, "", conferred{s.w.ID, []workspaceRole{member}})
		second := s.confer(t, s.owner, "conferred-again", 201, "", conferred{project, []workspaceRole{guest}})
		a.accept(t, token, first.ID, 409, "WORKSPACE_INVITATION_CLOSED")
		apiHTTP(t, a.base, "DELETE", s.path("invitations/"+second.ID), "", s.owner, 204, "")
		a.accept(t, token, second.ID, 409, "WORKSPACE_INVITATION_CLOSED")
		s.requireHeld(t, held...)
		s.confer(t, s.owner, "conferred-again", 201, "", conferred{s.w.ID, []workspaceRole{member}})
		third := s.confer(t, s.owner, "conferred-again", 201, "", conferred{project, []workspaceRole{guest}})
		a.accept(t, token, third.ID, 200, "")
		s.requireHeld(t, append(slices.Clone(held), "conferred-again "+project+" Guest")...)
	})
}

// testConferredOnMember accepts an invitation as somebody who became a member
// in another way, with and without roles.
func testConferredOnMember(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "conferring-member")
	owner, guest := s.roles(t)["Owner"], s.roles(t)["Guest"]
	for name, roles := range map[string][]workspaceRole{"holding": {guest}, "roleless": nil} {
		t.Run(name, func(t *testing.T) {
			name = "conferred-" + name
			id := a.create(t, name).ID
			sent := s.confer(t, s.owner, name, 201, "", conferred{s.w.ID, []workspaceRole{owner}})
			a.state.AddMember(t, s.w.ID, id)
			s.assign(t, s.w.ID, id, roles...)
			before := s.state.ScopedRoles(t, s.w.ID)
			a.accept(t, a.signIn(t, name).AccessToken, sent.ID, 200, "")
			s.requireHeld(t, before...)
			a.requireInvitation(t, s.owner, s.w.ID, sent.ID, "accepted")
		})
	}
}

func testConferringAuthority(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "naming-roles"), a.newTeam(t, "naming-elsewhere")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	sibling := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	restricted := a.state.InsertScope(t, s.w.ID, project, "folder", true)
	foreign := a.state.InsertScope(t, other.w.ID, other.w.ID, "project", false)
	guest, empty := s.roles(t)["Guest"], s.role(t, "Empty")
	inviterID, inviter := s.member(t, "naming-inviter", s.role(t, "Inviter", append(all("membership.invite"), guestGrants...)...))
	s.assign(t, project, inviterID, s.role(t, "Manager", append(all("membership.assign_roles"), guestGrants...)...))
	_, assigner := s.member(t, "naming-assigner", s.role(t, "Assigner", all("membership.assign_roles")...))
	at := func(scopes ...string) []conferred {
		var list []conferred
		for _, scope := range scopes {
			list = append(list, conferred{scope, []workspaceRole{empty}})
		}
		return list
	}

	var manyScopes []conferred
	for i := range 21 {
		manyScopes = append(manyScopes, at(fmt.Sprintf("01930000-0000-7000-8000-%012d", i))...)
	}

	s.confer(t, assigner, "named", 403, "AUTH_FORBIDDEN", at(s.w.ID)...)
	s.confer(t, inviter, "named", 403, "AUTH_FORBIDDEN", at(s.w.ID)...)
	s.confer(t, inviter, "named", 403, "AUTH_FORBIDDEN", at(project, sibling)...)
	for _, scope := range []string{restricted, foreign, unknownID, other.w.ID} {
		s.confer(t, inviter, "named", 404, "NOT_FOUND", at(project, scope)...)
	}
	for body, field := range map[string]string{
		conferringBody("named", conferred{project, []workspaceRole{empty, other.roles(t)["Guest"]}}): "roleIds",
		conferringBody("named", conferred{project, nil}):                                             "assignments.0.roleIds",
		conferringBody("named", conferred{"here", []workspaceRole{empty}}):                           "assignments.0.scopeId",
		conferringBody("named", conferred{project, slices.Repeat([]workspaceRole{empty}, 2)}):        "assignments.0.roleIds",
		conferringBody("named", at(project, strings.ToUpper(project))...):                            "assignments",
		conferringBody("named", manyScopes...):                                                       "assignments",
	} {
		b, _ := apiHTTP(t, a.base, "POST", s.path("invitations"), body, inviter, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}
	if got := s.invitations(t); len(got) != 0 {
		t.Errorf("after the refusals there are %+v, want no invitations", got)
	}
	s.confer(t, inviter, "named", 201, "", conferred{project, []workspaceRole{guest, empty}})
	a.invite(t, inviter, s.w.ID, "named-nothing")
}

// testNarrowManager lets somebody who may edit only the items assigned to them
// try to hand out the editing of every item, in each way there is.
func testNarrowManager(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "narrow")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	own := []roleGrant{grant("view", "ALL", ""), grant("edit_field", "ASSIGNED_TO_ME", "")}
	broad := []roleGrant{grant("view", "ALL", ""), grant("edit_field", "ALL", "")}
	lead := s.role(t, "Lead", append(all("membership.assign_roles", "membership.invite", "workspace.manage_roles"), own...)...)
	contributor, editor := s.role(t, "Contributor", own...), s.role(t, "Editor", broad...)
	_, leading := s.member(t, "narrow-lead", lead)
	id, _ := s.member(t, "narrow-colleague")
	s.assign(t, project, id, contributor)
	a.create(t, "narrow-invited")
	invited := a.signIn(t, "narrow-invited").AccessToken
	open := s.confer(t, leading, "narrow-invited", 201, "", conferred{project, []workspaceRole{contributor}})

	roles, held, invitations, seen := jsonOf(s.roles(t)), s.state.ScopedRoles(t, s.w.ID), jsonOf(s.invitations(t)), a.audited(t)
	mixed := append(slices.Clone(own), grant("edit_field", "CREATED_BY_ME", "title"))
	for name, attempt := range map[string]func(t *testing.T){
		"a clone": func(t *testing.T) {
			apiHTTP(t, a.base, "POST", s.path("roles/"+editor.ID+"/duplicate"), `{"name":"Clone"}`, leading, 403, "DELEGATION_EXCEEDED")
		},
		"a new role": func(t *testing.T) {
			apiHTTP(t, a.base, "POST", s.path("roles"), roleBody("New", broad), leading, 403, "DELEGATION_EXCEEDED")
		},
		"a new role with one grant too many": func(t *testing.T) {
			apiHTTP(t, a.base, "POST", s.path("roles"), roleBody("New", mixed), leading, 403, "DELEGATION_EXCEEDED")
		},
		"a shared role": func(t *testing.T) {
			s.edit(t, leading, contributor, `"grants":`+jsonOf(broad), 403, "DELEGATION_EXCEEDED")
		},
		"a shared role with one grant too many": func(t *testing.T) {
			s.edit(t, leading, contributor, `"name":"Renamed","grants":`+jsonOf(mixed), 403, "DELEGATION_EXCEEDED")
		},
		"an assignment with one role too many": func(t *testing.T) {
			s.replace(t, leading, project, id, []workspaceRole{contributor, editor}, []workspaceRole{contributor}, 403, "DELEGATION_EXCEEDED")
		},
		"an invitation": func(t *testing.T) {
			s.confer(t, leading, "narrow-new", 403, "DELEGATION_EXCEEDED", conferred{project, []workspaceRole{editor}})
		},
		"an invitation with one role too many": func(t *testing.T) {
			// It would replace the open one for the same person.
			s.confer(t, leading, "narrow-invited", 403, "DELEGATION_EXCEEDED",
				conferred{s.w.ID, []workspaceRole{contributor}}, conferred{project, []workspaceRole{contributor, editor}})
		},
	} {
		t.Run(name, attempt)
	}
	if got := jsonOf(s.roles(t)); got != roles {
		t.Errorf("after the refusals the roles are %s, want %s", got, roles)
	}
	s.requireHeld(t, held...)
	if got := jsonOf(s.invitations(t)); got != invitations {
		t.Errorf("after the refusals the invitations are %s, want %s", got, invitations)
	}
	s.requireNoSuccess(t, seen)

	t.Run("the allowed invitation confers no more", func(t *testing.T) {
		a.accept(t, invited, open.ID, 200, "")
		user, _ := a.state.User(t, "narrow-invited@people.test")
		assigned := a.state.InsertFixtureItem(t, s.w.ID, project, s.w.OwnerID, user.ID)
		created := a.state.InsertFixtureItem(t, s.w.ID, project, user.ID)
		s.requireAccess(t, user.ID, invited, assigned, "view", "edit_field title", "edit_field estimate")
		s.requireAccess(t, user.ID, invited, created, "view")
	})
}

// testConferredScopes checks invitations against what the manager holds in every
// scope that the roles reach, not only where they are assigned.
func testConferredScopes(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "reaching")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	inviting, assigning := s.role(t, "Inviting", all("membership.invite")...), s.role(t, "Assigning", all("membership.assign_roles")...)
	id, token := s.member(t, "reaching-manager", inviting, assigning)
	s.assign(t, project, id, assigning)
	// The role would reach the project, where the manager may not invite.
	s.confer(t, token, "reached", 403, "DELEGATION_EXCEEDED", conferred{s.w.ID, []workspaceRole{inviting}})
	// Unless the invitation itself keeps it out of there.
	s.confer(t, token, "reached", 201, "", conferred{s.w.ID, []workspaceRole{inviting}}, conferred{project, []workspaceRole{assigning}})

	// The owner can always assign any role in the whole workspace, not below.
	owner, updating := s.roles(t)["Owner"], s.role(t, "Updating", all("workspace.update")...)
	s.replace(t, s.owner, s.w.ID, s.w.OwnerID, []workspaceRole{inviting, assigning}, []workspaceRole{owner}, 200, "")
	s.confer(t, s.owner, "reached-by-owner", 201, "", conferred{s.w.ID, []workspaceRole{owner}})
	s.confer(t, s.owner, "reached-by-owner", 403, "DELEGATION_EXCEEDED", conferred{project, []workspaceRole{updating}})
}

// testInvitedHolders edits and deletes roles that invitations name.
func testInvitedHolders(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "holding-open")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	leading := s.role(t, "Leading", all("workspace.manage_roles", "membership.invite")...)
	leadID, lead := s.member(t, "holding-lead", leading)
	// In the project the lead may do nothing.
	s.assign(t, project, leadID, s.role(t, "Empty"))
	inviting := `"grants":` + jsonOf(all("membership.invite"))
	remove := func(t *testing.T, r workspaceRole, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "DELETE", s.path("roles/"+r.ID), "", s.owner, status, code)
	}

	t.Run("open, then accepted", func(t *testing.T) {
		r := s.role(t, "Promised")
		a.create(t, "holding-accepted")
		open := s.confer(t, s.owner, "holding-accepted", 201, "", conferred{project, []workspaceRole{r}})
		remove(t, r, 409, "ROLE_IN_USE")
		s.edit(t, lead, r, inviting, 403, "DELEGATION_EXCEEDED")
		s.requireRole(t, r)
		r = s.edit(t, lead, r, `"name":"Still promised"`, 200, "")
		a.accept(t, a.signIn(t, "holding-accepted").AccessToken, open.ID, 200, "")
		remove(t, r, 409, "ROLE_IN_USE")
		s.edit(t, lead, r, inviting, 403, "DELEGATION_EXCEEDED")
		s.requireRole(t, r)
	})
	t.Run("broadened by the owner", func(t *testing.T) {
		r := s.role(t, "Growing")
		a.create(t, "holding-grown")
		open := s.confer(t, s.owner, "holding-grown", 201, "", conferred{s.w.ID, []workspaceRole{r}})
		s.edit(t, s.owner, r, inviting, 200, "")
		token := a.signIn(t, "holding-grown").AccessToken
		a.accept(t, token, open.ID, 200, "")
		apiHTTP(t, a.base, "GET", s.path("invitations"), "", token, 200, "")
	})
	for name, end := range map[string]func(id string){
		"expired":   func(id string) { a.state.ExpireWorkspaceInvitation(t, id) },
		"withdrawn": func(id string) { apiHTTP(t, a.base, "DELETE", s.path("invitations/"+id), "", s.owner, 204, "") },
		"replaced":  func(string) { a.invite(t, s.owner, s.w.ID, "holding-replaced") },
	} {
		t.Run(name, func(t *testing.T) {
			r := s.role(t, "Once "+name)
			ended := s.confer(t, s.owner, "holding-"+name, 201, "", conferred{project, []workspaceRole{r}})
			remove(t, r, 409, "ROLE_IN_USE")
			end(ended.ID)
			s.edit(t, lead, r, inviting, 200, "")
			remove(t, r, 204, "")
			for _, i := range s.invitations(t) {
				if i.ID == ended.ID && len(i.Assignments) != 0 {
					t.Errorf("the closed invitation still names %q", i.confers())
				}
			}
		})
	}
}

func proposalBody(kind, resourceID, scopeID string, roles ...workspaceRole) string {
	ids := []string{}
	for _, r := range roles {
		ids = append(ids, r.ID)
	}
	return `{"resourceKind":"` + kind + `","resourceId":"` + resourceID + `","proposed":{"scopeId":"` + scopeID + `","roleIds":` + jsonOf(ids) + `}}`
}

// propose previews what the user could do with the resource if roles were their
// only ones at the scope.
func (s team) propose(t *testing.T, userID, kind, resourceID, scopeID string, roles ...workspaceRole) preview {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("members/"+userID+"/effective-permissions"), proposalBody(kind, resourceID, scopeID, roles...), s.owner, 200, "")
	return decoded[preview](t, b)
}

// testProposedAssignment previews assignments, then makes them and compares the
// preview with what the operations answer.
func testProposedAssignment(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "proposing")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	folder := a.state.InsertScope(t, s.w.ID, project, "folder", false)
	restricted := a.state.InsertScope(t, s.w.ID, folder, "folder", true)
	a.state.AssignRole(t, s.w.ID, restricted, s.w.OwnerID, s.roles(t)["Owner"].ID)
	editor := s.role(t, "Editor", grant("view", "ALL", ""), grant("edit_field", "ALL", "title"))
	mover := s.itemRole(t, "Mover", grant("transition", "ASSIGNED_TO_ME", "pending:ready"))
	viewer := s.role(t, "Viewer", grant("view", "ALL", ""))
	id, token := s.member(t, "proposed", viewer)
	item := a.state.InsertFixtureItem(t, s.w.ID, folder, s.w.OwnerID, id)
	hidden := a.state.InsertFixtureItem(t, s.w.ID, restricted, s.w.OwnerID, id)

	held, seen := s.state.ScopedRoles(t, s.w.ID), a.audited(t)
	combined := s.propose(t, id, "work_item", item, project, editor, mover)
	requirePreview(t, combined, "project", project, "Editor,Mover", "work_item.view ALL ALLOWED",
		"work_item.edit_field=title ALL ALLOWED", "work_item.transition=pending:ready ASSIGNED_TO_ME ALLOWED")
	requirePreview(t, s.propose(t, id, "folder", strings.ToUpper(folder), strings.ToUpper(project), editor, mover), "project", project, "Editor,Mover",
		"work_item.view ALL ALLOWED", "work_item.edit_field=title ALL ALLOWED", "work_item.transition=pending:ready ASSIGNED_TO_ME CONDITIONAL")
	// Neither a change below the workspace nor one above a restricted folder
	// reaches these.
	requirePreview(t, s.propose(t, id, "workspace", s.w.ID, project, editor), "workspace", s.w.ID, "Viewer", "work_item.view ALL ALLOWED")
	requirePreview(t, s.propose(t, id, "work_item", hidden, project, editor), "", "", "")
	requirePreview(t, s.propose(t, id, "work_item", hidden, restricted, editor), "folder", restricted, "Editor",
		"work_item.view ALL ALLOWED", "work_item.edit_field=title ALL ALLOWED")
	requirePreview(t, s.propose(t, id, "work_item", item, s.w.ID), "", "", "")
	s.requireHeld(t, held...)
	if got := a.audited(t); got != seen {
		t.Errorf("the previews left %d audit events, want none", got-seen)
	}
	s.requireAccess(t, id, token, item, "view")

	s.assign(t, project, id, editor, mover)
	if got := s.preview(t, s.owner, id, "work_item", item); jsonOf(got) != jsonOf(combined) {
		t.Errorf("after the change the preview is %+v, want %+v as proposed", got, combined)
	}
	s.requireAccess(t, id, token, item, "view", "edit_field title", "transition pending:ready")
	// Removing the nearer assignment inherits again.
	requirePreview(t, s.propose(t, id, "work_item", item, project), "workspace", s.w.ID, "Viewer", "work_item.view ALL ALLOWED")
	s.assign(t, folder, id, viewer)
	requirePreview(t, s.propose(t, id, "work_item", item, project, mover), "folder", folder, "Viewer", "work_item.view ALL ALLOWED")

	t.Run("a disabled Staff identity", func(t *testing.T) {
		a.state.SetIdentityEnabled(t, id, "staff", false)
		requirePreview(t, s.propose(t, id, "work_item", item, folder, editor), "", "", "")
	})
}

func testRefusedProposals(t *testing.T, a identityAdmin) {
	s, other := a.newItemTeam(t, "refusing-proposals"), a.newTeam(t, "refusing-elsewhere")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	sibling := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	narrow := s.role(t, "Narrow", grant("edit_field", "ASSIGNED_TO_ME", ""))
	broad := s.role(t, "Broad", grant("edit_field", "ALL", ""))
	managerID, manager := s.member(t, "refusing-manager")
	s.assign(t, project, managerID, narrow, s.role(t, "Assigner", all("membership.assign_roles")...))
	id, token := s.member(t, "refused-proposal", s.roles(t)["Guest"])
	stranger := a.create(t, "refusing-stranger").ID
	held, seen := s.state.ScopedRoles(t, s.w.ID), a.audited(t)
	ask := func(token, userID, kind, resourceID, scopeID string, role workspaceRole, status int, code string) []byte {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "POST", s.path("members/"+userID+"/effective-permissions"), proposalBody(kind, resourceID, scopeID, role), token, status, code)
		return b
	}

	ask(manager, id, "project", project, project, narrow, 200, "")
	ask(manager, id, "project", project, project, broad, 403, "DELEGATION_EXCEEDED")
	// Asking about oneself takes the authority for the change all the same.
	ask(manager, managerID, "project", project, project, broad, 403, "DELEGATION_EXCEEDED")
	ask(token, id, "project", project, project, narrow, 403, "AUTH_FORBIDDEN")
	ask(manager, id, "project", project, s.w.ID, narrow, 403, "AUTH_FORBIDDEN")
	ask(manager, id, "workspace", s.w.ID, project, narrow, 403, "AUTH_FORBIDDEN")
	ask(manager, id, "project", project, sibling, narrow, 404, "NOT_FOUND")
	ask(manager, id, "project", sibling, project, narrow, 404, "NOT_FOUND")
	ask(manager, id, "project", project, unknownID, narrow, 404, "NOT_FOUND")
	ask(manager, stranger, "project", project, project, narrow, 404, "NOT_FOUND")
	requireField(t, ask(manager, id, "project", project, project, other.roles(t)["Guest"], 400, "VALIDATION_FAILED"), "roleIds")
	for body, field := range map[string]string{
		`{"resourceKind":"project","resourceId":"` + project + `"}`:                                          "proposed",
		`{"resourceKind":"project","resourceId":"` + project + `","proposed":{"scopeId":"` + project + `"}}`: "proposed.roleIds",
		proposalBody("project", project, "here"):                                                             "proposed.scopeId",
	} {
		b, _ := apiHTTP(t, a.base, "POST", s.path("members/"+id+"/effective-permissions"), body, manager, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}
	s.requireHeld(t, held...)
	if got := a.audited(t); got != seen {
		t.Errorf("the refused previews left %d audit events, want none", got-seen)
	}
}

// testFailedConferring lets the database fail an invitation and its acceptance
// after their first statements, which must not stay behind.
func testFailedConferring(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "conferring-fails")
	guest := s.roles(t)["Guest"]
	a.create(t, "failing-invited")
	token := a.signIn(t, "failing-invited").AccessToken
	open := s.confer(t, s.owner, "failing-invited", 201, "", conferred{s.w.ID, []workspaceRole{guest}})
	before := jsonOf(s.invitations(t))
	for _, c := range []struct{ table, path, body, token string }{
		{"workspace_invitation_roles", s.path("invitations"), conferringBody("failing-invited", conferred{s.w.ID, []workspaceRole{guest}}), s.owner},
		{"user_roles", "workspace-invitations/" + open.ID + "/accept", "", token},
	} {
		repair := a.state.FailRows(t, "INSERT", c.table)
		status, _, err := tryHTTP(t.Context(), a.base, "POST", c.path, c.body, c.token)
		repair()
		if err != nil || status != 500 {
			t.Errorf("%s = %d, want 500: %v", c.path, status, err)
		}
		if after := jsonOf(s.invitations(t)); after != before {
			t.Errorf("after the failure the invitations are %s, want %s", after, before)
		}
		a.requireMembers(t, s.owner, s.w.ID, "conferring-fails")
	}
	a.accept(t, token, open.ID, 200, "")
	s.requireHeld(t, "conferring-fails "+s.w.ID+" Owner", "failing-invited "+s.w.ID+" Guest")
}

func testConferringAudit(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "conferring-recorded")
	guest, owner := s.roles(t)["Guest"], s.roles(t)["Owner"]
	_, inviter := s.member(t, "recorded-inviter", s.role(t, "Inviter", all("membership.invite", "membership.assign_roles")...))
	a.create(t, "recorded-invited")
	seen := a.audited(t)
	sent := s.confer(t, s.owner, "recorded-invited", 201, "", conferred{s.w.ID, []workspaceRole{guest}})
	s.confer(t, inviter, "recorded-invited", 403, "DELEGATION_EXCEEDED", conferred{s.w.ID, []workspaceRole{owner}})
	assignments := func(r workspaceRole) string {
		return `"assignments": [{"role_ids": ["` + r.ID + `"], "scope_id": "` + s.w.ID + `"}]`
	}
	requireAudit(t, a, seen, "workspace.invitation_issue",
		"success "+s.w.ID+` {`+assignments(guest)+`, "invitation_id": "`+sent.ID+`", "replaced_invitations": 0}`,
		"failure DELEGATION_EXCEEDED "+s.w.ID+` {`+assignments(owner)+`}`)
	a.accept(t, a.signIn(t, "recorded-invited").AccessToken, sent.ID, 200, "")
	requireAudit(t, a, seen, "workspace.invitation_accept",
		"success "+s.w.ID+` {`+assignments(guest)+`, "invitation_id": "`+sent.ID+`"}`)
}

// testConferringRaces makes an acceptance and a change of its role wait for the
// workspace, so that the second one decides on what the first one left.
func testConferringRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "conferring-raced")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	leadID, lead := s.member(t, "raced-lead", s.role(t, "Leading", all("workspace.manage_roles", "membership.invite")...))
	s.assign(t, project, leadID, s.role(t, "Empty"))
	type change struct {
		method, path, body, token string
		want                      int
	}
	race := func(t *testing.T, first, second change) {
		t.Helper()
		release := a.state.HoldRow(t, "workspaces", s.w.ID)
		results := make(chan error, 2)
		for i, c := range []change{first, second} {
			go func() {
				status, _, err := tryHTTP(t.Context(), a.base, c.method, c.path, c.body, c.token)
				if err == nil && status != c.want {
					err = fmt.Errorf("%s %s = %d, want %d", c.method, c.path, status, c.want)
				}
				results <- err
			}()
			a.state.AwaitBlocked(t, i+1)
		}
		release()
		for range 2 {
			if err := <-results; err != nil {
				t.Error(err)
			}
		}
	}
	for i, acceptFirst := range []bool{true, false} {
		// inOrder lets the change of the role meet the acceptance.
		inOrder := func(t *testing.T, accept, other change) {
			t.Helper()
			if acceptFirst {
				race(t, accept, other)
			} else {
				race(t, other, accept)
			}
		}
		invited := func(t *testing.T, name string) (r workspaceRole, token string, accept change) {
			t.Helper()
			name = fmt.Sprintf("%s-%d", name, i)
			r = s.role(t, name)
			a.create(t, name)
			token = a.signIn(t, name).AccessToken
			open := s.confer(t, s.owner, name, 201, "", conferred{project, []workspaceRole{r}})
			return r, token, change{"POST", "workspace-invitations/" + open.ID + "/accept", "", token, 200}
		}
		edit := func(r workspaceRole, token string, want int) change {
			return change{"PATCH", s.path("roles/" + r.ID), editBody(r, `"grants":`+jsonOf(all("membership.assign_roles", "membership.invite"))), token, want}
		}
		t.Run(fmt.Sprintf("a deletion, acceptance first %t", acceptFirst), func(t *testing.T) {
			r, _, accept := invited(t, "raced-deleted")
			inOrder(t, accept, change{"DELETE", s.path("roles/" + r.ID), "", s.owner, 409})
			if got := s.state.ScopedRoles(t, s.w.ID); !slices.Contains(got, r.Name+" "+project+" "+r.Name) {
				t.Errorf("assignments = %q, want the role for %s", got, r.Name)
			}
		})
		t.Run(fmt.Sprintf("an edit by the owner, acceptance first %t", acceptFirst), func(t *testing.T) {
			r, token, accept := invited(t, "raced-edited")
			inOrder(t, accept, edit(r, s.owner, 200))
			s.requireManages(t, token, project, true)
		})
		t.Run(fmt.Sprintf("an edit beyond the editor, acceptance first %t", acceptFirst), func(t *testing.T) {
			r, token, accept := invited(t, "raced-exceeding")
			inOrder(t, accept, edit(r, lead, 403))
			s.requireRole(t, r)
			s.requireManages(t, token, project, false)
		})
	}
}

// testReadableRoles shows the roles to whoever can hand them out anywhere.
func testReadableRoles(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "readable")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	restricted := a.state.InsertScope(t, s.w.ID, a.state.InsertScope(t, s.w.ID, project, "folder", false), "folder", true)
	assigner, inviter := s.role(t, "Assigner", all("membership.assign_roles")...), s.role(t, "Inviter", all("membership.invite")...)
	read := func(token string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.path("roles"), "", token, status, code)
		apiHTTP(t, a.base, "GET", s.path("roles/"+assigner.ID), "", token, status, code)
	}
	id, token := s.member(t, "reading-project")
	read(token, 403, "AUTH_FORBIDDEN")
	// Inviting counts in the whole workspace only.
	s.assign(t, project, id, inviter)
	read(token, 403, "AUTH_FORBIDDEN")
	s.replace(t, s.owner, project, id, []workspaceRole{assigner}, []workspaceRole{inviter}, 200, "")
	read(token, 200, "")
	s.replace(t, s.owner, project, id, nil, []workspaceRole{assigner}, 200, "")
	read(token, 403, "AUTH_FORBIDDEN")
	a.state.AssignRole(t, s.w.ID, restricted, id, assigner.ID)
	read(token, 200, "")
}

// testUnreachableResources asks for assignments and previews where the caller
// has no permission at all, some permission, and the right one.
func testUnreachableResources(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "unreachable")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	hidden := a.state.InsertScope(t, s.w.ID, project, "folder", true)
	guest, empty := s.roles(t)["Guest"], s.role(t, "Empty")
	id, token := s.member(t, "unreaching", guest)
	other, _ := s.member(t, "unreached")
	missing, _ := apiHTTP(t, a.base, "GET", s.path("scopes/"+unknownID+"/assignments"), "", token, 404, "NOT_FOUND")
	ask := func(scope, kind string, assignments, self, others int) {
		t.Helper()
		for _, c := range []struct {
			method, path, body string
			status             int
		}{
			{"GET", "scopes/" + scope + "/assignments", "", assignments},
			{"PUT", "scopes/" + scope + "/assignments/" + other, assignmentBody([]workspaceRole{empty}, nil), assignments},
			{"GET", previewPath(id, kind, scope), "", self},
			{"GET", previewPath(other, kind, scope), "", others},
		} {
			code := map[int]string{403: "AUTH_FORBIDDEN", 404: "NOT_FOUND"}[c.status]
			b, _ := apiHTTP(t, a.base, c.method, s.path(c.path), c.body, token, c.status, code)
			if c.status == 404 && string(b) != string(missing) {
				t.Errorf("%s %s answers %s, want %s as for an unknown one", c.method, c.path, b, missing)
			}
		}
	}
	ask(project, "project", 403, 200, 403)
	ask(hidden, "folder", 404, 404, 404)
	s.assign(t, project, id, empty)
	ask(project, "project", 404, 404, 404)
	s.replace(t, s.owner, s.w.ID, id, nil, []workspaceRole{guest}, 200, "")
	ask(s.w.ID, "workspace", 403, 200, 403)
	// The owner has no way around it below the workspace.
	apiHTTP(t, a.base, "GET", s.path(previewPath(s.w.OwnerID, "folder", hidden)), "", s.owner, 404, "NOT_FOUND")
	s.requireHeld(t, "unreachable "+s.w.ID+" Owner", "unreaching "+project+" Empty")
}
