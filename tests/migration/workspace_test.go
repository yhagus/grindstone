package migration_test

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// workspace is a workspace as its members see it.
type workspace struct {
	ID, Name, Slug, OwnerID string
	CreatedAt, UpdatedAt    time.Time
}

// installedWorkspace is a workspace as Administrators see it.
type installedWorkspace struct {
	ID, Name, Slug string
	Owner          struct{ ID, Name, Email string }
}

type workspacePage struct {
	Items              []workspace
	Total, Page, Limit int
}

// newWorkspace creates a workspace named after slug, as an Administrator, for
// the user that identityAdmin.create named owner.
func (a identityAdmin) newWorkspace(t *testing.T, slug, owner string) workspace {
	t.Helper()
	b, _ := apiHTTP(t, a.base, "POST", "workspaces", workspaceBody(slug, owner), a.token, 201, "")
	return decoded[workspace](t, b)
}

func workspaceBody(slug, owner string) string {
	return `{"name":"` + slug + `","slug":"` + slug + `","ownerEmail":"` + owner + `@people.test"}`
}

// changeBody asks for changes, written as JSON members, of the workspace as the
// caller last saw it in w.
func changeBody(w workspace, changes string) string {
	return `{"updatedAt":"` + w.UpdatedAt.Format(time.RFC3339Nano) + `",` + changes + `}`
}

// testWorkspaces creates, finds and renames workspaces on a server of its own.
func testWorkspaces(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	a := identityAdmin{base: "http://" + addr, state: support.OpenState(t, cfg)}
	admin, _ := a.state.Role(t, "admin")
	user, _ := a.state.Role(t, "user")
	a.adminRole, a.userRole = admin.ID, user.ID
	a.token = signInAs(t, a.base, "admin@example.test", adminPassword).AccessToken

	t.Run("creation by an Administrator", func(t *testing.T) { testAdministratorCreation(t, a) })
	t.Run("creation by Staff", func(t *testing.T) { testStaffCreation(t, a) })
	t.Run("ineligible owners", func(t *testing.T) { testIneligibleOwners(t, a) })
	t.Run("addresses", func(t *testing.T) { testWorkspaceAddresses(t, a) })
	t.Run("rename", func(t *testing.T) { testWorkspaceRename(t, a) })
	t.Run("stale edits", func(t *testing.T) { testStaleEdits(t, a) })
	t.Run("isolation", func(t *testing.T) { testWorkspaceIsolation(t, a) })
	t.Run("lists", func(t *testing.T) { testWorkspaceLists(t, a) })
	t.Run("races", func(t *testing.T) { testWorkspaceRaces(t, a) })
}

