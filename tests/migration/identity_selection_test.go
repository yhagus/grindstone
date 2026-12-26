package migration_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

const dualPassword = "selection-secret"

// createDual creates a Staff user and also makes them an Administrator. token
// belongs to an administrator.
func createDual(t *testing.T, base, token string, state *support.State, name string) account {
	t.Helper()
	admin, _ := state.Role(t, "admin")
	b, _ := apiHTTP(t, base, "POST", "users", `{"email":"`+name+`@selection.test","name":"`+name+`","password":"`+dualPassword+`","emailVerified":true}`, token, 201, "")
	b, _ = apiHTTP(t, base, "PATCH", "users/"+decoded[account](t, b).ID, `{"roleIds":["`+admin.ID+`"]}`, token, 200, "")
	u := decoded[account](t, b)
	if u.held() != "administrator[admin] staff[]" {
		t.Fatalf("promoted Staff user holds %s, want both identities", u.held())
	}
	return u
}

// selected makes identity the active one of the session access belongs to.
func selected(t *testing.T, base, access, identity string) signedIn {
	t.Helper()
	b, cookies := authHTTP(t, base, "POST", "identity", `{"identityType":"`+identity+`"}`, access, 200, "")
	if len(cookies) != 0 {
		t.Errorf("selecting %s set cookies, want the refresh cookie untouched", identity)
	}
	return decoded[signedIn](t, b)
}

