package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

// trashItem is something deleted as those who may restore or purge it see it.
type trashItem struct {
	ID, Kind, ResourceID, Name, ProjectID string
	// Key is that of a work item.
	Key, ProjectName     *string
	DeletedAt, PurgeAt   time.Time
	DeletedBy            *struct{ ID, Name string }
	CanRestore, CanPurge bool
}

// testTrash deletes, restores and purges on a server of its own. Nothing there
// is old enough for the cleanup.
func testTrash(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("a branch", func(t *testing.T) { testTrashedBranch(t, a) })
	t.Run("the former place", func(t *testing.T) { testFormerPlace(t, a) })
	t.Run("a parent in the Trash", func(t *testing.T) { testTrashedParent(t, a) })
	t.Run("current rights", func(t *testing.T) { testRestoreRights(t, a) })
	t.Run("a project", func(t *testing.T) { testTrashedProject(t, a) })
	t.Run("purging", func(t *testing.T) { testPurge(t, a) })
	t.Run("invitations", func(t *testing.T) { testInvitedToTrash(t, a) })
	t.Run("retention", func(t *testing.T) { testTrashSettings(t, a) })
	t.Run("archiving", func(t *testing.T) { testArchiving(t, a) })
	t.Run("races", func(t *testing.T) { testTrashRaces(t, a) })
	t.Run("cleanup", func(t *testing.T) { testTrashCleanup(t, a) })
}

// trash returns what the owner of token finds in the Trash. Its length has to be
// the total.
func (s team) trash(t *testing.T, token string) []trashItem {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("trash?limit=100"), "", token, 200, "")
	page := decoded[pageOf[trashItem]](t, b)
	if page.Total != len(page.Items) {
		t.Errorf("the Trash counts %d items, want its %d", page.Total, len(page.Items))
	}
	return page.Items
}

// requireTrash requires these items in this order, each as its kind, name,
// project and what the owner of token may do with it.
func (s team) requireTrash(t *testing.T, token string, want ...string) {
	t.Helper()
	got := []string{}
	for _, i := range s.trash(t, token) {
		line := i.Kind + " "
		if i.Key != nil {
			line += *i.Key + " "
		}
		line += i.Name + " in "
		if i.ProjectName == nil {
			line += "(project)"
		} else {
			line += *i.ProjectName
		}
		if i.CanRestore {
			line += " restore"
		}
		if i.CanPurge {
			line += " purge"
		}
		got = append(got, line)
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the Trash holds %q, want %q", got, want)
	}
}

// discard deletes a project, folder, list or work_item as the owner of token, and returns the
// ID of the deletion.
func (s team) discard(t *testing.T, token, kind, id string) string {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path(strings.ReplaceAll(kind, "_", "-")+"s/"+id), "", token, 204, "")
	for _, i := range s.trash(t, token) {
		if i.ResourceID == id && i.Kind == kind {
			return i.ID
		}
	}
	t.Fatalf("the Trash lacks the %s %s", kind, id)
	return ""
}

// restore brings a deletion back as the owner of token. body names the parent, or
// is empty for the former one.
func (s team) restore(t *testing.T, token, deletionID, body string, status int, code string) []byte {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("trash/"+deletionID+"/restore"), body, token, status, code)
	return b
}

func (s team) purge(t *testing.T, token, deletionID string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path("trash/"+deletionID), "", token, status, code)
}

func below(parentID string) string { return `{"parentId":"` + parentID + `"}` }

// grove is a project with a folder between two lists. The folder has a list on
// each side of a restricted folder.
type grove struct {
	team
	p                                                      project
	before, plans, alpha, old, drafts, ideas, omega, after node
}

// newGrove has the owner restrict Drafts, where they keep their role.
func (a identityAdmin) newGrove(t *testing.T, slug string) grove {
	t.Helper()
	g := grove{team: a.newTeam(t, slug)}
	b, _ := apiHTTP(t, a.base, "POST", g.path("projects"), `{"name":"Grove","identifier":"GROVE"}`, g.owner, 201, "")
	g.p = decoded[project](t, b)
	g.before = g.list(t, g.p, "Before", "")
	g.plans = g.folder(t, g.p, "Plans", "")
	g.alpha = g.list(t, g.p, "Alpha", g.plans.ID)
	g.old = g.list(t, g.p, "Old", g.plans.ID)
	g.drafts = g.folder(t, g.p, "Drafts", g.plans.ID)
	g.ideas = g.list(t, g.p, "Ideas", g.drafts.ID)
	g.omega = g.list(t, g.p, "Omega", g.plans.ID)
	g.after = g.list(t, g.p, "After", "")
	g.drafts, _ = g.restrict(t, g.owner, g.drafts, true, 200, "")
	return g
}

// The tree of a grove without the list Old, for its owner and for a guest of the
// workspace.
var (
	ownGrove   = []string{"GROVE 6", "  General", "  Before", "  Plans 3", "    Alpha", "    Drafts 1", "      Ideas", "    Omega", "  After"}
	guestGrove = []string{"GROVE 5", "  General", "  Before", "  Plans 2", "    Alpha", "    Omega", "  After"}
)

