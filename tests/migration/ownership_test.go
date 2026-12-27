package migration_test

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// testOwnership hands workspaces over and tries to end their owners, on a
// server of its own.
func testOwnership(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	a := identityAdmin{base: "http://" + addr, state: support.OpenState(t, cfg)}
	admin, _ := a.state.Role(t, "admin")
	a.adminRole = admin.ID
	a.token = signInAs(t, a.base, "admin@example.test", adminPassword).AccessToken

	t.Run("the owner stays", func(t *testing.T) { testOwnerStays(t, a) })
	t.Run("a transfer", func(t *testing.T) { testTransfer(t, a) })
	t.Run("ineligible successors", func(t *testing.T) { testIneligibleSuccessors(t, a) })
	t.Run("who may transfer", func(t *testing.T) { testTransferAuthority(t, a) })
	t.Run("roles", func(t *testing.T) { testOwnerWithoutRoles(t, a) })
	t.Run("races", func(t *testing.T) { testTransferRaces(t, a) })
}

// transfer hands the workspace to the user with successorID in the name of the
// caller with token.
func (a identityAdmin) transfer(t *testing.T, token, workspaceID, successorID string, status int, code string) workspace {
	t.Helper()
	b, _ := apiHTTP(t, a.base, "POST", "workspaces/"+workspaceID+"/transfer-ownership", successorBody(successorID), token, status, code)
	return decoded[workspace](t, b)
}

func successorBody(id string) string { return `{"successorId":"` + id + `"}` }

// requireOwner requires that name is the one owner in the list of members.
func (a identityAdmin) requireOwner(t *testing.T, token, workspaceID, name string) {
	t.Helper()
	b, _ := apiHTTP(t, a.base, "GET", "workspaces/"+workspaceID+"/members?limit=100", "", token, 200, "")
	var owners []string
	for _, m := range decoded[pageOf[workspaceMember]](t, b).Items {
		if m.IsOwner {
			owners = append(owners, m.User.Name)
		}
	}
	if !slices.Equal(owners, []string{name}) {
		t.Errorf("owners = %v, want %s alone", owners, name)
	}
}

// ownership returns all that a transfer or the end of an account could change
// about the workspace and its owner: the workspace, its members, its
// invitations and the account.
func (a identityAdmin) ownership(t *testing.T, token string, w workspace) string {
	t.Helper()
	var seen string
	for _, path := range []string{"", "/members", "/invitations"} {
		b, _ := apiHTTP(t, a.base, "GET", "workspaces/"+w.ID+path, "", token, 200, "")
		seen += string(b)
	}
	return seen + string(a.read(t, account{ID: w.OwnerID}))
}

