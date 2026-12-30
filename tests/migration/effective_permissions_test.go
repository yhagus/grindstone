package migration_test

import (
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// preview is what a user may do with one resource.
type preview struct {
	UserID, ResourceKind, ResourceID string
	DecidingScope                    *struct{ ID, Kind string }
	Roles                            []struct{ ID, Name string }
	Recovery                         bool
	Permissions                      []struct {
		Name, Target string
		Conditions   []string
		State        string
	}
}

// list describes the permissions, each as name, target, conditions and state.
func (p preview) list() []string {
	list := []string{}
	for _, e := range p.Permissions {
		name := e.Name
		if e.Target != "" {
			name += "=" + e.Target
		}
		list = append(list, name+" "+strings.Join(e.Conditions, "+")+" "+e.State)
	}
	return list
}

func previewPath(userID, kind, resourceID string) string {
	return "members/" + userID + "/effective-permissions?" + url.Values{"resourceKind": {kind}, "resourceId": {resourceID}}.Encode()
}

func (s team) preview(t *testing.T, token, userID, kind, resourceID string) preview {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path(previewPath(userID, kind, resourceID)), "", token, 200, "")
	return decoded[preview](t, b)
}

// requirePreview requires that p was decided at the scope by the roles named in
// roles, and permits exactly want. An empty scope means that nothing decided.
func requirePreview(t *testing.T, p preview, scopeKind, scopeID, roles string, want ...string) {
	t.Helper()
	kind, id := "", ""
	if p.DecidingScope != nil {
		kind, id = p.DecidingScope.Kind, p.DecidingScope.ID
	}
	if kind != scopeKind || id != scopeID {
		t.Errorf("decided by %q %q, want %q %q", kind, id, scopeKind, scopeID)
	}
	var names []string
	for _, r := range p.Roles {
		names = append(names, r.Name)
	}
	if got := strings.Join(names, ","); got != roles {
		t.Errorf("decided by the roles %q, want %q", got, roles)
	}
	if got := p.list(); !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("permits %q, want %q", got, want)
	}
}

// newRoleAdmin returns an administrator of the server at addr.
func newRoleAdmin(t *testing.T, addr string) identityAdmin {
	t.Helper()
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	a := identityAdmin{base: "http://" + addr, state: support.OpenState(t, cfg)}
	admin, _ := a.state.Role(t, "admin")
	user, _ := a.state.Role(t, "user")
	a.adminRole, a.userRole = admin.ID, user.ID
	a.token = signInAs(t, a.base, "admin@example.test", adminPassword).AccessToken
	return a
}

func testEffectivePermissions(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("scopes", func(t *testing.T) { testScopePreview(t, a) })
	t.Run("operations agree", func(t *testing.T) { testPreviewedOperations(t, a) })
	t.Run("the owner", func(t *testing.T) { testOwnerPreview(t, a) })
	t.Run("who may ask", func(t *testing.T) { testPreviewAuthority(t, a) })
	t.Run("unknown resources", func(t *testing.T) { testUnknownPreview(t, a) })
}