func testTrashedBranch(t *testing.T, a identityAdmin) {
	g := a.newGrove(t, "trash-branch")
	side, _ := g.project(t, g.owner, "SIDE", "", 201, "")
	aside := g.folder(t, side, "Aside", "")
	guest := g.roles(t)["Guest"]
	memberID, member := g.member(t, "trash-branch-member", guest)
	reviewerID, reviewer := g.member(t, "trash-branch-reviewer")
	g.assign(t, g.drafts.ID, reviewerID, guest)
	held := []string{"trash-branch " + g.w.ID + " Owner", "trash-branch " + g.drafts.ID + " Owner",
		"trash-branch-member " + g.w.ID + " Guest", "trash-branch-reviewer " + g.drafts.ID + " Guest"}
	other := []string{"SIDE 1", "  General", "  Aside 0"}
	pins := pinAll(pin("folder", g.plans.ID), pin("list", g.alpha.ID), pin("list", g.before.ID))
	a.arrange(t, member, g.w.ID, pins, with(t, defaultNavigation, pins))

	old := g.discard(t, g.owner, "list", g.old.ID)
	g.requireTree(t, g.owner, append(slices.Clone(ownGrove), other...)...)
	seen := a.audited(t)
	deleted := time.Now()
	plans := g.discard(t, g.owner, "folder", g.plans.ID)
	requireAudit(t, a, seen, "folder.delete", "success "+g.w.ID+` {"folder_id": "`+g.plans.ID+`", "project_id": "`+g.p.ID+`", "deletion_id": "`+plans+`"}`)

	t.Run("gone everywhere", func(t *testing.T) {
		g.requireTree(t, g.owner, append([]string{"GROVE 3", "  General", "  Before", "  After"}, other...)...)
		g.requireTree(t, member, append([]string{"GROVE 3", "  General", "  Before", "  After"}, other...)...)
		g.requireTree(t, reviewer)
		for _, n := range []node{g.plans, g.alpha, g.old, g.drafts, g.ideas, g.omega} {
			g.node(t, g.owner, n, 404, "NOT_FOUND")
			g.change(t, g.owner, n, `"name":"Found"`, 404, "NOT_FOUND")
			g.move(t, g.owner, n, "", "", 404, "NOT_FOUND")
			apiHTTP(t, a.base, "DELETE", g.path(n.Kind+"s/"+n.ID), "", g.owner, 404, "NOT_FOUND")
		}
		g.node(t, reviewer, g.ideas, 404, "NOT_FOUND")
		g.move(t, g.owner, g.before, g.plans.ID, "", 400, "VALIDATION_FAILED")
		g.add(t, g.owner, "list", g.p.ID, "Lost", g.plans.ID, 400, "VALIDATION_FAILED")
		for _, folder := range []node{g.plans, g.drafts} {
			g.restrict(t, g.owner, folder, false, 404, "NOT_FOUND")
			apiHTTP(t, a.base, "GET", g.path(previewPath(memberID, "folder", folder.ID)), "", g.owner, 404, "NOT_FOUND")
			apiHTTP(t, a.base, "GET", g.path(previewPath(reviewerID, "folder", folder.ID)), "", reviewer, 404, "NOT_FOUND")
			apiHTTP(t, a.base, "GET", g.path("scopes/"+folder.ID+"/assignments"), "", g.owner, 404, "NOT_FOUND")
			g.replace(t, g.owner, folder.ID, memberID, []workspaceRole{guest}, nil, 404, "NOT_FOUND")
			g.confer(t, g.owner, "trash-branch-nobody", 404, "NOT_FOUND", conferred{folder.ID, []workspaceRole{guest}})
		}
		b, _ := apiHTTP(t, a.base, "GET", g.path("projects/"+g.p.ID+"/lists"), "", g.owner, 200, "")
		if page := decoded[pageOf[node]](t, b); page.Total != 3 {
			t.Errorf("the project counts %d lists, want 3", page.Total)
		}
		kept := pinAll(pin("list", g.before.ID))
		a.requireNavigation(t, member, g.w.ID, with(t, defaultNavigation, kept))
		a.refuse(t, member, g.w.ID, pins)
		g.requireHeld(t, slices.Clone(held)...)
	})

	t.Run("listed", func(t *testing.T) {
		g.requireTrash(t, g.owner, "folder Plans in Grove restore purge", "list Old in Grove restore purge")
		g.requireTrash(t, member)
		g.requireTrash(t, reviewer)
		i := g.trash(t, g.owner)[0]
		want := trashItem{ID: plans, Kind: "folder", ResourceID: g.plans.ID, Name: "Plans", ProjectID: g.p.ID, ProjectName: &g.p.Name,
			DeletedAt: i.DeletedAt, PurgeAt: i.DeletedAt.Add(30 * 24 * time.Hour), DeletedBy: i.DeletedBy, CanRestore: true, CanPurge: true}
		if !reflect.DeepEqual(i, want) || i.DeletedBy == nil || i.DeletedBy.ID != g.w.OwnerID || i.DeletedBy.Name != "trash-branch" {
			t.Errorf("the Trash shows %+v, want %+v by the owner", i, want)
		}
		if i.DeletedAt.Before(deleted.Add(-time.Second)) || i.DeletedAt.After(time.Now().Add(time.Second)) {
			t.Errorf("deleted at %v, want about %v", i.DeletedAt, deleted)
		}
		b, _ := apiHTTP(t, a.base, "GET", g.path("trash?page=2&limit=1"), "", g.owner, 200, "")
		if page := decoded[pageOf[trashItem]](t, b); page.Total != 2 || page.Page != 2 || page.Limit != 1 || len(page.Items) != 1 || page.Items[0].ID != old {
			t.Errorf("the second page is %s, want Old alone of 2", b)
		}
	})

	t.Run("restored together", func(t *testing.T) {
		seen := a.audited(t)
		if b := g.restore(t, g.owner, plans, "", 204, ""); len(b) != 0 {
			t.Errorf("the restore answers %s, want nothing", b)
		}
		requireAudit(t, a, seen, "trash.restore", "success "+g.w.ID+` {"folder_id": "`+g.plans.ID+`", "project_id": "`+g.p.ID+`", "deletion_id": "`+plans+`"}`)
		g.requireTree(t, g.owner, append(slices.Clone(ownGrove), other...)...)
		g.requireTree(t, member, append(slices.Clone(guestGrove), other...)...)
		g.requireTree(t, reviewer, "(project)", "  (folder)", "    Drafts 1", "      Ideas")
		for _, n := range []node{g.alpha, g.drafts, g.ideas, g.omega} {
			if got, _ := g.node(t, g.owner, n, 200, ""); !reflect.DeepEqual(got, n) {
				t.Errorf("restored %+v, want %+v", got, n)
			}
		}
		got, _ := g.node(t, g.owner, g.plans, 200, "")
		want := g.plans
		want.UpdatedAt = got.UpdatedAt
		if !reflect.DeepEqual(got, want) {
			t.Errorf("restored %+v, want %+v", got, want)
		}
		g.node(t, member, g.ideas, 404, "NOT_FOUND")
		g.requireHeld(t, slices.Clone(held)...)
		a.requireNavigation(t, member, g.w.ID, with(t, defaultNavigation, pins))
		g.restore(t, g.owner, plans, "", 404, "NOT_FOUND")
	})

	t.Run("the earlier deletion on its own", func(t *testing.T) {
		g.node(t, g.owner, g.old, 404, "NOT_FOUND")
		g.requireTrash(t, g.owner, "list Old in Grove restore purge")
		g.restore(t, g.owner, old, "", 204, "")
		g.requireTree(t, g.owner, append([]string{"GROVE 7", "  General", "  Before", "  Plans 4", "    Alpha", "    Old", "    Drafts 1", "      Ideas", "    Omega", "  After"}, other...)...)
		g.requireTrash(t, g.owner)
	})
	if got, _ := g.node(t, g.owner, aside, 200, ""); !reflect.DeepEqual(got, aside) {
		t.Errorf("the other project has %+v, want %+v", got, aside)
	}
	g.requireProject(t, g.owner, side)
}

