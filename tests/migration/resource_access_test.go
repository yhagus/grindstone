package migration_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fixtureRoute is below every operation on fixture items.
const fixtureRoute = "/api/v1/fixture/"

// TestResourceFixtureStaysInTests searches every shipped command for the
// operations on fixture items. The Dockerfile builds the same packages.
func TestResourceFixtureStaysInTests(t *testing.T) {
	t.Chdir("../..")
	build := func(args ...string) string {
		t.Helper()
		dir := t.TempDir()
		args = append([]string{"build", "-trimpath", "-ldflags=-s -w", "-o", dir + "/"}, args...)
		if out, err := exec.CommandContext(t.Context(), "go", args...).CombinedOutput(); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, out)
		}
		return dir
	}
	holdsFixture := func(binary string) bool {
		t.Helper()
		content, err := os.ReadFile(binary)
		if err != nil {
			t.Fatal(err)
		}
		return bytes.Contains(content, []byte(fixtureRoute))
	}
	shipped := build("./cmd/...")
	for _, name := range []string{"server", "migrate", "seed", "setup", "storage", "queue", "healthcheck"} {
		if holdsFixture(filepath.Join(shipped, name)) {
			t.Errorf("the command %s contains the operations on fixture items", name)
		}
	}
	// The same search finds the fixture where it is.
	if !holdsFixture(filepath.Join(build("-tags", "resourcefixture", "./cmd/server"), "server")) {
		t.Error("the search does not find the fixture in the server that contains it")
	}
}

// testResourceAccess compares previews of work items with what the operations of
// the fixture build answer.
func testResourceAccess(t *testing.T) {
	addr, _, _ := startTaggedServer(t, "resourcefixture", generousLimits...)
	a := newRoleAdmin(t, addr)
	a.state.CreateFixtureItems(t)
	t.Run("the nearest assignment decides", func(t *testing.T) { testItemResolution(t, a) })
	t.Run("conditions", func(t *testing.T) { testItemConditions(t, a) })
	t.Run("Developer and QA", func(t *testing.T) { testCombinedRoles(t, a) })
	t.Run("a change of several parts", func(t *testing.T) { testCombinedChange(t, a) })
	t.Run("stored sub-items", func(t *testing.T) { testStoredSubItems(t, a) })
	t.Run("undeclared actions", func(t *testing.T) { testUndeclaredActions(t, a) })
	t.Run("another identity", func(t *testing.T) { testItemIdentity(t, a) })
	t.Run("another scope", func(t *testing.T) { testMovedItem(t, a) })
	t.Run("the limit of the owner", func(t *testing.T) { testOwnerLimit(t, a) })
	t.Run("who may ask", func(t *testing.T) { testItemPreviewAuthority(t, a) })
	t.Run("navigation", func(t *testing.T) { testNavigation(t, a) })
	t.Run("a collection", func(t *testing.T) { testItemCollection(t, a) })
	t.Run("hidden fields", func(t *testing.T) { testHiddenFields(t, a) })
	t.Run("a collection and the preview", func(t *testing.T) { testCollectionAgrees(t, a) })
	t.Run("one moment", func(t *testing.T) { testCollectionMoment(t, a) })
	t.Run("items in the Trash", func(t *testing.T) { testTrashedItems(t, a) })
	t.Run("events of a change", func(t *testing.T) { testChangeEvents(t, a) })
	t.Run("reductions", func(t *testing.T) { testReductions(t, a) })
	t.Run("a change against a revocation", func(t *testing.T) { testRevocationRaces(t, a) })
	t.Run("a background change", func(t *testing.T) { testBackgroundChange(t, a) })
}

// grant is one grant of a work item permission.
func grant(permission, condition, target string) roleGrant {
	return roleGrant{Permission: "work_item." + permission, Condition: condition, Target: target}
}

