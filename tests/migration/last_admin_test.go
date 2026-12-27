package migration_test

import (
	"slices"
	"sync"
	"testing"
)

// testLastAdministrator tries every way to remove the last active
// Administrator, one at a time and in concurrent pairs. An operator makes the
// changes: the permissions come from a custom role, so the operator is no
// active Administrator and no rule about the own account applies.
func testLastAdministrator(t *testing.T, a identityAdmin, seeded account) {
	b, _ := apiHTTP(t, a.base, "POST", "roles", `{"name":"operator","permissions":["users:read","users:create","users:update","users:delete","settings:read","settings:update","invitations:create"]}`, a.token, 201, "")
	operatorRole := decoded[account](t, b).ID
	a.create(t, "operator", operatorRole)
	a.token = a.signIn(t, "operator").AccessToken

	// Only the Administrators of each scenario count.
	b, _ = apiHTTP(t, a.base, "GET", "users?identity=administrator&limit=100", "", a.token, 200, "")
	for _, u := range decoded[struct{ Items []account }](t, b).Items {
		if u.administers() {
			a.state.SetIdentityEnabled(t, u.ID, "administrator", false)
		}
	}
	// The seeded administrator returns for the scenarios that follow.
	defer a.state.SetIdentityEnabled(t, seeded.ID, "administrator", true)

	t.Run("every way is refused", func(t *testing.T) { testLastRefusals(t, a, operatorRole) })
	t.Run("who counts as another one", func(t *testing.T) { testWhoCounts(t, a, operatorRole) })
	t.Run("an invited one without mail", func(t *testing.T) { testInvitedCounts(t, a) })
	t.Run("concurrent removals", func(t *testing.T) { testRemovalRaces(t, a) })
}

// administers reports whether the account holds admin under an enabled
// administrator identity.
func (a account) administers() bool {
	return slices.ContainsFunc(a.Identities, func(held heldIdentity) bool {
		return held.IdentityType == "administrator" && held.Enabled &&
			slices.ContainsFunc(held.Roles, func(r struct{ Name string }) bool { return r.Name == "admin" })
	})
}

// removal is a request that ends the administration of a user.
type removal struct{ name, method, path, body string }

// removals lists every way to end the administration of the user with id.
func removals(id string) []removal {
	return []removal{
		{"delete", "DELETE", "users/" + id, ""},
		{"demote", "PATCH", "users/" + id, `{"roleIds":[]}`},
		{"disable", "PUT", "users/" + id + "/identities/administrator", enabledBody(false)},
		{"unverify", "PATCH", "users/" + id, `{"emailVerified":false}`},
	}
}