func testAdministratorCreation(t *testing.T, a identityAdmin) {
	owner := a.create(t, "atlas-owner")
	dual := a.dual(t, "atlas-dual")
	seen := a.audited(t)
	b, _ := apiHTTP(t, a.base, "POST", "workspaces", `{"name":" Atlas Team ","slug":"atlas","ownerEmail":" Atlas-Owner@People.Test "}`, a.token, 201, "")
	created := decoded[workspace](t, b)
	if created.Name != "Atlas Team" || created.Slug != "atlas" || created.OwnerID != owner.ID || created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
		t.Errorf("created %s, want Atlas Team at atlas owned by %s", b, owner.ID)
	}
	requireAudit(t, a, seen, "workspace.create", "success "+created.ID+` {"name": "Atlas Team", "slug": "atlas", "owner_id": "`+owner.ID+`"}`)
	for kind, id := range map[string]string{"workspace": created.ID, "membership": a.state.MembershipID(t, created.ID, owner.ID)} {
		if parsed, err := uuid.Parse(id); err != nil || parsed.Version() != 7 {
			t.Errorf("%s ID %q is not a UUIDv7", kind, id)
		}
	}

	staff := a.signIn(t, "atlas-owner").AccessToken
	b, _ = apiHTTP(t, a.base, "GET", "workspaces/"+created.ID, "", staff, 200, "")
	if got := decoded[workspace](t, b); got != created {
		t.Errorf("the owner reads %+v, want %+v", got, created)
	}

	t.Run("reveals nothing to the Administrator", func(t *testing.T) {
		for _, path := range []string{"workspaces", "workspaces/" + created.ID, "workspace-addresses/atlas"} {
			apiHTTP(t, a.base, "GET", path, "", a.token, 403, "AUTH_FORBIDDEN")
		}
		apiHTTP(t, a.base, "PATCH", "workspaces/"+created.ID, changeBody(created, `"name":"Taken over"`), a.token, 403, "AUTH_FORBIDDEN")
	})

	t.Run("an Administrator names the owner", func(t *testing.T) {
		b, _ := apiHTTP(t, a.base, "POST", "workspaces", `{"name":"Nobody's","slug":"nobodys"}`, a.token, 400, "VALIDATION_FAILED")
		requireField(t, b, "ownerEmail")
	})

	t.Run("a member needs the Staff identity", func(t *testing.T) {
		b, _ := apiHTTP(t, a.base, "POST", "workspaces", workspaceBody("atlas-second", "atlas-dual"), a.token, 201, "")
		owned := decoded[workspace](t, b)
		if owned.OwnerID != dual.ID {
			t.Fatalf("owner = %s, want %s", owned.OwnerID, dual.ID)
		}
		undecided := a.signIn(t, "atlas-dual").AccessToken
		apiHTTP(t, a.base, "GET", "workspaces/"+owned.ID, "", undecided, 403, "AUTH_IDENTITY_REQUIRED")
		apiHTTP(t, a.base, "POST", "workspaces", workspaceBody("undecided", "atlas-dual"), undecided, 403, "AUTH_IDENTITY_REQUIRED")
		administrator := selected(t, a.base, undecided, "administrator").AccessToken
		apiHTTP(t, a.base, "GET", "workspaces/"+owned.ID, "", administrator, 403, "AUTH_FORBIDDEN")
		apiHTTP(t, a.base, "PATCH", "workspaces/"+owned.ID, changeBody(owned, `"name":"Mine"`), administrator, 403, "AUTH_FORBIDDEN")
		apiHTTP(t, a.base, "GET", "workspaces/"+owned.ID, "", selected(t, a.base, administrator, "staff").AccessToken, 200, "")
	})
}

func testStaffCreation(t *testing.T, a identityAdmin) {
	b, _ := apiHTTP(t, a.base, "POST", "roles", `{"name":"founder","permissions":["workspaces:create"]}`, a.token, 201, "")
	founderRole := decoded[account](t, b).ID
	founder := a.create(t, "founder", founderRole)
	other := a.create(t, "founded-for")
	if founder.held() != "staff[founder]" {
		t.Fatalf("founder holds %s, want staff[founder]", founder.held())
	}
	login := a.signIn(t, "founder")
	if !slices.Equal(login.User.Permissions, []string{"workspaces:create"}) {
		t.Errorf("founder has permissions %v, want workspaces:create", login.User.Permissions)
	}

	b, _ = apiHTTP(t, a.base, "POST", "workspaces", `{"name":"Founded","slug":"founded"}`, login.AccessToken, 201, "")
	own := decoded[workspace](t, b)
	if own.OwnerID != founder.ID {
		t.Errorf("owner = %s, want the creator %s", own.OwnerID, founder.ID)
	}
	apiHTTP(t, a.base, "GET", "workspaces/"+own.ID, "", login.AccessToken, 200, "")
	b, _ = apiHTTP(t, a.base, "POST", "workspaces", workspaceBody("founded-for", "founded-for"), login.AccessToken, 201, "")
	theirs := decoded[workspace](t, b)
	if theirs.OwnerID != other.ID {
		t.Errorf("owner = %s, want the chosen %s", theirs.OwnerID, other.ID)
	}
	// Choosing another owner leaves the creator outside.
	apiHTTP(t, a.base, "GET", "workspaces/"+theirs.ID, "", login.AccessToken, 404, "NOT_FOUND")
	// The grant covers creation, not the administration of workspaces.
	apiHTTP(t, a.base, "GET", "admin/workspaces", "", login.AccessToken, 403, "AUTH_FORBIDDEN")

	before := a.state.WorkspaceRows(t)
	ordinary := a.signIn(t, "founded-for").AccessToken
	apiHTTP(t, a.base, "POST", "workspaces", `{"name":"Refused","slug":"refused"}`, ordinary, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "POST", "workspaces", `{"name":"Refused","slug":"refused"}`, "", 401, "AUTH_UNAUTHENTICATED")
	apiHTTP(t, a.base, "PATCH", "users/"+founder.ID, `{"roleIds":[]}`, a.token, 200, "")
	apiHTTP(t, a.base, "POST", "workspaces", `{"name":"Refused","slug":"refused"}`, login.AccessToken, 403, "AUTH_FORBIDDEN")
	if after := a.state.WorkspaceRows(t); after != before {
		t.Errorf("refused creations changed the records from %+v to %+v", before, after)
	}
}