// testIdentitySelection chooses and switches the identity of sessions. token
// belongs to the administrator.
func testIdentitySelection(t *testing.T, base, token string) {
	t.Helper()
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	state := support.OpenState(t, cfg)

	t.Run("either identity can be chosen", func(t *testing.T) {
		createDual(t, base, token, state, "chooser")
		login := signInAs(t, base, "chooser@selection.test", dualPassword)
		requireIdentity(t, login.User.ActiveIdentity, login.User.AvailableIdentities, "", "administrator", "staff")

		administrator := selected(t, base, login.AccessToken, "administrator")
		requireIdentity(t, administrator.User.ActiveIdentity, administrator.User.AvailableIdentities, "administrator", "administrator", "staff")
		if len(administrator.User.Roles) != 1 || administrator.User.Roles[0].Name != "admin" || len(administrator.User.Permissions) != 15 {
			t.Errorf("Administrator has roles %v and permissions %v, want admin and all 15", administrator.User.Roles, administrator.User.Permissions)
		}
		apiHTTP(t, base, "GET", "users", "", administrator.AccessToken, 200, "")

		other := signInAs(t, base, "chooser@selection.test", dualPassword)
		staff := selected(t, base, other.AccessToken, "staff")
		requireIdentity(t, staff.User.ActiveIdentity, staff.User.AvailableIdentities, "staff", "administrator", "staff")
		if len(staff.User.Roles) != 0 || len(staff.User.Permissions) != 0 {
			t.Errorf("Staff has roles %v and permissions %v, want none of the Administrator's", staff.User.Roles, staff.User.Permissions)
		}
		apiHTTP(t, base, "GET", "users", "", staff.AccessToken, 403, "AUTH_FORBIDDEN")
		// The choice belongs to one session.
		apiHTTP(t, base, "GET", "users", "", administrator.AccessToken, 200, "")
	})

	t.Run("a provider limits the choice of the same user", func(t *testing.T) {
		u := createDual(t, base, token, state, "limited")
		state.PermitIdentities(t, "fixture", "staff")
		state.LinkProvider(t, "fixture", "selection-subject", u.ID)
		state.InsertProviderSession(t, "fixture", u.ID, "fixture-selection")
		limited := refreshed(t, base, "fixture-selection")
		requireIdentity(t, limited.ActiveIdentity, limited.AvailableIdentities, "staff", "staff")
		authHTTP(t, base, "POST", "identity", `{"identityType":"administrator"}`, limited.AccessToken, 403, "AUTH_IDENTITY_UNAVAILABLE")
		apiHTTP(t, base, "GET", "users", "", limited.AccessToken, 403, "AUTH_FORBIDDEN")
		staff := selected(t, base, limited.AccessToken, "staff")
		requireIdentity(t, staff.User.ActiveIdentity, staff.User.AvailableIdentities, "staff", "staff")

		local := signInAs(t, base, "limited@selection.test", dualPassword)
		administrator := selected(t, base, local.AccessToken, "administrator")
		apiHTTP(t, base, "GET", "users", "", administrator.AccessToken, 200, "")
		staff = selected(t, base, administrator.AccessToken, "staff")
		requireIdentity(t, staff.User.ActiveIdentity, staff.User.AvailableIdentities, "staff", "administrator", "staff")
	})

	t.Run("a refused choice changes nothing", func(t *testing.T) {
		u := createDual(t, base, token, state, "refused")
		login := signInAs(t, base, "refused@selection.test", dualPassword)
		for _, body := range []string{`{"identityType":"owner"}`, `{"identityType":""}`, `{}`} {
			authHTTP(t, base, "POST", "identity", body, login.AccessToken, 400, "VALIDATION_FAILED")
		}
		authHTTP(t, base, "POST", "identity", `{"identityType":"staff"}`, "", 401, "AUTH_UNAUTHENTICATED")
		state.SetIdentityEnabled(t, u.ID, "administrator", false)
		authHTTP(t, base, "POST", "identity", `{"identityType":"administrator"}`, login.AccessToken, 403, "AUTH_IDENTITY_UNAVAILABLE")
		state.SetIdentityEnabled(t, u.ID, "administrator", true)
		b, _ := authHTTP(t, base, "GET", "me", "", login.AccessToken, 200, "")
		me := decoded[account](t, b)
		requireIdentity(t, me.ActiveIdentity, me.AvailableIdentities, "", "administrator", "staff")
	})

	t.Run("switching to Staff ends administration", func(t *testing.T) {
		createDual(t, base, token, state, "switcher")
		b, cookies := authHTTP(t, base, "POST", "login", `{"email":"switcher@selection.test","password":"`+dualPassword+`"}`, "", 200, "")
		login := decoded[signedIn](t, b)
		administrator := selected(t, base, login.AccessToken, "administrator")
		again := selected(t, base, administrator.AccessToken, "administrator")
		// Selecting the active identity again must not sign out other tabs.
		apiHTTP(t, base, "GET", "users", "", administrator.AccessToken, 200, "")

		staff := selected(t, base, administrator.AccessToken, "staff")
		for _, old := range []string{login.AccessToken, administrator.AccessToken, again.AccessToken} {
			apiHTTP(t, base, "GET", "users", "", old, 401, "AUTH_UNAUTHENTICATED")
			authHTTP(t, base, "POST", "identity", `{"identityType":"administrator"}`, old, 401, "AUTH_UNAUTHENTICATED")
		}
		apiHTTP(t, base, "GET", "users", "", staff.AccessToken, 403, "AUTH_FORBIDDEN")

		// The cookie set at sign-in survives both switches.
		b, cookies = authHTTP(t, base, "POST", "refresh", "", "", 200, "", cookies...)
		pair := decoded[signedIn](t, b)
		requireIdentity(t, pair.ActiveIdentity, pair.AvailableIdentities, "staff", "administrator", "staff")
		apiHTTP(t, base, "GET", "users", "", pair.AccessToken, 403, "AUTH_FORBIDDEN")

		back := selected(t, base, pair.AccessToken, "administrator")
		apiHTTP(t, base, "GET", "users", "", back.AccessToken, 200, "")
		apiHTTP(t, base, "GET", "users", "", staff.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		if len(cookies) != 1 {
			t.Fatalf("refresh set %d cookies, want 1", len(cookies))
		}
		final := refreshed(t, base, cookies[0].Value)
		requireIdentity(t, final.ActiveIdentity, final.AvailableIdentities, "administrator", "administrator", "staff")
	})

	t.Run("an ended session cannot choose", func(t *testing.T) {
		createDual(t, base, token, state, "ended")
		sessionID := func(access string) string {
			t.Helper()
			b, _ := authHTTP(t, base, "GET", "sessions", "", access, 200, "")
			for _, s := range decoded[[]struct {
				ID      string
				Current bool
			}](t, b) {
				if s.Current {
					return s.ID
				}
			}
			t.Fatal("the current session is not listed")
			return ""
		}
		expired := signInAs(t, base, "ended@selection.test", dualPassword)
		state.ExpireSession(t, sessionID(expired.AccessToken))
		revoked := signInAs(t, base, "ended@selection.test", dualPassword)
		other := signInAs(t, base, "ended@selection.test", dualPassword)
		authHTTP(t, base, "DELETE", "sessions/"+sessionID(revoked.AccessToken), "", other.AccessToken, 204, "")
		for _, access := range []string{expired.AccessToken, revoked.AccessToken} {
			authHTTP(t, base, "POST", "identity", `{"identityType":"administrator"}`, access, 401, "AUTH_UNAUTHENTICATED")
		}
		selected(t, base, other.AccessToken, "administrator")
	})

	t.Run("the audit trail names both identities", func(t *testing.T) {
		u := createDual(t, base, token, state, "audited")
		login := signInAs(t, base, "audited@selection.test", dualPassword)
		since := state.Now(t)
		administrator := selected(t, base, login.AccessToken, "administrator")
		selected(t, base, administrator.AccessToken, "staff")
		authHTTP(t, base, "POST", "identity", `{"identityType":"administrator"}`, administrator.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		pair := refreshed(t, base, login.RefreshToken)
		state.SetIdentityEnabled(t, u.ID, "administrator", false)
		authHTTP(t, base, "POST", "identity", `{"identityType":"administrator"}`, pair.AccessToken, 403, "AUTH_IDENTITY_UNAVAILABLE")

		var got []string
		for _, e := range state.AuditEvents(t, since) {
			if e.Action != "auth.identity_select" || e.Actor != u.ID {
				continue
			}
			if e.Session == "" {
				t.Errorf("event %s names no session", e.Details)
			}
			got = append(got, strings.TrimSpace(e.Outcome+" "+e.Reason)+" "+e.Details)
		}
		// Whole records, so that a credential added to them fails the test.
		want := []string{
			`success {"to": "administrator", "from": ""}`,
			`success {"to": "staff", "from": "administrator"}`,
			`failure AUTH_IDENTITY_UNAVAILABLE {"to": "administrator", "from": "staff"}`,
		}
		if !slices.Equal(got, want) {
			t.Errorf("audited %q, want %q", got, want)
		}
	})

	t.Run("a race never leaves administration to Staff", func(t *testing.T) {
		createDual(t, base, token, state, "racer")
		var sessions sync.WaitGroup
		for range 4 {
			login := signInAs(t, base, "racer@selection.test", dualPassword)
			sessions.Go(func() { raceSelection(t, base, login) })
		}
		sessions.Wait()
	})
}

// raceSelection repeatedly switches a session from Administrator to Staff
// while other tabs refresh it and select Administrator with the same access
// token. Whatever the order, the session must end each round as Staff.
func raceSelection(t *testing.T, base string, login signedIn) {
	access, refresh := login.AccessToken, login.RefreshToken
	call := func(method, path, body, token string) (int, signedIn) {
		status, reply, err := tryHTTP(t.Context(), base, method, path, body, token)
		if err != nil {
			t.Errorf("%s: %v", path, err)
		}
		return status, reply
	}
	const administrator, staff = `{"identityType":"administrator"}`, `{"identityType":"staff"}`
	for round := range 10 {
		status, start := call("POST", "auth/identity", administrator, access)
		if status != 200 {
			t.Errorf("round %d: switching back = %d, want 200", round, status)
			return
		}
		var (
			tabs   sync.WaitGroup
			mu     sync.Mutex
			issued = []string{start.AccessToken}
		)
		keep := func(token string) {
			mu.Lock()
			defer mu.Unlock()
			issued = append(issued, token)
		}
		release := make(chan struct{})
		tabs.Go(func() {
			<-release
			status, reply := call("POST", "auth/identity", staff, start.AccessToken)
			if status != 200 {
				t.Errorf("round %d: switching to Staff = %d, want 200", round, status)
			}
			keep(reply.AccessToken)
		})
		for range 4 {
			tabs.Go(func() {
				<-release
				status, reply := call("POST", "auth/identity", administrator, start.AccessToken)
				if status == 200 {
					keep(reply.AccessToken)
				} else if status != 401 {
					t.Errorf("round %d: a competing choice = %d, want 200 or 401", round, status)
				}
			})
		}
		// One tab at a time refreshes, as the client coordinates it.
		tabs.Go(func() {
			<-release
			for range 5 {
				status, reply := call("POST", "auth/refresh", `{"refreshToken":"`+refresh+`"}`, "")
				if status != 200 {
					t.Errorf("round %d: refresh = %d, want 200", round, status)
					return
				}
				refresh = reply.RefreshToken
				keep(reply.AccessToken)
			}
		})
		close(release)
		tabs.Wait()
		if t.Failed() {
			return
		}
		for _, token := range issued {
			if status, _ := call("GET", "users", "", token); status != 401 && status != 403 {
				t.Errorf("round %d: administration as Staff = %d, want 401 or 403", round, status)
			}
		}
		status, pair := call("POST", "auth/refresh", `{"refreshToken":"`+refresh+`"}`, "")
		if status != 200 || pair.ActiveIdentity != "staff" {
			t.Errorf("round %d: final refresh = %d as %q, want 200 as staff", round, status, pair.ActiveIdentity)
			return
		}
		access, refresh = pair.AccessToken, pair.RefreshToken
	}
}

// tryHTTP sends a request like apiHTTP but returns failures, so goroutines
// can call it. The reply is empty unless the status is 200.
func tryHTTP(ctx context.Context, base, method, path, body, token string) (int, signedIn, error) {
	req, err := http.NewRequestWithContext(ctx, method, base+"/api/v1/"+path, strings.NewReader(body))
	if err != nil {
		return 0, signedIn{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, signedIn{}, err
	}
	defer res.Body.Close()
	var reply signedIn
	if res.StatusCode == http.StatusOK {
		err = json.NewDecoder(res.Body).Decode(&reply)
	}
	return res.StatusCode, reply, err
}