// testFormerPlace changes the order around something in the Trash.
func testFormerPlace(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "trash-placing")
	p, _ := s.project(t, s.owner, "PLACE", `"listName":"L0"`, 201, "")
	nodes := map[string]node{}
	for _, name := range []string{"L1", "L2", "L3", "L4"} {
		nodes[name] = s.list(t, p, name, "")
	}
	b, _ := apiHTTP(t, a.base, "GET", s.path("projects/"+p.ID+"/lists"), "", s.owner, 200, "")
	nodes["L0"] = decoded[pageOf[node]](t, b).Items[0]
	// move puts a list before another one, or at the end without one.
	move := func(name, before string) {
		t.Helper()
		current, _ := s.node(t, s.owner, nodes[name], 200, "")
		s.move(t, s.owner, current, "", nodes[before].ID, 200, "")
	}
	restored := func(deletionID, count string, want ...string) {
		t.Helper()
		s.restore(t, s.owner, deletionID, "", 204, "")
		lines := []string{"PLACE " + count}
		for _, name := range want {
			lines = append(lines, "  "+name)
		}
		s.requireTree(t, s.owner, lines...)
	}

	between := s.discard(t, s.owner, "list", nodes["L2"].ID)
	move("L4", "L0")
	move("L3", "L1")
	move("L3", "")
	restored(between, "5", "L4", "L0", "L1", "L2", "L3")

	last := s.discard(t, s.owner, "list", nodes["L3"].ID)
	nodes["L5"] = s.list(t, p, "L5", "")
	restored(last, "6", "L4", "L0", "L1", "L2", "L3", "L5")

	first := s.discard(t, s.owner, "list", nodes["L4"].ID)
	move("L5", "L0")
	restored(first, "6", "L4", "L5", "L0", "L1", "L2", "L3")

	// The one that it followed moves away, and it stays between the others.
	followed := s.discard(t, s.owner, "list", nodes["L5"].ID)
	move("L4", "")
	restored(followed, "6", "L5", "L0", "L1", "L2", "L3", "L4")

	// Two that were deleted one after the other return in either order.
	one, two := s.discard(t, s.owner, "list", nodes["L1"].ID), s.discard(t, s.owner, "list", nodes["L2"].ID)
	move("L3", "L0")
	restored(two, "5", "L5", "L3", "L0", "L2", "L4")
	restored(one, "6", "L5", "L3", "L0", "L1", "L2", "L4")
}

func testTrashedParent(t *testing.T, a identityAdmin) {
	g := a.newGrove(t, "trash-parent")
	guest := g.roles(t)["Guest"]
	reviewerID, reviewer := g.member(t, "trash-parent-reviewer")
	g.assign(t, g.drafts.ID, reviewerID, guest)
	shelf := g.folder(t, g.p, "Shelf", "")
	g.list(t, g.p, "Taken", shelf.ID)
	side, _ := g.project(t, g.owner, "SIDE", "", 201, "")
	aside := g.folder(t, side, "Aside", "")
	far := a.newTeam(t, "trash-parent-elsewhere")
	foreign, _ := far.project(t, far.owner, "FAR", "", 201, "")
	abroad := far.folder(t, foreign, "Abroad", "")
	// Whoever restricts a folder shuts the owner out.
	_, admin := g.member(t, "trash-parent-admin", g.roles(t)["Admin"])
	closed := g.folder(t, g.p, "Closed", "")
	g.restrict(t, admin, closed, true, 200, "")

	alpha := g.discard(t, g.owner, "list", g.alpha.ID)
	drafts := g.discard(t, g.owner, "folder", g.drafts.ID)
	plans := g.discard(t, g.owner, "folder", g.plans.ID)
	g.requireTrash(t, g.owner, "folder Plans in Grove restore purge", "folder Drafts in Grove restore purge", "list Alpha in Grove restore purge")
	before := g.trash(t, g.owner)
	seen := a.audited(t)
	for name, tt := range map[string]struct {
		body   string
		status int
		code   string
	}{
		"the former one":                 {"", 409, "RESTORE_PARENT_UNAVAILABLE"},
		"the former one by name":         {below(g.plans.ID), 409, "RESTORE_PARENT_UNAVAILABLE"},
		"another one in the Trash":       {below(g.drafts.ID), 409, "RESTORE_PARENT_UNAVAILABLE"},
		"an unknown one":                 {below(unknownID), 400, "VALIDATION_FAILED"},
		"a hidden one":                   {below(closed.ID), 400, "VALIDATION_FAILED"},
		"a list":                         {below(g.before.ID), 400, "VALIDATION_FAILED"},
		"the project":                    {below(g.p.ID), 400, "VALIDATION_FAILED"},
		"one of another project":         {below(aside.ID), 400, "VALIDATION_FAILED"},
		"one of another workspace":       {below(abroad.ID), 400, "VALIDATION_FAILED"},
		"something that cannot be an ID": {below("root"), 400, "VALIDATION_FAILED"},
	} {
		t.Run(name, func(t *testing.T) {
			b := g.restore(t, g.owner, alpha, tt.body, tt.status, tt.code)
			if tt.status == 400 {
				requireField(t, b, "parentId")
			}
		})
	}
	g.requireNoSuccess(t, seen)
	if got := g.trash(t, g.owner); !reflect.DeepEqual(got, before) {
		t.Errorf("refused restores left %+v in the Trash, want %+v", got, before)
	}

	g.restore(t, g.owner, alpha, below(shelf.ID), 204, "")
	g.restore(t, g.owner, drafts, below(""), 204, "")
	g.requireTree(t, g.owner, "GROVE 6", "  General", "  Before", "  After", "  Shelf 2", "    Taken", "    Alpha", "  Drafts 1", "    Ideas",
		"SIDE 1", "  General", "  Aside 0")
	if moved, _ := g.node(t, g.owner, g.alpha, 200, ""); moved.place() != "Grove / Shelf / Alpha" {
		t.Errorf("Alpha returned to %s, want Shelf", moved.place())
	}
	// The folder is still restricted and still shared with the reviewer.
	g.requireTree(t, reviewer, "(project)", "  Drafts 1", "    Ideas")
	g.requireTree(t, admin, "GROVE 5", "  General", "  Before", "  After", "  Shelf 2", "    Taken", "    Alpha", "  Closed 0", "SIDE 1", "  General", "  Aside 0")
	g.restore(t, g.owner, plans, "", 204, "")
	g.requireTree(t, g.owner, "GROVE 8", "  General", "  Before", "  Plans 2", "    Old", "    Omega", "  After", "  Shelf 2", "    Taken", "    Alpha", "  Drafts 1", "    Ideas",
		"SIDE 1", "  General", "  Aside 0")
	far.requireTree(t, far.owner, "FAR 1", "  General", "  Abroad 0")
}

