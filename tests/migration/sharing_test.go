package migration_test

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// testSharing shares and restricts branches of a tree on a server of its own.
func testSharing(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("restricting", func(t *testing.T) { testFolderRestriction(t, a) })
	t.Run("one branch", func(t *testing.T) { testSharedBranch(t, a) })
	t.Run("an invitation to a branch", func(t *testing.T) { testInvitedToBranch(t, a) })
	t.Run("moves across a restriction", func(t *testing.T) { testMovedPastRestriction(t, a) })
	t.Run("races", func(t *testing.T) { testSharingRaces(t, a) })
}

// restrict closes or opens a folder as the owner of token last saw it in from.
func (s team) restrict(t *testing.T, token string, from node, restricted bool, status int, code string) (node, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PUT", s.path("folders/"+from.ID+"/restriction"), restrictionBody(from, restricted), token, status, code)
	return decoded[node](t, b), b
}

func restrictionBody(from node, restricted bool) string {
	return `{"updatedAt":"` + written(from.UpdatedAt) + `","restricted":` + strconv.FormatBool(restricted) + `}`
}

func testFolderRestriction(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "sharing-closing")
	roles := s.roles(t)
	p, _ := s.project(t, s.owner, "CLOSE", "", 201, "")
	outer := s.folder(t, p, "Outer", "")
	plans := s.folder(t, p, "Plans", outer.ID)
	budget := s.list(t, p, "Budget", plans.ID)
	_, admin := s.member(t, "sharing-closing-admin", roles["Admin"])
	_, member := s.member(t, "sharing-closing-member", roles["Member"])
	insiderID, insider := s.member(t, "sharing-closing-insider", roles["Guest"])
	s.assign(t, plans.ID, insiderID, roles["Member"])
	held := []string{"sharing-closing " + s.w.ID + " Owner", "sharing-closing-admin " + s.w.ID + " Admin", "sharing-closing-member " + s.w.ID + " Member",
		"sharing-closing-insider " + s.w.ID + " Guest", "sharing-closing-insider " + plans.ID + " Member"}

	seen := a.audited(t)
	closed, _ := s.restrict(t, admin, plans, true, 200, "")
	yes := true
	want := plans
	want.Restricted, want.UpdatedAt = &yes, closed.UpdatedAt
	want.Permissions = closed.Permissions
	if !reflect.DeepEqual(closed, want) || !closed.UpdatedAt.After(plans.UpdatedAt) || !slices.Contains(closed.Permissions, "membership.assign_roles") {
		t.Errorf("restricted to %+v, want %+v, a later update and the actor still in charge", closed, want)
	}
	requireAudit(t, a, seen, "folder.restrict", "success "+s.w.ID+` {"folder_id": "`+plans.ID+`", "project_id": "`+p.ID+`", "restricted": true, "copied_role_ids": ["`+roles["Admin"].ID+`"]}`)
	kept := append(slices.Clone(held), "sharing-closing-admin "+plans.ID+" Admin")
	s.requireHeld(t, kept...)
	if again, _ := s.restrict(t, admin, closed, true, 200, ""); !reflect.DeepEqual(again, closed) {
		t.Errorf("restricted again to %+v, want %+v as before", again, closed)
	}
	s.requireHeld(t, kept...)
	s.requireTree(t, admin, "CLOSE 2", "  General", "  Outer 1", "    Plans 1", "      Budget")
	s.requireTree(t, insider, "CLOSE 2", "  General", "  Outer 1", "    Plans 1", "      Budget")
	for name, token := range map[string]string{"the owner": s.owner, "a member": member} {
		t.Run(name+" is shut out", func(t *testing.T) {
			s.requireTree(t, token, "CLOSE 1", "  General", "  Outer 0")
			s.node(t, token, closed, 404, "NOT_FOUND")
			s.node(t, token, budget, 404, "NOT_FOUND")
			s.restrict(t, token, closed, false, 404, "NOT_FOUND")
		})
	}

	t.Run("refusals", func(t *testing.T) {
		seen := a.audited(t)
		s.restrict(t, insider, closed, false, 403, "AUTH_FORBIDDEN")
		// Whoever may not restrict it does not learn about another change either.
		s.restrict(t, insider, plans, false, 403, "AUTH_FORBIDDEN")
		s.restrict(t, admin, plans, false, 409, "TREE_CHANGED")
		s.restrict(t, member, outer, true, 403, "AUTH_FORBIDDEN")
		s.restrict(t, a.token, outer, true, 403, "AUTH_FORBIDDEN")
		requireAudit(t, a, seen, "folder.restrict",
			"failure AUTH_FORBIDDEN "+s.w.ID+` {"folder_id": "`+plans.ID+`", "project_id": "`+p.ID+`", "restricted": false}`,
			"failure AUTH_FORBIDDEN "+s.w.ID+` {"folder_id": "`+plans.ID+`", "project_id": "`+p.ID+`", "restricted": false}`,
			"failure TREE_CHANGED "+s.w.ID+` {"folder_id": "`+plans.ID+`", "project_id": "`+p.ID+`", "restricted": false}`,
			"failure AUTH_FORBIDDEN "+s.w.ID+` {"folder_id": "`+outer.ID+`", "project_id": "`+p.ID+`", "restricted": true}`)
		// A list follows the scope it is in.
		s.restrict(t, admin, budget, true, 404, "NOT_FOUND")
		for body, field := range map[string]string{`{"restricted":true}`: "updatedAt", `{"updatedAt":"` + written(closed.UpdatedAt) + `"}`: "restricted"} {
			b, _ := apiHTTP(t, a.base, "PUT", s.path("folders/"+plans.ID+"/restriction"), body, admin, 400, "VALIDATION_FAILED")
			requireField(t, b, field)
		}
		repair := a.state.FailRows(t, "UPDATE", "project_nodes")
		s.restrict(t, admin, outer, true, 500, "INTERNAL_ERROR")
		repair()
		if got, _ := s.node(t, admin, closed, 200, ""); !reflect.DeepEqual(got, closed) {
			t.Errorf("the refusals left %+v, want %+v", got, closed)
		}
		s.requireTree(t, member, "CLOSE 1", "  General", "  Outer 0")
		s.requireHeld(t, kept...)
	})

	t.Run("opening", func(t *testing.T) {
		// The owner would receive list.delete, among others.
		keeperID, keeper := s.member(t, "sharing-closing-keeper")
		s.replace(t, admin, plans.ID, keeperID, []workspaceRole{roles["Member"], s.role(t, "Sharer", all("membership.assign_roles")...)}, nil, 200, "")
		s.restrict(t, keeper, closed, false, 403, "DELEGATION_EXCEEDED")
		s.node(t, s.owner, closed, 404, "NOT_FOUND")

		seen := a.audited(t)
		opened, _ := s.restrict(t, admin, closed, false, 200, "")
		if opened.Restricted == nil || *opened.Restricted {
			t.Errorf("opened to %+v, want it no longer restricted", opened)
		}
		requireAudit(t, a, seen, "folder.restrict", "success "+s.w.ID+` {"folder_id": "`+plans.ID+`", "project_id": "`+p.ID+`", "restricted": false}`)
		if again, _ := s.restrict(t, admin, opened, false, 200, ""); !reflect.DeepEqual(again, opened) {
			t.Errorf("opened again to %+v, want %+v as before", again, opened)
		}
		for _, token := range []string{s.owner, member} {
			s.requireTree(t, token, "CLOSE 2", "  General", "  Outer 1", "    Plans 1", "      Budget")
		}
		s.requireHeld(t, append(slices.Clone(kept), "sharing-closing-keeper "+plans.ID+" Member+Sharer")...)
	})
}