func testLastRefusals(t *testing.T, a identityAdmin, operatorRole string) {
	last := a.dual(t, "last")
	login := a.signIn(t, "last")
	administrator := selected(t, a.base, login.AccessToken, "administrator")
	before := a.read(t, last)
	seen := a.audited(t)
	attempts := append(removals(last.ID),
		// Another role under the same identity does not replace admin.
		removal{"other role", "PATCH", "users/" + last.ID, `{"roleIds":["` + operatorRole + `"]}`},
		removal{"with other changes", "PATCH", "users/" + last.ID, `{"name":"Gone","email":"gone@people.test","password":"replaced-secret","roleIds":["` + a.userRole + `"]}`})
	for _, r := range attempts {
		t.Run(r.name, func(t *testing.T) {
			apiHTTP(t, a.base, r.method, r.path, r.body, a.token, 409, "USER_LAST_ADMINISTRATOR")
			if after := a.read(t, last); string(after) != string(before) {
				t.Errorf("user = %s, want %s", after, before)
			}
			// The session goes on as well.
			apiHTTP(t, a.base, "GET", "users", "", administrator.AccessToken, 200, "")
		})
	}
	requireAudit(t, a, seen, "user.identity_update", "failure USER_LAST_ADMINISTRATOR "+last.ID+` {"enabled": false, "identity_type": "administrator"}`)
	requireAudit(t, a, seen, "user.delete", "failure USER_LAST_ADMINISTRATOR "+last.ID+" {}")
	requireAudit(t, a, seen, "user.update",
		"failure USER_LAST_ADMINISTRATOR "+last.ID+` {"changed": ["roles"], "role_ids": null}`,
		"failure USER_LAST_ADMINISTRATOR "+last.ID+` {"changed": ["email_verified"]}`,
		"failure USER_LAST_ADMINISTRATOR "+last.ID+` {"changed": ["roles"], "role_ids": ["`+operatorRole+`"]}`,
		"failure USER_LAST_ADMINISTRATOR "+last.ID+` {"changed": ["email", "name", "roles", "password"], "role_ids": ["`+a.userRole+`"]}`)

	t.Run("their own account", func(t *testing.T) {
		apiHTTP(t, a.base, "PUT", "users/"+last.ID+"/identities/administrator", enabledBody(false), administrator.AccessToken, 409, "USER_LAST_ADMINISTRATOR")
		apiHTTP(t, a.base, "PATCH", "users/"+last.ID, `{"roleIds":[]}`, administrator.AccessToken, 409, "USER_LAST_ADMINISTRATOR")
		apiHTTP(t, a.base, "DELETE", "users/"+last.ID, "", administrator.AccessToken, 409, "USER_CANNOT_DELETE_SELF")
	})

	t.Run("changes that keep the administration pass", func(t *testing.T) {
		apiHTTP(t, a.base, "PATCH", "users/"+last.ID, `{"name":"Last","emailVerified":true,"roleIds":["`+a.adminRole+`","`+operatorRole+`"]}`, a.token, 200, "")
		a.set(t, last, "staff", false, "administrator[admin,operator] staff[] disabled")
		a.set(t, last, "administrator", true, "administrator[admin,operator] staff[] disabled")
	})

	// With a successor the same requests succeed.
	successor := a.create(t, "successor", a.adminRole)
	apiHTTP(t, a.base, "DELETE", "users/"+last.ID, "", a.token, 204, "")
	apiHTTP(t, a.base, "GET", "users", "", administrator.AccessToken, 401, "AUTH_UNAUTHENTICATED")
	a.state.SetIdentityEnabled(t, successor.ID, "administrator", false)
}

func testWhoCounts(t *testing.T, a identityAdmin, operatorRole string) {
	last := a.create(t, "counted", a.adminRole)
	other := a.create(t, "candidate", a.adminRole)
	disable := func(base string, want int, code string) {
		t.Helper()
		apiHTTP(t, base, "PUT", "users/"+last.ID+"/identities/administrator", enabledBody(false), a.token, want, code)
	}
	patch := func(body string) {
		t.Helper()
		apiHTTP(t, a.base, "PATCH", "users/"+other.ID, body, a.token, 200, "")
	}
	const refused = "USER_LAST_ADMINISTRATOR"

	a.set(t, other, "administrator", false, "administrator[admin] disabled")
	disable(a.base, 409, refused)
	a.set(t, other, "administrator", true, "administrator[admin]")

	patch(`{"roleIds":["` + operatorRole + `"]}`)
	disable(a.base, 409, refused)
	patch(`{"roleIds":["` + a.adminRole + `"]}`)

	patch(`{"emailVerified":false}`)
	disable(a.base, 409, refused)
	// Without the verification rule the same Administrator counts, and
	// verification decides nothing.
	addr, _, _ := startServer(t, append([]string{"EMAIL_VERIFICATION_ENABLED=false"}, generousLimits...)...)
	unverified := "http://" + addr
	apiHTTP(t, unverified, "PATCH", "users/"+last.ID, `{"emailVerified":false}`, a.token, 200, "")
	disable(unverified, 200, "")
	apiHTTP(t, unverified, "PUT", "users/"+other.ID+"/identities/administrator", enabledBody(false), a.token, 409, refused)

	patch(`{"emailVerified":true}`)
	a.set(t, last, "administrator", true, "administrator[admin]")
	apiHTTP(t, a.base, "PATCH", "users/"+last.ID, `{"emailVerified":true}`, a.token, 200, "")
	disable(a.base, 200, "")
	a.state.SetIdentityEnabled(t, other.ID, "administrator", false)
}