func testIneligibleOwners(t *testing.T, a identityAdmin) {
	disabled := a.create(t, "suspended-owner")
	a.set(t, disabled, "staff", false, "staff[] disabled")
	a.create(t, "administrator-owner", a.adminRole)
	seen, before := a.audited(t), a.state.WorkspaceRows(t)
	for _, owner := range []string{"nobody", "suspended-owner", "administrator-owner"} {
		apiHTTP(t, a.base, "POST", "workspaces", workspaceBody("orphan", owner), a.token, 409, "WORKSPACE_OWNER_INELIGIBLE")
	}
	b, _ := apiHTTP(t, a.base, "POST", "workspaces", `{"name":"Orphan","slug":"orphan","ownerEmail":"nobody"}`, a.token, 400, "VALIDATION_FAILED")
	requireField(t, b, "ownerEmail")
	if after := a.state.WorkspaceRows(t); after != before {
		t.Errorf("refused owners changed the records from %+v to %+v", before, after)
	}
	refused := "failure WORKSPACE_OWNER_INELIGIBLE " + ` {"name": "orphan", "slug": "orphan"}`
	requireAudit(t, a, seen, "workspace.create", refused, refused, refused)

	// The refusals left the address free.
	a.set(t, disabled, "staff", true, "staff[]")
	a.newWorkspace(t, "orphan", "suspended-owner")
}

