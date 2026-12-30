package migration_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"testing"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// defaultPreferences is what an account has that never chose anything.
const defaultPreferences = `{"theme":"light","accent":"black","density":"standard","fontSize":"medium","motion":"system",
	"sidebarAppearance":"neutral","language":"","timeZone":"","dateFormat":"medium","timeFormat":"24h","firstWeekday":"monday",
	"singleKeyShortcuts":true}`

// with returns the JSON object base with the members of changes replaced.
func with(t *testing.T, base, changes string) string {
	t.Helper()
	merged := map[string]any{}
	for _, object := range []string{base, changes} {
		var members map[string]any
		if err := json.Unmarshal([]byte(object), &members); err != nil {
			t.Fatalf("%v in %s", err, object)
		}
		maps.Copy(merged, members)
	}
	out, err := json.Marshal(merged)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func (a identityAdmin) requirePreferences(t *testing.T, token, want string) {
	t.Helper()
	if b, _ := authHTTP(t, a.base, "GET", "me/preferences", "", token, 200, ""); !sameJSON(t, b, want) {
		t.Errorf("preferences = %s, want %s", b, want)
	}
}

// prefer changes preferences and requires them all as the answer and as the
// next read shows them.
func (a identityAdmin) prefer(t *testing.T, token, changes, want string) {
	t.Helper()
	if b, _ := authHTTP(t, a.base, "PATCH", "me/preferences", changes, token, 200, ""); !sameJSON(t, b, want) {
		t.Errorf("after %s the answer is %s, want %s", changes, b, want)
	}
	a.requirePreferences(t, token, want)
}

// testPreferences saves personal settings on a server of its own.
func testPreferences(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	a := identityAdmin{base: "http://" + addr, state: support.OpenState(t, cfg)}
	a.token = signInAs(t, a.base, "admin@example.test", adminPassword).AccessToken

	t.Run("account", func(t *testing.T) { testAccountPreferences(t, a) })
	t.Run("refused account preferences", func(t *testing.T) { testRefusedPreferences(t, a) })
	t.Run("simultaneous saves of the account", func(t *testing.T) { testSimultaneousPreferences(t, a) })
	t.Run("navigation", func(t *testing.T) { testSavedNavigation(t, a) })
	t.Run("access to navigation", func(t *testing.T) { testNavigationAccess(t, a) })
	t.Run("refused navigation", func(t *testing.T) { testRefusedNavigation(t, a) })
	t.Run("the display of work items", func(t *testing.T) { testSavedDisplay(t, a) })
	t.Run("refused displays", func(t *testing.T) { testRefusedDisplay(t, a) })
	t.Run("visibility of favorites", func(t *testing.T) { testFavoriteVisibility(t, a) })
	t.Run("favorites follow the permissions", func(t *testing.T) { testFavoritePermissions(t, a) })
	t.Run("favorite projects, folders and lists", func(t *testing.T) { testFavoriteResources(t, a) })
	t.Run("refused projects, folders and lists", func(t *testing.T) { testRefusedResources(t, a) })
	t.Run("favorites follow the access to a place", func(t *testing.T) { testFavoriteReach(t, a) })
	t.Run("expanded branches", func(t *testing.T) { testExpandedBranches(t, a) })
	t.Run("the end of a membership", func(t *testing.T) { testNavigationEnds(t, a) })
	t.Run("simultaneous saves of navigation", func(t *testing.T) { testSimultaneousNavigation(t, a) })
	t.Run("a transfer while the owner arranges the sidebar", func(t *testing.T) { testNavigationDuringTransfer(t, a) })
	t.Run("a change of permissions during a save", func(t *testing.T) { testNavigationDuringChanges(t, a) })
}

func testAccountPreferences(t *testing.T, a identityAdmin) {
	a.create(t, "prefs-reader")
	a.create(t, "prefs-neighbour")
	token := a.signIn(t, "prefs-reader").AccessToken
	seen := a.audited(t)
	a.requirePreferences(t, token, defaultPreferences)

	// The first save stores one field and leaves the others at their defaults.
	want := with(t, defaultPreferences, `{"singleKeyShortcuts":false}`)
	a.prefer(t, token, `{"singleKeyShortcuts":false}`, want)
	const all = `{"theme":"dark","accent":"teal","density":"compact","fontSize":"large","motion":"reduced",
		"sidebarAppearance":"accent","language":"id","timeZone":"America/Argentina/Buenos_Aires","dateFormat":"iso",
		"timeFormat":"12h","firstWeekday":"sunday","singleKeyShortcuts":true}`
	a.prefer(t, token, all, all)
	want = with(t, all, `{"theme":"light","accent":"rose"}`)
	a.prefer(t, token, `{"theme":"light","accent":"rose"}`, want)
	a.prefer(t, token, `{}`, want)
	if after := a.audited(t); after != seen {
		t.Errorf("personal settings left %d audit events, want none", after-seen)
	}
	a.requirePreferences(t, a.signIn(t, "prefs-reader").AccessToken, want)
	a.requirePreferences(t, a.signIn(t, "prefs-neighbour").AccessToken, defaultPreferences)

	want = with(t, want, `{"language":"","timeZone":""}`)
	a.prefer(t, token, `{"language":"","timeZone":""}`, want)
	for _, zone := range []string{"UTC", "Etc/GMT+7", "America/Port-au-Prince", "Asia/Jakarta"} {
		a.prefer(t, token, `{"timeZone":"`+zone+`"}`, with(t, want, `{"timeZone":"`+zone+`"}`))
	}

	t.Run("under every identity and before a choice", func(t *testing.T) {
		a.dual(t, "prefs-two-hats")
		undecided := a.signIn(t, "prefs-two-hats").AccessToken
		want := with(t, defaultPreferences, `{"theme":"dark"}`)
		a.prefer(t, undecided, `{"theme":"dark"}`, want)
		administrator := selected(t, a.base, undecided, "administrator").AccessToken
		want = with(t, want, `{"density":"compact"}`)
		a.prefer(t, administrator, `{"density":"compact"}`, want)
		a.requirePreferences(t, selected(t, a.base, administrator, "staff").AccessToken, want)
	})
}

func testRefusedPreferences(t *testing.T, a identityAdmin) {
	a.create(t, "prefs-refused")
	token := a.signIn(t, "prefs-refused").AccessToken
	want := with(t, defaultPreferences, `{"accent":"green","timeZone":"Asia/Jakarta"}`)
	a.prefer(t, token, `{"accent":"green","timeZone":"Asia/Jakarta"}`, want)
	for _, tt := range []struct{ field, value string }{
		{"theme", `"sepia"`}, {"theme", `""`}, {"accent", `"#ff0000"`}, {"density", `"dense"`}, {"fontSize", `"huge"`},
		{"motion", `"none"`}, {"sidebarAppearance", `"dark"`}, {"language", `"fr"`}, {"language", `"id-ID"`},
		{"timeZone", `"Asia/Atlantis"`}, {"timeZone", `"Local"`}, {"timeZone", `"Factory"`}, {"timeZone", `"+07:00"`},
		{"timeZone", `"posix/Asia/Jakarta"`}, {"timeZone", `"asia/jakarta"`}, {"timeZone", `"../Asia/Jakarta"`},
		{"dateFormat", `"DD/MM/YYYY"`}, {"timeFormat", `"24"`}, {"firstWeekday", `"friday"`}, {"colour", `"red"`},
	} {
		t.Run(tt.field+" "+tt.value, func(t *testing.T) {
			// The accent is valid, and must not be saved without the rest.
			b, _ := authHTTP(t, a.base, "PATCH", "me/preferences", `{"accent":"rose","`+tt.field+`":`+tt.value+`}`, token, 400, "VALIDATION_FAILED")
			requireField(t, b, tt.field)
		})
	}
	authHTTP(t, a.base, "PATCH", "me/preferences", `{"singleKeyShortcuts":"yes"}`, token, 400, "BAD_REQUEST")
	a.requirePreferences(t, token, want)
	for _, method := range []string{"GET", "PATCH"} {
		authHTTP(t, a.base, method, "me/preferences", "", "", 401, "AUTH_UNAUTHENTICATED")
	}
}

// call is a request and the status it must get.
type call struct {
	method, path, body, token string
	want                      int
	// answer is the JSON it must get, empty when that does not matter.
	answer string
}

// together starts the calls in their order. release ends a lock that each of
// them needs, so all have begun before the first one ends.
func (a identityAdmin) together(t *testing.T, release func(), calls ...call) {
	t.Helper()
	type result struct {
		call
		status int
		got    []byte
		err    error
	}
	results := make(chan result, len(calls))
	for i, c := range calls {
		go func() {
			status, got, err := sendHTTP(t.Context(), a.base, c.method, c.path, c.body, c.token)
			results <- result{c, status, got, err}
		}()
		a.state.AwaitBlocked(t, i+1)
	}
	release()
	for range calls {
		switch r := <-results; {
		case r.err != nil:
			t.Error(r.err)
		case r.status != r.want:
			t.Errorf("%s %s %s = %d, want %d", r.method, r.path, r.body, r.status, r.want)
		case r.answer != "" && !sameJSON(t, r.got, r.answer):
			t.Errorf("%s %s %s answers %s, want %s", r.method, r.path, r.body, r.got, r.answer)
		}
	}
}

func testSimultaneousPreferences(t *testing.T, a identityAdmin) {
	u := a.create(t, "prefs-two-devices")
	token := a.signIn(t, "prefs-two-devices").AccessToken
	save := func(body string) call {
		return call{method: "PATCH", path: "auth/me/preferences", body: body, token: token, want: 200}
	}
	a.together(t, a.state.HoldRow(t, "users", u.ID),
		save(`{"theme":"dark"}`), save(`{"density":"compact"}`), save(`{"timeZone":"Asia/Jakarta"}`))
	want := with(t, defaultPreferences, `{"theme":"dark","density":"compact","timeZone":"Asia/Jakarta"}`)
	a.requirePreferences(t, token, want)

	a.together(t, a.state.HoldPreferences(t, u.ID), save(`{"theme":"light"}`), save(`{"language":"id"}`))
	a.requirePreferences(t, token, with(t, want, `{"theme":"light","language":"id"}`))

	t.Run("a first save while the account ends", func(t *testing.T) {
		u := a.create(t, "prefs-ending")
		token := a.signIn(t, "prefs-ending").AccessToken
		a.together(t, a.state.HoldRow(t, "users", u.ID),
			call{method: "DELETE", path: "users/" + u.ID, token: a.token, want: 204},
			call{method: "PATCH", path: "auth/me/preferences", body: `{"theme":"dark"}`, token: token, want: 401})
	})
}

// defaultNavigation is what a member has who never arranged the sidebar.
const defaultNavigation = `{"sidebarWidth":316,"collapsed":false,"collapsedGroups":[],"hiddenSections":[],"sectionOrder":[],"favorites":[],"expandedBranches":[]}`

func navigationPath(workspaceID string) string { return "workspaces/" + workspaceID + "/navigation" }

func (a identityAdmin) requireNavigation(t *testing.T, token, workspaceID, want string) {
	t.Helper()
	if b, _ := apiHTTP(t, a.base, "GET", navigationPath(workspaceID), "", token, 200, ""); !sameJSON(t, b, want) {
		t.Errorf("navigation = %s, want %s", b, want)
	}
}

// arrange changes the navigation and requires all of it as the answer and as
// the next read shows it.
func (a identityAdmin) arrange(t *testing.T, token, workspaceID, changes, want string) {
	t.Helper()
	if b, _ := apiHTTP(t, a.base, "PATCH", navigationPath(workspaceID), changes, token, 200, ""); !sameJSON(t, b, want) {
		t.Errorf("after %s the answer is %s, want %s", changes, b, want)
	}
	a.requireNavigation(t, token, workspaceID, want)
}

func testSavedNavigation(t *testing.T, a identityAdmin) {
	a.create(t, "nav-pilot")
	guest := a.create(t, "nav-copilot")
	first, second := a.newWorkspace(t, "nav-cockpit", "nav-pilot"), a.newWorkspace(t, "nav-hangar", "nav-pilot")
	a.state.AddMember(t, first.ID, guest.ID)
	owner, member := a.signIn(t, "nav-pilot").AccessToken, a.signIn(t, "nav-copilot").AccessToken
	seen := a.audited(t)
	a.requireNavigation(t, owner, first.ID, defaultNavigation)

	want := with(t, defaultNavigation, `{"collapsed":true}`)
	a.arrange(t, owner, first.ID, `{"collapsed":true}`, want)
	const all = `{"sidebarWidth":320,"collapsed":false,"collapsedGroups":["work","folder:01930000-0000-7000-8000-00000000dead"],
		"hiddenSections":["reports"],"sectionOrder":["work","people","reports"],
		"favorites":[{"type":"destination","id":"settings"},{"type":"destination","id":"inbox"},{"type":"destination","id":"home"}],
		"expandedBranches":["01930000-0000-7000-8000-00000000dead"]}`
	a.arrange(t, owner, first.ID, all, all)
	// A list is replaced as a whole, and an empty one clears it.
	const changes = `{"sidebarWidth":200,"collapsedGroups":[],"sectionOrder":["people","work"],"favorites":[{"type":"destination","id":"home"},{"type":"destination","id":"members"}]}`
	want = with(t, all, changes)
	a.arrange(t, owner, first.ID, changes, want)
	a.arrange(t, owner, first.ID, `{}`, want)

	a.requireNavigation(t, owner, second.ID, defaultNavigation)
	a.requireNavigation(t, member, first.ID, defaultNavigation)
	a.arrange(t, owner, second.ID, `{"sidebarWidth":480}`, with(t, defaultNavigation, `{"sidebarWidth":480}`))
	a.arrange(t, member, first.ID, `{"sidebarWidth":200}`, with(t, defaultNavigation, `{"sidebarWidth":200}`))
	a.requireNavigation(t, owner, first.ID, want)
	if after := a.audited(t); after != seen {
		t.Errorf("personal settings left %d audit events, want none", after-seen)
	}
	a.requireNavigation(t, a.signIn(t, "nav-pilot").AccessToken, first.ID, want)
}

func testNavigationAccess(t *testing.T, a identityAdmin) {
	a.create(t, "nav-insider")
	a.create(t, "nav-outsider")
	a.dual(t, "nav-insider-dual")
	w := a.newWorkspace(t, "nav-vault", "nav-insider")
	dual := a.newWorkspace(t, "nav-vault-dual", "nav-insider-dual")
	a.arrange(t, a.signIn(t, "nav-insider").AccessToken, w.ID, `{"collapsed":true}`, with(t, defaultNavigation, `{"collapsed":true}`))
	outsider := a.signIn(t, "nav-outsider").AccessToken
	// Choosing an identity voids the token of that session, so each has its own.
	undecided := a.signIn(t, "nav-insider-dual").AccessToken
	administrator := selected(t, a.base, a.signIn(t, "nav-insider-dual").AccessToken, "administrator").AccessToken
	for _, tt := range []struct {
		name, token, workspaceID string
		status                   int
		code                     string
	}{
		{"not a member", outsider, w.ID, 404, "NOT_FOUND"},
		{"unknown workspace", outsider, unknownID, 404, "NOT_FOUND"},
		{"malformed ID", outsider, "vault", 400, "BAD_REQUEST"},
		{"no identity chosen", undecided, dual.ID, 403, "AUTH_IDENTITY_REQUIRED"},
		{"signed out", "", w.ID, 401, "AUTH_UNAUTHENTICATED"},
		{"Administrator", administrator, dual.ID, 403, "AUTH_FORBIDDEN"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			apiHTTP(t, a.base, "GET", navigationPath(tt.workspaceID), "", tt.token, tt.status, tt.code)
			// To someone else even a refused favorite looks like no workspace.
			for _, body := range []string{`{"collapsed":false}`, `{"favorites":[{"type":"destination","id":"nowhere"}]}`} {
				apiHTTP(t, a.base, "PATCH", navigationPath(tt.workspaceID), body, tt.token, tt.status, tt.code)
			}
		})
	}
}