func testOwnerStays(t *testing.T, a identityAdmin) {
	owner := a.dual(t, "anchor")
	member := a.create(t, "anchored")
	w := a.newWorkspace(t, "harbour", "anchor")
	a.state.AddMember(t, w.ID, member.ID)
	token := selected(t, a.base, a.signIn(t, "anchor").AccessToken, "staff").AccessToken
	a.invite(t, token, w.ID, "sighted")
	before, seen := a.ownership(t, token, w), a.audited(t)

	for _, end := range []struct{ name, method, path, body, token string }{
		{"leaving", "POST", "workspaces/" + w.ID + "/leave", "", token},
		{"removal", "DELETE", "workspaces/" + w.ID + "/members/" + owner.ID, "", token},
		{"deletion of the account", "DELETE", "users/" + owner.ID, "", a.token},
		{"loss of the Staff identity", "PUT", "users/" + owner.ID + "/identities/staff", enabledBody(false), a.token},
	} {
		t.Run(end.name, func(t *testing.T) {
			apiHTTP(t, a.base, end.method, end.path, end.body, end.token, 409, "WORKSPACE_OWNER_PROTECTED")
			// The token still works, so the session goes on as well.
			if after := a.ownership(t, token, w); after != before {
				t.Errorf("after the refusal: %s, want %s", after, before)
			}
		})
	}
	requireAudit(t, a, seen, "user.delete", "failure WORKSPACE_OWNER_PROTECTED "+owner.ID+" {}")
	requireAudit(t, a, seen, "user.identity_update", "failure WORKSPACE_OWNER_PROTECTED "+owner.ID+` {"enabled": false, "identity_type": "staff"}`)

	t.Run("the Administrator identity can go", func(t *testing.T) {
		a.set(t, owner, "administrator", false, "administrator[admin] disabled staff[]")
		apiHTTP(t, a.base, "GET", "workspaces/"+w.ID, "", token, 200, "")
		a.set(t, owner, "administrator", true, "administrator[admin] staff[]")
	})

	t.Run("no role takes the Staff identity", func(t *testing.T) {
		b, _ := apiHTTP(t, a.base, "POST", "roles", `{"name":"harbourmaster","permissions":[]}`, a.token, 201, "")
		role := decoded[account](t, b).ID
		for _, change := range []struct{ path, body, held string }{
			{"users/" + owner.ID, `{"roleIds":["` + role + `"]}`, "staff[harbourmaster]"},
			{"roles/" + role, `{"permissions":["users:read"]}`, "administrator[harbourmaster] staff[]"},
			{"roles/" + role, `{"permissions":[]}`, "staff[harbourmaster]"},
			{"users/" + owner.ID, `{"roleIds":["` + a.adminRole + `"]}`, "administrator[admin] staff[]"},
			{"users/" + owner.ID, `{"roleIds":[]}`, "staff[]"},
		} {
			apiHTTP(t, a.base, "PATCH", change.path, change.body, a.token, 200, "")
			if got := decoded[account](t, a.read(t, owner)).held(); got != change.held {
				t.Errorf("after %s the owner holds %s, want %s", change.body, got, change.held)
			}
			b, _ := apiHTTP(t, a.base, "PATCH", "workspaces/"+w.ID, changeBody(w, `"name":"harbour"`), token, 200, "")
			w = decoded[workspace](t, b)
		}
	})
}