// itemRole adds a role for fixture items. Their statuses, such as "pending", are of no
// workflow, so no operation grants a transition between them. itemRole stores these
// grants itself.
func (s team) itemRole(t *testing.T, name string, grants ...roleGrant) workspaceRole {
	t.Helper()
	var others, transitions []roleGrant
	for _, g := range grants {
		if g.Permission == "work_item.transition" {
			transitions = append(transitions, g)
		} else {
			others = append(others, g)
		}
	}
	added := s.role(t, name, others...)
	for _, g := range transitions {
		s.state.AddGrant(t, added.ID, g.Permission, g.Condition, g.Target)
	}
	return s.roles(t)[name]
}

func (s team) itemPath(id string) string { return "fixture/workspaces/" + s.w.ID + "/items/" + id }

// probe is one request for an item and the permission that it needs, written as
// preview.list writes it.
type probe struct {
	permission, target string
	from, body         string
	// after is what the item holds once the request succeeded.
	after string
}

var probes = []probe{
	{"work_item.view", "", "pending", "", "Untouched 1 pending"},
	{"work_item.edit_field", "title", "pending", `{"title":"Changed"}`, "Changed 1 pending"},
	{"work_item.edit_field", "estimate", "pending", `{"estimate":8}`, "Untouched 8 pending"},
	{"work_item.edit_relationships", "", "pending", `{"relatedIds":["` + unknownID + `"]}`, "Untouched 1 pending relationship"},
	{"work_item.edit_sub_items", "", "pending", `{"subItemIds":["` + unknownID + `"]}`, "Untouched 1 pending sub_item"},
	{"work_item.transition", "pending:ready", "pending", `{"status":"ready"}`, "Untouched 1 ready"},
	{"work_item.transition", "ready:pending", "ready", `{"status":"pending"}`, "Untouched 1 pending"},
	{"work_item.transition", "ready:done", "ready", `{"status":"done"}`, "Untouched 1 done"},
	{"work_item.transition", "pending:done", "pending", `{"status":"done"}`, "Untouched 1 done"},
}

func (p probe) name() string {
	return strings.TrimSuffix(strings.TrimPrefix(p.permission, "work_item.")+" "+p.target, " ")
}

// permits reports whether the preview shows the action of p as allowed.
func (p preview) permits(action probe) bool {
	for _, e := range p.Permissions {
		if e.Name == action.permission && e.State == "ALLOWED" && (e.Target == "" || e.Target == action.target) {
			return true
		}
	}
	return false
}

// requireAccess requires that the user may take exactly the actions want on the
// item, each named as in probe.name, by the preview and by the operations. An
// item that they may not view answers as if it did not exist.
func (s team) requireAccess(t *testing.T, userID, token, itemID string, want ...string) {
	t.Helper()
	p := s.preview(t, s.owner, userID, "work_item", itemID)
	for _, e := range p.Permissions {
		if e.State != "ALLOWED" {
			t.Errorf("the preview of an item shows %s as %s", e.Name, e.State)
		}
	}
	var known []string
	for _, action := range probes {
		known = append(known, action.name())
		allowed := slices.Contains(want, action.name())
		if got := p.permits(action); got != allowed {
			t.Errorf("preview allows %s = %t, want %t", action.name(), got, allowed)
		}
		s.state.ResetFixtureItem(t, itemID, action.from)
		method, status, content := "PATCH", 404, "Untouched 1 "+action.from
		if slices.Contains(want, "view") {
			status = 403
		}
		if action.body == "" {
			method = "GET"
		}
		if allowed {
			status, content = 200, action.after
		}
		got, _, err := tryHTTP(t.Context(), s.base, method, s.itemPath(itemID), action.body, token)
		if got != status {
			t.Errorf("%s answers %d, want %d: %v", action.name(), got, status, err)
		}
		if stored := s.state.FixtureItem(t, itemID); stored != content {
			t.Errorf("after %s the item is %q, want %q", action.name(), stored, content)
		}
	}
	for _, name := range want {
		if !slices.Contains(known, name) {
			t.Fatalf("no request shows %q", name)
		}
	}
}