// jsonNames returns a JSON list of n different names of the given length.
func jsonNames(n, length int) string {
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("%0*d", length, i)
	}
	return jsonList(names)
}

func testRefusedNavigation(t *testing.T, a identityAdmin) {
	a.create(t, "nav-strict")
	w := a.newWorkspace(t, "nav-strict", "nav-strict")
	token := a.signIn(t, "nav-strict").AccessToken
	want := with(t, defaultNavigation, `{"collapsedGroups":`+jsonNames(100, 64)+`,"favorites":[{"type":"destination","id":"home"}]}`)
	a.arrange(t, token, w.ID, `{"collapsedGroups":`+jsonNames(100, 64)+`,"favorites":[{"type":"destination","id":"home"}]}`, want)

	pinned := func(n int) string {
		favorites := make([]string, n)
		for i := range favorites {
			favorites[i] = fmt.Sprintf(`{"type":"destination","id":"%d"}`, i)
		}
		return "[" + strings.Join(favorites, ",") + "]"
	}
	for _, tt := range []struct{ name, field, value string }{
		{"too narrow", "sidebarWidth", "199"},
		{"too wide", "sidebarWidth", "481"},
		{"too many groups", "collapsedGroups", jsonNames(101, 3)},
		{"a long name", "collapsedGroups", jsonNames(1, 65)},
		{"a repeated name", "hiddenSections", `["work","work"]`},
		{"an empty name", "hiddenSections", `[""]`},
		{"text as a name", "sectionOrder", `["My work"]`},
		{"no list", "sectionOrder", `"work"`},
		{"too many favorites", "favorites", pinned(51)},
		{"a repeated favorite", "favorites", `[{"type":"destination","id":"home"},{"type":"destination","id":"home"}]`},
		{"an unknown destination", "favorites", `[{"type":"destination","id":"billing"}]`},
		{"an unknown type", "favorites", `[{"type":"board","id":"home"}]`},
		{"a favorite without an ID", "favorites", `[{"type":"destination"}]`},
		{"an unknown field", "colour", `"red"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// The other field is valid, and must not be saved without the rest.
			b, _ := apiHTTP(t, a.base, "PATCH", navigationPath(w.ID), `{"collapsed":true,"`+tt.field+`":`+tt.value+`}`, token, 400, "VALIDATION_FAILED")
			requireField(t, b, tt.field)
		})
	}
	b, _ := apiHTTP(t, a.base, "PATCH", navigationPath(w.ID), `{"favorites":[{"type":"destination","id":"home","label":"Mine"}]}`, token, 400, "VALIDATION_FAILED")
	requireField(t, b, "favorites.0.label")
	a.requireNavigation(t, token, w.ID, want)
}

// destinations returns the change that pins these destinations in this order.
func destinations(ids ...string) string {
	favorites := make([]string, len(ids))
	for i, id := range ids {
		favorites[i] = `{"type":"destination","id":"` + id + `"}`
	}
	return `{"favorites":[` + strings.Join(favorites, ",") + `]}`
}

// refuse requires that the member cannot save pins, and that the answer does not
// tell a favorite they may not open from one that does not exist.
func (a identityAdmin) refuse(t *testing.T, token, workspaceID, pins string) {
	t.Helper()
	hidden, _ := apiHTTP(t, a.base, "PATCH", navigationPath(workspaceID), pins, token, 400, "VALIDATION_FAILED")
	unknown, _ := apiHTTP(t, a.base, "PATCH", navigationPath(workspaceID), destinations("nowhere"), token, 400, "VALIDATION_FAILED")
	if string(hidden) != string(unknown) {
		t.Errorf("a hidden favorite answers %s, an unknown one %s", hidden, unknown)
	}
}

func testFavoriteVisibility(t *testing.T, a identityAdmin) {
	a.create(t, "nav-captain")
	mate := a.create(t, "nav-mate")
	w := a.newWorkspace(t, "nav-frigate", "nav-captain")
	a.state.AddMember(t, w.ID, mate.ID)
	former, successor := a.signIn(t, "nav-captain").AccessToken, a.signIn(t, "nav-mate").AccessToken
	const (
		pins    = `{"favorites":[{"type":"destination","id":"home"},{"type":"destination","id":"settings"},{"type":"destination","id":"members"}]}`
		allowed = `{"favorites":[{"type":"destination","id":"home"},{"type":"destination","id":"members"}]}`
	)
	a.arrange(t, former, w.ID, pins, with(t, defaultNavigation, pins))
	a.refuse(t, successor, w.ID, pins)
	a.requireNavigation(t, successor, w.ID, defaultNavigation)

	a.transfer(t, former, w.ID, mate.ID, 200, "")
	a.requireNavigation(t, former, w.ID, with(t, defaultNavigation, allowed))
	// The answer to an unrelated change leaves it out as well.
	a.arrange(t, former, w.ID, `{"collapsed":true}`, with(t, with(t, defaultNavigation, allowed), `{"collapsed":true}`))
	a.refuse(t, former, w.ID, pins)
	a.arrange(t, successor, w.ID, pins, with(t, defaultNavigation, pins))
}

// testFavoritePermissions pins what a member may open and then changes what they
// may open. A favorite that disappears stays saved and returns with the right.
func testFavoritePermissions(t *testing.T, a identityAdmin) {
	pinned := func(ids ...string) string { return with(t, defaultNavigation, destinations(ids...)) }

	t.Run("the pages of every member", func(t *testing.T) {
		s := a.newTeam(t, "nav-open")
		_, token := s.member(t, "nav-open-member")
		a.arrange(t, token, s.w.ID, destinations("trash", "my-work", "projects", "timesheets", "analytics", "members", "access", "home"), pinned("trash", "my-work", "projects", "timesheets", "analytics", "members", "access", "home"))
		a.requireNavigation(t, token, s.w.ID, pinned("trash", "my-work", "projects", "timesheets", "analytics", "members", "access", "home"))
	})
	t.Run("a role edit", func(t *testing.T) {
		s := a.newTeam(t, "nav-edited")
		settling := s.role(t, "Settling", all("workspace.update")...)
		_, token := s.member(t, "nav-settling", settling)
		a.arrange(t, token, s.w.ID, destinations("settings", "access", "home"), pinned("settings", "access", "home"))
		settling = s.edit(t, s.owner, settling, `"grants":[]`, 200, "")
		a.requireNavigation(t, token, s.w.ID, pinned("access", "home"))
		a.refuse(t, token, s.w.ID, destinations("settings"))
		s.edit(t, s.owner, settling, `"grants":`+jsonOf(all("workspace.update")), 200, "")
		a.requireNavigation(t, token, s.w.ID, pinned("settings", "access", "home"))
	})
	t.Run("schedules in one project", func(t *testing.T) {
		s := a.newWorkplace(t, "nav-schedules", "NAVS")
		id, token := s.member(t, "nav-scheduler")
		a.refuse(t, token, s.w.ID, destinations("recurring-work-items"))
		s.assign(t, s.project.ID, id, s.role(t, "Scheduler", all("recurring_work_item.manage")...))
		a.arrange(t, token, s.w.ID, destinations("recurring-work-items", "home"), pinned("recurring-work-items", "home"))
		s.edit(t, s.owner, s.roles(t)["Scheduler"], `"grants":[]`, 200, "")
		a.requireNavigation(t, token, s.w.ID, pinned("home"))
	})
	t.Run("an assignment", func(t *testing.T) {
		s := a.newTeam(t, "nav-assigned")
		admin := []workspaceRole{s.roles(t)["Admin"]}
		id, token := s.member(t, "nav-assignee")
		a.refuse(t, token, s.w.ID, destinations("home", "settings"))
		s.replace(t, s.owner, s.w.ID, id, admin, nil, 200, "")
		a.arrange(t, token, s.w.ID, destinations("roles", "home", "settings"), pinned("roles", "home", "settings"))
		s.replace(t, s.owner, s.w.ID, id, nil, admin, 200, "")
		a.requireNavigation(t, token, s.w.ID, pinned("home"))
		s.replace(t, s.owner, s.w.ID, id, admin, nil, 200, "")
		a.requireNavigation(t, token, s.w.ID, pinned("roles", "home", "settings"))
	})
	t.Run("a transfer", func(t *testing.T) {
		s := a.newTeam(t, "nav-handed")
		heir, token := s.member(t, "nav-handed-heir")
		all := destinations("settings", "roles", "access", "members", "home")
		a.arrange(t, s.owner, s.w.ID, all, with(t, defaultNavigation, all))
		a.refuse(t, token, s.w.ID, destinations("roles"))
		a.transfer(t, s.owner, s.w.ID, heir, 200, "")
		a.requireNavigation(t, s.owner, s.w.ID, pinned("access", "members", "home"))
		a.arrange(t, token, s.w.ID, all, with(t, defaultNavigation, all))
		a.transfer(t, token, s.w.ID, s.w.OwnerID, 200, "")
		a.requireNavigation(t, s.owner, s.w.ID, with(t, defaultNavigation, all))
	})
	// The ownership alone lets the owner manage roles and nothing else.
	t.Run("an owner whose roles lack a permission", func(t *testing.T) {
		s := a.newTeam(t, "nav-powerless")
		a.arrange(t, s.owner, s.w.ID, destinations("settings", "roles"), pinned("settings", "roles"))
		s.replace(t, s.owner, s.w.ID, s.w.OwnerID, nil, []workspaceRole{s.roles(t)["Owner"]}, 200, "")
		a.requireNavigation(t, s.owner, s.w.ID, pinned("roles"))
		a.refuse(t, s.owner, s.w.ID, destinations("settings"))
	})
	t.Run("what each permission opens", func(t *testing.T) {
		s := a.newTeam(t, "nav-opening")
		project := a.state.InsertScope(t, s.w.ID, s.w.ID, "project", false)
		for i, tt := range []struct {
			permission, scope           string
			roles, settings, automation bool
		}{
			{"workspace.manage_roles", s.w.ID, true, false, false},
			{"membership.invite", s.w.ID, true, false, false},
			{"membership.assign_roles", s.w.ID, true, false, false},
			{"membership.assign_roles", project, true, false, false},
			{"membership.invite", project, false, false, false},
			{"membership.remove", s.w.ID, false, false, false},
			{"workspace.update", s.w.ID, false, true, false},
			{"workspace.update", project, false, false, false},
			{"automation.view", s.w.ID, false, false, true},
			{"automation.manage", s.w.ID, false, false, true},
			{"automation.view", project, false, false, false},
		} {
			where := "the workspace"
			if tt.scope == project {
				where = "a project"
			}
			t.Run(tt.permission+" in "+where, func(t *testing.T) {
				id, token := s.member(t, fmt.Sprintf("nav-opener-%d", i))
				s.assign(t, tt.scope, id, s.role(t, fmt.Sprintf("Opening %d", i), all(tt.permission)...))
				a.arrange(t, token, s.w.ID, destinations("home", "projects", "members", "access"), pinned("home", "projects", "members", "access"))
				for destination, open := range map[string]bool{"roles": tt.roles, "settings": tt.settings, "automation": tt.automation} {
					if open {
						a.arrange(t, token, s.w.ID, destinations(destination), pinned(destination))
					} else {
						a.refuse(t, token, s.w.ID, destinations(destination))
					}
				}
			})
		}
	})
}

// pin is a favorite as the API writes it.
func pin(kind, id string) string { return `{"type":"` + kind + `","id":"` + id + `"}` }

// pinAll returns the change that saves these favorites in this order.
func pinAll(favorites ...string) string {
	return `{"favorites":[` + strings.Join(favorites, ",") + `]}`
}

func testFavoriteResources(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "nav-pinning")
	p, _ := s.project(t, s.owner, "PIN", "", 201, "")
	plans := s.folder(t, p, "Plans", "")
	drafts := s.folder(t, p, "Drafts", plans.ID)
	nested, top := s.list(t, p, "Nested", drafts.ID), s.list(t, p, "Top", "")
	_, member := s.member(t, "nav-pinning-member", s.roles(t)["Guest"])

	mixed := pinAll(pin("list", nested.ID), pin("destination", "projects"), pin("project", p.ID), pin("list", top.ID), pin("folder", drafts.ID))
	a.arrange(t, member, s.w.ID, mixed, with(t, defaultNavigation, mixed))
	turned := pinAll(pin("folder", drafts.ID), pin("project", p.ID), pin("list", nested.ID))
	a.arrange(t, member, s.w.ID, turned, with(t, defaultNavigation, turned))
	a.requireNavigation(t, s.owner, s.w.ID, defaultNavigation)

	capitals := pinAll(pin("folder", strings.ToUpper(drafts.ID)), pin("project", strings.ToUpper(p.ID)), pin("list", strings.ToUpper(nested.ID)))
	a.arrange(t, member, s.w.ID, capitals, with(t, defaultNavigation, turned))
	for kind, id := range map[string]string{"project": p.ID, "folder": drafts.ID, "list": nested.ID} {
		b, _ := apiHTTP(t, a.base, "PATCH", navigationPath(s.w.ID), pinAll(pin(kind, id), pin(kind, strings.ToUpper(id))), member, 400, "VALIDATION_FAILED")
		requireField(t, b, "favorites")
	}
	a.requireNavigation(t, member, s.w.ID, with(t, defaultNavigation, turned))
}

func testRefusedResources(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "nav-refusing"), a.newTeam(t, "nav-refusing-elsewhere")
	p, _ := s.project(t, s.owner, "SHUT", "", 201, "")
	outer := s.folder(t, p, "Outer", "")
	shared := s.folder(t, p, "Shared", outer.ID)
	beside, inside, root := s.list(t, p, "Beside", outer.ID), s.list(t, p, "Inside", shared.ID), s.list(t, p, "Root", "")
	sibling := s.folder(t, p, "Sibling", outer.ID)
	foreign, _ := other.project(t, other.owner, "FAR", "", 201, "")
	abroad := other.folder(t, foreign, "Abroad", "")
	afar := other.list(t, foreign, "Afar", abroad.ID)
	// The client reaches Shared alone, and what leads there is only a path.
	id, client := s.member(t, "nav-refusing-client")
	s.assign(t, shared.ID, id, s.roles(t)["Guest"])
	saved := pinAll(pin("list", inside.ID), pin("folder", shared.ID))
	a.arrange(t, client, s.w.ID, saved, with(t, defaultNavigation, saved))

	compact := strings.ReplaceAll(shared.ID, "-", "")
	for _, tt := range []struct{ name, token, kind, id string }{
		{"a project that is only a path", client, "project", p.ID},
		{"a folder that is only a path", client, "folder", outer.ID},
		{"a hidden folder", client, "folder", sibling.ID},
		{"a list in a folder that is only a path", client, "list", beside.ID},
		{"a list in a project that is only a path", client, "list", root.ID},
		{"an unknown project", s.owner, "project", unknownID},
		{"an unknown folder", s.owner, "folder", unknownID},
		{"an unknown list", s.owner, "list", unknownID},
		{"a project of another workspace", s.owner, "project", foreign.ID},
		{"a folder of another workspace", s.owner, "folder", abroad.ID},
		{"a list of another workspace", s.owner, "list", afar.ID},
		{"a project as a folder", s.owner, "folder", p.ID},
		{"a project as a list", s.owner, "list", p.ID},
		{"a folder as a project", s.owner, "project", shared.ID},
		{"a folder as a list", s.owner, "list", shared.ID},
		{"a list as a folder", s.owner, "folder", inside.ID},
		{"a list as a project", s.owner, "project", inside.ID},
		{"the workspace as a project", s.owner, "project", s.w.ID},
		{"a folder as a destination", s.owner, "destination", shared.ID},
		{"a page as a project", s.owner, "project", "home"},
		{"text as a folder", s.owner, "folder", "Shared"},
		{"a list without an ID", s.owner, "list", ""},
		{"an ID without hyphens", s.owner, "folder", compact},
		{"an ID in braces", s.owner, "folder", "{" + shared.ID + "}"},
		{"an ID as a URN", s.owner, "folder", "urn:uuid:" + shared.ID},
		{"an ID with a null character", s.owner, "list", `\u0000`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			a.refuse(t, tt.token, s.w.ID, pinAll(pin("destination", "home"), pin(tt.kind, tt.id)))
		})
	}
	a.requireNavigation(t, client, s.w.ID, with(t, defaultNavigation, saved))
	a.requireNavigation(t, s.owner, s.w.ID, defaultNavigation)
}

// testFavoriteReach takes access to pinned resources away and gives it back, by a
// change of roles and by a move.
func testFavoriteReach(t *testing.T, a identityAdmin) {
	t.Run("a role", func(t *testing.T) {
		s := a.newTeam(t, "nav-reaching")
		guest := []workspaceRole{s.roles(t)["Guest"]}
		p, _ := s.project(t, s.owner, "REACH", "", 201, "")
		folder := s.folder(t, p, "Folder", "")
		list := s.list(t, p, "List", folder.ID)
		id, token := s.member(t, "nav-reaching-member")
		s.assign(t, p.ID, id, guest...)
		all := pinAll(pin("list", list.ID), pin("destination", "home"), pin("folder", folder.ID), pin("project", p.ID))
		a.arrange(t, token, s.w.ID, all, with(t, defaultNavigation, all))

		s.replace(t, s.owner, p.ID, id, nil, guest, 200, "")
		home := with(t, defaultNavigation, destinations("home"))
		a.requireNavigation(t, token, s.w.ID, home)
		a.refuse(t, token, s.w.ID, all)
		a.arrange(t, token, s.w.ID, `{"collapsed":true}`, with(t, home, `{"collapsed":true}`))

		s.replace(t, s.owner, p.ID, id, guest, nil, 200, "")
		a.requireNavigation(t, token, s.w.ID, with(t, with(t, defaultNavigation, all), `{"collapsed":true}`))
	})
	t.Run("a move", func(t *testing.T) {
		s := a.newTeam(t, "nav-moving")
		p, _ := s.project(t, s.owner, "MOVE", "", 201, "")
		open, closed := s.folder(t, p, "Open", ""), s.folder(t, p, "Closed", "")
		parcel, letter := s.folder(t, p, "Parcel", open.ID), s.list(t, p, "Letter", open.ID)
		stamps := s.list(t, p, "Stamps", parcel.ID)
		id, token := s.member(t, "nav-moving-reader")
		s.assign(t, open.ID, id, s.roles(t)["Guest"])
		all := pinAll(pin("folder", parcel.ID), pin("list", letter.ID), pin("list", stamps.ID), pin("folder", open.ID))
		a.arrange(t, token, s.w.ID, all, with(t, defaultNavigation, all))

		letter, _ = s.move(t, s.owner, letter, closed.ID, "", 200, "")
		a.requireNavigation(t, token, s.w.ID, with(t, defaultNavigation, pinAll(pin("folder", parcel.ID), pin("list", stamps.ID), pin("folder", open.ID))))
		parcel, _ = s.move(t, s.owner, parcel, closed.ID, "", 200, "")
		a.requireNavigation(t, token, s.w.ID, with(t, defaultNavigation, pinAll(pin("folder", open.ID))))
		a.refuse(t, token, s.w.ID, pinAll(pin("list", letter.ID)))

		s.move(t, s.owner, parcel, open.ID, "", 200, "")
		letter, _ = s.move(t, s.owner, letter, open.ID, "", 200, "")
		a.requireNavigation(t, token, s.w.ID, with(t, defaultNavigation, all))

		// A save that waits for the move sees where the list went.
		a.together(t, a.state.HoldRow(t, "workspaces", s.w.ID),
			call{method: "POST", path: s.path("lists/" + letter.ID + "/move"), body: moveBody(letter, closed.ID, ""), token: s.owner, want: 200},
			call{method: "PATCH", path: navigationPath(s.w.ID), body: all, token: token, want: 400})
	})
}

// branches returns the change that leaves these projects and folders open.
func branches(ids ...string) string { return `{"expandedBranches":` + jsonList(ids) + `}` }

// uuids returns n different UUIDs.
func uuids(n int) []string {
	ids := make([]string, n)
	for i := range ids {
		ids[i] = fmt.Sprintf("01930000-0000-7000-8000-%012x", i)
	}
	return ids
}

func testExpandedBranches(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "nav-branching")
	p, _ := s.project(t, s.owner, "BRANCH", "", 201, "")
	outer := s.folder(t, p, "Outer", "")
	inner := s.folder(t, p, "Inner", outer.ID)
	id, member := s.member(t, "nav-branching-member", s.roles(t)["Guest"])
	other := a.newWorkspace(t, "nav-branching-other", "nav-branching")
	a.state.AddMember(t, other.ID, id)

	pinned := pinAll(pin("folder", inner.ID))
	a.arrange(t, member, s.w.ID, pinned, with(t, defaultNavigation, pinned))
	want := with(t, with(t, defaultNavigation, pinned), branches(inner.ID, p.ID, outer.ID))
	a.arrange(t, member, s.w.ID, branches(inner.ID, strings.ToUpper(p.ID), outer.ID), want)
	want = with(t, want, `{"sidebarWidth":300}`)
	a.arrange(t, member, s.w.ID, `{"sidebarWidth":300}`, want)
	a.requireNavigation(t, s.owner, s.w.ID, defaultNavigation)
	a.requireNavigation(t, member, other.ID, defaultNavigation)
	a.arrange(t, member, other.ID, branches(unknownID), with(t, defaultNavigation, branches(unknownID)))
	want = with(t, want, branches(outer.ID))
	a.arrange(t, member, s.w.ID, branches(outer.ID), want)

	// The member loses the folder, and what they left open stays as it was.
	guest := []workspaceRole{s.roles(t)["Guest"]}
	s.replace(t, s.owner, s.w.ID, id, nil, guest, 200, "")
	a.requireNavigation(t, member, s.w.ID, with(t, want, `{"favorites":[]}`))
	s.replace(t, s.owner, s.w.ID, id, guest, nil, 200, "")
	a.requireNavigation(t, member, s.w.ID, want)

	most := branches(uuids(500)...)
	want = with(t, want, most)
	a.arrange(t, member, s.w.ID, most, want)
	for name, ids := range map[string]string{
		"too many":                   jsonList(uuids(501)),
		"a repeated one":             jsonList([]string{outer.ID, outer.ID}),
		"a repeated one in capitals": jsonList([]string{outer.ID, strings.ToUpper(outer.ID)}),
		"a name":                     `["Outer"]`,
		"an empty one":               `[""]`,
		"an ID without hyphens":      `["` + strings.ReplaceAll(outer.ID, "-", "") + `"]`,
		"an ID in braces":            `["{` + outer.ID + `}"]`,
		"no list":                    `"` + outer.ID + `"`,
	} {
		t.Run(name, func(t *testing.T) {
			b, _ := apiHTTP(t, a.base, "PATCH", navigationPath(s.w.ID), `{"collapsed":true,"expandedBranches":`+ids+`}`, member, 400, "VALIDATION_FAILED")
			requireField(t, b, "expandedBranches")
		})
	}
	a.requireNavigation(t, member, s.w.ID, want)
	a.arrange(t, member, s.w.ID, branches(), with(t, want, `{"expandedBranches":[]}`))
}

func testNavigationEnds(t *testing.T, a identityAdmin) {
	a.create(t, "nav-innkeeper")
	guest := a.create(t, "nav-lodger")
	inn, other := a.newWorkspace(t, "nav-inn", "nav-innkeeper"), a.newWorkspace(t, "nav-tavern", "nav-innkeeper")
	owner, token := a.signIn(t, "nav-innkeeper").AccessToken, a.signIn(t, "nav-lodger").AccessToken
	a.state.AddMember(t, other.ID, guest.ID)
	narrow := with(t, defaultNavigation, `{"sidebarWidth":200}`)
	a.arrange(t, token, other.ID, `{"sidebarWidth":200}`, narrow)
	for name, end := range map[string]call{
		"leaving": {method: "POST", path: "workspaces/" + inn.ID + "/leave", token: token, want: 204},
		"removal": {method: "DELETE", path: "workspaces/" + inn.ID + "/members/" + guest.ID, token: owner, want: 204},
	} {
		t.Run(name, func(t *testing.T) {
			a.state.AddMember(t, inn.ID, guest.ID)
			a.arrange(t, token, inn.ID, `{"sidebarWidth":200}`, narrow)
			apiHTTP(t, a.base, end.method, end.path, "", end.token, end.want, "")
			apiHTTP(t, a.base, "GET", navigationPath(inn.ID), "", token, 404, "NOT_FOUND")
			apiHTTP(t, a.base, "PATCH", navigationPath(inn.ID), `{"collapsed":true}`, token, 404, "NOT_FOUND")
			a.accept(t, token, a.invite(t, owner, inn.ID, "nav-lodger").ID, 200, "")
			a.requireNavigation(t, token, inn.ID, defaultNavigation)
			apiHTTP(t, a.base, end.method, end.path, "", end.token, end.want, "")

			// The first save and the end of the membership meet.
			save := call{method: "PATCH", path: navigationPath(inn.ID), body: `{"collapsed":true}`, token: token}
			for _, order := range []struct {
				saveFirst bool
				status    int
			}{{true, 200}, {false, 404}} {
				a.state.AddMember(t, inn.ID, guest.ID)
				save.want = order.status
				calls := []call{end, save}
				if order.saveFirst {
					calls = []call{save, end}
				}
				a.together(t, a.state.HoldRow(t, "workspace_memberships", a.state.MembershipID(t, inn.ID, guest.ID)), calls...)
				apiHTTP(t, a.base, "GET", navigationPath(inn.ID), "", token, 404, "NOT_FOUND")
			}
		})
	}
	a.requireNavigation(t, token, other.ID, narrow)
}

func testSimultaneousNavigation(t *testing.T, a identityAdmin) {
	u := a.create(t, "nav-ambidextrous")
	w := a.newWorkspace(t, "nav-two-hands", "nav-ambidextrous")
	token := a.signIn(t, "nav-ambidextrous").AccessToken
	save := func(body string) call {
		return call{method: "PATCH", path: navigationPath(w.ID), body: body, token: token, want: 200}
	}
	a.together(t, a.state.HoldRow(t, "workspace_memberships", a.state.MembershipID(t, w.ID, u.ID)),
		save(`{"sidebarWidth":300}`), save(`{"collapsed":true}`), save(`{"favorites":[{"type":"destination","id":"members"}]}`))
	want := with(t, defaultNavigation, `{"sidebarWidth":300,"collapsed":true,"favorites":[{"type":"destination","id":"members"}]}`)
	a.requireNavigation(t, token, w.ID, want)

	a.together(t, a.state.HoldNavigation(t, w.ID, u.ID), save(`{"sectionOrder":["people"]}`), save(`{"hiddenSections":["work"]}`))
	a.requireNavigation(t, token, w.ID, with(t, want, `{"sectionOrder":["people"],"hiddenSections":["work"]}`))
}

// testNavigationDuringTransfer lets a transfer meet a save of the owner. Who
// comes first decides what the save may pin and what its answer shows.
func testNavigationDuringTransfer(t *testing.T, a identityAdmin) {
	const (
		pins    = `{"favorites":[{"type":"destination","id":"home"},{"type":"destination","id":"settings"}]}`
		allowed = `{"favorites":[{"type":"destination","id":"home"}]}`
	)
	a.create(t, "nav-heir")
	heir, _ := a.state.User(t, "nav-heir@people.test")
	// owned returns a workspace whose owner pinned the settings.
	owned := func(t *testing.T, name string) (w workspace, token string, transfer call) {
		t.Helper()
		a.create(t, name)
		w = a.newWorkspace(t, name, name)
		a.state.AddMember(t, w.ID, heir.ID)
		token = a.signIn(t, name).AccessToken
		a.arrange(t, token, w.ID, pins, with(t, defaultNavigation, pins))
		return w, token, call{method: "POST", path: "workspaces/" + w.ID + "/transfer-ownership", body: successorBody(heir.ID), token: token, want: 200}
	}

	t.Run("the transfer first", func(t *testing.T) {
		w, token, transfer := owned(t, "nav-abdicating")
		narrow := with(t, with(t, defaultNavigation, allowed), `{"sidebarWidth":200}`)
		a.together(t, a.state.HoldRow(t, "workspaces", w.ID), transfer,
			call{method: "PATCH", path: navigationPath(w.ID), body: pins, token: token, want: 400},
			call{method: "PATCH", path: navigationPath(w.ID), body: `{"sidebarWidth":200}`, token: token, want: 200, answer: narrow})
		a.requireNavigation(t, token, w.ID, narrow)
	})
	t.Run("the save first", func(t *testing.T) {
		w, token, transfer := owned(t, "nav-reigning")
		a.together(t, a.state.HoldNavigation(t, w.ID, w.OwnerID),
			call{method: "PATCH", path: navigationPath(w.ID), body: pins, token: token, want: 200, answer: with(t, defaultNavigation, pins)}, transfer)
		a.requireNavigation(t, token, w.ID, with(t, defaultNavigation, allowed))
	})
}

// testNavigationDuringChanges lets a save meet a change of what the member may
// open. Whichever comes first takes effect wholly.
func testNavigationDuringChanges(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "nav-shifting")
	pins, pinned := destinations("home", "settings"), with(t, defaultNavigation, destinations("home", "settings"))
	save := func(token string, want int, answer string) call {
		return call{method: "PATCH", path: navigationPath(s.w.ID), body: pins, token: token, want: want, answer: answer}
	}
	n := 0
	for name, change := range map[string]func(id string, r workspaceRole, granted bool) call{
		"a role edit": func(_ string, r workspaceRole, granted bool) call {
			grants := []roleGrant{}
			if granted {
				grants = all("workspace.update")
			}
			return call{method: "PATCH", path: s.path("roles/" + r.ID), body: editBody(r, `"grants":`+jsonOf(grants)), token: s.owner, want: 200}
		},
		"an assignment": func(id string, r workspaceRole, granted bool) call {
			roles, expected := []workspaceRole{}, []workspaceRole{r}
			if granted {
				roles, expected = expected, roles
			}
			return call{method: "PUT", path: s.path("scopes/" + s.w.ID + "/assignments/" + id), body: assignmentBody(roles, expected), token: s.owner, want: 200}
		},
	} {
		t.Run(name, func(t *testing.T) {
			n++
			r := s.role(t, fmt.Sprintf("Shifting %d", n), all("workspace.update")...)
			id, token := s.member(t, fmt.Sprintf("nav-shifted-%d", n), r)
			a.arrange(t, token, s.w.ID, pins, pinned)
			a.together(t, a.state.HoldNavigation(t, s.w.ID, id), save(token, 200, pinned), change(id, r, false))
			a.requireNavigation(t, token, s.w.ID, with(t, defaultNavigation, destinations("home")))
			a.together(t, a.state.HoldRow(t, "workspaces", s.w.ID), change(id, s.roles(t)[r.Name], true), save(token, 200, pinned))
			a.together(t, a.state.HoldRow(t, "workspaces", s.w.ID), change(id, s.roles(t)[r.Name], false), save(token, 400, ""))
		})
	}
	t.Run("the end of the Staff identity", func(t *testing.T) {
		id, token := s.member(t, "nav-dismissed")
		save := func(body string, want int) call {
			return call{method: "PATCH", path: navigationPath(s.w.ID), body: body, token: token, want: want}
		}
		enable := func(enabled bool) call {
			return call{method: "PUT", path: "users/" + id + "/identities/staff", body: enabledBody(enabled), token: a.token, want: 200}
		}
		a.together(t, a.state.HoldRow(t, "workspaces", s.w.ID), save(`{"sidebarWidth":300}`, 200), enable(false))
		apiHTTP(t, a.base, "PUT", enable(true).path, enable(true).body, a.token, 200, "")
		token = a.signIn(t, "nav-dismissed").AccessToken
		a.together(t, a.state.HoldRow(t, "users", id), enable(false), save(`{"sidebarWidth":400}`, 403))
		apiHTTP(t, a.base, "PUT", enable(true).path, enable(true).body, a.token, 200, "")
		a.requireNavigation(t, a.signIn(t, "nav-dismissed").AccessToken, s.w.ID, with(t, defaultNavigation, `{"sidebarWidth":300}`))
	})
}