func testScopePreview(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "previewing")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	folder := a.state.InsertScope(t, s.w.ID, project, "folder", false)
	restricted := a.state.InsertScope(t, s.w.ID, folder, "folder", true)
	developer, qa := s.role(t, "Developer"), s.role(t, "QA", all("membership.invite", "membership.assign_roles")...)
	id, _ := s.member(t, "previewed", s.roles(t)["Guest"])
	s.assign(t, project, id, developer, qa)
	a.state.AddGrant(t, developer.ID, "work_item.view", "ALL", "")
	a.state.AddGrant(t, developer.ID, "work_item.view", "CREATED_BY_ME", "")
	a.state.AddGrant(t, developer.ID, "work_item.edit_field", "CREATED_BY_ME", "title")
	a.state.AddGrant(t, developer.ID, "work_item.edit_field", "ASSIGNED_TO_ME", "")
	a.state.AddGrant(t, developer.ID, "work_item.transition", "ALL", "pending:ready")

	t.Run("the workspace", func(t *testing.T) {
		p := s.preview(t, s.owner, id, "workspace", s.w.ID)
		if p.UserID != id || p.ResourceKind != "workspace" || p.ResourceID != s.w.ID || p.Recovery {
			t.Errorf("preview = %+v, want it to name the user and the workspace", p)
		}
		requirePreview(t, p, "workspace", s.w.ID, "Guest", "folder.view ALL ALLOWED", "page.view ALL ALLOWED", "page.comment ALL ALLOWED",
			"comment.create ALL ALLOWED", "work_item.view ALL ALLOWED", "work_item.view_field ALL ALLOWED")
	})
	// The two roles combine, without the grants that only the whole workspace
	// can use.
	combined := []string{"membership.assign_roles ALL ALLOWED", "work_item.view ALL+CREATED_BY_ME ALLOWED",
		"work_item.edit_field ASSIGNED_TO_ME CONDITIONAL", "work_item.edit_field=title CREATED_BY_ME+ASSIGNED_TO_ME CONDITIONAL",
		"work_item.transition=pending:ready ALL ALLOWED"}
	for kind, scope := range map[string]string{"project": project, "folder": folder} {
		t.Run("the "+kind, func(t *testing.T) {
			requirePreview(t, s.preview(t, s.owner, id, kind, strings.ToUpper(scope)), "project", project, "Developer,QA", combined...)
		})
	}
	t.Run("a restricted folder", func(t *testing.T) {
		a.state.AssignRole(t, s.w.ID, restricted, s.w.OwnerID, s.roles(t)["Owner"].ID)
		requirePreview(t, s.preview(t, s.owner, id, "folder", restricted), "", "", "")
	})
	t.Run("a role without grants", func(t *testing.T) {
		s.assign(t, folder, id, s.role(t, "Empty"))
		requirePreview(t, s.preview(t, s.owner, id, "folder", folder), "folder", folder, "Empty")
	})
}

// testPreviewedOperations compares the preview with what the operations on
// scopes answer to the same person.
func testPreviewedOperations(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "agreeing")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	folder := a.state.InsertScope(t, s.w.ID, project, "folder", false)
	restricted := a.state.InsertScope(t, s.w.ID, folder, "folder", true)
	a.state.AssignRole(t, s.w.ID, restricted, s.w.OwnerID, s.roles(t)["Owner"].ID)
	inviter := s.role(t, "Inviter", all("membership.invite")...)
	id, token := s.member(t, "agreed", s.role(t, "Manager", all("membership.assign_roles")...))
	// managed names the scopes where the user can assign roles.
	expect := func(t *testing.T, invites bool, managed ...string) {
		t.Helper()
		for scope, kind := range map[string]string{s.w.ID: "workspace", project: "project", folder: "folder", restricted: "folder"} {
			want := []string{}
			if invites && kind == "workspace" {
				want = append(want, "membership.invite ALL ALLOWED")
			}
			if slices.Contains(managed, scope) {
				want = append(want, "membership.assign_roles ALL ALLOWED")
			}
			if len(want) == 0 && kind != "workspace" {
				apiHTTP(t, a.base, "GET", s.path(previewPath(id, kind, scope)), "", token, 404, "NOT_FOUND")
			} else if got := s.preview(t, token, id, kind, scope).list(); !slices.Equal(got, want) {
				t.Errorf("preview of the %s permits %q, want %q", kind, got, want)
			}
			s.requireManages(t, token, scope, slices.Contains(managed, scope))
		}
		status, _, err := tryHTTP(t.Context(), a.base, "POST", s.path("invitations"), `{"email":"agreed-new@people.test"}`, token)
		if want := map[bool]int{true: 201, false: 403}[invites]; err != nil || status != want {
			t.Errorf("inviting = %d, want %d: %v", status, want, err)
		}
	}
	expect(t, false, s.w.ID, project, folder)
	manager := s.roles(t)["Manager"]
	s.assign(t, folder, id, inviter)
	expect(t, false, s.w.ID, project)
	s.replace(t, s.owner, s.w.ID, id, []workspaceRole{inviter}, []workspaceRole{manager}, 200, "")
	expect(t, true)
	s.replace(t, s.owner, folder, id, []workspaceRole{inviter, manager}, []workspaceRole{inviter}, 200, "")
	expect(t, true, folder)
}

func testOwnerPreview(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "recovering-preview")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	owner := s.roles(t)["Owner"]
	s.replace(t, s.owner, s.w.ID, s.w.OwnerID, nil, []workspaceRole{owner}, 200, "")
	p := s.preview(t, s.owner, s.w.OwnerID, "workspace", s.w.ID)
	requirePreview(t, p, "", "", "", "workspace.manage_roles  ALLOWED", "membership.assign_roles  ALLOWED")
	if !p.Recovery {
		t.Error("the preview does not show the recovery of the owner")
	}
	// The recovery does not reach a project.
	apiHTTP(t, a.base, "GET", s.path(previewPath(s.w.OwnerID, "project", project)), "", s.owner, 404, "NOT_FOUND")
	s.requireManages(t, s.owner, s.w.ID, true)
	s.requireManages(t, s.owner, project, false)
}