// guestMay is what the preset Guest permits in a project or folder.
var guestMay = []string{"folder.view", "page.view", "page.comment", "comment.create", "work_item.view", "work_item.view_field"}

// velo is a project with two branches, of which one has a restricted folder.
type velo struct {
	team
	p                                                        project
	documentation, guides, handbook, chapters, drafts, ideas node
	development, sprint, backend, endpoints                  node
}

// newVelo has the owner restrict Drafts, where they keep their roles.
func (a identityAdmin) newVelo(t *testing.T, slug string) velo {
	t.Helper()
	v := velo{team: a.newTeam(t, slug)}
	b, _ := apiHTTP(t, a.base, "POST", v.path("projects"), `{"name":"Velocity","identifier":"VELO"}`, v.owner, 201, "")
	v.p = decoded[project](t, b)
	v.documentation = v.folder(t, v.p, "Documentation", "")
	v.guides = v.list(t, v.p, "Guides", v.documentation.ID)
	v.handbook = v.folder(t, v.p, "Handbook", v.documentation.ID)
	v.chapters = v.list(t, v.p, "Chapters", v.handbook.ID)
	v.drafts = v.folder(t, v.p, "Drafts", v.documentation.ID)
	v.ideas = v.list(t, v.p, "Ideas", v.drafts.ID)
	v.development = v.folder(t, v.p, "Development", "")
	v.sprint = v.list(t, v.p, "Sprint", v.development.ID)
	v.backend = v.folder(t, v.p, "Backend", v.development.ID)
	v.endpoints = v.list(t, v.p, "Endpoints", v.backend.ID)
	v.drafts, _ = v.restrict(t, v.owner, v.drafts, true, 200, "")
	return v
}

