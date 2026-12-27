package migration_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// account is a user as the API shows it.
type account struct {
	ID          string
	Identities  []heldIdentity
	Roles       []struct{ Name string }
	Permissions []string

	ActiveIdentity      string
	AvailableIdentities []string
}

type heldIdentity struct {
	IdentityType string
	Enabled      bool
	Roles        []struct{ Name string }
}

// held describes the identities of the account with their roles, such as
// "administrator[admin] staff[] disabled".
func (a account) held() string {
	var all []string
	for _, identity := range a.Identities {
		var roles []string
		for _, role := range identity.Roles {
			roles = append(roles, role.Name)
		}
		text := identity.IdentityType + "[" + strings.Join(roles, ",") + "]"
		if !identity.Enabled {
			text += " disabled"
		}
		all = append(all, text)
	}
	return strings.Join(all, " ")
}

// signedIn is the reply to a sign-in or a refresh. A refresh has no User.
type signedIn struct {
	AccessToken, RefreshToken string
	User                      account

	ActiveIdentity      string
	AvailableIdentities []string
}

func signInAs(t *testing.T, base, email, password string) signedIn {
	t.Helper()
	b, _ := authHTTP(t, base, "POST", "login", `{"email":"`+email+`","password":"`+password+`"}`, "", 200, "")
	return decoded[signedIn](t, b)
}

func refreshed(t *testing.T, base, token string) signedIn {
	t.Helper()
	b, _ := authHTTP(t, base, "POST", "refresh", `{"refreshToken":"`+token+`"}`, "", 200, "")
	return decoded[signedIn](t, b)
}

func decoded[T any](t *testing.T, body []byte) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func requireIdentity(t *testing.T, active string, available []string, wantActive string, wantAvailable ...string) {
	t.Helper()
	if active != wantActive || !slices.Equal(available, wantAvailable) {
		t.Fatalf("active identity %q of %v, want %q of %v", active, available, wantActive, wantAvailable)
	}
}

// createDual creates a verified Staff user, named after the local part of
// email, and makes them an Administrator too. token belongs to an administrator.
func createDual(t *testing.T, base, token string, state *support.State, email, password string) account {
	t.Helper()
	admin, _ := state.Role(t, "admin")
	name, _, _ := strings.Cut(email, "@")
	b, _ := apiHTTP(t, base, "POST", "users", `{"email":"`+email+`","name":"`+name+`","password":"`+password+`","emailVerified":true}`, token, 201, "")
	b, _ = apiHTTP(t, base, "PATCH", "users/"+decoded[account](t, b).ID, `{"roleIds":["`+admin.ID+`"]}`, token, 200, "")
	u := decoded[account](t, b)
	if u.held() != "administrator[admin] staff[]" {
		t.Fatalf("promoted Staff user holds %s, want both identities", u.held())
	}
	return u
}