func testWorkspaceAddresses(t *testing.T, a identityAdmin) {
	a.create(t, "addressee")
	refuse := func(t *testing.T, slug string, status int, code string) []byte {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "POST", "workspaces", workspaceBody(slug, "addressee"), a.token, status, code)
		return b
	}

	t.Run("a readable form", func(t *testing.T) {
		for _, slug := range []string{"a", strings.Repeat("a", 41), "Capital", "two words", "-lead", "trail-", "two--dashes", "under_score", "caf\u00e9", "a/b"} {
			requireField(t, refuse(t, slug, 400, "VALIDATION_FAILED"), "slug")
		}
		b, _ := apiHTTP(t, a.base, "POST", "workspaces", `{"name":"No address","ownerEmail":"addressee@people.test"}`, a.token, 400, "VALIDATION_FAILED")
		requireField(t, b, "slug")
		for _, slug := range []string{"a1", strings.Repeat("a", 40), "2-b-3"} {
			if got := a.newWorkspace(t, slug, "addressee").Slug; got != slug {
				t.Errorf("slug = %q, want %q", got, slug)
			}
		}
	})

	t.Run("reserved", func(t *testing.T) {
		for _, slug := range []string{
			"api", "admin", "choose", "dashboard", "login", "logout", "register", "forgot-password", "reset-password",
			"verify-email", "accept-invitation", "workspaces", "invitations", "metrics", "livez", "readyz", "healthz", "health",
			"docs", "openapi", "swagger", "assets", "static", "public", "settings", "profile", "account", "inbox", "my-work", "new", "help",
		} {
			refuse(t, slug, 409, "WORKSPACE_SLUG_RESERVED")
		}
	})

	// Every top-level page and server route would hide a workspace of its name.
	t.Run("pages and routes are reserved", func(t *testing.T) {
		pages, err := os.ReadDir("web/app/pages")
		if err != nil {
			t.Fatal(err)
		}
		taken := map[string]bool{}
		for _, page := range pages {
			name := strings.TrimSuffix(page.Name(), ".vue")
			// The page index is the root, and [workspace] shows workspaces.
			if name != "index" && !strings.HasPrefix(name, "[") {
				taken[name] = true
			}
		}
		if !taken["login"] || !taken["admin"] {
			t.Fatalf("pages = %v, want login and admin among them", taken)
		}
		for _, op := range operations {
			taken[strings.Split(op.path, "/")[1]] = true
		}
		for name := range taken {
			refuse(t, name, 409, "WORKSPACE_SLUG_RESERVED")
		}
	})

	t.Run("taken", func(t *testing.T) {
		a.newWorkspace(t, "occupied", "addressee")
		before := a.state.WorkspaceRows(t)
		refuse(t, "occupied", 409, "WORKSPACE_SLUG_TAKEN")
		if after := a.state.WorkspaceRows(t); after != before {
			t.Errorf("a taken address changed the records from %+v to %+v", before, after)
		}
	})
}

func testWorkspaceRename(t *testing.T, a identityAdmin) {
	owner := a.create(t, "renamer")
	member := a.create(t, "rename-member")
	a.create(t, "rename-rival")
	created := a.newWorkspace(t, "before", "renamer")
	rival := a.newWorkspace(t, "rival", "rename-rival")
	a.state.AddMember(t, created.ID, member.ID)
	token := a.signIn(t, "renamer").AccessToken
	path := "workspaces/" + created.ID
	// patch changes the workspace as the caller saw it last in from.
	patch := func(t *testing.T, from workspace, changes string, status int, code string) workspace {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "PATCH", path, changeBody(from, changes), token, status, code)
		return decoded[workspace](t, b)
	}
	at := func(t *testing.T, slug string) workspace {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", "workspace-addresses/"+slug, "", token, 200, "")
		return decoded[workspace](t, b)
	}

	seen := a.audited(t)
	renamed := patch(t, created, `"slug":"after"`, 200, "")
	if renamed.ID != created.ID || renamed.Name != "before" || renamed.Slug != "after" || renamed.OwnerID != owner.ID || !renamed.UpdatedAt.After(created.UpdatedAt) {
		t.Errorf("renamed to %+v, want %s at after with a later update", renamed, created.ID)
	}
	for _, slug := range []string{"before", "after"} {
		if got := at(t, slug); got != renamed {
			t.Errorf("%s leads to %+v, want %+v", slug, got, renamed)
		}
	}
	named := patch(t, renamed, `"name":" New name "`, 200, "")
	if named.Name != "New name" || named.Slug != "after" {
		t.Errorf("after a new name: %+v, want New name at after", named)
	}
	requireAudit(t, a, seen, "workspace.update",
		"success "+created.ID+` {"slug": "after"}`, "success "+created.ID+` {"name": "New name"}`)

	t.Run("a former address stays with its workspace", func(t *testing.T) {
		apiHTTP(t, a.base, "POST", "workspaces", workspaceBody("before", "renamer"), a.token, 409, "WORKSPACE_SLUG_TAKEN")
		rivalToken := a.signIn(t, "rename-rival").AccessToken
		apiHTTP(t, a.base, "PATCH", "workspaces/"+rival.ID, changeBody(rival, `"slug":"before"`), rivalToken, 409, "WORKSPACE_SLUG_TAKEN")
		if got := patch(t, named, `"slug":"before"`, 200, ""); got.Slug != "before" {
			t.Errorf("slug = %q, want the former address before", got.Slug)
		}
		if got := at(t, "after"); got.ID != created.ID || got.Slug != "before" {
			t.Errorf("after leads to %+v, want %s at before", got, created.ID)
		}
	})

	t.Run("a refused change stores nothing", func(t *testing.T) {
		want := at(t, "before")
		for changes, code := range map[string]string{
			`"name":"Lost","slug":"rival"`: "WORKSPACE_SLUG_TAKEN",
			`"name":"Lost","slug":"login"`: "WORKSPACE_SLUG_RESERVED",
		} {
			patch(t, want, changes, 409, code)
		}
		for _, changes := range []string{`"slug":"Not Valid"`, `"name":" "`, `"ownerId":"` + member.ID + `"`} {
			patch(t, want, changes, 400, "VALIDATION_FAILED")
		}
		if got := at(t, "before"); got != want {
			t.Errorf("after refused changes: %+v, want %+v", got, want)
		}
	})

	t.Run("only the owner changes a workspace", func(t *testing.T) {
		memberToken := a.signIn(t, "rename-member").AccessToken
		b, _ := apiHTTP(t, a.base, "GET", path, "", memberToken, 200, "")
		before := decoded[workspace](t, b)
		apiHTTP(t, a.base, "PATCH", path, changeBody(before, `"name":"Mutiny"`), memberToken, 403, "AUTH_FORBIDDEN")
		apiHTTP(t, a.base, "PATCH", path, changeBody(before, `"slug":"login"`), memberToken, 403, "AUTH_FORBIDDEN")
		b, _ = apiHTTP(t, a.base, "GET", path, "", memberToken, 200, "")
		if got := decoded[workspace](t, b); got != before {
			t.Errorf("a member changed the workspace to %+v, want %+v", got, before)
		}
	})
}