// testRestoreRights deletes a folder and then changes the roles of those involved.
func testRestoreRights(t *testing.T, a identityAdmin) {
	g := a.newGrove(t, "trash-rights")
	shelf := g.folder(t, g.p, "Shelf", "")
	roles := g.roles(t)
	id, token := g.member(t, "trash-rights-admin", roles["Admin"])
	plans := g.discard(t, token, "folder", g.plans.ID)
	g.requireTrash(t, token, "folder Plans in Grove restore purge")

	t.Run("reduced to a role that may only create", func(t *testing.T) {
		g.replace(t, g.owner, g.w.ID, id, []workspaceRole{roles["Member"]}, []workspaceRole{roles["Admin"]}, 200, "")
		g.requireTrash(t, token)
		seen := a.audited(t)
		g.restore(t, token, plans, "", 403, "AUTH_FORBIDDEN")
		requireAudit(t, a, seen, "trash.restore", "failure AUTH_FORBIDDEN "+g.w.ID+` {"folder_id": "`+g.plans.ID+`", "project_id": "`+g.p.ID+`", "deletion_id": "`+plans+`"}`)
		g.purge(t, token, plans, 403, "AUTH_FORBIDDEN")
	})
	t.Run("without any role", func(t *testing.T) {
		g.replace(t, g.owner, g.w.ID, id, nil, []workspaceRole{roles["Member"]}, 200, "")
		g.requireTrash(t, token)
		g.restore(t, token, plans, "", 404, "NOT_FOUND")
		g.purge(t, token, plans, 404, "NOT_FOUND")
	})
	t.Run("without the right to create", func(t *testing.T) {
		remover := g.role(t, "Remover", all("folder.view", "folder.delete")...)
		g.assign(t, g.w.ID, id, remover)
		g.requireTrash(t, token, "folder Plans in Grove")
		g.restore(t, token, plans, "", 403, "AUTH_FORBIDDEN")
		g.restore(t, token, plans, below(shelf.ID), 403, "AUTH_FORBIDDEN")
		// One folder where they may create is enough, for that place.
		g.assign(t, shelf.ID, id, roles["Member"])
		g.requireTrash(t, token, "folder Plans in Grove restore")
		g.restore(t, token, plans, "", 403, "AUTH_FORBIDDEN")
		g.restore(t, token, plans, below(shelf.ID), 204, "")
		g.requireTree(t, token, "GROVE 6", "  General", "  Before", "  After", "  Shelf 3", "    Plans 3", "      Alpha", "      Old", "      Omega")
	})
	t.Run("others", func(t *testing.T) {
		deleted := g.discard(t, g.owner, "list", g.after.ID)
		a.create(t, "trash-rights-stranger")
		stranger := a.signIn(t, "trash-rights-stranger").AccessToken
		for token, want := range map[string]struct {
			status int
			code   string
		}{stranger: {404, "NOT_FOUND"}, a.token: {403, "AUTH_FORBIDDEN"}, "": {401, "AUTH_UNAUTHENTICATED"}} {
			apiHTTP(t, a.base, "GET", g.path("trash"), "", token, want.status, want.code)
			apiHTTP(t, a.base, "DELETE", g.path("lists/"+g.before.ID), "", token, want.status, want.code)
			g.restore(t, token, deleted, "", want.status, want.code)
			g.purge(t, token, deleted, want.status, want.code)
		}
		g.restore(t, g.owner, unknownID, "", 404, "NOT_FOUND")
		g.restore(t, g.owner, "after", "", 400, "BAD_REQUEST")
		// A deletion belongs to one workspace.
		other := a.newTeam(t, "trash-rights-elsewhere")
		apiHTTP(t, a.base, "POST", other.path("trash/"+deleted+"/restore"), "", other.owner, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "DELETE", other.path("trash/"+deleted), "", other.owner, 404, "NOT_FOUND")
	})
	t.Run("who may delete", func(t *testing.T) {
		_, member := g.member(t, "trash-rights-member", roles["Member"])
		seen := a.audited(t)
		apiHTTP(t, a.base, "DELETE", g.path("lists/"+g.before.ID), "", member, 403, "AUTH_FORBIDDEN")
		apiHTTP(t, a.base, "DELETE", g.path("projects/"+g.p.ID), "", member, 403, "AUTH_FORBIDDEN")
		apiHTTP(t, a.base, "DELETE", g.path("folders/"+g.drafts.ID), "", member, 404, "NOT_FOUND")
		requireAudit(t, a, seen, "list.delete", "failure AUTH_FORBIDDEN "+g.w.ID+` {"list_id": "`+g.before.ID+`", "project_id": "`+g.p.ID+`"}`)
		requireAudit(t, a, seen, "project.delete", "failure AUTH_FORBIDDEN "+g.w.ID+` {"project_id": "`+g.p.ID+`"}`)
		requireAudit(t, a, seen, "folder.delete", "failure NOT_FOUND "+g.w.ID+` {"folder_id": "`+g.drafts.ID+`", "project_id": "`+g.p.ID+`"}`)
	})
}