// testTransfer hands a workspace over, after which the former owner is a
// member like any other.
func testTransfer(t *testing.T, a identityAdmin) {
	// ends lists every way for a former owner to go, with what is left of them.
	type end struct {
		name  string
		apply func(t *testing.T, workspaceID string, former account, token string)
		left  []string
	}
	for i, end := range []end{
		{"leaves", func(t *testing.T, workspaceID string, _ account, token string) {
			apiHTTP(t, a.base, "POST", "workspaces/"+workspaceID+"/leave", "", token, 204, "")
		}, []string{"heir"}},
		{"is deleted", func(t *testing.T, _ string, former account, _ string) {
			apiHTTP(t, a.base, "DELETE", "users/"+former.ID, "", a.token, 204, "")
		}, []string{"heir"}},
		{"is disabled", func(t *testing.T, _ string, former account, _ string) {
			a.set(t, former, "staff", false, "staff[] disabled")
		}, []string{"former-is-disabled", "heir"}},
	} {
		t.Run("then the former owner "+end.name, func(t *testing.T) {
			slug := strings.ReplaceAll("former "+end.name, " ", "-")
			former := a.create(t, slug)
			if i == 0 {
				a.create(t, "heir")
			}
			heir, _ := a.state.User(t, "heir@people.test")
			w := a.newWorkspace(t, slug, slug)
			a.state.AddMember(t, w.ID, heir.ID)
			token, heirToken := a.signIn(t, slug).AccessToken, a.signIn(t, "heir").AccessToken
			// Issued by the former owner, whose end must not take it along.
			pending := a.invite(t, token, w.ID, "pending")
			seen := a.audited(t)

			// An ID in capitals is the same user.
			got := a.transfer(t, token, w.ID, strings.ToUpper(heir.ID), 200, "")
			if got.OwnerID != heir.ID || got.ID != w.ID || got.Name != w.Name || got.Slug != w.Slug || got.CreatedAt != w.CreatedAt || !got.UpdatedAt.After(w.UpdatedAt) {
				t.Errorf("transferred to %+v, want %+v owned by %s with a later update", got, w, heir.ID)
			}
			requireAudit(t, a, seen, "workspace.transfer_ownership",
				"success "+w.ID+` {"new_owner_id": "`+heir.ID+`", "previous_owner_id": "`+former.ID+`"}`)
			events := a.state.AuditEvents(t, time.Time{})
			if last := events[len(events)-1]; last.Actor != former.ID || last.TargetType != "workspace" {
				t.Errorf("last event = %+v, want one on a workspace by %s", last, former.ID)
			}
			a.requireMembers(t, token, w.ID, slug, "heir")
			a.requireOwner(t, token, w.ID, "heir")

			for _, c := range []struct{ method, path, body string }{
				{"PATCH", "", changeBody(got, `"name":"Mine again"`)},
				{"GET", "/invitations", ""},
				{"POST", "/invitations", `{"email":"crony@people.test"}`},
				{"DELETE", "/members/" + heir.ID, ""},
				{"POST", "/transfer-ownership", successorBody(former.ID)},
			} {
				apiHTTP(t, a.base, c.method, "workspaces/"+w.ID+c.path, c.body, token, 403, "AUTH_FORBIDDEN")
			}
			apiHTTP(t, a.base, "PATCH", "workspaces/"+w.ID, changeBody(got, `"name":"Inherited"`), heirToken, 200, "")
			apiHTTP(t, a.base, "POST", "workspaces/"+w.ID+"/leave", "", heirToken, 409, "WORKSPACE_OWNER_PROTECTED")
			apiHTTP(t, a.base, "DELETE", "users/"+heir.ID, "", a.token, 409, "WORKSPACE_OWNER_PROTECTED")

			end.apply(t, w.ID, former, token)
			a.requireMembers(t, heirToken, w.ID, end.left...)
			a.requireOwner(t, heirToken, w.ID, "heir")
			a.requireInvitation(t, heirToken, w.ID, pending.ID, "open")
		})
	}
}

func testIneligibleSuccessors(t *testing.T, a identityAdmin) {
	owner := a.create(t, "chooser")
	w := a.newWorkspace(t, "choosing", "chooser")
	token := a.signIn(t, "chooser").AccessToken
	// The owner of another workspace, who is no member of this one.
	foreign := a.create(t, "chosen-abroad")
	a.newWorkspace(t, "abroad", "chosen-abroad")
	invited := a.create(t, "chosen-invited")
	a.invite(t, token, w.ID, "chosen-invited")
	disabled := a.create(t, "chosen-disabled")
	a.state.AddMember(t, w.ID, disabled.ID)
	a.set(t, disabled, "staff", false, "staff[] disabled")
	administrator := a.dual(t, "chosen-administrator")
	a.state.AddMember(t, w.ID, administrator.ID)
	a.set(t, administrator, "staff", false, "administrator[admin] staff[] disabled")
	before, seen := a.ownership(t, token, w), a.audited(t)

	var refusals []string
	for _, successor := range []struct{ name, id string }{
		{"of another workspace", foreign.ID},
		{"only invited", invited.ID},
		{"unknown", unknownID},
		{"disabled", disabled.ID},
		{"only an Administrator", administrator.ID},
		{"the owner", owner.ID},
		{"the owner in capitals", strings.ToUpper(owner.ID)},
	} {
		t.Run(successor.name, func(t *testing.T) {
			a.transfer(t, token, w.ID, successor.id, 409, "WORKSPACE_SUCCESSOR_INELIGIBLE")
			if after := a.ownership(t, token, w); after != before {
				t.Errorf("after the refusal: %s, want %s", after, before)
			}
		})
		refusals = append(refusals, "failure WORKSPACE_SUCCESSOR_INELIGIBLE "+w.ID+` {"new_owner_id": "`+successor.id+`"}`)
	}
	requireAudit(t, a, seen, "workspace.transfer_ownership", refusals...)

	for _, body := range []string{"", `{"successorId":"chosen-invited@people.test"}`} {
		b, _ := apiHTTP(t, a.base, "POST", "workspaces/"+w.ID+"/transfer-ownership", body, token, 400, "VALIDATION_FAILED")
		requireField(t, b, "successorId")
	}
}