// testInvitedCounts promotes a user who joined by invitation, so with an
// unverified address. They count wherever they can sign in: in local mail mode,
// but not where the same installation sends mail.
func testInvitedCounts(t *testing.T, a identityAdmin) {
	addr, _, _ := startServer(t, append([]string{"MAIL_MODE=local", "SMTP_ADDR=", "EMAIL_VERIFICATION_ENABLED=true"}, generousLimits...)...)
	local := "http://" + addr
	const refused = "USER_LAST_ADMINISTRATOR"
	disable := func(base string, u account, want int, code string) {
		t.Helper()
		apiHTTP(t, base, "PUT", "users/"+u.ID+"/identities/administrator", enabledBody(false), a.token, want, code)
	}
	last := a.create(t, "with-invited", a.adminRole)

	// An unverified account that an Administrator created cannot sign in.
	created := a.create(t, "unproven", a.adminRole)
	apiHTTP(t, a.base, "PATCH", "users/"+created.ID, `{"emailVerified":false}`, a.token, 200, "")
	authHTTP(t, local, "POST", "login", `{"email":"unproven@people.test","password":"`+managedPassword+`"}`, "", 403, "AUTH_EMAIL_NOT_VERIFIED")
	disable(local, last, 409, refused)

	b, _ := apiHTTP(t, local, "POST", "invitations", `{"email":"invited@people.test"}`, a.token, 201, "")
	b, _ = authHTTP(t, local, "POST", "invitations/accept", `{"token":"`+decoded[issued](t, b).Token+`","name":"Invited","password":"`+managedPassword+`"}`, "", 201, "")
	invited := decoded[account](t, b)
	apiHTTP(t, local, "PATCH", "users/"+invited.ID, `{"roleIds":["`+a.adminRole+`"]}`, a.token, 200, "")
	signInAs(t, local, "invited@people.test", managedPassword)
	disable(a.base, last, 409, refused)
	disable(local, last, 200, "")
	disable(local, invited, 409, refused)
	a.state.SetIdentityEnabled(t, invited.ID, "administrator", false)
	a.state.SetIdentityEnabled(t, created.ID, "administrator", false)
}