// testStaleEdits changes a workspace that somebody else changed after the
// caller loaded it. The first change has to survive.
func testStaleEdits(t *testing.T, a identityAdmin) {
	a.create(t, "editor")
	member := a.create(t, "edit-member")
	loaded := a.newWorkspace(t, "edited", "editor")
	a.state.AddMember(t, loaded.ID, member.ID)
	token, memberToken := a.signIn(t, "editor").AccessToken, a.signIn(t, "edit-member").AccessToken
	path := "workspaces/" + loaded.ID
	change := func(t *testing.T, body string) workspace {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "PATCH", path, body, token, 200, "")
		return decoded[workspace](t, b)
	}
	requireStored := func(t *testing.T, want workspace) {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", path, "", token, 200, "")
		if got := decoded[workspace](t, b); got != want {
			t.Errorf("the workspace is %+v, want %+v", got, want)
		}
	}

	t.Run("the second of two edits", func(t *testing.T) {
		first := change(t, changeBody(loaded, `"name":"First"`))
		seen := a.audited(t)
		// Also with an address that would be refused for itself.
		for _, changes := range []string{`"name":"Second"`, `"slug":"edited-second"`, `"slug":"login"`} {
			apiHTTP(t, a.base, "PATCH", path, changeBody(loaded, changes), token, 409, "WORKSPACE_CHANGED")
		}
		requireStored(t, first)
		requireAudit(t, a, seen, "workspace.update",
			"failure WORKSPACE_CHANGED "+loaded.ID+` {"name": "Second"}`,
			"failure WORKSPACE_CHANGED "+loaded.ID+` {"slug": "edited-second"}`,
			"failure WORKSPACE_CHANGED "+loaded.ID+` {"slug": "login"}`)
		// Only the owner learns that there was another change.
		apiHTTP(t, a.base, "PATCH", path, changeBody(loaded, `"name":"Second"`), memberToken, 403, "AUTH_FORBIDDEN")
		if second := change(t, changeBody(first, `"name":"Second"`)); second.Name != "Second" {
			t.Errorf("an edit of the loaded change stores %+v, want the name Second", second)
		}
	})

	t.Run("an edit that does not say what it started from", func(t *testing.T) {
		b, _ := apiHTTP(t, a.base, "PATCH", path, `{"name":"Blind"}`, token, 400, "VALIDATION_FAILED")
		requireField(t, b, "updatedAt")
	})

	t.Run("microseconds count, and every change is later", func(t *testing.T) {
		// As a server leaves it whose clock was ahead of this one.
		a.state.SetWorkspaceUpdated(t, loaded.ID, time.Date(2100, 1, 2, 3, 4, 5, 123456000, time.UTC))
		apiHTTP(t, a.base, "PATCH", path, `{"updatedAt":"2100-01-02T03:04:05.123Z","name":"Rounded"}`, token, 409, "WORKSPACE_CHANGED")
		apiHTTP(t, a.base, "PATCH", path, `{"updatedAt":"2100-01-02T03:04:05.123455Z","name":"Earlier"}`, token, 409, "WORKSPACE_CHANGED")
		saved := change(t, `{"updatedAt":"2100-01-02T03:04:05.123456789Z","name":"Precise"}`)
		if want := time.Date(2100, 1, 2, 3, 4, 5, 123457000, time.UTC); !saved.UpdatedAt.Equal(want) {
			t.Errorf("updated at %s, want %s", saved.UpdatedAt, want)
		}
		transferred := a.transfer(t, token, loaded.ID, member.ID, 200, "")
		if want := time.Date(2100, 1, 2, 3, 4, 5, 123458000, time.UTC); !transferred.UpdatedAt.Equal(want) {
			t.Errorf("transferred at %s, want %s", transferred.UpdatedAt, want)
		}
		apiHTTP(t, a.base, "PATCH", path, changeBody(saved, `"name":"Before the transfer"`), memberToken, 409, "WORKSPACE_CHANGED")
		requireStored(t, transferred)
	})
}