// testIdentities follows accounts with no, one and two identities through
// sign-in, refresh and protected calls. token belongs to the administrator.
func testIdentities(t *testing.T, base, token string) {
	t.Helper()
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	state := support.OpenState(t, cfg)
	adminRole, _ := state.Role(t, "admin")
	userRole, _ := state.Role(t, "user")
	const password = "identity-secret"
	create := func(t *testing.T, name string, roles ...string) account {
		t.Helper()
		list, err := json.Marshal(append([]string{}, roles...))
		if err != nil {
			t.Fatal(err)
		}
		b, _ := apiHTTP(t, base, "POST", "users", `{"email":"`+name+`@identity.test","name":"`+name+`","password":"`+password+`","emailVerified":true,"roleIds":`+string(list)+`}`, token, 201, "")
		return decoded[account](t, b)
	}
	assign := func(t *testing.T, id string, roles ...string) account {
		t.Helper()
		list, err := json.Marshal(append([]string{}, roles...))
		if err != nil {
			t.Fatal(err)
		}
		b, _ := apiHTTP(t, base, "PATCH", "users/"+id, `{"roleIds":`+string(list)+`}`, token, 200, "")
		return decoded[account](t, b)
	}
	dual := func(t *testing.T, name string) account {
		t.Helper()
		return createDual(t, base, token, state, name+"@identity.test", password)
	}

	t.Run("an administrator has no Staff identity", func(t *testing.T) {
		b, _ := authHTTP(t, base, "GET", "me", "", token, 200, "")
		me := decoded[account](t, b)
		if me.held() != "administrator[admin]" {
			t.Errorf("administrator holds %s, want administrator[admin]", me.held())
		}
		requireIdentity(t, me.ActiveIdentity, me.AvailableIdentities, "administrator", "administrator")
	})

	t.Run("Staff cannot use what its role grants", func(t *testing.T) {
		state.ReplaceGrants(t, "user")
		defer state.ReplaceGrants(t, "user", userRole.Permissions...)
		if u := create(t, "staff", userRole.ID); u.held() != "staff[user]" || u.ActiveIdentity != "" || len(u.AvailableIdentities) != 0 {
			t.Fatalf("created %+v, want a Staff user without session fields", u)
		}
		state.ReplaceGrants(t, "user", "users:read")
		login := signInAs(t, base, "staff@identity.test", password)
		requireIdentity(t, login.User.ActiveIdentity, login.User.AvailableIdentities, "staff", "staff")
		if len(login.User.Roles) != 1 || login.User.Roles[0].Name != "user" || len(login.User.Permissions) != 0 {
			t.Errorf("Staff has roles %v and permissions %v, want user and none", login.User.Roles, login.User.Permissions)
		}
		apiHTTP(t, base, "GET", "users", "", login.AccessToken, 403, "AUTH_FORBIDDEN")
	})

	t.Run("two identities stay unprivileged until a choice", func(t *testing.T) {
		dual(t, "dual")
		login := signInAs(t, base, "dual@identity.test", password)
		requireIdentity(t, login.User.ActiveIdentity, login.User.AvailableIdentities, "", "administrator", "staff")
		if len(login.User.Roles) != 0 || len(login.User.Permissions) != 0 {
			t.Errorf("roles %v and permissions %v before a choice, want none", login.User.Roles, login.User.Permissions)
		}
		access := login.AccessToken
		apiHTTP(t, base, "GET", "users", "", access, 403, "AUTH_IDENTITY_REQUIRED")
		b, _ := authHTTP(t, base, "PATCH", "me", `{"name":"Renamed"}`, access, 200, "")
		renamed := decoded[account](t, b)
		requireIdentity(t, renamed.ActiveIdentity, renamed.AvailableIdentities, "", "administrator", "staff")
		if len(renamed.Permissions) != 0 {
			t.Errorf("renaming showed permissions %v, want none", renamed.Permissions)
		}
		b, _ = authHTTP(t, base, "GET", "sessions", "", access, 200, "")
		sessions := decoded[[]struct{ Provider, ActiveIdentity string }](t, b)
		if len(sessions) != 1 || sessions[0].Provider != "local" || sessions[0].ActiveIdentity != "" {
			t.Errorf("sessions %+v, want one local session without an identity", sessions)
		}
		authHTTP(t, base, "POST", "password/change", `{"currentPassword":"`+password+`","newPassword":"changed-secret"}`, access, 204, "")
		pair := refreshed(t, base, login.RefreshToken)
		requireIdentity(t, pair.ActiveIdentity, pair.AvailableIdentities, "", "administrator", "staff")
		apiHTTP(t, base, "GET", "users", "", pair.AccessToken, 403, "AUTH_IDENTITY_REQUIRED")
		authHTTP(t, base, "POST", "logout", "", pair.AccessToken, 204, "")
		authHTTP(t, base, "GET", "me", "", pair.AccessToken, 401, "AUTH_UNAUTHENTICATED")
	})

	t.Run("the last choice left activates on refresh", func(t *testing.T) {
		u := dual(t, "narrowed")
		login := signInAs(t, base, "narrowed@identity.test", password)
		state.SetIdentityEnabled(t, u.ID, "staff", false)
		apiHTTP(t, base, "GET", "users", "", login.AccessToken, 403, "AUTH_IDENTITY_REQUIRED")
		pair := refreshed(t, base, login.RefreshToken)
		requireIdentity(t, pair.ActiveIdentity, pair.AvailableIdentities, "administrator", "administrator")
		apiHTTP(t, base, "GET", "users", "", pair.AccessToken, 200, "")
		// The earlier token must not inherit the identity.
		apiHTTP(t, base, "GET", "users", "", login.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		authHTTP(t, base, "GET", "me", "", login.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		// An unchanged identity keeps the tokens issued for it.
		refreshed(t, base, pair.RefreshToken)
		apiHTTP(t, base, "GET", "users", "", pair.AccessToken, 200, "")
	})

	t.Run("a session leaves a lost identity", func(t *testing.T) {
		u := create(t, "demoted", adminRole.ID)
		login := signInAs(t, base, "demoted@identity.test", password)
		apiHTTP(t, base, "GET", "users", "", login.AccessToken, 200, "")
		if got := assign(t, u.ID); got.held() != "staff[]" {
			t.Errorf("demoted administrator holds %s, want staff[]", got.held())
		}
		authHTTP(t, base, "GET", "me", "", login.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		pair := refreshed(t, base, login.RefreshToken)
		requireIdentity(t, pair.ActiveIdentity, pair.AvailableIdentities, "staff", "staff")
		apiHTTP(t, base, "GET", "users", "", pair.AccessToken, 403, "AUTH_FORBIDDEN")
		// Promoted again, the session stays with Staff and old tokens stay void.
		assign(t, u.ID, adminRole.ID)
		apiHTTP(t, base, "GET", "users", "", login.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		apiHTTP(t, base, "GET", "users", "", pair.AccessToken, 403, "AUTH_FORBIDDEN")
	})

	t.Run("no identity ends the session", func(t *testing.T) {
		u := create(t, "none")
		login := signInAs(t, base, "none@identity.test", password)
		state.SetIdentityEnabled(t, u.ID, "staff", false)
		authHTTP(t, base, "POST", "login", `{"email":"none@identity.test","password":"`+password+`"}`, "", 403, "AUTH_NO_IDENTITY")
		authHTTP(t, base, "GET", "me", "", login.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		since := support.AuditStart()
		_, cookies := authHTTP(t, base, "POST", "refresh", `{"refreshToken":"`+login.RefreshToken+`"}`, "", 401, "AUTH_INVALID_REFRESH_TOKEN")
		if len(cookies) != 0 {
			t.Errorf("refused refresh set cookies %v", cookies)
		}
		ended := slices.ContainsFunc(state.AuditEvents(t, since), func(e support.AuditEvent) bool {
			return e.Action == "auth.refresh" && e.Outcome == "failure" && e.Actor == u.ID && e.Details == `{"session_revoked": true}`
		})
		if !ended {
			t.Error("the audit trail does not say that the refresh ended the session")
		}
		state.SetIdentityEnabled(t, u.ID, "staff", true)
		authHTTP(t, base, "POST", "refresh", `{"refreshToken":"`+login.RefreshToken+`"}`, "", 401, "AUTH_INVALID_REFRESH_TOKEN")
		authHTTP(t, base, "GET", "me", "", login.AccessToken, 401, "AUTH_UNAUTHENTICATED")
	})

	t.Run("a role never re-enables an identity", func(t *testing.T) {
		u := dual(t, "disabled")
		state.SetIdentityEnabled(t, u.ID, "administrator", false)
		if got := assign(t, u.ID, adminRole.ID); got.held() != "administrator[admin] disabled staff[]" {
			t.Errorf("after assigning a role the user holds %s, want administrator disabled", got.held())
		}
		login := signInAs(t, base, "disabled@identity.test", password)
		requireIdentity(t, login.User.ActiveIdentity, login.User.AvailableIdentities, "staff", "staff")
		apiHTTP(t, base, "GET", "users", "", login.AccessToken, 403, "AUTH_FORBIDDEN")
	})

	t.Run("a provider limits the identities of the same user", func(t *testing.T) {
		u := dual(t, "federated")
		local := signInAs(t, base, "federated@identity.test", password)
		requireIdentity(t, local.User.ActiveIdentity, local.User.AvailableIdentities, "", "administrator", "staff")

		state.PermitIdentities(t, "fixture", "staff")
		state.LinkProvider(t, "fixture", "subject-1", u.ID)
		state.InsertProviderSession(t, "fixture", u.ID, "fixture-one")
		one := refreshed(t, base, "fixture-one")
		requireIdentity(t, one.ActiveIdentity, one.AvailableIdentities, "staff", "staff")
		apiHTTP(t, base, "GET", "users", "", one.AccessToken, 403, "AUTH_FORBIDDEN")
		b, _ := authHTTP(t, base, "GET", "me", "", one.AccessToken, 200, "")
		me := decoded[account](t, b)
		requireIdentity(t, me.ActiveIdentity, me.AvailableIdentities, "staff", "staff")

		state.PermitIdentities(t, "fixture", "administrator", "staff")
		state.InsertProviderSession(t, "fixture", u.ID, "fixture-two")
		two := refreshed(t, base, "fixture-two")
		requireIdentity(t, two.ActiveIdentity, two.AvailableIdentities, "", "administrator", "staff")

		state.PermitIdentities(t, "fixture")
		state.InsertProviderSession(t, "fixture", u.ID, "fixture-zero")
		authHTTP(t, base, "POST", "refresh", `{"refreshToken":"fixture-zero"}`, "", 401, "AUTH_INVALID_REFRESH_TOKEN")
		authHTTP(t, base, "GET", "me", "", one.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		authHTTP(t, base, "GET", "me", "", local.AccessToken, 200, "")
	})

	t.Run("a matching email links no account", func(t *testing.T) {
		state.PermitIdentities(t, "fixture", "administrator", "staff")
		known := create(t, "known")
		state.LinkProvider(t, "fixture", "namesake@identity.test", known.ID)
		namesake := create(t, "namesake")
		state.InsertProviderSession(t, "fixture", namesake.ID, "fixture-namesake")
		authHTTP(t, base, "POST", "refresh", `{"refreshToken":"fixture-namesake"}`, "", 401, "AUTH_INVALID_REFRESH_TOKEN")
	})
}