// newItemTeam returns a team whose owner holds every grant that these tests hand
// out, so that delegation never stands in the way.
func (a identityAdmin) newItemTeam(t *testing.T, slug string) team {
	t.Helper()
	s := a.newTeam(t, slug)
	owner := s.roles(t)["Owner"]
	flow := s.itemRole(t, "Flow", grant("transition", "ALL", "pending:ready"), grant("transition", "ALL", "ready:pending"), grant("transition", "ALL", "ready:done"))
	s.replace(t, s.owner, s.w.ID, s.w.OwnerID, []workspaceRole{owner, flow}, []workspaceRole{owner}, 200, "")
	return s
}

func testItemResolution(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "resolving-items")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	outer := a.state.InsertScope(t, s.w.ID, project, "folder", false)
	folder := a.state.InsertScope(t, s.w.ID, outer, "folder", false)
	editor := s.role(t, "Title editor", grant("view", "ALL", ""), grant("edit_field", "ALL", "title"))
	mover := s.itemRole(t, "Mover", grant("transition", "ALL", "pending:ready"))
	linker := s.role(t, "Linker", grant("edit_relationships", "ALL", ""))
	parent := s.role(t, "Parent", grant("edit_sub_items", "ALL", ""))
	estimator := s.role(t, "Estimator", grant("edit_field", "ALL", "estimate"))
	id, token := s.member(t, "resolving-item", editor)
	item := a.state.InsertFixtureItem(t, s.w.ID, folder, s.w.OwnerID)
	decidedBy := func(t *testing.T, kind, scope, roles string) {
		t.Helper()
		p := s.preview(t, s.owner, id, "work_item", item)
		if p.DecidingScope == nil || p.DecidingScope.ID != scope || p.DecidingScope.Kind != kind {
			t.Errorf("decided by %+v, want the %s %s", p.DecidingScope, kind, scope)
		}
		var names []string
		for _, r := range p.Roles {
			names = append(names, r.Name)
		}
		if got := strings.Join(names, ","); got != roles {
			t.Errorf("decided by the roles %q, want %q", got, roles)
		}
	}

	t.Run("the workspace without anything nearer", func(t *testing.T) {
		s.requireAccess(t, id, token, item, "view", "edit_field title")
		decidedBy(t, "workspace", s.w.ID, "Title editor")
	})
	t.Run("the project before the workspace", func(t *testing.T) {
		s.assign(t, project, id, estimator)
		s.requireAccess(t, id, token, item, "edit_field estimate")
		decidedBy(t, "project", project, "Estimator")
	})
	t.Run("an ancestor before the project", func(t *testing.T) {
		s.assign(t, outer, id, parent)
		s.requireAccess(t, id, token, item, "edit_sub_items")
		decidedBy(t, "folder", outer, "Parent")
	})
	t.Run("the containing folder before its ancestors", func(t *testing.T) {
		s.assign(t, folder, id, mover)
		s.requireAccess(t, id, token, item, "transition pending:ready")
		decidedBy(t, "folder", folder, "Mover")
	})
	t.Run("a second role of the same scope adds only its own grants", func(t *testing.T) {
		s.replace(t, s.owner, folder, id, []workspaceRole{mover, linker}, []workspaceRole{mover}, 200, "")
		s.requireAccess(t, id, token, item, "transition pending:ready", "edit_relationships")
		decidedBy(t, "folder", folder, "Linker,Mover")
	})
	t.Run("a restricted folder ends the search", func(t *testing.T) {
		restricted := a.state.InsertScope(t, s.w.ID, folder, "folder", true)
		inside := a.state.InsertScope(t, s.w.ID, restricted, "folder", false)
		a.state.AssignRole(t, s.w.ID, restricted, s.w.OwnerID, s.roles(t)["Owner"].ID)
		hidden := a.state.InsertFixtureItem(t, s.w.ID, inside, id, id)
		s.requireAccess(t, id, token, hidden)
		if p := s.preview(t, s.owner, id, "work_item", hidden); p.DecidingScope != nil || len(p.Roles) != 0 || len(p.Permissions) != 0 {
			t.Errorf("preview = %+v, want nothing to decide", p)
		}
		// An assignment at the restricted folder itself still counts.
		a.state.AssignRole(t, s.w.ID, restricted, id, editor.ID)
		s.requireAccess(t, id, token, hidden, "view", "edit_field title")
	})
}

