package migration_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

const managedPassword = "managed-secret"

// identityAdmin drives the operations that manage the identities and sessions
// of other users.
type identityAdmin struct {
	base  string
	token string // of the Administrator who makes the changes
	state *support.State
	// adminRole and userRole are the IDs of the system roles.
	adminRole, userRole string
}

// create adds a user with a verified address under @people.test.
func (a identityAdmin) create(t *testing.T, name string, roles ...string) account {
	t.Helper()
	b, _ := apiHTTP(t, a.base, "POST", "users", `{"email":"`+name+`@people.test","name":"`+name+`","password":"`+managedPassword+`","emailVerified":true,"roleIds":`+jsonList(roles)+`}`, a.token, 201, "")
	return decoded[account](t, b)
}

// dual adds a Staff user under @people.test who is an Administrator too.
func (a identityAdmin) dual(t *testing.T, name string) account {
	t.Helper()
	return createDual(t, a.base, a.token, a.state, name+"@people.test", managedPassword)
}

// set enables or disables an identity and requires what the user then holds.
func (a identityAdmin) set(t *testing.T, u account, identity string, enabled bool, held string) {
	t.Helper()
	b, _ := apiHTTP(t, a.base, "PUT", "users/"+u.ID+"/identities/"+identity, enabledBody(enabled), a.token, 200, "")
	if got := decoded[account](t, b); got.held() != held {
		t.Errorf("reply shows %s, want %s", got.held(), held)
	}
	if got := decoded[account](t, a.read(t, u)); got.held() != held {
		t.Errorf("user holds %s, want %s", got.held(), held)
	}
}

func (a identityAdmin) read(t *testing.T, u account) []byte {
	t.Helper()
	b, _ := apiHTTP(t, a.base, "GET", "users/"+u.ID, "", a.token, 200, "")
	return b
}

func (a identityAdmin) signIn(t *testing.T, name string) signedIn {
	t.Helper()
	return signInAs(t, a.base, name+"@people.test", managedPassword)
}

func enabledBody(enabled bool) string {
	if enabled {
		return `{"enabled":true}`
	}
	return `{"enabled":false}`
}

func jsonList(values []string) string {
	list, _ := json.Marshal(append([]string{}, values...)) // Strings always encode.
	return string(list)
}

// listedSession is a session as the administrative list shows it.
type listedSession struct {
	ID, Provider, ActiveIdentity string
	Current                      bool
	User                         struct{ ID, Name, Email string }
}

type sessionPage struct {
	Items              []listedSession
	Total, Page, Limit int
}

// testIdentityAdministration manages identities and sessions of other users
// on a server of its own, as the seeded administrator.
func testIdentityAdministration(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	a := identityAdmin{base: "http://" + addr, state: support.OpenState(t, cfg)}
	admin, _ := a.state.Role(t, "admin")
	user, _ := a.state.Role(t, "user")
	a.adminRole, a.userRole = admin.ID, user.ID
	seeded := signInAs(t, a.base, "admin@example.test", adminPassword)
	a.token = seeded.AccessToken

	t.Run("identities", func(t *testing.T) { testManagedIdentities(t, a) })
	t.Run("length limits", func(t *testing.T) { testLengthLimits(t, a) })
	t.Run("role grants", func(t *testing.T) { testGrantChanges(t, a) })
	t.Run("identity filter", func(t *testing.T) { testIdentityFilter(t, a) })
	t.Run("sessions", func(t *testing.T) { testManagedSessions(t, a) })
	t.Run("callers without administration", func(t *testing.T) { testUnprivilegedCallers(t, a) })
	t.Run("last Administrator", func(t *testing.T) { testLastAdministrator(t, a, seeded.User) })
	t.Run("identity change races", func(t *testing.T) { testDisableRace(t, a) })
}