func testWorkspaceIsolation(t *testing.T, a identityAdmin) {
	owner := a.create(t, "insider")
	a.create(t, "outsider")
	private := a.newWorkspace(t, "private", "insider")
	insider := a.signIn(t, "insider").AccessToken
	b, _ := apiHTTP(t, a.base, "PATCH", "workspaces/"+private.ID, changeBody(private, `"slug":"private-now"`), insider, 200, "")
	renamed := decoded[workspace](t, b)

	const unknown = "01930000-0000-7000-8000-00000000dead"
	outsider := a.signIn(t, "outsider").AccessToken
	// What exists must look exactly like what does not.
	read := func(method, path, body string) string {
		t.Helper()
		b, _ := apiHTTP(t, a.base, method, path, body, outsider, 404, "NOT_FOUND")
		return string(b)
	}
	missing := read("GET", "workspaces/"+unknown, "")
	for name, got := range map[string]string{
		"by ID":                read("GET", "workspaces/"+private.ID, ""),
		"by address":           read("GET", "workspace-addresses/private-now", ""),
		"by former address":    read("GET", "workspace-addresses/private", ""),
		"by unknown address":   read("GET", "workspace-addresses/unheard-of", ""),
		"change":               read("PATCH", "workspaces/"+private.ID, changeBody(renamed, `"name":"Mine"`)),
		"stale change":         read("PATCH", "workspaces/"+private.ID, changeBody(private, `"name":"Mine"`)),
		"change to a reserved": read("PATCH", "workspaces/"+private.ID, changeBody(renamed, `"slug":"login"`)),
		"change of an unknown": read("PATCH", "workspaces/"+unknown, changeBody(renamed, `"name":"Mine"`)),
	} {
		if got != missing {
			t.Errorf("%s answers %s, want %s", name, got, missing)
		}
	}
	apiHTTP(t, a.base, "GET", "workspaces/not-a-uuid", "", outsider, 400, "BAD_REQUEST")

	t.Run("the owner is always a member", func(t *testing.T) {
		if err := a.state.DeleteMembership(t, private.ID, owner.ID); err == nil {
			t.Error("the database removed the membership of the owner")
		}
		apiHTTP(t, a.base, "GET", "workspaces/"+private.ID, "", insider, 200, "")
	})
}