func testItemConditions(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "conditional-items")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	id, token := s.member(t, "conditional-item",
		s.role(t, "Everywhere", grant("view", "ALL", ""), grant("edit_relationships", "ALL", "")),
		s.role(t, "Creator", grant("edit_field", "CREATED_BY_ME", "title"), grant("edit_sub_items", "CREATED_BY_ME", "")),
		s.itemRole(t, "Assignee", grant("transition", "ASSIGNED_TO_ME", "pending:ready"), grant("edit_sub_items", "ASSIGNED_TO_ME", "")))
	other := s.w.OwnerID
	for _, c := range []struct {
		name, item string
		want       []string
	}{
		{"neither", a.state.InsertFixtureItem(t, s.w.ID, project, other, other), nil},
		{"created", a.state.InsertFixtureItem(t, s.w.ID, project, id, other), []string{"edit_field title", "edit_sub_items"}},
		{"assigned", a.state.InsertFixtureItem(t, s.w.ID, project, other, other, id), []string{"transition pending:ready", "edit_sub_items"}},
		{"both", a.state.InsertFixtureItem(t, s.w.ID, project, id, id), []string{"edit_field title", "transition pending:ready", "edit_sub_items"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s.requireAccess(t, id, token, c.item, append(c.want, "view", "edit_relationships")...)
		})
	}
	t.Run("the preview names the conditions that hold", func(t *testing.T) {
		item := a.state.InsertFixtureItem(t, s.w.ID, project, id)
		want := []string{"work_item.view ALL ALLOWED", "work_item.edit_field=title CREATED_BY_ME ALLOWED",
			"work_item.edit_relationships ALL ALLOWED", "work_item.edit_sub_items CREATED_BY_ME ALLOWED"}
		if got := s.preview(t, token, id, "work_item", item).list(); !slices.Equal(got, want) {
			t.Errorf("preview of the item permits %q, want %q", got, want)
		}
		want = []string{"work_item.view ALL ALLOWED", "work_item.edit_field=title CREATED_BY_ME CONDITIONAL",
			"work_item.edit_relationships ALL ALLOWED", "work_item.edit_sub_items CREATED_BY_ME+ASSIGNED_TO_ME CONDITIONAL",
			"work_item.transition=pending:ready ASSIGNED_TO_ME CONDITIONAL"}
		if got := s.preview(t, token, id, "project", project).list(); !slices.Equal(got, want) {
			t.Errorf("preview of the project permits %q, want %q", got, want)
		}
	})
	t.Run("one condition alone", func(t *testing.T) {
		only, onlyToken := s.member(t, "conditional-viewer", s.role(t, "Own work", grant("view", "ASSIGNED_TO_ME", "")))
		s.requireAccess(t, only, onlyToken, a.state.InsertFixtureItem(t, s.w.ID, project, other, only), "view")
		s.requireAccess(t, only, onlyToken, a.state.InsertFixtureItem(t, s.w.ID, project, only, other))
	})
}

func testCombinedRoles(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "combining")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	elsewhere := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	developer := s.itemRole(t, "Developer", grant("view", "ALL", ""), grant("transition", "ASSIGNED_TO_ME", "pending:ready"))
	qa := s.itemRole(t, "QA", grant("view", "ALL", ""), grant("transition", "ALL", "ready:done"), grant("edit_field", "ALL", "estimate"))
	id, token := s.member(t, "combined", s.roles(t)["Member"])
	assigned := a.state.InsertFixtureItem(t, s.w.ID, project, s.w.OwnerID, id)
	unassigned := a.state.InsertFixtureItem(t, s.w.ID, project, id)
	outside := a.state.InsertFixtureItem(t, s.w.ID, elsewhere, s.w.OwnerID)

	s.assign(t, project, id, developer)
	s.requireAccess(t, id, token, assigned, "view", "transition pending:ready")
	s.requireAccess(t, id, token, unassigned, "view")
	s.replace(t, s.owner, project, id, []workspaceRole{developer, qa}, []workspaceRole{developer}, 200, "")
	s.requireAccess(t, id, token, assigned, "view", "transition pending:ready", "transition ready:done", "edit_field estimate")
	s.requireAccess(t, id, token, unassigned, "view", "transition ready:done", "edit_field estimate")
	// The other project keeps the rules of the workspace.
	s.requireAccess(t, id, token, outside, "view", "edit_field title", "edit_field estimate", "edit_relationships", "edit_sub_items")
}

