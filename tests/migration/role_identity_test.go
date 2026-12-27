package migration_test

import (
	"slices"
	"testing"
)

// testGrantChanges gives roles their first grants and takes the last ones
// away while users hold them.
func testGrantChanges(t *testing.T, a identityAdmin) {
	role := func(t *testing.T, name, permissions string) string {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "POST", "roles", `{"name":"`+name+`","permissions":`+permissions+`}`, a.token, 201, "")
		return decoded[account](t, b).ID
	}
	grant := func(t *testing.T, id, permissions string) {
		t.Helper()
		apiHTTP(t, a.base, "PATCH", "roles/"+id, `{"permissions":`+permissions+`}`, a.token, 200, "")
	}
	requireHeld := func(t *testing.T, u account, want string) {
		t.Helper()
		if got := decoded[account](t, a.read(t, u)).held(); got != want {
			t.Errorf("user holds %s, want %s", got, want)
		}
	}

	t.Run("a first grant makes the holders Administrators", func(t *testing.T) {
		id := role(t, "gains", `[]`)
		member := a.create(t, "gains-member", id)
		suspended := a.create(t, "gains-suspended", id)
		a.set(t, suspended, "administrator", false, "administrator[] disabled staff[gains]")
		login := a.signIn(t, "gains-member")

		grant(t, id, `["users:read"]`)
		requireHeld(t, member, "administrator[gains] staff[]")
		requireHeld(t, suspended, "administrator[gains] disabled staff[]")
		apiHTTP(t, a.base, "GET", "users", "", login.AccessToken, 403, "AUTH_FORBIDDEN")
		administrator := selected(t, a.base, login.AccessToken, "administrator")
		apiHTTP(t, a.base, "GET", "users", "", administrator.AccessToken, 200, "")
	})

	t.Run("without its last grant a role belongs to Staff", func(t *testing.T) {
		id := role(t, "loses", `["users:read"]`)
		sole := a.create(t, "loses-sole", id)
		other := a.create(t, "loses-other", id, a.adminRole)
		login := a.signIn(t, "loses-sole")
		administrator := a.signIn(t, "loses-other")
		apiHTTP(t, a.base, "GET", "users", "", login.AccessToken, 200, "")

		grant(t, id, `[]`)
		requireHeld(t, sole, "staff[loses]")
		requireHeld(t, other, "administrator[admin] staff[loses]")
		apiHTTP(t, a.base, "GET", "users", "", login.AccessToken, 401, "AUTH_UNAUTHENTICATED")
		pair := refreshed(t, a.base, login.RefreshToken)
		requireIdentity(t, pair.ActiveIdentity, pair.AvailableIdentities, "staff", "staff")
		// Another administrator role keeps its holder at work.
		apiHTTP(t, a.base, "GET", "users", "", administrator.AccessToken, 200, "")
	})

	t.Run("a role edit reactivates nobody", func(t *testing.T) {
		id := role(t, "returns", `["users:read"]`)
		administrator := a.create(t, "returns-administrator", id)
		a.set(t, administrator, "administrator", false, "administrator[returns] disabled")
		grant(t, id, `[]`)
		requireHeld(t, administrator, "administrator[] disabled staff[returns] disabled")
		grant(t, id, `["users:read"]`)
		requireHeld(t, administrator, "administrator[returns] disabled staff[] disabled")

		label := role(t, "label", `[]`)
		staff := a.create(t, "returns-staff", label)
		a.set(t, staff, "staff", false, "staff[label] disabled")
		grant(t, label, `["users:read"]`)
		requireHeld(t, staff, "administrator[label] disabled staff[] disabled")

		demoted := a.create(t, "returns-demoted", a.adminRole)
		a.set(t, demoted, "administrator", false, "administrator[admin] disabled")
		for _, roles := range []string{`[]`, `["` + a.adminRole + `"]`} {
			apiHTTP(t, a.base, "PATCH", "users/"+demoted.ID, `{"roleIds":`+roles+`}`, a.token, 200, "")
		}
		requireHeld(t, demoted, "administrator[admin] disabled")
	})

	t.Run("other changes leave the assignments alone", func(t *testing.T) {
		id := role(t, "steady", `["users:read"]`)
		u := a.create(t, "steady", id)
		grant(t, id, `["roles:read"]`)
		apiHTTP(t, a.base, "PATCH", "roles/"+id, `{"description":"Reads"}`, a.token, 200, "")
		requireHeld(t, u, "administrator[steady]")

		allow := a.state.RefuseGrant(t, "sessions:revoke")
		label := role(t, "refused", `[]`)
		holder := a.create(t, "refused", label)
		apiHTTP(t, a.base, "PATCH", "roles/"+label, `{"permissions":["sessions:revoke"]}`, a.token, 500, "INTERNAL_ERROR")
		allow()
		requireHeld(t, holder, "staff[refused]")
	})

	t.Run("a grant that Staff can use belongs to Staff", func(t *testing.T) {
		id := role(t, "creates", `["workspaces:create"]`)
		u := a.create(t, "creates", id)
		requireHeld(t, u, "staff[creates]")
		grant(t, id, `["workspaces:create","users:read"]`)
		requireHeld(t, u, "administrator[creates] staff[]")
		administrator := selected(t, a.base, a.signIn(t, "creates").AccessToken, "administrator").User
		if !slices.Equal(administrator.Permissions, []string{"users:read", "workspaces:create"}) {
			t.Errorf("administrator has permissions %v, want both grants", administrator.Permissions)
		}
		grant(t, id, `["workspaces:create"]`)
		requireHeld(t, u, "staff[creates]")
		// Reading every workspace is administration.
		grant(t, id, `["workspaces:read"]`)
		requireHeld(t, u, "administrator[creates] staff[]")
	})

	t.Run("the user role never moves", func(t *testing.T) {
		role, _ := a.state.Role(t, "user")
		defer a.state.ReplaceGrants(t, "user", role.Permissions...)
		grant(t, a.userRole, `[]`)
		before := a.create(t, "registered-before", a.userRole)
		grant(t, a.userRole, `["workspaces:create"]`)
		requireHeld(t, a.create(t, "registered-creator", a.userRole), "staff[user]")
		if got := a.signIn(t, "registered-before").User.Permissions; !slices.Equal(got, []string{"workspaces:create"}) {
			t.Errorf("registered user has permissions %v, want workspaces:create", got)
		}
		grant(t, a.userRole, `["users:read"]`)
		requireHeld(t, before, "staff[user]")
		during := a.create(t, "registered-during", a.userRole)
		grant(t, a.userRole, `[]`)
		requireHeld(t, before, "staff[user]")
		requireHeld(t, during, "administrator[user] staff[user]")
	})
}