// requireSees requires that every way to ask gives the same answer about the
// folders and the project: the tree, the address of each, the preview of the user
// and the preview that the owner has of them. The user holds guestMay in those
// named in seen and nothing in the others.
func (v velo) requireSees(t *testing.T, userID, token string, seen ...string) {
	t.Helper()
	b, _ := apiHTTP(t, v.base, "GET", v.path("tree"), "", token, 200, "")
	tree := decoded[workspaceTree](t, b)
	inTree := map[string][]string{}
	for _, p := range tree.Projects {
		if !p.PathOnly {
			inTree[p.ID] = p.Permissions
		}
	}
	for _, n := range tree.Nodes {
		if !n.PathOnly {
			inTree[n.ID] = n.Permissions
		}
	}
	names := func(p preview) []string {
		names := []string{}
		for _, e := range p.Permissions {
			names = append(names, e.Name)
		}
		return names
	}
	for name, scope := range map[string]struct{ kind, id string }{
		"Velocity": {"project", v.p.ID}, "Documentation": {"folder", v.documentation.ID}, "Handbook": {"folder", v.handbook.ID},
		"Drafts": {"folder", v.drafts.ID}, "Development": {"folder", v.development.ID}, "Backend": {"folder", v.backend.ID},
	} {
		address, own := v.path(scope.kind+"s/"+scope.id), v.path(previewPath(userID, scope.kind, scope.id))
		if !slices.Contains(seen, name) {
			if may, found := inTree[scope.id]; found {
				t.Errorf("the tree shows %s with %v, want it hidden", name, may)
			}
			apiHTTP(t, v.base, "GET", address, "", token, 404, "NOT_FOUND")
			apiHTTP(t, v.base, "GET", own, "", token, 404, "NOT_FOUND")
			if got := v.preview(t, v.owner, userID, scope.kind, scope.id); got.DecidingScope != nil || len(got.Permissions) != 0 {
				t.Errorf("the owner previews %+v in %s, want nothing", got, name)
			}
			continue
		}
		read, _ := apiHTTP(t, v.base, "GET", address, "", token, 200, "")
		for way, got := range map[string][]string{"tree": inTree[scope.id], "address": decoded[node](t, read).Permissions,
			"own preview": names(v.preview(t, token, userID, scope.kind, scope.id)), "preview of the owner": names(v.preview(t, v.owner, userID, scope.kind, scope.id))} {
			if !slices.Equal(got, guestMay) {
				t.Errorf("the %s permits %v in %s, want %v", way, got, name, guestMay)
			}
		}
	}
}