func testTrashedProject(t *testing.T, a identityAdmin) {
	g := a.newGrove(t, "trash-project")
	p, _ := g.patch(t, g.owner, g.p, `"identifier":"WOOD"`, 200, "")
	side, _ := g.project(t, g.owner, "SIDE", "", 201, "")
	guest := g.roles(t)["Guest"]
	guestID, client := g.member(t, "trash-project-client")
	g.assign(t, p.ID, guestID, guest)
	held := []string{"trash-project " + g.w.ID + " Owner", "trash-project " + g.drafts.ID + " Owner", "trash-project-client " + p.ID + " Guest"}
	other := []string{"SIDE 1", "  General"}
	pins := pinAll(pin("project", p.ID), pin("list", g.alpha.ID))
	a.arrange(t, client, g.w.ID, pins, with(t, defaultNavigation, pins))
	old := g.discard(t, g.owner, "list", g.old.ID)
	tree := []string{"WOOD 6", "  General", "  Before", "  Plans 3", "    Alpha", "    Drafts 1", "      Ideas", "    Omega", "  After"}
	g.requireTree(t, g.owner, append(slices.Clone(tree), other...)...)

	seen := a.audited(t)
	deletion := g.discard(t, g.owner, "project", p.ID)
	requireAudit(t, a, seen, "project.delete", "success "+g.w.ID+` {"project_id": "`+p.ID+`", "deletion_id": "`+deletion+`"}`)
	g.requireHidden(t, g.owner, p)
	apiHTTP(t, a.base, "GET", g.path("project-addresses/GROVE"), "", g.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", g.path("projects/"+p.ID+"/lists"), "", g.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", g.path("scopes/"+p.ID+"/assignments"), "", g.owner, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", g.path(previewPath(guestID, "project", p.ID)), "", client, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "DELETE", g.path("projects/"+p.ID), "", g.owner, 404, "NOT_FOUND")
	g.archive(t, g.owner, p, true, 404, "NOT_FOUND")
	g.add(t, g.owner, "list", p.ID, "Lost", "", 404, "NOT_FOUND")
	g.node(t, client, g.alpha, 404, "NOT_FOUND")
	g.requireTree(t, g.owner, other...)
	g.requireTree(t, client)
	a.requireNavigation(t, client, g.w.ID, defaultNavigation)
	for _, identifier := range []string{"WOOD", "GROVE"} {
		g.project(t, g.owner, identifier, "", 409, "PROJECT_IDENTIFIER_TAKEN")
	}
	// Nothing in the project can return before the project does.
	g.requireTrash(t, g.owner, "project Grove in Grove restore purge", "list Old in Grove purge")
	g.restore(t, g.owner, old, "", 409, "RESTORE_PARENT_UNAVAILABLE")
	g.restore(t, g.owner, old, below(""), 409, "RESTORE_PARENT_UNAVAILABLE")
	requireField(t, g.restore(t, g.owner, deletion, below(g.plans.ID), 400, "VALIDATION_FAILED"), "parentId")

	g.restore(t, g.owner, deletion, "", 204, "")
	b, _ := apiHTTP(t, a.base, "GET", g.path("projects/"+p.ID), "", g.owner, 200, "")
	restored := decoded[project](t, b)
	want := p
	want.UpdatedAt = restored.UpdatedAt
	if !reflect.DeepEqual(restored, want) {
		t.Errorf("restored %+v, want %+v", restored, want)
	}
	g.requireTree(t, g.owner, append(slices.Clone(tree), other...)...)
	g.requireTree(t, client, "WOOD 5", "  General", "  Before", "  Plans 2", "    Alpha", "    Omega", "  After")
	a.requireNavigation(t, client, g.w.ID, with(t, defaultNavigation, pins))
	g.requireHeld(t, slices.Clone(held)...)
	g.requireTrash(t, g.owner, "list Old in Grove restore purge")

	rows := a.state.ProjectRows(t)
	g.purge(t, g.owner, g.discard(t, g.owner, "project", p.ID), 204, "")
	g.requireTrash(t, g.owner)
	g.requireHeld(t, "trash-project "+g.w.ID+" Owner")
	// One project with two identifiers, two folders and seven lists, one of which
	// was deleted before.
	rows.Projects, rows.Identifiers, rows.Nodes, rows.Scopes = rows.Projects-1, rows.Identifiers-2, rows.Nodes-9, rows.Scopes-3
	if got := a.state.ProjectRows(t); got != rows {
		t.Errorf("the purge left %+v, want %+v", got, rows)
	}
	g.requireTree(t, g.owner, other...)
	g.requireProject(t, g.owner, side)
	for _, identifier := range []string{"WOOD", "GROVE"} {
		g.project(t, g.owner, identifier, "", 201, "")
	}
}

func testPurge(t *testing.T, a identityAdmin) {
	g := a.newGrove(t, "trash-purge")
	remover := g.role(t, "Remover", all("folder.view", "folder.delete", "list.delete")...)
	removerID, removing := g.member(t, "trash-purge-remover", remover)
	purger := g.role(t, "Purger", all("folder.view", "trash.purge")...)
	purgerID, purging := g.member(t, "trash-purge-purger", purger)
	_, blind := g.member(t, "trash-purge-blind", g.role(t, "Blind", all("trash.purge")...))
	g.assign(t, g.plans.ID, purgerID, purger)
	g.assign(t, g.plans.ID, removerID, remover)
	held := []string{"trash-purge " + g.w.ID + " Owner", "trash-purge-remover " + g.w.ID + " Remover",
		"trash-purge-purger " + g.w.ID + " Purger", "trash-purge-blind " + g.w.ID + " Blind"}
	scoped := []string{"trash-purge " + g.drafts.ID + " Owner", "trash-purge-remover " + g.plans.ID + " Remover", "trash-purge-purger " + g.plans.ID + " Purger"}

	g.discard(t, g.owner, "list", g.old.ID)
	drafts := g.discard(t, g.owner, "folder", g.drafts.ID)
	repair := a.state.FailRows(t, "UPDATE", "access_scopes")
	apiHTTP(t, a.base, "DELETE", g.path("folders/"+g.plans.ID), "", g.owner, 500, "INTERNAL_ERROR")
	repair()
	g.requireTree(t, g.owner, "GROVE 5", "  General", "  Before", "  Plans 2", "    Alpha", "    Omega", "  After")
	plans := g.discard(t, removing, "folder", g.plans.ID)
	other := g.discard(t, g.owner, "list", g.after.ID)

	g.requireTrash(t, removing, "list After in Grove", "folder Plans in Grove", "list Old in Grove")
	g.requireTrash(t, purging, "list After in Grove purge", "folder Plans in Grove purge", "list Old in Grove purge")
	g.requireTrash(t, blind)
	seen := a.audited(t)
	g.purge(t, removing, plans, 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "trash.purge", "failure AUTH_FORBIDDEN "+g.w.ID+` {"folder_id": "`+g.plans.ID+`", "project_id": "`+g.p.ID+`", "deletion_id": "`+plans+`"}`)
	g.purge(t, blind, plans, 404, "NOT_FOUND")
	// The restricted folder stays hidden in the Trash.
	g.purge(t, purging, drafts, 404, "NOT_FOUND")
	g.restore(t, purging, plans, "", 403, "AUTH_FORBIDDEN")
	rows := a.state.ProjectRows(t)
	repair = a.state.FailRows(t, "DELETE", "access_scopes")
	g.purge(t, purging, plans, 500, "INTERNAL_ERROR")
	repair()
	if got := a.state.ProjectRows(t); got != rows {
		t.Errorf("a failed purge left %+v, want %+v", got, rows)
	}
	g.requireHeld(t, append(slices.Clone(held), scoped...)...)

	seen = a.audited(t)
	g.purge(t, purging, plans, 204, "")
	requireAudit(t, a, seen, "trash.purge", "success "+g.w.ID+` {"folder_id": "`+g.plans.ID+`", "project_id": "`+g.p.ID+`", "deletion_id": "`+plans+`"}`)
	// Two folders and four lists, also those with a deletion of their own.
	rows.Nodes, rows.Scopes = rows.Nodes-6, rows.Scopes-2
	if got := a.state.ProjectRows(t); got != rows {
		t.Errorf("the purge left %+v, want %+v", got, rows)
	}
	g.requireTrash(t, g.owner, "list After in Grove restore purge")
	for _, id := range []string{plans, drafts} {
		g.restore(t, g.owner, id, "", 404, "NOT_FOUND")
		g.purge(t, g.owner, id, 404, "NOT_FOUND")
	}
	g.requireHeld(t, held...)
	g.restore(t, g.owner, other, "", 204, "")
	g.requireTree(t, g.owner, "GROVE 3", "  General", "  Before", "  After")
	if got, _ := g.node(t, g.owner, g.before, 200, ""); !reflect.DeepEqual(got, g.before) {
		t.Errorf("the purge left %+v, want %+v", got, g.before)
	}
}

func testInvitedToTrash(t *testing.T, a identityAdmin) {
	g := a.newGrove(t, "trash-inviting")
	side, _ := g.project(t, g.owner, "SIDE", "", 201, "")
	guest, reader := g.roles(t)["Guest"], g.role(t, "Reader", all("folder.view")...)
	invite := func(name string) (token, invitationID string) {
		t.Helper()
		a.create(t, name)
		i := g.confer(t, g.owner, name, 201, "", conferred{g.plans.ID, []workspaceRole{reader}}, conferred{side.ID, []workspaceRole{guest}})
		return a.signIn(t, name).AccessToken, i.ID
	}
	requireConfers := func(want ...string) {
		t.Helper()
		slices.Sort(want)
		for _, i := range g.invitations(t) {
			got := i.confers()
			slices.Sort(got)
			if i.Status == "open" && !slices.Equal(got, want) {
				t.Errorf("the invitation confers %q, want %q", got, want)
			}
		}
	}
	early, earlyID := invite("trash-invited-early")
	late, lateID := invite("trash-invited-late")
	never, neverID := invite("trash-invited-never")

	plans := g.discard(t, g.owner, "folder", g.plans.ID)
	requireConfers("project " + side.ID + " Guest")
	a.accept(t, early, earlyID, 200, "")
	g.requireTree(t, early, "SIDE 1", "  General")
	held := []string{"trash-inviting " + g.w.ID + " Owner", "trash-inviting " + g.drafts.ID + " Owner", "trash-invited-early " + side.ID + " Guest"}
	g.requireHeld(t, slices.Clone(held)...)
	// The role returns with the folder, so it cannot go meanwhile.
	apiHTTP(t, a.base, "DELETE", g.path("roles/"+reader.ID), "", g.owner, 409, "ROLE_IN_USE")

	g.restore(t, g.owner, plans, "", 204, "")
	g.requireTree(t, early, "SIDE 1", "  General")
	requireConfers("folder "+g.plans.ID+" Reader", "project "+side.ID+" Guest")
	a.accept(t, late, lateID, 200, "")
	g.requireTree(t, late, "SIDE 1", "  General", "(project)", "  Plans 3", "    Alpha", "    Old", "    Omega")

	g.purge(t, g.owner, g.discard(t, g.owner, "folder", g.plans.ID), 204, "")
	requireConfers("project " + side.ID + " Guest")
	a.accept(t, never, neverID, 200, "")
	g.requireTree(t, never, "SIDE 1", "  General")
	apiHTTP(t, a.base, "DELETE", g.path("roles/"+reader.ID), "", g.owner, 204, "")
}

func testTrashSettings(t *testing.T, a identityAdmin) {
	g := a.newGrove(t, "trash-settings")
	_, member := g.member(t, "trash-settings-member", g.roles(t)["Member"])
	requireDays := func(t *testing.T, want string) {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", g.path("trash-settings"), "", member, 200, "")
		if !sameJSON(t, b, want) {
			t.Errorf("the settings are %s, want %s", b, want)
		}
	}
	keep := func(t *testing.T, token, body string, status int, code string) []byte {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "PATCH", g.path("trash-settings"), body, token, status, code)
		return b
	}
	requireDays(t, `{"retentionDays":30}`)
	g.discard(t, g.owner, "list", g.after.ID)

	seen := a.audited(t)
	keep(t, member, `{"retentionDays":7}`, 403, "AUTH_FORBIDDEN")
	// A purge right in one project is none in the workspace.
	id, manager := g.member(t, "trash-settings-manager")
	g.assign(t, g.p.ID, id, g.roles(t)["Admin"])
	keep(t, manager, `{"retentionDays":7}`, 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "trash.settings_update", "failure AUTH_FORBIDDEN "+g.w.ID+` {"retention_days": 7}`, "failure AUTH_FORBIDDEN "+g.w.ID+` {"retention_days": 7}`)
	for _, body := range []string{`{"retentionDays":0}`, `{"retentionDays":3651}`, `{}`} {
		requireField(t, keep(t, g.owner, body, 400, "VALIDATION_FAILED"), "retentionDays")
	}
	requireDays(t, `{"retentionDays":30}`)

	seen = a.audited(t)
	if b := keep(t, g.owner, `{"retentionDays":7}`, 200, ""); !sameJSON(t, b, `{"retentionDays":7}`) {
		t.Errorf("the change answers %s, want 7 days", b)
	}
	requireAudit(t, a, seen, "trash.settings_update", "success "+g.w.ID+` {"retention_days": 7}`)
	requireDays(t, `{"retentionDays":7}`)
	if i := g.trash(t, g.owner)[0]; i.PurgeAt.Sub(i.DeletedAt) != 7*24*time.Hour {
		t.Errorf("deleted at %v and purged at %v, want 7 days between them", i.DeletedAt, i.PurgeAt)
	}
	keep(t, g.owner, `{"retentionDays":1}`, 200, "")
	keep(t, g.owner, `{"retentionDays":3650}`, 200, "")
	other := a.newTeam(t, "trash-settings-elsewhere")
	apiHTTP(t, a.base, "GET", g.path("trash-settings"), "", other.owner, 404, "NOT_FOUND")
	keep(t, other.owner, `{"retentionDays":7}`, 404, "NOT_FOUND")
	b, _ := apiHTTP(t, a.base, "GET", other.path("trash-settings"), "", other.owner, 200, "")
	if !sameJSON(t, b, `{"retentionDays":30}`) {
		t.Errorf("the other workspace has %s, want 30 days", b)
	}
}