func testWorkspaceLists(t *testing.T, a identityAdmin) {
	a.create(t, "list-empty")
	b, _ := apiHTTP(t, a.base, "GET", "workspaces", "", a.signIn(t, "list-empty").AccessToken, 200, "")
	if got := decoded[workspacePage](t, b); len(got.Items) != 0 || got.Total != 0 || got.Page != 1 || got.Limit != 20 {
		t.Errorf("list of a new user = %s, want an empty first page of 20", b)
	}

	member := a.create(t, "list-member")
	a.create(t, "list-other")
	create := func(name, slug, owner string) workspace {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "POST", "workspaces", `{"name":"`+name+`","slug":"`+slug+`","ownerEmail":"`+owner+`@people.test"}`, a.token, 201, "")
		return decoded[workspace](t, b)
	}
	later := create("0002 same", "list-c", "list-member")
	twin := create("0002 same", "list-a", "list-member")
	joined := create("0001 first", "list-b", "list-other")
	create("0000 hidden", "list-d", "list-other")
	a.state.AddMember(t, joined.ID, member.ID)
	token := a.signIn(t, "list-member").AccessToken
	// An alias must not list its workspace twice.
	apiHTTP(t, a.base, "PATCH", "workspaces/"+later.ID, changeBody(later, `"slug":"list-c-renamed"`), token, 200, "")

	list := func(query string) (ids []string, page workspacePage) {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", "workspaces"+query, "", token, 200, "")
		page = decoded[workspacePage](t, b)
		for _, item := range page.Items {
			ids = append(ids, item.ID)
		}
		return ids, page
	}
	if ids, page := list(""); !slices.Equal(ids, []string{joined.ID, later.ID, twin.ID}) || page.Total != 3 {
		t.Errorf("list = %+v, want the workspace 0001, then both 0002 in order of creation", page)
	}
	if ids, page := list("?limit=1&page=2"); !slices.Equal(ids, []string{later.ID}) || page.Total != 3 || page.Page != 2 || page.Limit != 1 || page.Items[0].Slug != "list-c-renamed" {
		t.Errorf("second page = %+v, want the renamed workspace alone", page)
	}
	b, _ = apiHTTP(t, a.base, "GET", "workspaces?limit=101", "", token, 400, "VALIDATION_FAILED")
	requireField(t, b, "limit")
	apiHTTP(t, a.base, "GET", "admin/workspaces", "", token, 403, "AUTH_FORBIDDEN")

	b, _ = apiHTTP(t, a.base, "GET", "admin/workspaces?limit=3", "", a.token, 200, "")
	page := decoded[struct {
		Items              []installedWorkspace
		Total, Page, Limit int
	}](t, b)
	if len(page.Items) != 3 || page.Total != a.state.WorkspaceRows(t).Workspaces || page.Page != 1 || page.Limit != 3 {
		t.Fatalf("installation list = %s, want 3 items and every workspace counted", b)
	}
	if got := page.Items[1]; got.ID != joined.ID || got.Name != "0001 first" || got.Slug != "list-b" || got.Owner.Name != "list-other" || got.Owner.Email != "list-other@people.test" {
		t.Errorf("second workspace = %+v, want 0001 first of list-other", got)
	}
	if page.Items[0].Name != "0000 hidden" || page.Items[2].Slug != "list-c-renamed" || page.Items[2].Owner.ID != member.ID {
		t.Errorf("installation list = %s, want it by name", b)
	}
	b, _ = apiHTTP(t, a.base, "GET", "admin/workspaces?limit=101", "", a.token, 400, "VALIDATION_FAILED")
	requireField(t, b, "limit")
}