// requireDocumentationOnly requires that the owner of token, whose only role is at
// Documentation, finds nothing else of the project.
func (v velo) requireDocumentationOnly(t *testing.T, userID, token string, others ...string) {
	t.Helper()
	v.requireTree(t, token, append(others, "(project)", "  Documentation 2", "    Guides", "    Handbook 1", "      Chapters")...)
	v.requireSees(t, userID, token, "Documentation", "Handbook")
	tree, _ := apiHTTP(t, v.base, "GET", v.path("tree"), "", token, 200, "")
	_, guides := v.node(t, token, v.guides, 200, "")
	_, chapters := v.node(t, token, v.chapters, 200, "")
	for _, answer := range [][]byte{tree, guides, chapters} {
		for _, secret := range []string{"Velocity", "VELO", "Drafts", v.drafts.ID, "Ideas", v.ideas.ID, "Development", v.development.ID,
			"Sprint", v.sprint.ID, "Backend", v.backend.ID, "Endpoints", v.endpoints.ID} {
			if strings.Contains(string(answer), secret) {
				t.Errorf("the answer %s tells about %s", answer, secret)
			}
		}
	}
	for _, hidden := range []node{v.drafts, v.ideas, v.development, v.sprint, v.backend, v.endpoints} {
		v.node(t, token, hidden, 404, "NOT_FOUND")
	}
	v.requireHidden(t, token, v.p)
	apiHTTP(t, v.base, "GET", v.path("projects/"+v.p.ID+"/lists"), "", token, 404, "NOT_FOUND")
}

// requireLists requires these lists of the project, and no other in the total.
func (v velo) requireLists(t *testing.T, token string, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, v.base, "GET", v.path("projects/"+v.p.ID+"/lists"), "", token, 200, "")
	page := decoded[pageOf[node]](t, b)
	got := []string{}
	for _, n := range page.Items {
		got = append(got, n.Name)
	}
	if page.Total != len(want) || !slices.Equal(got, want) {
		t.Errorf("the project has the lists %q of %d, want %q", got, page.Total, want)
	}
}

func testSharedBranch(t *testing.T, a identityAdmin) {
	v := a.newVelo(t, "sharing-branch")
	side, _ := v.project(t, v.owner, "SIDE", "", 201, "")
	guest := v.roles(t)["Guest"]
	guestID, client := v.member(t, "sharing-branch-client")
	v.assign(t, side.ID, guestID, guest)
	memberID, member := v.member(t, "sharing-branch-member", guest)
	authorID, author := v.member(t, "sharing-branch-author")
	v.requireSees(t, guestID, client)

	// What the assignment would do is what it does.
	proposed := map[string]preview{}
	for name, folder := range map[string]node{"Documentation": v.documentation, "Handbook": v.handbook, "Drafts": v.drafts, "Development": v.development} {
		proposed[folder.ID] = v.propose(t, guestID, "folder", folder.ID, v.documentation.ID, guest)
		if name == "Documentation" || name == "Handbook" {
			requirePreview(t, proposed[folder.ID], "folder", v.documentation.ID, "Guest", "folder.view ALL ALLOWED", "page.view ALL ALLOWED", "page.comment ALL ALLOWED",
				"comment.create ALL ALLOWED", "work_item.view ALL ALLOWED", "work_item.view_field ALL ALLOWED")
		} else {
			requirePreview(t, proposed[folder.ID], "", "", "")
		}
	}
	v.requireSees(t, guestID, client)
	v.assign(t, v.documentation.ID, guestID, guest)
	for id, want := range proposed {
		if got := v.preview(t, v.owner, guestID, "folder", id); jsonOf(got) != jsonOf(want) {
			t.Errorf("after the assignment the preview is %+v, want %+v as proposed", got, want)
		}
	}
	v.requireDocumentationOnly(t, guestID, client, "SIDE 1", "  General")
	if got := v.projects(t, client); !slices.Equal(got, []string{"SIDE"}) {
		t.Errorf("the client sees the projects %v, want SIDE alone", got)
	}

	t.Run("a role in the whole workspace", func(t *testing.T) {
		v.requireTree(t, member, "SIDE 1", "  General", "VELO 5", "  General", "  Documentation 2", "    Guides", "    Handbook 1", "      Chapters",
			"  Development 2", "    Sprint", "    Backend 1", "      Endpoints")
		v.requireLists(t, member, "General", "Guides", "Chapters", "Sprint", "Endpoints")
		v.requireSees(t, memberID, member, "Velocity", "Documentation", "Handbook", "Development", "Backend")
		v.node(t, member, v.ideas, 404, "NOT_FOUND")
	})
	t.Run("a role in the restricted folder", func(t *testing.T) {
		v.assign(t, v.drafts.ID, authorID, guest)
		v.requireTree(t, author, "(project)", "  (folder)", "    Drafts 1", "      Ideas")
		v.requireSees(t, authorID, author, "Drafts")
		if ideas, _ := v.node(t, author, v.ideas, 200, ""); ideas.place() != "(project) / (folder) / Drafts / Ideas" {
			t.Errorf("Ideas is at %s, want two paths above Drafts", ideas.place())
		}
	})
	t.Run("whoever restricted it", func(t *testing.T) {
		v.requireTree(t, v.owner, "SIDE 1", "  General", "VELO 6", "  General", "  Documentation 3", "    Guides", "    Handbook 1", "      Chapters",
			"    Drafts 1", "      Ideas", "  Development 2", "    Sprint", "    Backend 1", "      Endpoints")
		v.requireLists(t, v.owner, "General", "Guides", "Chapters", "Ideas", "Sprint", "Endpoints")
	})
	t.Run("the end of the assignment", func(t *testing.T) {
		// The same session has just read the tree.
		v.requireDocumentationOnly(t, guestID, client, "SIDE 1", "  General")
		v.replace(t, v.owner, v.documentation.ID, guestID, nil, []workspaceRole{guest}, 200, "")
		v.requireTree(t, client, "SIDE 1", "  General")
		v.node(t, client, v.guides, 404, "NOT_FOUND")
		v.requireSees(t, guestID, client)
		v.requireSees(t, authorID, author, "Drafts")
		v.requireHeld(t, "sharing-branch "+v.w.ID+" Owner", "sharing-branch "+v.drafts.ID+" Owner", "sharing-branch-client "+side.ID+" Guest",
			"sharing-branch-member "+v.w.ID+" Guest", "sharing-branch-author "+v.drafts.ID+" Guest")
	})
}