// testRemovalRaces removes two active Administrators at the same moment, each
// in another way. Exactly one removal may pass. A deadlock would answer 500.
func testRemovalRaces(t *testing.T, a identityAdmin) {
	const rounds = 25
	// administrator returns the active Administrator called name, creating
	// or restoring the account a round before took it from.
	administrator := func(t *testing.T, name string) account {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", "users?search="+name+"%40", "", a.token, 200, "")
		found := decoded[struct{ Items []account }](t, b).Items
		if len(found) == 0 {
			return a.create(t, name, a.adminRole)
		}
		apiHTTP(t, a.base, "PATCH", "users/"+found[0].ID, `{"emailVerified":true,"roleIds":["`+a.adminRole+`"]}`, a.token, 200, "")
		apiHTTP(t, a.base, "PUT", "users/"+found[0].ID+"/identities/administrator", enabledBody(true), a.token, 200, "")
		return found[0]
	}
	// active counts who can still administer through administration itself.
	active := func(t *testing.T) int {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", "users?search=racing-&identity=administrator", "", a.token, 200, "")
		count := 0
		for _, u := range decoded[struct {
			Items []struct {
				account
				EmailVerified bool
			}
		}](t, b).Items {
			if u.EmailVerified && u.administers() {
				count++
			}
		}
		return count
	}
	// race sends both requests at once and returns their statuses in order.
	race := func(t *testing.T, first, second removal) []int {
		t.Helper()
		var (
			requests sync.WaitGroup
			statuses [2]int
			release  = make(chan struct{})
		)
		for i, r := range []removal{first, second} {
			requests.Go(func() {
				<-release
				status, _, err := tryHTTP(t.Context(), a.base, r.method, r.path, r.body, a.token)
				if err != nil {
					t.Errorf("%s: %v", r.name, err)
				}
				statuses[i] = status
			})
		}
		close(release)
		requests.Wait()
		slices.Sort(statuses[:])
		return statuses[:]
	}

	for _, pair := range [][2]int{{0, 2}, {1, 1}, {2, 2}, {0, 1}, {3, 0}, {1, 2}, {3, 3}} {
		ways := removals("")
		t.Run(ways[pair[0]].name+" against "+ways[pair[1]].name, func(t *testing.T) {
			for round := range rounds {
				one, two := administrator(t, "racing-one"), administrator(t, "racing-two")
				got := race(t, removals(one.ID)[pair[0]], removals(two.ID)[pair[1]])
				if got[0] >= 300 || got[1] != 409 {
					t.Fatalf("round %d: statuses %v, want one success and one 409", round, got)
				}
				if left := active(t); left != 1 {
					t.Fatalf("round %d: %d active Administrators left, want 1", round, left)
				}
			}
		})
	}

	t.Run("local sign-in off against disable", func(t *testing.T) {
		// The second Administrator signs in with a password only.
		one, _ := administrator(t, "racing-one"), administrator(t, "racing-two")
		a.state.PermitIdentities(t, "fixture", "administrator")
		a.state.LinkProvider(t, "fixture", "racing-one", one.ID)
		off := removal{"local sign-in off", "PUT", "settings/admission", providerOnly}
		for round := range rounds {
			got := race(t, off, removals(one.ID)[2])
			if got[0] >= 300 || got[1] != 409 {
				t.Fatalf("round %d: statuses %v, want one success and one 409", round, got)
			}
			b, _ := apiHTTP(t, a.base, "GET", "settings/admission", "", a.token, 200, "")
			passwords := decoded[struct{ LocalSignInEnabled bool }](t, b).LocalSignInEnabled
			federated := decoded[account](t, a.read(t, one)).administers()
			if passwords == federated {
				t.Fatalf("round %d: local sign-in %t and provider Administrator enabled %t, want exactly one", round, passwords, federated)
			}
			apiHTTP(t, a.base, "PUT", "settings/admission", invitationOnly, a.token, 200, "")
			apiHTTP(t, a.base, "PUT", "users/"+one.ID+"/identities/administrator", enabledBody(true), a.token, 200, "")
		}
	})
}

// testDisableRace disables an identity while the session under it refreshes
// and selects it again. No access token issued meanwhile may administer,
// even once the identity is enabled again.
func testDisableRace(t *testing.T, a identityAdmin) {
	u := a.dual(t, "switching")
	path := "users/" + u.ID + "/identities/administrator"
	for round := range 25 {
		login := a.signIn(t, "switching")
		staff := selected(t, a.base, login.AccessToken, "staff")
		var (
			tabs    sync.WaitGroup
			mu      sync.Mutex
			issued  []string
			release = make(chan struct{})
		)
		call := func(method, path, body, token string, allowed ...int) {
			tabs.Go(func() {
				<-release
				status, reply, err := tryHTTP(t.Context(), a.base, method, path, body, token)
				if err != nil || !slices.Contains(allowed, status) {
					t.Errorf("round %d: %s = %d %v, want one of %v", round, path, status, err, allowed)
				}
				mu.Lock()
				defer mu.Unlock()
				issued = append(issued, reply.AccessToken)
			})
		}
		call("PUT", path, enabledBody(false), a.token, 200)
		// Refused once the identity is disabled or another tab switched.
		for range 3 {
			call("POST", "auth/identity", `{"identityType":"administrator"}`, staff.AccessToken, 200, 401, 403)
		}
		call("POST", "auth/refresh", `{"refreshToken":"`+login.RefreshToken+`"}`, "", 200)
		close(release)
		tabs.Wait()
		apiHTTP(t, a.base, "PUT", path, enabledBody(true), a.token, 200, "")
		for _, token := range issued {
			if token == "" {
				continue
			}
			if status, _, err := tryHTTP(t.Context(), a.base, "GET", "users", "", token); err != nil || status != 401 && status != 403 {
				t.Fatalf("round %d: administration with an earlier token = %d %v, want 401 or 403", round, status, err)
			}
		}
		if t.Failed() {
			return
		}
	}
}