func testTransferAuthority(t *testing.T, a identityAdmin) {
	a.dual(t, "crowned")
	member := a.create(t, "courtier")
	outsider := a.create(t, "pretender")
	w := a.newWorkspace(t, "throne", "crowned")
	a.state.AddMember(t, w.ID, member.ID)
	undecided := a.signIn(t, "crowned").AccessToken
	administrator := selected(t, a.base, a.signIn(t, "crowned").AccessToken, "administrator").AccessToken
	token := selected(t, a.base, a.signIn(t, "crowned").AccessToken, "staff").AccessToken
	courtier, pretender := a.signIn(t, "courtier").AccessToken, a.signIn(t, "pretender").AccessToken
	before := a.ownership(t, token, w)

	// Whether a successor is eligible is only for the owner to learn.
	for _, successorID := range []string{member.ID, outsider.ID, w.OwnerID, unknownID} {
		a.transfer(t, courtier, w.ID, successorID, 403, "AUTH_FORBIDDEN")
		a.transfer(t, pretender, w.ID, successorID, 404, "NOT_FOUND")
		a.transfer(t, pretender, unknownID, successorID, 404, "NOT_FOUND")
		a.transfer(t, administrator, w.ID, successorID, 403, "AUTH_FORBIDDEN")
		a.transfer(t, a.token, w.ID, successorID, 403, "AUTH_FORBIDDEN")
		a.transfer(t, undecided, w.ID, successorID, 403, "AUTH_IDENTITY_REQUIRED")
		a.transfer(t, "", w.ID, successorID, 401, "AUTH_UNAUTHENTICATED")
	}
	if after := a.ownership(t, token, w); after != before {
		t.Errorf("after the refusals: %s, want %s", after, before)
	}
}

// testOwnerWithoutRoles shows that neither the authority of the owner nor who
// it is depends on a role, whatever a role is called.
func testOwnerWithoutRoles(t *testing.T, a identityAdmin) {
	b, _ := apiHTTP(t, a.base, "POST", "roles", `{"name":"deputy","permissions":[]}`, a.token, 201, "")
	role := decoded[account](t, b).ID
	owner := a.create(t, "roleless")
	deputy := a.create(t, "deputy", role)
	guest := a.create(t, "deputy-guest")
	if owner.held() != "staff[]" {
		t.Fatalf("the owner holds %s, want no role", owner.held())
	}
	w := a.newWorkspace(t, "roleless", "roleless")
	a.state.AddMember(t, w.ID, deputy.ID)
	token := a.signIn(t, "roleless").AccessToken
	path := "workspaces/" + w.ID

	for _, edit := range []string{
		`{"name":"owner"}`,
		`{"permissions":["workspaces:create"]}`,
		`{"permissions":["workspaces:read","workspaces:create","users:update"]}`,
		`{"name":"workspace-owner","permissions":[]}`,
	} {
		t.Run(edit, func(t *testing.T) {
			apiHTTP(t, a.base, "PATCH", "roles/"+role, edit, a.token, 200, "")
			a.requireOwner(t, token, w.ID, "roleless")
			// Editing grants can end sessions, so the deputy signs in again.
			login := a.signIn(t, "deputy")
			deputyToken := login.AccessToken
			if len(login.User.AvailableIdentities) == 2 {
				deputyToken = selected(t, a.base, deputyToken, "staff").AccessToken
			}
			a.transfer(t, deputyToken, w.ID, deputy.ID, 403, "AUTH_FORBIDDEN")
			apiHTTP(t, a.base, "PATCH", path, changeBody(w, `"name":"Deputised"`), deputyToken, 403, "AUTH_FORBIDDEN")

			b, _ := apiHTTP(t, a.base, "PATCH", path, changeBody(w, `"name":"roleless"`), token, 200, "")
			w = decoded[workspace](t, b)
			i := a.invite(t, token, w.ID, "deputy-guest")
			apiHTTP(t, a.base, "GET", path+"/invitations", "", token, 200, "")
			apiHTTP(t, a.base, "DELETE", path+"/invitations/"+i.ID, "", token, 204, "")
			a.state.AddMember(t, w.ID, guest.ID)
			apiHTTP(t, a.base, "DELETE", path+"/members/"+guest.ID, "", token, 204, "")
		})
	}
	a.transfer(t, token, w.ID, deputy.ID, 200, "")
	a.requireOwner(t, token, w.ID, "deputy")
}