func testInvitedToBranch(t *testing.T, a identityAdmin) {
	v := a.newVelo(t, "sharing-inviting")
	id := a.create(t, "sharing-invited").ID
	token := a.signIn(t, "sharing-invited").AccessToken
	sent := v.confer(t, v.owner, "sharing-invited", 201, "", conferred{v.documentation.ID, []workspaceRole{v.roles(t)["Guest"]}})
	if got := sent.confers(); !slices.Equal(got, []string{"folder " + v.documentation.ID + " Guest"}) {
		t.Errorf("the invitation confers %q, want Guest at Documentation alone", got)
	}
	apiHTTP(t, a.base, "GET", v.path("tree"), "", token, 404, "NOT_FOUND")
	a.accept(t, token, sent.ID, 200, "")
	v.requireDocumentationOnly(t, id, token)
}

// testMovedPastRestriction moves a folder below a restricted one and back.
func testMovedPastRestriction(t *testing.T, a identityAdmin) {
	v := a.newVelo(t, "sharing-moving")
	roles := v.roles(t)
	readerID, reader := v.member(t, "sharing-moving-reader")
	v.assign(t, v.p.ID, readerID, roles["Guest"])
	v.assign(t, v.development.ID, readerID, roles["Member"])
	holderID, holder := v.member(t, "sharing-moving-holder")
	v.assign(t, v.handbook.ID, holderID, roles["Guest"])
	v.assign(t, v.backend.ID, holderID, roles["Member"])
	held := []string{"sharing-moving " + v.w.ID + " Owner", "sharing-moving " + v.drafts.ID + " Owner",
		"sharing-moving-reader " + v.p.ID + " Guest", "sharing-moving-reader " + v.development.ID + " Member",
		"sharing-moving-holder " + v.handbook.ID + " Guest", "sharing-moving-holder " + v.backend.ID + " Member"}
	open := []string{"VELO 5", "  General", "  Documentation 2", "    Guides", "    Handbook 1", "      Chapters",
		"  Development 2", "    Sprint", "    Backend 1", "      Endpoints"}
	v.requireTree(t, reader, open...)
	v.requireTree(t, holder, "(project)", "  (folder)", "    Handbook 1", "      Chapters", "  (folder)", "    Backend 1", "      Endpoints")

	moved, _ := v.move(t, v.owner, v.handbook, v.drafts.ID, "", 200, "")
	v.requireTree(t, reader, "VELO 4", "  General", "  Documentation 1", "    Guides", "  Development 2", "    Sprint", "    Backend 1", "      Endpoints")
	v.requireLists(t, reader, "General", "Guides", "Sprint", "Endpoints")
	v.node(t, reader, v.handbook, 404, "NOT_FOUND")
	v.node(t, reader, v.chapters, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", v.path(previewPath(readerID, "folder", v.handbook.ID)), "", reader, 404, "NOT_FOUND")
	requirePreview(t, v.preview(t, v.owner, readerID, "folder", v.handbook.ID), "", "", "")
	v.requireTree(t, holder, "(project)", "  (folder)", "    (folder)", "      Handbook 1", "        Chapters", "  (folder)", "    Backend 1", "      Endpoints")
	v.node(t, holder, v.chapters, 200, "")
	v.requireHeld(t, slices.Clone(held)...)

	v.move(t, v.owner, moved, v.documentation.ID, "", 200, "")
	v.requireTree(t, reader, open...)
	v.node(t, reader, v.chapters, 200, "")
	v.requireTree(t, holder, "(project)", "  (folder)", "    Handbook 1", "      Chapters", "  (folder)", "    Backend 1", "      Endpoints")
	v.requireHeld(t, slices.Clone(held)...)
}

// testSharingRaces makes the end of an access meet a change by the person who
// loses it. The first of both takes effect wholly.
func testSharingRaces(t *testing.T, a identityAdmin) {
	v := a.newVelo(t, "sharing-racing")
	member := v.roles(t)["Member"]
	editorID, editor := v.member(t, "sharing-racing-editor")
	rename := func(n node, name string, want int) call {
		return call{method: "PATCH", path: v.path("lists/" + n.ID), body: `{"updatedAt":"` + written(n.UpdatedAt) + `","name":"` + name + `"}`, token: editor, want: want}
	}
	revoke := call{method: "PUT", path: v.path("scopes/" + v.documentation.ID + "/assignments/" + editorID),
		body: assignmentBody(nil, []workspaceRole{member}), token: v.owner, want: 200}
	requireName := func(t *testing.T, n node, want string) {
		t.Helper()
		read, _ := v.node(t, v.owner, n, 200, "")
		if read.Name != want {
			t.Errorf("the list is called %s, want %s", read.Name, want)
		}
	}

	t.Run("a revocation first", func(t *testing.T) {
		v.assign(t, v.documentation.ID, editorID, member)
		a.together(t, a.state.HoldRow(t, "workspaces", v.w.ID), revoke, rename(v.guides, "Late", 404))
		requireName(t, v.guides, "Guides")
	})
	t.Run("a change first", func(t *testing.T) {
		v.assign(t, v.documentation.ID, editorID, member)
		a.together(t, a.state.HoldRow(t, "workspaces", v.w.ID), rename(v.guides, "Early", 200), revoke)
		requireName(t, v.guides, "Early")
		v.requireTree(t, editor)
	})
	v.assign(t, v.p.ID, editorID, member)
	restrict := func(n node) call {
		return call{method: "PUT", path: v.path("folders/" + n.ID + "/restriction"), body: restrictionBody(n, true), token: v.owner, want: 200}
	}
	t.Run("a restriction first", func(t *testing.T) {
		a.together(t, a.state.HoldRow(t, "workspaces", v.w.ID), restrict(v.handbook), rename(v.chapters, "Late", 404))
		requireName(t, v.chapters, "Chapters")
	})
	t.Run("a change before the restriction", func(t *testing.T) {
		a.together(t, a.state.HoldRow(t, "workspaces", v.w.ID), rename(v.endpoints, "Early", 200), restrict(v.backend))
		requireName(t, v.endpoints, "Early")
		v.node(t, editor, v.endpoints, 404, "NOT_FOUND")
	})
}