func testManagedIdentities(t *testing.T, a identityAdmin) {
	t.Run("disabling administrator leaves the user working as Staff", func(t *testing.T) {
		u := a.dual(t, "keeps-staff")
		login := a.signIn(t, "keeps-staff")
		administrator := selected(t, a.base, login.AccessToken, "administrator")
		staff := selected(t, a.base, a.signIn(t, "keeps-staff").AccessToken, "staff")
		apiHTTP(t, a.base, "GET", "users", "", administrator.AccessToken, 200, "")

		a.set(t, u, "administrator", false, "administrator[admin] disabled staff[]")
		apiHTTP(t, a.base, "GET", "users", "", administrator.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		authHTTP(t, a.base, "GET", "me", "", administrator.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		// The Staff session never notices.
		authHTTP(t, a.base, "GET", "me", "", staff.AccessToken, 200, "")
		authHTTP(t, a.base, "POST", "identity", `{"identityType":"administrator"}`, staff.AccessToken, 403, "AUTH_IDENTITY_UNAVAILABLE")

		pair := refreshed(t, a.base, login.RefreshToken)
		requireIdentity(t, pair.ActiveIdentity, pair.AvailableIdentities, "staff", "staff")
		authHTTP(t, a.base, "GET", "me", "", pair.AccessToken, 200, "")
		apiHTTP(t, a.base, "GET", "users", "", pair.AccessToken, 403, "AUTH_FORBIDDEN")

		a.set(t, u, "administrator", true, "administrator[admin] staff[]")
		apiHTTP(t, a.base, "GET", "users", "", administrator.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		back := selected(t, a.base, staff.AccessToken, "administrator")
		apiHTTP(t, a.base, "GET", "users", "", back.AccessToken, 200, "")
	})

	t.Run("disabling Staff leaves the user administrating", func(t *testing.T) {
		u := a.dual(t, "keeps-admin")
		login := a.signIn(t, "keeps-admin")
		staff := selected(t, a.base, login.AccessToken, "staff")
		a.set(t, u, "staff", false, "administrator[admin] staff[] disabled")
		authHTTP(t, a.base, "GET", "me", "", staff.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		pair := refreshed(t, a.base, login.RefreshToken)
		requireIdentity(t, pair.ActiveIdentity, pair.AvailableIdentities, "administrator", "administrator")
		apiHTTP(t, a.base, "GET", "users", "", pair.AccessToken, 200, "")
		a.set(t, u, "staff", true, "administrator[admin] staff[]")
		apiHTTP(t, a.base, "GET", "users", "", pair.AccessToken, 200, "")
	})

	t.Run("enabling again revives no access token", func(t *testing.T) {
		u := a.dual(t, "revived")
		login := a.signIn(t, "revived")
		administrator := selected(t, a.base, login.AccessToken, "administrator")
		a.set(t, u, "administrator", false, "administrator[admin] disabled staff[]")
		a.set(t, u, "administrator", true, "administrator[admin] staff[]")
		apiHTTP(t, a.base, "GET", "users", "", administrator.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		pair := refreshed(t, a.base, login.RefreshToken)
		requireIdentity(t, pair.ActiveIdentity, pair.AvailableIdentities, "administrator", "administrator", "staff")
		apiHTTP(t, a.base, "GET", "users", "", pair.AccessToken, 200, "")
	})

	t.Run("disabling both deactivates the account", func(t *testing.T) {
		u := a.dual(t, "deactivated")
		login := a.signIn(t, "deactivated")
		selected(t, a.base, login.AccessToken, "staff")
		other := a.signIn(t, "deactivated")
		a.set(t, u, "administrator", false, "administrator[admin] disabled staff[]")
		a.set(t, u, "staff", false, "administrator[admin] disabled staff[] disabled")
		authHTTP(t, a.base, "GET", "me", "", other.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		authHTTP(t, a.base, "POST", "login", `{"email":"deactivated@people.test","password":"`+managedPassword+`"}`, "", 403, "AUTH_NO_IDENTITY")
		for _, token := range []string{login.RefreshToken, other.RefreshToken} {
			authHTTP(t, a.base, "POST", "refresh", `{"refreshToken":"`+token+`"}`, "", 401, "AUTH_INVALID_REFRESH_TOKEN")
		}
		a.set(t, u, "staff", true, "administrator[admin] disabled staff[]")
		again := a.signIn(t, "deactivated")
		requireIdentity(t, again.User.ActiveIdentity, again.User.AvailableIdentities, "staff", "staff")
	})

	t.Run("an identity the user lacked", func(t *testing.T) {
		u := a.create(t, "widened")
		a.set(t, u, "administrator", true, "administrator[] staff[]")
		// The identity alone grants nothing.
		administrator := selected(t, a.base, a.signIn(t, "widened").AccessToken, "administrator")
		apiHTTP(t, a.base, "GET", "users", "", administrator.AccessToken, 403, "AUTH_FORBIDDEN")
		sole := a.create(t, "admin-only", a.adminRole)
		a.set(t, sole, "staff", false, "administrator[admin] staff[] disabled")
	})

	t.Run("invalid requests change nothing", func(t *testing.T) {
		u := a.create(t, "unchanged")
		before := a.read(t, u)
		put := func(path, body string, want int, code string) []byte {
			t.Helper()
			b, _ := apiHTTP(t, a.base, "PUT", path, body, a.token, want, code)
			return b
		}
		requireField(t, put("users/"+u.ID+"/identities/owner", enabledBody(true), 400, "VALIDATION_FAILED"), "identityType")
		requireField(t, put("users/"+u.ID+"/identities/staff", `{}`, 400, "VALIDATION_FAILED"), "enabled")
		put("users/bad-id/identities/staff", enabledBody(false), 400, "BAD_REQUEST")
		for _, enabled := range []bool{true, false} {
			put("users/"+a.adminRole+"/identities/staff", enabledBody(enabled), 404, "NOT_FOUND")
		}
		if after := a.read(t, u); string(after) != string(before) {
			t.Errorf("user = %s, want %s", after, before)
		}
	})

	t.Run("changes are audited", func(t *testing.T) {
		seen := a.audited(t)
		u := a.create(t, "audited")
		requireAudit(t, a, seen, "user.create", "success "+u.ID+` {"role_ids": [], "email_verified": true}`)
		a.set(t, u, "staff", false, "staff[] disabled")
		a.set(t, u, "staff", true, "staff[]")
		apiHTTP(t, a.base, "PUT", "users/"+a.adminRole+"/identities/staff", enabledBody(false), a.token, 404, "NOT_FOUND")
		requireAudit(t, a, seen, "user.identity_update",
			"success "+u.ID+` {"enabled": false, "identity_type": "staff"}`,
			"success "+u.ID+` {"enabled": true, "identity_type": "staff"}`,
			"failure NOT_FOUND "+a.adminRole+` {"enabled": false, "identity_type": "staff"}`)
	})
}

// testLengthLimits sends the longest accepted name and token, in characters
// that take two bytes, and one character more. The policy refuses what passes
// validation when visitors register or accept an invitation.
func testLengthLimits(t *testing.T, a identityAdmin) {
	const longestName, longestToken = 200, 128
	u := a.create(t, "lengthy")
	login := a.signIn(t, "lengthy")
	for _, op := range []struct {
		method, path, token, body string // body with the name for %s
		want                      int
		code                      string
	}{
		{"POST", "users", a.token, `{"email":"long-name@people.test","password":"` + managedPassword + `","name":"%s"}`, 201, ""},
		{"PATCH", "users/" + u.ID, a.token, `{"name":"%s"}`, 200, ""},
		{"PATCH", "auth/me", login.AccessToken, `{"name":"%s"}`, 200, ""},
		{"POST", "auth/register", "", `{"email":"visitor@people.test","password":"` + managedPassword + `","name":"%s"}`, 403, "AUTH_REGISTRATION_CLOSED"},
		{"POST", "auth/invitations/accept", "", `{"token":"any","password":"` + managedPassword + `","name":"%s"}`, 409, "INVITATION_UNAVAILABLE"},
	} {
		b, _ := apiHTTP(t, a.base, op.method, op.path, fmt.Sprintf(op.body, strings.Repeat("\u00e9", longestName+1)), op.token, 400, "VALIDATION_FAILED")
		requireField(t, b, "name")
		apiHTTP(t, a.base, op.method, op.path, fmt.Sprintf(op.body, strings.Repeat("\u00e9", longestName)), op.token, op.want, op.code)
	}
	acceptance := func(length int) string {
		return `{"token":"` + strings.Repeat("t", length) + `","password":"` + managedPassword + `","name":"Long"}`
	}
	b, _ := authHTTP(t, a.base, "POST", "invitations/accept", acceptance(longestToken+1), "", 400, "VALIDATION_FAILED")
	requireField(t, b, "token")
	authHTTP(t, a.base, "POST", "invitations/accept", acceptance(longestToken), "", 409, "INVITATION_UNAVAILABLE")
}

func testIdentityFilter(t *testing.T, a identityAdmin) {
	a.create(t, "filter-staff")
	a.create(t, "filter-admin", a.adminRole)
	disabled := a.dual(t, "filter-dual")
	a.set(t, disabled, "administrator", false, "administrator[admin] disabled staff[]")
	for query, want := range map[string][]string{
		"search=filter-":                                {"filter-admin", "filter-dual", "filter-staff"},
		"search=filter-&identity=administrator":         {"filter-admin", "filter-dual"},
		"search=filter-&identity=staff":                 {"filter-dual", "filter-staff"},
		"search=filter-&identity=staff&limit=1&page=2":  {"filter-staff"},
		"search=filter-admin%40people&identity=staff":   {},
		"search=nobody-by-this-name&identity=staff":     {},
		"search=FILTER-ADMIN&identity=administrator":    {"filter-admin"},
		"search=filter-dual&identity=administrator":     {"filter-dual"},
		"search=filter-&identity=administrator&page=99": {},
	} {
		b, _ := apiHTTP(t, a.base, "GET", "users?"+query, "", a.token, 200, "")
		got := []string{}
		for _, u := range decoded[struct{ Items []struct{ Name string } }](t, b).Items {
			got = append(got, u.Name)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s lists %v, want %v", query, got, want)
		}
	}
	b, _ := apiHTTP(t, a.base, "GET", "users?search=filter-&identity=staff&limit=1", "", a.token, 200, "")
	if total := decoded[struct{ Total int }](t, b).Total; total != 2 {
		t.Errorf("filtered total = %d, want 2", total)
	}
	b, _ = apiHTTP(t, a.base, "GET", "users?identity=owner", "", a.token, 400, "VALIDATION_FAILED")
	requireField(t, b, "identity")
}

func testManagedSessions(t *testing.T, a identityAdmin) {
	list := func(t *testing.T, token, query string) sessionPage {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", "sessions"+query, "", token, 200, "")
		return decoded[sessionPage](t, b)
	}
	before := list(t, a.token, "").Total
	staff := a.create(t, "session-staff")
	first := a.signIn(t, "session-staff")
	auditor := a.create(t, "session-auditor", a.adminRole)
	second := a.signIn(t, "session-auditor")

	b, _ := apiHTTP(t, a.base, "GET", "sessions?limit=2", "", second.AccessToken, 200, "")
	page := decoded[sessionPage](t, b)
	if page.Total != before+2 || page.Page != 1 || page.Limit != 2 || len(page.Items) != 2 {
		t.Fatalf("sessions = %+v, want the 2 newest of %d", page, before+2)
	}
	// The newest session comes first.
	for i, want := range []listedSession{
		{Provider: "local", ActiveIdentity: "administrator", Current: true, User: struct{ ID, Name, Email string }{auditor.ID, "session-auditor", "session-auditor@people.test"}},
		{Provider: "local", ActiveIdentity: "staff", User: struct{ ID, Name, Email string }{staff.ID, "session-staff", "session-staff@people.test"}},
	} {
		want.ID = page.Items[i].ID
		if page.Items[i] != want {
			t.Errorf("session %d = %+v, want %+v", i, page.Items[i], want)
		}
	}
	// Exactly these fields, so that a digest or token added to them fails.
	for _, item := range decoded[struct{ Items []map[string]any }](t, b).Items {
		got := slices.Sorted(maps.Keys(item))
		if want := []string{"activeIdentity", "createdAt", "current", "expiresAt", "id", "ip", "lastUsedAt", "provider", "user", "userAgent"}; !slices.Equal(got, want) {
			t.Errorf("session fields = %v, want %v", got, want)
		}
	}
	if next := list(t, a.token, "?limit=1&page=2"); len(next.Items) != 1 || next.Items[0].ID != page.Items[1].ID || next.Items[0].Current {
		t.Errorf("page 2 = %+v, want the older session", next)
	}
	if beyond := list(t, a.token, "?page=2147483647&limit=100"); len(beyond.Items) != 0 || beyond.Total != before+2 {
		t.Errorf("page beyond the end = %+v, want no sessions and the total", beyond)
	}
	if standard := list(t, a.token, ""); standard.Limit != 20 || len(standard.Items) > 20 {
		t.Errorf("default page holds %d of at most %d sessions, want 20", len(standard.Items), standard.Limit)
	}
	for query, field := range map[string]string{"?limit=101": "limit", "?limit=0": "limit", "?page=0": "page", "?user=x": "user"} {
		b, _ := apiHTTP(t, a.base, "GET", "sessions"+query, "", a.token, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}

	target := page.Items[1].ID
	revoke := "users/" + staff.ID + "/sessions/" + target
	seen := a.audited(t)
	// The session belongs to somebody else.
	apiHTTP(t, a.base, "DELETE", "users/"+auditor.ID+"/sessions/"+target, "", a.token, 404, "NOT_FOUND")
	authHTTP(t, a.base, "GET", "me", "", first.AccessToken, 200, "")
	apiHTTP(t, a.base, "DELETE", revoke, "", a.token, 204, "")
	authHTTP(t, a.base, "GET", "me", "", first.AccessToken, 401, "AUTH_UNAUTHENTICATED")
	authHTTP(t, a.base, "POST", "refresh", `{"refreshToken":"`+first.RefreshToken+`"}`, "", 401, "AUTH_INVALID_REFRESH_TOKEN")
	authHTTP(t, a.base, "GET", "me", "", second.AccessToken, 200, "")
	apiHTTP(t, a.base, "DELETE", revoke, "", a.token, 404, "NOT_FOUND")
	requireAudit(t, a, seen, "session.revoke",
		"failure NOT_FOUND "+target+` {"user_id": "`+auditor.ID+`"}`,
		"success "+target+` {"user_id": "`+staff.ID+`"}`,
		"failure NOT_FOUND "+target+` {"user_id": "`+staff.ID+`"}`)

	a.state.ExpireSession(t, page.Items[0].ID)
	if left := list(t, a.token, "?limit=100"); left.Total != before || slices.ContainsFunc(left.Items, func(s listedSession) bool {
		return s.ID == page.Items[0].ID || s.ID == target
	}) {
		t.Errorf("sessions = %+v, want neither the revoked nor the expired one", left)
	}
}

// testUnprivilegedCallers sends every administrative operation as a Staff
// user and in a session that has yet to choose its identity.
func testUnprivilegedCallers(t *testing.T, a identityAdmin) {
	victim := a.create(t, "victim")
	open := a.signIn(t, "victim")
	b, _ := authHTTP(t, a.base, "GET", "sessions", "", open.AccessToken, 200, "")
	session := decoded[[]listedSession](t, b)[0].ID
	before := a.read(t, victim)
	a.create(t, "caller-staff")
	a.dual(t, "caller-undecided")
	staff, undecided := a.signIn(t, "caller-staff").AccessToken, a.signIn(t, "caller-undecided").AccessToken

	for _, op := range []struct{ method, path, body string }{
		{"GET", "users", ""},
		{"GET", "users?identity=administrator", ""},
		{"GET", "users/" + victim.ID, ""},
		{"POST", "users", `{"email":"intruder@people.test","name":"Intruder","password":"` + managedPassword + `"}`},
		{"PATCH", "users/" + victim.ID, `{"roleIds":["` + a.adminRole + `"]}`},
		{"DELETE", "users/" + victim.ID, ""},
		{"PUT", "users/" + victim.ID + "/identities/administrator", enabledBody(true)},
		{"PUT", "users/" + victim.ID + "/identities/staff", enabledBody(false)},
		{"GET", "sessions", ""},
		{"GET", "users/" + victim.ID + "/sessions", ""},
		{"DELETE", "users/" + victim.ID + "/sessions/" + session, ""},
		{"GET", "roles", ""},
		{"GET", "roles/" + a.userRole, ""},
		{"POST", "roles", `{"name":"intruders","permissions":[]}`},
		{"PATCH", "roles/" + a.userRole, `{"permissions":["users:read"]}`},
		{"DELETE", "roles/" + a.userRole, ""},
		{"GET", "permissions", ""},
		{"GET", "settings/admission", ""},
		{"PUT", "settings/admission", openToAll},
	} {
		apiHTTP(t, a.base, op.method, op.path, op.body, staff, 403, "AUTH_FORBIDDEN")
		apiHTTP(t, a.base, op.method, op.path, op.body, undecided, 403, "AUTH_IDENTITY_REQUIRED")
		apiHTTP(t, a.base, op.method, op.path, op.body, "", 401, "AUTH_UNAUTHENTICATED")
	}
	if after := a.read(t, victim); string(after) != string(before) {
		t.Errorf("user = %s, want %s", after, before)
	}
	authHTTP(t, a.base, "GET", "me", "", open.AccessToken, 200, "")
}

// audited returns the length of the audit trail, for requireAudit to start at.
// The clock of the database may differ from the one that dates the events.
func (a identityAdmin) audited(t *testing.T) int {
	t.Helper()
	return len(a.state.AuditEvents(t, time.Time{}))
}

// requireAudit requires exactly the events of action after the first seen
// ones, each as outcome, reason, target and details. Whole records make a credential added
// to them fail the test.
func requireAudit(t *testing.T, a identityAdmin, seen int, action string, want ...string) {
	t.Helper()
	var got []string
	for _, e := range a.state.AuditEvents(t, time.Time{})[seen:] {
		if e.Action != action {
			continue
		}
		if e.Actor == "" || e.Session == "" {
			t.Errorf("event %s names no actor or session", e.Details)
		}
		got = append(got, strings.TrimSpace(e.Outcome+" "+e.Reason)+" "+e.Target+" "+e.Details)
	}
	if !slices.Equal(got, want) {
		t.Errorf("audited %q, want %q", got, want)
	}
}