func testWorkspaceRaces(t *testing.T, a identityAdmin) {
	a.create(t, "racer-one")
	a.create(t, "racer-two")
	tokens := []string{a.signIn(t, "racer-one").AccessToken, a.signIn(t, "racer-two").AccessToken}
	// both runs two requests at once and returns their statuses in order.
	both := func(t *testing.T, send func(i int) (int, signedIn, error)) []int {
		t.Helper()
		statuses := make([]int, 2)
		var wg sync.WaitGroup
		for i := range statuses {
			wg.Go(func() {
				var err error
				if statuses[i], _, err = send(i); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		return statuses
	}

	t.Run("one of two creations gets the address", func(t *testing.T) {
		for round := range 5 {
			before := a.state.WorkspaceRows(t)
			slug := fmt.Sprintf("contested-%d", round)
			owners := []string{"racer-one", "racer-two"}
			statuses := both(t, func(i int) (int, signedIn, error) {
				return tryHTTP(t.Context(), a.base, "POST", "workspaces", workspaceBody(slug, owners[i]), a.token)
			})
			if slices.Sort(statuses); !slices.Equal(statuses, []int{201, 409}) {
				t.Fatalf("round %d: creations = %v, want one 201 and one 409", round, statuses)
			}
			want := support.WorkspaceRows{Workspaces: before.Workspaces + 1, Memberships: before.Memberships + 1, Slugs: before.Slugs + 1}
			if got := a.state.WorkspaceRows(t); got != want {
				t.Errorf("round %d: records = %+v, want %+v", round, got, want)
			}
		}
	})

	t.Run("one of two edits from the same state is stored", func(t *testing.T) {
		w := a.newWorkspace(t, "edited-twice", "racer-one")
		// Both read the workspace only after they waited for it.
		release := a.state.HoldRow(t, "workspaces", w.ID)
		result := make(chan []int, 1)
		go func() {
			result <- both(t, func(i int) (int, signedIn, error) {
				return tryHTTP(t.Context(), a.base, "PATCH", "workspaces/"+w.ID, changeBody(w, fmt.Sprintf(`"name":"Edit %d"`, i)), tokens[0])
			})
		}()
		a.state.AwaitBlocked(t, 2)
		release()
		statuses := <-result
		stored := "Edit 0"
		if statuses[1] == 200 {
			stored = "Edit 1"
		}
		if slices.Sort(statuses); !slices.Equal(statuses, []int{200, 409}) {
			t.Fatalf("edits = %v, want one 200 and one 409", statuses)
		}
		b, _ := apiHTTP(t, a.base, "GET", "workspaces/"+w.ID, "", tokens[0], 200, "")
		if got := decoded[workspace](t, b); got.Name != stored {
			t.Errorf("name = %q, want %q of the edit that succeeded", got.Name, stored)
		}
	})

	t.Run("two workspaces cannot swap addresses", func(t *testing.T) {
		slugs := []string{"swap-one", "swap-two"}
		one, two := a.newWorkspace(t, slugs[0], "racer-one"), a.newWorkspace(t, slugs[1], "racer-two")
		swapped := []workspace{one, two}
		for round := range 5 {
			statuses := both(t, func(i int) (int, signedIn, error) {
				return tryHTTP(t.Context(), a.base, "PATCH", "workspaces/"+swapped[i].ID, changeBody(swapped[i], `"slug":"`+slugs[1-i]+`"`), tokens[i])
			})
			if !slices.Equal(statuses, []int{409, 409}) {
				t.Fatalf("round %d: renames = %v, want two 409", round, statuses)
			}
		}
	})
}