// testTransferRaces lets a transfer meet another change that decides on the
// same facts. Whichever comes first makes the other one fail.
func testTransferRaces(t *testing.T, a identityAdmin) {
	type change struct {
		method, path, body, token string
		want                      int
	}
	send := func(c change) error {
		status, _, err := tryHTTP(t.Context(), a.base, c.method, c.path, c.body, c.token)
		if err == nil && status != c.want {
			err = fmt.Errorf("%s %s = %d, want %d", c.method, c.path, status, c.want)
		}
		return err
	}
	// inOrder makes both changes wait for the row with id, first in front.
	inOrder := func(t *testing.T, table, id string, first, second change) {
		t.Helper()
		release := a.state.HoldRow(t, table, id)
		results := make(chan error, 2)
		for i, c := range []change{first, second} {
			go func() { results <- send(c) }()
			a.state.AwaitBlocked(t, i+1)
		}
		release()
		for range 2 {
			if err := <-results; err != nil {
				t.Error(err)
			}
		}
	}
	a.create(t, "rival-one")
	a.create(t, "rival-two")
	one, _ := a.state.User(t, "rival-one@people.test")
	two, _ := a.state.User(t, "rival-two@people.test")
	// contested returns a workspace with both rivals as members, and its owner.
	contested := func(t *testing.T, slug string) (w workspace, owner string) {
		t.Helper()
		a.create(t, slug)
		w = a.newWorkspace(t, slug, slug)
		a.state.AddMember(t, w.ID, one.ID)
		a.state.AddMember(t, w.ID, two.ID)
		return w, a.signIn(t, slug).AccessToken
	}
	transfer := func(w workspace, token, successorID string, want int) change {
		return change{"POST", "workspaces/" + w.ID + "/transfer-ownership", successorBody(successorID), token, want}
	}

	t.Run("two transfers in order", func(t *testing.T) {
		w, token := contested(t, "ordered")
		inOrder(t, "workspaces", w.ID, transfer(w, token, one.ID, 200), transfer(w, token, two.ID, 403))
		a.requireMembers(t, token, w.ID, "ordered", "rival-one", "rival-two")
		a.requireOwner(t, token, w.ID, "rival-one")
	})
	t.Run("two transfers at once", func(t *testing.T) {
		for round := range 10 {
			slug := fmt.Sprintf("rivals-%d", round)
			w, token := contested(t, slug)
			statuses := make([]int, 2)
			var wg sync.WaitGroup
			for i, successorID := range []string{one.ID, two.ID} {
				wg.Go(func() {
					var err error
					statuses[i], _, err = tryHTTP(t.Context(), a.base, "POST", "workspaces/"+w.ID+"/transfer-ownership", successorBody(successorID), token)
					if err != nil {
						t.Error(err)
					}
				})
			}
			wg.Wait()
			winner := "rival-one"
			if statuses[1] == 200 {
				winner = "rival-two"
			}
			if slices.Sort(statuses); !slices.Equal(statuses, []int{200, 403}) {
				t.Fatalf("round %d: transfers = %v, want one 200 and one 403", round, statuses)
			}
			a.requireOwner(t, token, w.ID, winner)
		}
	})

	for i, c := range []struct {
		name string
		// row is what both changes wait for.
		row func(w workspace, successorID string) (table, id string)
		end func(w workspace, successorID, token, successorToken string) change
		// first and afterwards are the statuses of the end before and after the transfer.
		first, afterwards int
	}{
		{"leaving", workspaceRow, func(w workspace, _, _, successorToken string) change {
			return change{method: "POST", path: "workspaces/" + w.ID + "/leave", token: successorToken}
		}, 204, 409},
		{"removal", workspaceRow, func(w workspace, successorID, token, _ string) change {
			return change{method: "DELETE", path: "workspaces/" + w.ID + "/members/" + successorID, token: token}
		}, 204, 403},
		{"disabling", userRow, func(_ workspace, successorID, _, _ string) change {
			return change{method: "PUT", path: "users/" + successorID + "/identities/staff", body: enabledBody(false), token: a.token}
		}, 200, 409},
		{"deletion", userRow, func(_ workspace, successorID, _, _ string) change {
			return change{method: "DELETE", path: "users/" + successorID, token: a.token}
		}, 204, 409},
	} {
		for _, transferFirst := range []bool{false, true} {
			name := fmt.Sprintf("the %s of the successor, then a transfer", c.name)
			if transferFirst {
				name = fmt.Sprintf("a transfer, then the %s of the successor", c.name)
			}
			t.Run(name, func(t *testing.T) {
				slug := fmt.Sprintf("raced-%d-%t", i, transferFirst)
				w, token := contested(t, slug)
				successor := a.create(t, slug+"-successor")
				a.state.AddMember(t, w.ID, successor.ID)
				end := c.end(w, successor.ID, token, a.signIn(t, slug+"-successor").AccessToken)
				table, id := c.row(w, successor.ID)
				if transferFirst {
					end.want = c.afterwards
					inOrder(t, table, id, transfer(w, token, successor.ID, 200), end)
					a.requireMembers(t, token, w.ID, slug, slug+"-successor", "rival-one", "rival-two")
					a.requireOwner(t, token, w.ID, slug+"-successor")
				} else {
					end.want = c.first
					inOrder(t, table, id, end, transfer(w, token, successor.ID, 409))
					a.requireOwner(t, token, w.ID, slug)
				}
			})
		}
	}

	t.Run("a new workspace, then the end of its owner", func(t *testing.T) {
		for name, end := range map[string]change{
			"kept-staff":   {method: "PUT", path: "/identities/staff", body: enabledBody(false)},
			"kept-account": {method: "DELETE"},
		} {
			u := a.create(t, name)
			end.path, end.token, end.want = "users/"+u.ID+end.path, a.token, 409
			inOrder(t, "users", u.ID, change{"POST", "workspaces", workspaceBody(name, name), a.token, 201}, end)
			if got := decoded[account](t, a.read(t, u)).held(); got != "staff[]" {
				t.Errorf("the owner holds %s, want staff[]", got)
			}
		}
	})
	t.Run("a transfer, then the deletion of the former owner", func(t *testing.T) {
		w, token := contested(t, "departing")
		release := a.state.HoldRow(t, "workspaces", w.ID)
		result := make(chan error, 1)
		go func() { result <- send(transfer(w, token, one.ID, 200)) }()
		a.state.AwaitBlocked(t, 1)
		// It does not wait for a transfer that may still fail.
		apiHTTP(t, a.base, "DELETE", "users/"+w.OwnerID, "", a.token, 409, "WORKSPACE_OWNER_PROTECTED")
		release()
		if err := <-result; err != nil {
			t.Error(err)
		}
		apiHTTP(t, a.base, "DELETE", "users/"+w.OwnerID, "", a.token, 204, "")
	})
}

func workspaceRow(w workspace, _ string) (table, id string) { return "workspaces", w.ID }

func userRow(_ workspace, userID string) (table, id string) { return "users", userID }