// archive sets a project aside or ends that, as the owner of token last saw it in
// from.
func (s team) archive(t *testing.T, token string, from project, archived bool, status int, code string) project {
	t.Helper()
	action := "unarchive"
	if archived {
		action = "archive"
	}
	b, _ := apiHTTP(t, s.base, "POST", s.path("projects/"+from.ID+"/"+action), `{"updatedAt":"`+written(from.UpdatedAt)+`"}`, token, status, code)
	return decoded[project](t, b)
}

func testArchiving(t *testing.T, a identityAdmin) {
	g := a.newGrove(t, "trash-archiving")
	guest := g.roles(t)["Guest"]
	memberID, member := g.member(t, "trash-archiving-member", g.roles(t)["Member"])
	old := g.discard(t, g.owner, "list", g.old.ID)
	g.archive(t, member, g.p, true, 403, "AUTH_FORBIDDEN")

	seen := a.audited(t)
	archived := g.archive(t, g.owner, g.p, true, 200, "")
	want := g.p
	want.ArchivedAt, want.UpdatedAt = archived.ArchivedAt, archived.UpdatedAt
	if !reflect.DeepEqual(archived, want) || archived.ArchivedAt == nil || time.Since(*archived.ArchivedAt).Abs() > time.Minute || !archived.UpdatedAt.After(g.p.UpdatedAt) {
		t.Errorf("archived %+v, want %+v from now on", archived, want)
	}
	requireAudit(t, a, seen, "project.archive", "success "+g.w.ID+` {"project_id": "`+g.p.ID+`"}`)

	t.Run("readable", func(t *testing.T) {
		g.requireProject(t, g.owner, archived)
		g.requireTree(t, member, guestGrove...)
		g.node(t, member, g.alpha, 200, "")
		if got := g.projects(t, member); len(got) != 0 {
			t.Errorf("the projects at work are %v, want none", got)
		}
	})
	t.Run("unchangeable", func(t *testing.T) {
		seen := a.audited(t)
		for _, changes := range []string{`"name":"Late"`, `"identifier":"LATE"`, `"visibility":"private"`, `"leadId":""`} {
			g.patch(t, g.owner, archived, changes, 409, "PROJECT_ARCHIVED")
		}
		g.archive(t, g.owner, archived, true, 409, "PROJECT_ARCHIVED")
		g.add(t, g.owner, "folder", g.p.ID, "Late", "", 409, "PROJECT_ARCHIVED")
		g.add(t, g.owner, "list", g.p.ID, "Late", g.plans.ID, 409, "PROJECT_ARCHIVED")
		for _, n := range []node{g.plans, g.alpha} {
			g.change(t, g.owner, n, `"name":"Late"`, 409, "PROJECT_ARCHIVED")
			g.move(t, g.owner, n, "", "", 409, "PROJECT_ARCHIVED")
		}
		g.restrict(t, g.owner, g.plans, true, 409, "PROJECT_ARCHIVED")
		g.restore(t, g.owner, old, "", 409, "PROJECT_ARCHIVED")
		// Whoever may not change it does not learn why else it fails.
		g.patch(t, member, archived, `"name":"Late"`, 403, "AUTH_FORBIDDEN")
		g.requireNoSuccess(t, seen)
		g.requireProject(t, g.owner, archived)
		g.requireTree(t, g.owner, ownGrove...)
	})
	t.Run("roles and deletions", func(t *testing.T) {
		g.assign(t, g.p.ID, memberID, guest)
		g.replace(t, g.owner, g.p.ID, memberID, nil, []workspaceRole{guest}, 200, "")
		before := g.discard(t, g.owner, "list", g.before.ID)
		g.purge(t, g.owner, before, 204, "")
	})
	t.Run("in the Trash and back", func(t *testing.T) {
		g.restore(t, g.owner, g.discard(t, g.owner, "project", g.p.ID), "", 204, "")
		b, _ := apiHTTP(t, a.base, "GET", g.path("projects/"+g.p.ID), "", g.owner, 200, "")
		got := decoded[project](t, b)
		if got.ArchivedAt == nil || !got.ArchivedAt.Equal(*archived.ArchivedAt) {
			t.Errorf("restored with the archive date %v, want %v", got.ArchivedAt, archived.ArchivedAt)
		}
		archived = got
	})
	t.Run("ended", func(t *testing.T) {
		g.archive(t, member, archived, false, 403, "AUTH_FORBIDDEN")
		g.archive(t, g.owner, g.p, false, 409, "PROJECT_CHANGED")
		seen := a.audited(t)
		opened := g.archive(t, g.owner, archived, false, 200, "")
		if opened.ArchivedAt != nil || !opened.UpdatedAt.After(archived.UpdatedAt) {
			t.Errorf("ended as %+v, want no archive date and a later update", opened)
		}
		requireAudit(t, a, seen, "project.unarchive", "success "+g.w.ID+` {"project_id": "`+g.p.ID+`"}`)
		if again := g.archive(t, g.owner, opened, false, 200, ""); !reflect.DeepEqual(again, opened) {
			t.Errorf("ended again as %+v, want %+v", again, opened)
		}
		g.archive(t, g.owner, archived, true, 409, "PROJECT_CHANGED")
		g.restore(t, g.owner, old, "", 204, "")
		g.patch(t, g.owner, opened, `"name":"Again"`, 200, "")
	})
}