func testPreviewAuthority(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "preview-authority")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	sibling := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	manager := s.role(t, "Manager", all("membership.assign_roles")...)
	id, token := s.member(t, "asked-about", s.roles(t)["Guest"])
	managerID, managing := s.member(t, "asking-manager")
	s.assign(t, project, managerID, manager)
	ask := func(token, userID, kind, scope string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.path(previewPath(userID, kind, scope)), "", token, status, code)
	}

	ask(managing, id, "project", project, 200, "")
	ask(managing, id, "project", sibling, 404, "NOT_FOUND")
	ask(managing, id, "workspace", s.w.ID, 403, "AUTH_FORBIDDEN")
	// Everybody may ask about themselves, wherever they have a permission.
	ask(token, id, "project", sibling, 200, "")
	ask(token, strings.ToUpper(id), "workspace", s.w.ID, 200, "")
	ask(token, managerID, "project", project, 403, "AUTH_FORBIDDEN")

	stranger := a.create(t, "asking-stranger")
	outside := a.signIn(t, "asking-stranger").AccessToken
	ask(outside, stranger.ID, "workspace", s.w.ID, 404, "NOT_FOUND")
	ask(outside, id, "workspace", s.w.ID, 404, "NOT_FOUND")
	ask(s.owner, stranger.ID, "workspace", s.w.ID, 404, "NOT_FOUND")
	ask(s.owner, unknownID, "workspace", s.w.ID, 404, "NOT_FOUND")
	ask("", id, "workspace", s.w.ID, 401, "AUTH_UNAUTHENTICATED")
	ask(a.token, id, "workspace", s.w.ID, 403, "AUTH_FORBIDDEN")

	t.Run("a disabled Staff identity", func(t *testing.T) {
		a.state.SetIdentityEnabled(t, id, "staff", false)
		requirePreview(t, s.preview(t, s.owner, id, "workspace", s.w.ID), "", "", "")
		a.state.SetIdentityEnabled(t, id, "staff", true)
		if got := s.preview(t, s.owner, id, "workspace", s.w.ID); len(got.Permissions) != 6 {
			t.Errorf("permits %q, want the 6 grants of Guest again", got.list())
		}
	})
	t.Run("a revoked role", func(t *testing.T) {
		s.replace(t, s.owner, project, managerID, nil, []workspaceRole{manager}, 200, "")
		ask(managing, id, "project", project, 404, "NOT_FOUND")
	})
}

func testUnknownPreview(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "locating"), a.newTeam(t, "locating-elsewhere")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	foreign := a.state.InsertScope(t, other.w.ID, other.w.ID, "project", false)
	for name, r := range map[string][2]string{
		"unknown":             {"project", unknownID},
		"of another one":      {"project", foreign},
		"another workspace":   {"workspace", other.w.ID},
		"of another kind":     {"folder", project},
		"a kind to come":      {"work_item", project},
		"not a kind at all":   {"Project", project},
		"a workspace as kind": {"workspace", project},
	} {
		t.Run(name, func(t *testing.T) {
			apiHTTP(t, a.base, "GET", s.path(previewPath(s.w.OwnerID, r[0], r[1])), "", s.owner, 404, "NOT_FOUND")
		})
	}
	for field, query := range map[string]string{
		"resourceId": "resourceKind=project&resourceId=here", "resourceKind": "resourceId=" + project,
	} {
		b, _ := apiHTTP(t, a.base, "GET", s.path("members/"+s.w.OwnerID+"/effective-permissions?"+query), "", s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}
	apiHTTP(t, a.base, "GET", s.path("members/me/effective-permissions?resourceKind=project&resourceId="+project), "", s.owner, 400, "BAD_REQUEST")
	if got := s.preview(t, s.owner, s.w.OwnerID, "project", project); !reflect.DeepEqual(got.list()[:1], []string{"membership.assign_roles ALL ALLOWED"}) {
		t.Errorf("the owner has %q in the project, want the grants of Owner", got.list())
	}
}
