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
const defaultPreferences = `{"theme":"system","accent":"indigo","density":"standard","fontSize":"medium","motion":"system",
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
	t.Run("visibility of favorites", func(t *testing.T) { testFavoriteVisibility(t, a) })
	t.Run("the end of a membership", func(t *testing.T) { testNavigationEnds(t, a) })
	t.Run("simultaneous saves of navigation", func(t *testing.T) { testSimultaneousNavigation(t, a) })
	t.Run("a transfer while the owner arranges the sidebar", func(t *testing.T) { testNavigationDuringTransfer(t, a) })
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
const defaultNavigation = `{"sidebarWidth":240,"collapsed":false,"collapsedGroups":[],"hiddenSections":[],"sectionOrder":[],"favorites":[]}`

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
		"favorites":[{"type":"destination","id":"settings"},{"type":"destination","id":"home"}]}`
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
		{"an unknown type", "favorites", `[{"type":"project","id":"home"}]`},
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
	refused := func(t *testing.T, token string) {
		t.Helper()
		hidden, _ := apiHTTP(t, a.base, "PATCH", navigationPath(w.ID), pins, token, 400, "VALIDATION_FAILED")
		unknown, _ := apiHTTP(t, a.base, "PATCH", navigationPath(w.ID), `{"favorites":[{"type":"destination","id":"nowhere"}]}`, token, 400, "VALIDATION_FAILED")
		if string(hidden) != string(unknown) {
			t.Errorf("a hidden favorite answers %s, an unknown one %s", hidden, unknown)
		}
	}
	a.arrange(t, former, w.ID, pins, with(t, defaultNavigation, pins))
	refused(t, successor)
	a.requireNavigation(t, successor, w.ID, defaultNavigation)

	a.transfer(t, former, w.ID, mate.ID, 200, "")
	a.requireNavigation(t, former, w.ID, with(t, defaultNavigation, allowed))
	// The answer to an unrelated change leaves it out as well.
	a.arrange(t, former, w.ID, `{"collapsed":true}`, with(t, with(t, defaultNavigation, allowed), `{"collapsed":true}`))
	refused(t, former)
	a.arrange(t, successor, w.ID, pins, with(t, defaultNavigation, pins))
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