func testTrashRaces(t *testing.T, a identityAdmin) {
	g := a.newGrove(t, "trash-racing")
	restoring := func(deletionID string, want int) call {
		return call{method: "POST", path: g.path("trash/" + deletionID + "/restore"), token: g.owner, want: want}
	}
	purging := func(deletionID string, want int) call {
		return call{method: "DELETE", path: g.path("trash/" + deletionID), token: g.owner, want: want}
	}
	discarding := call{method: "DELETE", path: g.path("folders/" + g.plans.ID), token: g.owner, want: 204}
	hold := func(t *testing.T) (release func()) { return a.state.HoldRow(t, "workspaces", g.w.ID) }

	t.Run("a restore, then a purge", func(t *testing.T) {
		id := g.discard(t, g.owner, "list", g.before.ID)
		a.together(t, hold(t), restoring(id, 204), purging(id, 404))
		if got, _ := g.node(t, g.owner, g.before, 200, ""); got.Name != "Before" {
			t.Errorf("found %+v, want Before", got)
		}
	})
	t.Run("a purge, then a restore", func(t *testing.T) {
		id := g.discard(t, g.owner, "list", g.after.ID)
		a.together(t, hold(t), purging(id, 204), restoring(id, 404))
		g.node(t, g.owner, g.after, 404, "NOT_FOUND")
	})
	id := g.discard(t, g.owner, "list", g.alpha.ID)
	t.Run("a restore, then the deletion of the parent", func(t *testing.T) {
		a.together(t, hold(t), restoring(id, 204), discarding)
		g.requireTree(t, g.owner, "GROVE 2", "  General", "  Before")
		// Both went together, so they return together.
		g.requireTrash(t, g.owner, "folder Plans in Grove restore purge")
		g.restore(t, g.owner, g.trash(t, g.owner)[0].ID, "", 204, "")
		g.node(t, g.owner, g.alpha, 200, "")
	})
	id = g.discard(t, g.owner, "list", g.alpha.ID)
	t.Run("the deletion of the parent, then a restore", func(t *testing.T) {
		a.together(t, hold(t), discarding, restoring(id, 409))
		g.requireTree(t, g.owner, "GROVE 2", "  General", "  Before")
		g.requireTrash(t, g.owner, "folder Plans in Grove restore purge", "list Alpha in Grove restore purge")
	})
	t.Run("two deletions of the same folder", func(t *testing.T) {
		shelf := g.folder(t, g.p, "Shelf", "")
		one := call{method: "DELETE", path: g.path("folders/" + shelf.ID), token: g.owner, want: 204}
		two := one
		two.want = 404
		a.together(t, hold(t), one, two)
	})
}