func testCombinedChange(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "changing-together")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	mover := s.itemRole(t, "Mover", grant("transition", "ALL", "pending:ready"), grant("edit_sub_items", "ASSIGNED_TO_ME", ""))
	editor := s.role(t, "Editor", grant("edit_field", "ALL", "title"), grant("edit_relationships", "ALL", ""))
	id, token := s.member(t, "changing-member", mover)
	item := a.state.InsertFixtureItem(t, s.w.ID, project, s.w.OwnerID)
	change := func(body string, status int, want string) {
		t.Helper()
		code := map[int]string{403: "AUTH_FORBIDDEN", 404: "NOT_FOUND"}[status]
		a.state.ResetFixtureItem(t, item, "pending")
		apiHTTP(t, a.base, "PATCH", s.itemPath(item), body, token, status, code)
		if got := a.state.FixtureItem(t, item); got != want {
			t.Errorf("after %s the item is %q, want %q", body, got, want)
		}
	}
	link := `["` + unknownID + `"]`
	change(`{"status":"ready"}`, 200, "Untouched 1 ready")
	// One permitted part shows that the item exists, so the refusal of the other
	// one may say so too. Without any it stays hidden.
	change(`{"title":"Changed"}`, 404, "Untouched 1 pending")
	change(`{}`, 404, "Untouched 1 pending")
	change(`{"status":"ready","title":"Changed"}`, 403, "Untouched 1 pending")
	change(`{"status":"ready","relatedIds":`+link+`}`, 403, "Untouched 1 pending")
	change(`{"status":"ready","subItemIds":`+link+`}`, 403, "Untouched 1 pending")
	s.replace(t, s.owner, s.w.ID, id, []workspaceRole{mover, editor}, []workspaceRole{mover}, 200, "")
	change(`{"status":"ready","title":"Changed","relatedIds":`+link+`}`, 200, "Changed 1 ready relationship")
	change(`{"status":"ready","title":"Changed","estimate":8}`, 403, "Untouched 1 pending")
	change(`{"status":"done","title":"Changed"}`, 403, "Untouched 1 pending")
	// Naming the status that the item has is no transition.
	change(`{"status":"pending","title":"Changed"}`, 200, "Changed 1 pending")

	t.Run("a failure midway", func(t *testing.T) {
		repair := a.state.FailRows(t, "INSERT", "fixture_item_links")
		change(`{"status":"ready","title":"Changed","relatedIds":`+link+`}`, 500, "Untouched 1 pending")
		repair()
	})
}

func testUndeclaredActions(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "undeclared")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	item := a.state.InsertFixtureItem(t, s.w.ID, project, s.w.OwnerID, s.w.OwnerID)
	// The owner holds every grant there is. Nobody granted pending:done.
	s.requireAccess(t, s.w.OwnerID, s.owner, item, "view", "edit_field title", "edit_field estimate", "edit_relationships", "edit_sub_items",
		"transition pending:ready", "transition ready:pending", "transition ready:done")
	a.state.ResetFixtureItem(t, item, "pending")
	for name, call := range map[string][2]string{
		"a status that no workflow has": {"PATCH", `{"status":"nowhere"}`},
		"a change of nothing":           {"PATCH", `{}`},
		"an operation without a policy": {"DELETE", ""},
	} {
		t.Run(name, func(t *testing.T) {
			apiHTTP(t, a.base, call[0], s.itemPath(item), call[1], s.owner, 403, "AUTH_FORBIDDEN")
			if got := a.state.FixtureItem(t, item); got != "Untouched 1 pending" {
				t.Errorf("the item is %q, want it untouched", got)
			}
		})
	}
	t.Run("a member without any role", func(t *testing.T) {
		id, token := s.member(t, "undeclared-member")
		s.requireAccess(t, id, token, a.state.InsertFixtureItem(t, s.w.ID, project, id, id))
	})
}