// testTrashCleanup prepares deletions of any age through the server of a, whose
// next round is an hour away, and lets others clean up every second.
func testTrashCleanup(t *testing.T, a identityAdmin) {
	const day = 24 * time.Hour
	cleaning := func(t *testing.T) (stop func() string) {
		t.Helper()
		_, _, stop = startServer(t, append([]string{"TRASH_CLEANUP_INTERVAL=1s", "WORKER_CONCURRENCY=1"}, generousLimits...)...)
		return stop
	}
	aged := func(t *testing.T, g grove, kind, id string, age time.Duration) string {
		t.Helper()
		deletion := g.discard(t, g.owner, kind, id)
		a.state.BackdateDeletion(t, deletion, age)
		return deletion
	}
	held := func(g grove, deletionID string) bool {
		return slices.ContainsFunc(g.trash(t, g.owner), func(i trashItem) bool { return i.ID == deletionID })
	}
	waitPurged := func(t *testing.T, g grove, deletionID string) {
		t.Helper()
		support.Poll(t, 30*time.Second, "the purge of "+deletionID, func() bool { return !held(g, deletionID) })
	}
	// marked purges one more list, which the only slot of each worker takes after
	// everything that was queued before.
	marked := func(t *testing.T, g grove) {
		t.Helper()
		waitPurged(t, g, aged(t, g, "list", g.list(t, g.p, "Marker", "").ID, 3651*day))
	}
	// expired lists the details of what the cleanup recorded about the workspace.
	expired := func(t *testing.T, g grove) []string {
		t.Helper()
		var details []string
		for _, e := range a.state.AuditEvents(t, time.Time{}) {
			if e.Action == "trash.expire" && e.Target == g.w.ID {
				if e.Outcome != "success" || e.Actor != "" || e.Session != "" {
					t.Errorf("audited %+v, want a success of nobody", e)
				}
				details = append(details, e.Details)
			}
		}
		return details
	}
	keep := func(t *testing.T, g grove, days string) {
		t.Helper()
		apiHTTP(t, a.base, "PATCH", g.path("trash-settings"), `{"retentionDays":`+days+`}`, g.owner, 200, "")
	}

	t.Run("both sides of the cutoff", func(t *testing.T) {
		g := a.newGrove(t, "trash-cleaning")
		guest := g.roles(t)["Guest"]
		memberID, _ := g.member(t, "trash-cleaning-member", guest)
		g.assign(t, g.plans.ID, memberID, guest)
		b, _ := apiHTTP(t, a.base, "POST", g.path("projects"), `{"name":"Shelved","identifier":"KEPT"}`, g.owner, 201, "")
		kept := g.archive(t, g.owner, decoded[project](t, b), true, 200, "")
		a.state.BackdateArchive(t, kept.ID, 4000*day)
		b, _ = apiHTTP(t, a.base, "GET", g.path("projects/"+kept.ID), "", g.owner, 200, "")
		kept = decoded[project](t, b)
		old := aged(t, g, "list", g.old.ID, 29*day)
		plans := aged(t, g, "folder", g.plans.ID, 30*day+time.Minute)
		young := aged(t, g, "list", g.after.ID, 30*day-10*time.Minute)

		stop := cleaning(t)
		waitPurged(t, g, plans)
		marked(t, g)
		marked(t, g)
		if held(g, old) || !held(g, young) {
			t.Errorf("the Trash holds %+v, want After alone", g.trash(t, g.owner))
		}
		got := expired(t, g)
		if want := `{"folder_id": "` + g.plans.ID + `", "project_id": "` + g.p.ID + `", "deletion_id": "` + plans + `"}`; len(got) != 3 || got[0] != want {
			t.Errorf("audited %q, want %s first and two markers", got, want)
		}
		g.requireProject(t, g.owner, kept)
		g.requireHeld(t, "trash-cleaning "+g.w.ID+" Owner", "trash-cleaning-member "+g.w.ID+" Guest")
		g.restore(t, g.owner, young, "", 204, "")
		g.requireTree(t, g.owner, "GROVE 3", "  General", "  Before", "  After", "KEPT 1", "  General")
		stop()
	})
	t.Run("another retention", func(t *testing.T) {
		short, long := a.newGrove(t, "trash-short"), a.newGrove(t, "trash-long")
		keep(t, short, "7")
		keep(t, long, "60")
		week, less := aged(t, short, "list", short.after.ID, 7*day+time.Minute), aged(t, short, "list", short.before.ID, 7*day-10*time.Minute)
		month := aged(t, long, "list", long.after.ID, 45*day)
		stop := cleaning(t)
		waitPurged(t, short, week)
		marked(t, long)
		if !held(short, less) || !held(long, month) {
			t.Error("the cleanup purged something before the retention of its workspace was over")
		}
		// A change counts for what is in the Trash already.
		keep(t, long, "44")
		waitPurged(t, long, month)
		stop()
	})
	t.Run("two workers and repeated tasks", func(t *testing.T) {
		g := a.newGrove(t, "trash-workers")
		plans := aged(t, g, "folder", g.plans.ID, 31*day)
		release := a.state.HoldRow(t, "workspaces", g.w.ID)
		first, second := cleaning(t), cleaning(t)
		// Every slot of all three runs a task for the same deletion: one of each new
		// worker, and the ten of the server that prepared it.
		a.state.AwaitBlocked(t, 12)
		release()
		waitPurged(t, g, plans)
		marked(t, g)
		if got := expired(t, g); len(got) != 2 {
			t.Errorf("audited %q, want the folder and the marker once each", got)
		}
		g.requireTree(t, g.owner, "GROVE 3", "  General", "  Before", "  After")
		for _, stop := range []func() string{first, second} {
			if logs := stop(); strings.Contains(logs, "queued task failed") || strings.Contains(logs, "trash cleanup failed") {
				t.Errorf("a worker failed:\n%s", logs)
			}
		}
	})
	// Each change waits for the workspace, and the task behind it finds that there is
	// nothing left to purge.
	for name, change := range map[string]struct {
		method, path, body string
		want               int
	}{
		"a restore before the task runs":          {"POST", "trash/{deletion}/restore", "", 204},
		"a longer retention before the task runs": {"PATCH", "trash-settings", `{"retentionDays":60}`, 200},
	} {
		t.Run(name, func(t *testing.T) {
			g := a.newGrove(t, fmt.Sprintf("trash-rescued-%d", change.want))
			plans := aged(t, g, "folder", g.plans.ID, 31*day)
			release := a.state.HoldRow(t, "workspaces", g.w.ID)
			changed := make(chan error, 1)
			go func() {
				path := g.path(strings.Replace(change.path, "{deletion}", plans, 1))
				status, _, err := tryHTTP(t.Context(), a.base, change.method, path, change.body, g.owner)
				if err == nil && status != change.want {
					err = fmt.Errorf("%s = %d, want %d", path, status, change.want)
				}
				changed <- err
			}()
			a.state.AwaitBlocked(t, 1)
			stop := cleaning(t)
			a.state.AwaitBlocked(t, 2)
			release()
			if err := <-changed; err != nil {
				t.Error(err)
			}
			marked(t, g)
			if held(g, plans) {
				g.restore(t, g.owner, plans, "", 204, "")
			}
			g.node(t, g.owner, g.alpha, 200, "")
			if got := expired(t, g); len(got) != 1 {
				t.Errorf("audited %q, want the marker alone", got)
			}
			stop()
		})
	}
}