func testItemIdentity(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "item-identity")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	both := a.dual(t, "item-identity-both")
	a.state.AddMember(t, s.w.ID, both.ID)
	s.assign(t, s.w.ID, both.ID, s.role(t, "Editor", grant("view", "ALL", ""), grant("edit_field", "ALL", "title")))
	item := a.state.InsertFixtureItem(t, s.w.ID, project, both.ID)
	choose := func(identity string) string {
		t.Helper()
		token := a.signIn(t, "item-identity-both").AccessToken
		b, _ := authHTTP(t, a.base, "POST", "identity", `{"identityType":"`+identity+`"}`, token, 200, "")
		return decoded[signedIn](t, b).AccessToken
	}
	staff := choose("staff")
	s.requireAccess(t, both.ID, staff, item, "view", "edit_field title")
	a.state.ResetFixtureItem(t, item, "pending")

	administrator := choose("administrator")
	apiHTTP(t, a.base, "GET", s.itemPath(item), "", administrator, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "PATCH", s.itemPath(item), `{"title":"Changed"}`, administrator, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", s.path(previewPath(both.ID, "work_item", item)), "", administrator, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", s.itemPath(item), "", staff, 200, "")

	a.state.SetIdentityEnabled(t, both.ID, "staff", false)
	if got := s.preview(t, s.owner, both.ID, "work_item", item); got.DecidingScope != nil || len(got.Permissions) != 0 {
		t.Errorf("preview without Staff = %+v, want nothing allowed", got)
	}
	if status, _, err := tryHTTP(t.Context(), a.base, "PATCH", s.itemPath(item), `{"title":"Changed"}`, staff); status != 401 && status != 403 {
		t.Errorf("changing without Staff = %d, want it refused: %v", status, err)
	}
	if got := a.state.FixtureItem(t, item); got != "Untouched 1 pending" {
		t.Errorf("the item is %q, want it untouched", got)
	}
}

func testMovedItem(t *testing.T, a identityAdmin) {
	s, other := a.newItemTeam(t, "moving-items"), a.newItemTeam(t, "moving-elsewhere")
	left := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	right := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	id, token := s.member(t, "moving-member")
	s.assign(t, left, id, s.role(t, "Editor", grant("view", "ALL", ""), grant("edit_field", "ALL", "title")))
	s.assign(t, right, id, s.role(t, "Viewer", grant("view", "ALL", "")))
	item := a.state.InsertFixtureItem(t, s.w.ID, left, id)
	s.requireAccess(t, id, token, item, "view", "edit_field title")
	a.state.MoveFixtureItem(t, item, right)
	s.requireAccess(t, id, token, item, "view")
	a.state.MoveFixtureItem(t, item, s.w.ID)
	s.requireAccess(t, id, token, item)

	// Nobody reaches the item through another workspace, not even its member.
	a.state.AddMember(t, other.w.ID, id)
	other.assign(t, other.w.ID, id, other.roles(t)["Member"])
	apiHTTP(t, a.base, "GET", other.itemPath(item), "", token, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "PATCH", other.itemPath(item), `{"title":"Changed"}`, token, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", other.path(previewPath(id, "work_item", item)), "", token, 404, "NOT_FOUND")
}

func testItemPreviewAuthority(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "asking-items")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	folder := a.state.InsertScope(t, s.w.ID, project, "folder", false)
	item, above := a.state.InsertFixtureItem(t, s.w.ID, folder, s.w.OwnerID), a.state.InsertFixtureItem(t, s.w.ID, project, s.w.OwnerID)
	id, token := s.member(t, "asked-item", s.roles(t)["Guest"])
	manager, managing := s.member(t, "asking-item-manager")
	s.assign(t, folder, manager, s.role(t, "Manager", all("membership.assign_roles")...))
	ask := func(token, userID, kind, resource string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.path(previewPath(userID, kind, resource)), "", token, status, code)
	}
	ask(managing, id, "work_item", item, 200, "")
	ask(managing, id, "work_item", above, 404, "NOT_FOUND")
	ask(managing, manager, "work_item", above, 404, "NOT_FOUND")
	ask(token, id, "work_item", above, 200, "")
	// A role that shows the project does not show its items.
	folderViewer, viewing := s.member(t, "asking-item-viewer", s.role(t, "Folder viewer", all("folder.view")...))
	ask(viewing, folderViewer, "project", project, 200, "")
	ask(viewing, folderViewer, "work_item", above, 404, "NOT_FOUND")
	ask(token, manager, "work_item", item, 403, "AUTH_FORBIDDEN")
	ask(token, id, "work_item", unknownID, 404, "NOT_FOUND")
	ask(token, id, "work_item", folder, 404, "NOT_FOUND")
	ask(token, id, "folder", item, 404, "NOT_FOUND")
	a.create(t, "asking-item-stranger")
	outside := a.signIn(t, "asking-item-stranger").AccessToken
	ask(outside, id, "work_item", item, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.itemPath(item), "", outside, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "PATCH", s.itemPath(item), `{"title":"Changed"}`, outside, 404, "NOT_FOUND")
}

func testNavigation(t *testing.T, a identityAdmin) {
	s := a.newItemTeam(t, "navigating")
	project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	folder := a.state.InsertScope(t, s.w.ID, project, "folder", false)
	shared := a.state.InsertScope(t, s.w.ID, folder, "folder", false)
	below := a.state.InsertScope(t, s.w.ID, shared, "folder", false)
	restricted := a.state.InsertScope(t, s.w.ID, shared, "folder", true)
	sibling := a.state.InsertScope(t, s.w.ID, folder, "folder", false)
	otherProject := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
	names := map[string]string{"": "", s.w.ID: "workspace", project: "project", folder: "folder", shared: "shared",
		below: "below", restricted: "restricted", sibling: "sibling", otherProject: "other"}
	guest := s.roles(t)["Guest"]
	expect := func(t *testing.T, token string, want ...string) {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", "fixture/workspaces/"+s.w.ID+"/navigation", "", token, 200, "")
		got := []string{}
		for _, scope := range decoded[[]map[string]any](t, b) {
			if len(scope) != 4 {
				t.Errorf("%v shows more than an ID, a kind and a place", scope)
			}
			seen := names[scope["id"].(string)] + " " + scope["kind"].(string) + " in " + names[scope["parentId"].(string)]
			if scope["pathOnly"].(bool) {
				seen = "past " + seen
			}
			got = append(got, seen)
		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("navigation = %q, want %q", got, want)
		}
	}

	id, token := s.member(t, "navigating-client")
	expect(t, token)
	s.assign(t, shared, id, guest)
	path := []string{"past workspace workspace in ", "past project project in workspace", "past folder folder in project"}
	expect(t, token, append(path, "shared folder in folder", "below folder in shared")...)

	t.Run("a narrower role hides what it does not show", func(t *testing.T) {
		s.assign(t, below, id, s.itemRole(t, "Mover", grant("transition", "ALL", "pending:ready")))
		expect(t, token, append(path, "shared folder in folder")...)
	})
	t.Run("a restricted folder below", func(t *testing.T) {
		a.state.AssignRole(t, s.w.ID, restricted, id, guest.ID)
		expect(t, token, append(path, "shared folder in folder", "restricted folder in shared")...)
	})
	t.Run("a role without a view of everything", func(t *testing.T) {
		_, narrow := s.member(t, "navigating-narrow", s.role(t, "Narrow", append(all("membership.invite"), grant("view", "ASSIGNED_TO_ME", ""))...))
		expect(t, narrow)
	})
	t.Run("the scopes of single visible items", func(t *testing.T) {
		assignee, narrow := s.member(t, "navigating-assignee", s.role(t, "Assignee", grant("view", "ASSIGNED_TO_ME", "")))
		a.state.InsertFixtureItem(t, s.w.ID, shared, assignee, assignee)
		a.state.InsertFixtureItem(t, s.w.ID, otherProject, assignee, s.w.OwnerID)
		a.state.InsertFixtureItem(t, s.w.ID, restricted, assignee, assignee)
		expect(t, narrow, append(path, "past shared folder in folder")...)
	})
	t.Run("the whole workspace", func(t *testing.T) {
		expect(t, s.owner, "workspace workspace in ", "project project in workspace", "folder folder in project", "shared folder in folder",
			"below folder in shared", "sibling folder in folder", "other project in workspace")
	})
	t.Run("the end of the assignment", func(t *testing.T) {
		s.replace(t, s.owner, shared, id, nil, []workspaceRole{guest}, 200, "")
		expect(t, token, append(path, "past shared folder in folder", "restricted folder in shared")...)
	})
	t.Run("a stranger", func(t *testing.T) {
		a.create(t, "navigating-stranger")
		apiHTTP(t, a.base, "GET", "fixture/workspaces/"+s.w.ID+"/navigation", "", a.signIn(t, "navigating-stranger").AccessToken, 404, "NOT_FOUND")
	})
}

// testStoredSubItems submits transitions of an item with a sub-item, which the work items of
// the product do not have yet.
func testStoredSubItems(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "submitting-parents")
	w, edge := s.draw(t, s.release(t, "Delivery"), "Ready to Test", "Done")
	l := s.itemsIn(t, "PARENT", w)
	_, token := s.worker(t, "submitting-parents-developer", w, edge)
	parent, child := a.state.InsertFixtureItem(t, s.w.ID, l.project.ID, s.w.OwnerID), a.state.InsertFixtureItem(t, s.w.ID, l.project.ID, s.w.OwnerID)
	a.state.LinkFixtureItems(t, parent, "sub_item", child)
	place := func(id, status string) {
		t.Helper()
		a.state.PlaceFixtureItem(t, id, l.list.ID, w.status(t, status))
	}
	place(parent, "Ready to Test")
	place(child, "Pending")
	const confirmed = `,"confirmed":true`
	submit := func(members string, status int, code string) []byte {
		t.Helper()
		events := a.state.CountEvents(t, "fixture_item_changed")
		b, _ := apiHTTP(t, a.base, "POST", s.itemPath(parent)+"/transitions", `{"expectedStatusId":"`+edge.FromStatusID+`","statusId":"`+edge.ToStatusID+`"`+members+`}`, token, status, code)
		want := "Untouched 1 " + edge.FromStatusID + " sub_item"
		if status == 200 {
			want, events = "Untouched 1 "+edge.ToStatusID+" sub_item", events+1
		}
		if got := a.state.FixtureItem(t, parent); got != want || a.state.CountEvents(t, "fixture_item_changed") != events {
			t.Errorf("the parent is %q, want %q and an event only for a change", got, want)
		}
		return b
	}
	policy := func(name string) {
		t.Helper()
		w, _ = s.alter(t, s.owner, "PATCH", "", s.reread(t, w), `"childrenPolicy":"`+name+`"`, 200, "")
	}
	unfinished := unmetDetail{"statusId", []string{"Finish all sub-items"}, requirement{Kind: "children_finished"}}
	policy("warn")
	submit("", 409, "TRANSITION_CONFIRMATION_REQUIRED")
	policy("block")
	requireUnmet(t, submit(confirmed, 409, "TRANSITION_REQUIREMENTS_UNMET"), unfinished)
	// The stored sub-item counts, and a cancelled one is finished.
	place(child, "Dropped")
	submit("", 200, "")
	place(parent, "Ready to Test")
	place(child, "Pending")
	policy("warn")
	submit(confirmed, 200, "")
	place(parent, "Ready to Test")
	policy("allow")
	submit("", 200, "")
	place(parent, "Ready to Test")
	// A requirement of finished sub-items holds against the policy and a confirmation.
	w = s.require(t, w, edge, needsChildren)
	unfinished.Requirement = w.Transitions[0].Requirements[0]
	requireUnmet(t, submit(confirmed, 409, "TRANSITION_REQUIREMENTS_UNMET"), unfinished)
	policy("block")
	requireUnmet(t, submit(confirmed, 409, "TRANSITION_REQUIREMENTS_UNMET"), unfinished)
}
