package migration_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// workspaceMember is a member as the other members see them.
type workspaceMember struct {
	ID       string
	User     struct{ ID, Name, Email string }
	IsOwner  bool
	JoinedAt time.Time
}

// receivedInvitation is an invitation as the invited person sees it.
type receivedInvitation struct {
	ID                   string
	Workspace            struct{ ID, Name string }
	CreatedAt, ExpiresAt time.Time
}

type pageOf[T any] struct {
	Items              []T
	Total, Page, Limit int
}

// unknownID belongs to no record.
const unknownID = "01930000-0000-7000-8000-00000000dead"

// invite invites the address of the user that identityAdmin.create would name
// invitee, as the manager with token.
func (a identityAdmin) invite(t *testing.T, token, workspaceID, invitee string) invitation {
	t.Helper()
	b, _ := apiHTTP(t, a.base, "POST", "workspaces/"+workspaceID+"/invitations", `{"email":"`+invitee+`@people.test"}`, token, 201, "")
	return decoded[invitation](t, b)
}

func (a identityAdmin) accept(t *testing.T, token, invitationID string, status int, code string) workspace {
	t.Helper()
	b, _ := apiHTTP(t, a.base, "POST", "workspace-invitations/"+invitationID+"/accept", "", token, status, code)
	return decoded[workspace](t, b)
}

// received returns the IDs of the open invitations for the caller.
func (a identityAdmin) received(t *testing.T, token string) []string {
	t.Helper()
	b, _ := apiHTTP(t, a.base, "GET", "workspace-invitations", "", token, 200, "")
	page := decoded[pageOf[receivedInvitation]](t, b)
	ids := []string{}
	for _, i := range page.Items {
		ids = append(ids, i.ID)
	}
	if page.Total != len(ids) {
		t.Errorf("list of invitations counts %d, want its %d items", page.Total, len(ids))
	}
	return ids
}

// requireReceived requires exactly these open invitations for the caller.
func (a identityAdmin) requireReceived(t *testing.T, token string, want ...string) {
	t.Helper()
	if got := a.received(t, token); !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("open invitations = %v, want %v", got, want)
	}
}

// requireMembers requires exactly these members, by name, with a total to match.
func (a identityAdmin) requireMembers(t *testing.T, token, workspaceID string, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, a.base, "GET", "workspaces/"+workspaceID+"/members", "", token, 200, "")
	page := decoded[pageOf[workspaceMember]](t, b)
	var got []string
	for _, m := range page.Items {
		got = append(got, m.User.Name)
	}
	if !slices.Equal(got, want) || page.Total != len(want) {
		t.Errorf("members = %v of %d, want %v", got, page.Total, want)
	}
}

// requireInvitation requires what the manager sees of one invitation.
func (a identityAdmin) requireInvitation(t *testing.T, token, workspaceID, id, status string) {
	t.Helper()
	b, _ := apiHTTP(t, a.base, "GET", "workspaces/"+workspaceID+"/invitations?limit=100", "", token, 200, "")
	for _, i := range decoded[pageOf[invitation]](t, b).Items {
		if i.ID != id {
			continue
		}
		if i.Status != status || (i.AcceptedAt != nil) != (status == "accepted") || (i.RevokedAt != nil) != (status == "revoked") {
			t.Errorf("invitation = %+v, want it %s", i, status)
		}
		return
	}
	t.Errorf("no invitation %s in %s", id, b)
}

// testMemberships invites people into workspaces and removes them, on a server
// where unverified accounts can sign in and new ones join by invitation.
func testMemberships(t *testing.T) {
	addr, _, _ := startServer(t, append([]string{"MAIL_MODE=local", "SMTP_ADDR=", "EMAIL_VERIFICATION_ENABLED=false", "INVITATION_TTL=2d"}, generousLimits...)...)
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	a := identityAdmin{base: "http://" + addr, state: support.OpenState(t, cfg)}
	admin, _ := a.state.Role(t, "admin")
	a.adminRole = admin.ID
	a.token = signInAs(t, a.base, "admin@example.test", adminPassword).AccessToken

	t.Run("one person in two workspaces", func(t *testing.T) { testTwoMemberships(t, a) })
	t.Run("a new account", func(t *testing.T) { testOnboardedMember(t, a) })
	t.Run("only the intended person accepts", func(t *testing.T) { testUnintendedInvitees(t, a) })
	t.Run("closed invitations", func(t *testing.T) { testClosedInvitations(t, a) })
	t.Run("failures midway", func(t *testing.T) { testFailedMembershipChanges(t, a) })
	t.Run("authority", func(t *testing.T) { testMembershipAuthority(t, a) })
	t.Run("the owner stays", func(t *testing.T) { testProtectedOwner(t, a) })
	t.Run("lists", func(t *testing.T) { testMembershipLists(t, a) })
	t.Run("audit", func(t *testing.T) { testMembershipAudit(t, a) })
	t.Run("races", func(t *testing.T) { testMembershipRaces(t, a) })
}

func testTwoMemberships(t *testing.T, a identityAdmin) {
	a.create(t, "north-owner")
	a.create(t, "south-owner")
	traveller := a.create(t, "traveller")
	north, south := a.newWorkspace(t, "north", "north-owner"), a.newWorkspace(t, "south", "south-owner")
	northOwner, southOwner := a.signIn(t, "north-owner").AccessToken, a.signIn(t, "south-owner").AccessToken
	token := a.signIn(t, "traveller").AccessToken
	a.requireReceived(t, token)

	b, _ := apiHTTP(t, a.base, "POST", "workspaces/"+north.ID+"/invitations", `{"email":" Traveller@People.Test "}`, northOwner, 201, "")
	toNorth := decoded[invitation](t, b)
	if toNorth.Email != "traveller@people.test" || toNorth.Status != "open" || toNorth.ExpiresAt.Sub(toNorth.CreatedAt) != 48*time.Hour || toNorth.AcceptedAt != nil || toNorth.RevokedAt != nil {
		t.Errorf("issued %s, want an open invitation of the normalized address for INVITATION_TTL", b)
	}
	toSouth := a.invite(t, southOwner, south.ID, "traveller")
	b, _ = apiHTTP(t, a.base, "GET", "workspace-invitations?limit=1&page=2", "", token, 200, "")
	if page := decoded[pageOf[receivedInvitation]](t, b); page.Total != 2 || page.Page != 2 || page.Limit != 1 || len(page.Items) != 1 ||
		page.Items[0].ID != toNorth.ID || page.Items[0].Workspace.ID != north.ID || page.Items[0].Workspace.Name != "north" || !page.Items[0].ExpiresAt.Equal(toNorth.ExpiresAt) {
		t.Errorf("second page = %s, want the older invitation, to north", b)
	}
	// An invitation alone opens nothing.
	apiHTTP(t, a.base, "GET", "workspaces/"+north.ID, "", token, 404, "NOT_FOUND")

	if got := a.accept(t, token, toNorth.ID, 200, ""); got != north {
		t.Errorf("accepting answers %+v, want %+v", got, north)
	}
	a.requireReceived(t, token, toSouth.ID)
	a.accept(t, token, toSouth.ID, 200, "")
	a.requireReceived(t, token)
	a.requireMembers(t, token, north.ID, "north-owner", "traveller")
	a.requireMembers(t, token, south.ID, "south-owner", "traveller")
	a.requireInvitation(t, northOwner, north.ID, toNorth.ID, "accepted")

	apiHTTP(t, a.base, "DELETE", "workspaces/"+north.ID+"/members/"+traveller.ID, "", northOwner, 204, "")
	for _, path := range []string{"workspaces/" + north.ID, "workspaces/" + north.ID + "/members", "workspace-addresses/north"} {
		apiHTTP(t, a.base, "GET", path, "", token, 404, "NOT_FOUND")
	}
	a.requireMembers(t, northOwner, north.ID, "north-owner")
	a.requireMembers(t, token, south.ID, "south-owner", "traveller")
	b, _ = apiHTTP(t, a.base, "GET", "workspaces", "", token, 200, "")
	if page := decoded[workspacePage](t, b); page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != south.ID {
		t.Errorf("workspaces after the removal = %s, want south alone", b)
	}
	// The invitation that was used cannot bring the membership back.
	a.accept(t, token, toNorth.ID, 409, "WORKSPACE_INVITATION_CLOSED")
	apiHTTP(t, a.base, "GET", "workspaces/"+north.ID, "", token, 404, "NOT_FOUND")
	// A new one can.
	a.accept(t, token, a.invite(t, northOwner, north.ID, "traveller").ID, 200, "")
	a.requireMembers(t, token, north.ID, "north-owner", "traveller")
}

func testOnboardedMember(t *testing.T, a identityAdmin) {
	a.create(t, "host")
	hosted := a.newWorkspace(t, "hosted", "host")
	host := a.signIn(t, "host").AccessToken
	invited := a.invite(t, host, hosted.ID, "newcomer")

	b, _ := apiHTTP(t, a.base, "POST", "invitations", `{"email":"newcomer@people.test"}`, a.token, 201, "")
	authHTTP(t, a.base, "POST", "invitations/accept", `{"token":"`+decoded[issued](t, b).Token+`","name":"newcomer","password":"`+managedPassword+`"}`, "", 201, "")
	// Joining the installation joins no workspace.
	a.requireMembers(t, host, hosted.ID, "host")
	// The private invitation stands in for a verified address.
	if got, _ := a.state.User(t, "newcomer@people.test"); got.EmailVerified {
		t.Fatal("the new account has a verified address")
	}
	newcomer := a.signIn(t, "newcomer").AccessToken
	a.requireReceived(t, newcomer, invited.ID)
	a.accept(t, newcomer, invited.ID, 200, "")
	a.requireMembers(t, newcomer, hosted.ID, "host", "newcomer")
}

func testUnintendedInvitees(t *testing.T, a identityAdmin) {
	a.create(t, "keeper")
	a.create(t, "stranger")
	kept := a.newWorkspace(t, "kept", "keeper")
	keeper, stranger := a.signIn(t, "keeper").AccessToken, a.signIn(t, "stranger").AccessToken
	b, _ := apiHTTP(t, a.base, "POST", "workspace-invitations/"+unknownID+"/accept", "", stranger, 404, "NOT_FOUND")
	missing := string(b)
	refuse := func(t *testing.T, token, invitationID string) {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "POST", "workspace-invitations/"+invitationID+"/accept", "", token, 404, "NOT_FOUND")
		if string(b) != missing {
			t.Errorf("refused with %s, want %s as for an unknown invitation", b, missing)
		}
		a.requireReceived(t, token)
		a.requireMembers(t, keeper, kept.ID, "keeper")
		a.requireInvitation(t, keeper, kept.ID, invitationID, "open")
	}

	t.Run("somebody else", func(t *testing.T) {
		a.create(t, "addressed")
		refuse(t, stranger, a.invite(t, keeper, kept.ID, "addressed").ID)
		refuse(t, stranger, a.invite(t, keeper, kept.ID, "nobody-yet").ID)
		// Not even the manager who issued it.
		refuse(t, keeper, a.invite(t, keeper, kept.ID, "addressed").ID)
	})

	t.Run("an unverified claimant of the address", func(t *testing.T) {
		invited := a.invite(t, keeper, kept.ID, "claimed")
		apiHTTP(t, a.base, "POST", "users", `{"email":"claimed@people.test","name":"claimed","password":"`+managedPassword+`"}`, a.token, 201, "")
		claimant := a.signIn(t, "claimed").AccessToken
		refuse(t, claimant, invited.ID)
		a.state.SetEmailVerified(t, "claimed@people.test", true)
		a.requireReceived(t, claimant, invited.ID)
		a.accept(t, claimant, invited.ID, 200, "")
		apiHTTP(t, a.base, "POST", "workspaces/"+kept.ID+"/leave", "", claimant, 204, "")
	})

	t.Run("a new user of an address that was bound to an account", func(t *testing.T) {
		original := a.create(t, "handed-over")
		invited := a.invite(t, keeper, kept.ID, "handed-over")
		apiHTTP(t, a.base, "PATCH", "users/"+original.ID, `{"email":"moved-away@people.test"}`, a.token, 200, "")
		a.create(t, "handed-over")
		refuse(t, a.signIn(t, "handed-over").AccessToken, invited.ID)
		// The account it was bound to keeps it under any address.
		moved := a.signIn(t, "moved-away").AccessToken
		a.accept(t, moved, invited.ID, 200, "")
		apiHTTP(t, a.base, "POST", "workspaces/"+kept.ID+"/leave", "", moved, 204, "")
	})

	t.Run("a new user of the address of a deleted account", func(t *testing.T) {
		original := a.create(t, "succeeded")
		invited := a.invite(t, keeper, kept.ID, "succeeded")
		apiHTTP(t, a.base, "DELETE", "users/"+original.ID, "", a.token, 204, "")
		a.create(t, "succeeded")
		successor := a.signIn(t, "succeeded").AccessToken
		a.requireReceived(t, successor)
		a.accept(t, successor, invited.ID, 404, "NOT_FOUND")
		a.requireMembers(t, keeper, kept.ID, "keeper")
	})

	t.Run("an account whose private invitation was for another address", func(t *testing.T) {
		b, _ := apiHTTP(t, a.base, "POST", "invitations", `{"email":"proven@people.test"}`, a.token, 201, "")
		b, _ = authHTTP(t, a.base, "POST", "invitations/accept", `{"token":"`+decoded[issued](t, b).Token+`","name":"proven","password":"`+managedPassword+`"}`, "", 201, "")
		joined := decoded[account](t, b)
		invited := a.invite(t, keeper, kept.ID, "readdressed")
		apiHTTP(t, a.base, "PATCH", "users/"+joined.ID, `{"email":"readdressed@people.test","emailVerified":false}`, a.token, 200, "")
		token := a.signIn(t, "readdressed").AccessToken
		refuse(t, token, invited.ID)
		// Verifying the new address proves it.
		a.state.SetEmailVerified(t, "readdressed@people.test", true)
		a.accept(t, token, invited.ID, 200, "")
		apiHTTP(t, a.base, "POST", "workspaces/"+kept.ID+"/leave", "", token, 204, "")
	})

	t.Run("an Administrator", func(t *testing.T) {
		a.dual(t, "two-hats")
		invited := a.invite(t, keeper, kept.ID, "two-hats")
		administrator := selected(t, a.base, a.signIn(t, "two-hats").AccessToken, "administrator").AccessToken
		apiHTTP(t, a.base, "GET", "workspace-invitations", "", administrator, 403, "AUTH_FORBIDDEN")
		a.accept(t, administrator, invited.ID, 403, "AUTH_FORBIDDEN")
		a.requireInvitation(t, keeper, kept.ID, invited.ID, "open")
		a.accept(t, selected(t, a.base, administrator, "staff").AccessToken, invited.ID, 200, "")
	})
}

func testClosedInvitations(t *testing.T, a identityAdmin) {
	a.create(t, "closer")
	guest := a.create(t, "guest")
	closed := a.newWorkspace(t, "closing", "closer")
	closer, token := a.signIn(t, "closer").AccessToken, a.signIn(t, "guest").AccessToken
	path := "workspaces/" + closed.ID + "/invitations"
	refuse := func(t *testing.T, id, status string) {
		t.Helper()
		a.accept(t, token, id, 409, "WORKSPACE_INVITATION_CLOSED")
		a.requireInvitation(t, closer, closed.ID, id, status)
		a.requireMembers(t, closer, closed.ID, "closer")
		// Only an open one can be withdrawn.
		apiHTTP(t, a.base, "DELETE", path+"/"+id, "", closer, 404, "NOT_FOUND")
	}

	t.Run("withdrawn", func(t *testing.T) {
		withdrawn := a.invite(t, closer, closed.ID, "guest")
		apiHTTP(t, a.base, "DELETE", path+"/"+withdrawn.ID, "", closer, 204, "")
		a.requireReceived(t, token)
		refuse(t, withdrawn.ID, "revoked")
	})
	t.Run("expired", func(t *testing.T) {
		expired := a.invite(t, closer, closed.ID, "guest")
		a.state.ExpireWorkspaceInvitation(t, expired.ID)
		a.requireReceived(t, token)
		refuse(t, expired.ID, "expired")
		// Its successor leaves it expired.
		a.invite(t, closer, closed.ID, "guest")
		a.requireInvitation(t, closer, closed.ID, expired.ID, "expired")
	})
	t.Run("replaced", func(t *testing.T) {
		replaced := a.invite(t, closer, closed.ID, "guest")
		elsewhere := a.newWorkspace(t, "closing-elsewhere", "closer")
		other := a.invite(t, closer, elsewhere.ID, "guest")
		current := a.invite(t, closer, closed.ID, "guest")
		// Only the one for the same workspace gives way.
		a.requireReceived(t, token, current.ID, other.ID)
		refuse(t, replaced.ID, "revoked")
	})
	t.Run("issued before the removal", func(t *testing.T) {
		pending := a.invite(t, closer, closed.ID, "guest")
		a.state.AddMember(t, closed.ID, guest.ID)
		apiHTTP(t, a.base, "DELETE", "workspaces/"+closed.ID+"/members/"+guest.ID, "", closer, 204, "")
		refuse(t, pending.ID, "revoked")
	})
	t.Run("issued to the address before the removal", func(t *testing.T) {
		pending := a.invite(t, closer, closed.ID, "guest-later")
		apiHTTP(t, a.base, "PATCH", "users/"+guest.ID, `{"email":"guest-later@people.test"}`, a.token, 200, "")
		if !slices.Contains(a.received(t, token), pending.ID) {
			t.Error("the holder of the address does not see the invitation")
		}
		a.state.AddMember(t, closed.ID, guest.ID)
		apiHTTP(t, a.base, "DELETE", "workspaces/"+closed.ID+"/members/"+guest.ID, "", closer, 204, "")
		refuse(t, pending.ID, "revoked")
	})
	t.Run("issued before leaving", func(t *testing.T) {
		pending := a.invite(t, closer, closed.ID, "guest-later")
		bystander := a.invite(t, closer, closed.ID, "bystander")
		a.state.AddMember(t, closed.ID, guest.ID)
		apiHTTP(t, a.base, "POST", "workspaces/"+closed.ID+"/leave", "", token, 204, "")
		refuse(t, pending.ID, "revoked")
		a.requireInvitation(t, closer, closed.ID, bystander.ID, "open")
	})
	t.Run("of a member", func(t *testing.T) {
		// A member who holds an invitation stays one member and uses it up.
		pending := a.invite(t, closer, closed.ID, "guest-later")
		a.state.AddMember(t, closed.ID, guest.ID)
		a.accept(t, token, pending.ID, 200, "")
		a.requireMembers(t, closer, closed.ID, "closer", "guest")
		a.requireInvitation(t, closer, closed.ID, pending.ID, "accepted")
		apiHTTP(t, a.base, "POST", path, `{"email":"guest-later@people.test"}`, closer, 409, "WORKSPACE_MEMBER_EXISTS")
		apiHTTP(t, a.base, "POST", path, `{"email":"closer@people.test"}`, closer, 409, "WORKSPACE_MEMBER_EXISTS")
	})
}

// testFailedMembershipChanges lets the database fail each change of a membership
// or an invitation after its first statement, which must not stay behind.
func testFailedMembershipChanges(t *testing.T, a identityAdmin) {
	a.create(t, "steward")
	a.create(t, "joining")
	member := a.create(t, "going")
	w := a.newWorkspace(t, "unlucky", "steward")
	a.state.AddMember(t, w.ID, member.ID)
	steward, joining, going := a.signIn(t, "steward").AccessToken, a.signIn(t, "joining").AccessToken, a.signIn(t, "going").AccessToken
	toJoining := a.invite(t, steward, w.ID, "joining")
	// Bound to nobody, then for the address of the member, whose going revokes it.
	a.invite(t, steward, w.ID, "going-later")
	apiHTTP(t, a.base, "PATCH", "users/"+member.ID, `{"email":"going-later@people.test"}`, a.token, 200, "")
	path := "workspaces/" + w.ID
	// lists returns the members and invitations as everyone involved sees them.
	lists := func(t *testing.T) string {
		t.Helper()
		var seen string
		for _, list := range []struct{ path, token string }{
			{path + "/members", steward},
			{path + "/invitations", steward},
			{"workspace-invitations", joining},
			{"workspace-invitations", going},
			{"workspaces", joining},
			{"workspaces", going},
		} {
			b, _ := apiHTTP(t, a.base, "GET", list.path, "", list.token, 200, "")
			seen += string(b) + "\n"
		}
		return seen
	}

	before := lists(t)
	for _, change := range []struct{ name, operation, method, path, body, token string }{
		{"acceptance", "UPDATE", "POST", "workspace-invitations/" + toJoining.ID + "/accept", "", joining},
		{"removal", "UPDATE", "DELETE", path + "/members/" + member.ID, "", steward},
		{"leaving", "UPDATE", "POST", path + "/leave", "", going},
		{"reissue", "INSERT", "POST", path + "/invitations", `{"email":"joining@people.test"}`, steward},
	} {
		t.Run(change.name, func(t *testing.T) {
			repair := a.state.FailRows(t, change.operation, "workspace_invitations")
			status, _, err := tryHTTP(t.Context(), a.base, change.method, change.path, change.body, change.token)
			repair()
			if err != nil || status != 500 {
				t.Errorf("status %d, want 500: %v", status, err)
			}
			if after := lists(t); after != before {
				t.Errorf("after the failure:\n%swant:\n%s", after, before)
			}
		})
	}

	// Without the fault the same changes succeed.
	a.accept(t, joining, toJoining.ID, 200, "")
	apiHTTP(t, a.base, "DELETE", path+"/members/"+member.ID, "", steward, 204, "")
	a.requireMembers(t, steward, w.ID, "joining", "steward")
}

func testMembershipAuthority(t *testing.T, a identityAdmin) {
	a.create(t, "ruler")
	member := a.create(t, "subject")
	a.create(t, "foreigner")
	both := a.dual(t, "ruling-administrator")
	ruled := a.newWorkspace(t, "ruled", "ruler")
	foreign := a.newWorkspace(t, "foreign", "foreigner")
	a.state.AddMember(t, ruled.ID, member.ID)
	a.state.AddMember(t, ruled.ID, both.ID)
	ruler, subject, foreigner := a.signIn(t, "ruler").AccessToken, a.signIn(t, "subject").AccessToken, a.signIn(t, "foreigner").AccessToken
	undecided := a.signIn(t, "ruling-administrator").AccessToken
	open := a.invite(t, ruler, ruled.ID, "awaited")

	type call struct{ method, path, body string }
	managing := func(workspaceID string) []call {
		return []call{
			{"GET", "workspaces/" + workspaceID + "/invitations", ""},
			{"POST", "workspaces/" + workspaceID + "/invitations", `{"email":"smuggled@people.test"}`},
			// Whether an address belongs to a member is not for outsiders.
			{"POST", "workspaces/" + workspaceID + "/invitations", `{"email":"subject@people.test"}`},
			{"DELETE", "workspaces/" + workspaceID + "/invitations/" + open.ID, ""},
			{"DELETE", "workspaces/" + workspaceID + "/invitations/" + unknownID, ""},
			{"DELETE", "workspaces/" + workspaceID + "/members/" + member.ID, ""},
			{"DELETE", "workspaces/" + workspaceID + "/members/" + ruled.OwnerID, ""},
			{"DELETE", "workspaces/" + workspaceID + "/members/" + unknownID, ""},
		}
	}
	participating := func(workspaceID string) []call {
		return []call{
			{"GET", "workspaces/" + workspaceID + "/members", ""},
			{"POST", "workspaces/" + workspaceID + "/leave", ""},
		}
	}
	unchanged := func(t *testing.T) {
		t.Helper()
		a.requireMembers(t, ruler, ruled.ID, "ruler", "ruling-administrator", "subject")
		b, _ := apiHTTP(t, a.base, "GET", "workspaces/"+ruled.ID+"/invitations", "", ruler, 200, "")
		if page := decoded[pageOf[invitation]](t, b); page.Total != 1 || page.Items[0].ID != open.ID || page.Items[0].Status != "open" {
			t.Errorf("invitations = %s, want the open one alone", b)
		}
	}

	t.Run("a nonmember", func(t *testing.T) {
		b, _ := apiHTTP(t, a.base, "GET", "workspaces/"+unknownID, "", foreigner, 404, "NOT_FOUND")
		missing := string(b)
		for _, id := range []string{ruled.ID, unknownID} {
			for _, c := range append(managing(id), participating(id)...) {
				b, _ := apiHTTP(t, a.base, c.method, c.path, c.body, foreigner, 404, "NOT_FOUND")
				if string(b) != missing {
					t.Errorf("%s %s answers %s, want %s", c.method, c.path, b, missing)
				}
			}
		}
		unchanged(t)
	})
	t.Run("a member who is not the owner", func(t *testing.T) {
		for _, c := range managing(ruled.ID) {
			apiHTTP(t, a.base, c.method, c.path, c.body, subject, 403, "AUTH_FORBIDDEN")
		}
		unchanged(t)
	})
	t.Run("without the Staff identity", func(t *testing.T) {
		administrator := selected(t, a.base, undecided, "administrator").AccessToken
		fresh := a.signIn(t, "ruling-administrator").AccessToken
		for _, c := range append(managing(ruled.ID), participating(ruled.ID)...) {
			apiHTTP(t, a.base, c.method, c.path, c.body, administrator, 403, "AUTH_FORBIDDEN")
			apiHTTP(t, a.base, c.method, c.path, c.body, a.token, 403, "AUTH_FORBIDDEN")
			apiHTTP(t, a.base, c.method, c.path, c.body, fresh, 403, "AUTH_IDENTITY_REQUIRED")
			apiHTTP(t, a.base, c.method, c.path, c.body, "", 401, "AUTH_UNAUTHENTICATED")
		}
		unchanged(t)
	})
	t.Run("the owner of another workspace", func(t *testing.T) {
		// IDs of one workspace mean nothing under another.
		apiHTTP(t, a.base, "DELETE", "workspaces/"+foreign.ID+"/invitations/"+open.ID, "", foreigner, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "DELETE", "workspaces/"+foreign.ID+"/members/"+member.ID, "", foreigner, 404, "NOT_FOUND")
		unchanged(t)
	})
	t.Run("malformed requests", func(t *testing.T) {
		apiHTTP(t, a.base, "DELETE", "workspaces/"+ruled.ID+"/members/nobody", "", ruler, 400, "BAD_REQUEST")
		apiHTTP(t, a.base, "DELETE", "workspaces/"+ruled.ID+"/invitations/none", "", ruler, 400, "BAD_REQUEST")
		b, _ := apiHTTP(t, a.base, "POST", "workspaces/"+ruled.ID+"/invitations", `{"email":"nobody"}`, ruler, 400, "VALIDATION_FAILED")
		requireField(t, b, "email")
		unchanged(t)
	})
}

func testProtectedOwner(t *testing.T, a identityAdmin) {
	owner := a.create(t, "captain")
	member := a.create(t, "sailor")
	ship := a.newWorkspace(t, "ship", "captain")
	a.state.AddMember(t, ship.ID, member.ID)
	token := a.signIn(t, "captain").AccessToken
	// An ID in capitals is the same user.
	for _, id := range []string{owner.ID, strings.ToUpper(owner.ID)} {
		apiHTTP(t, a.base, "DELETE", "workspaces/"+ship.ID+"/members/"+id, "", token, 409, "WORKSPACE_OWNER_PROTECTED")
	}
	apiHTTP(t, a.base, "POST", "workspaces/"+ship.ID+"/leave", "", token, 409, "WORKSPACE_OWNER_PROTECTED")
	a.requireMembers(t, token, ship.ID, "captain", "sailor")
}

func testMembershipLists(t *testing.T, a identityAdmin) {
	owner := a.create(t, "counting-owner")
	a.create(t, "counted-b")
	first := a.create(t, "counted-a")
	counted := a.newWorkspace(t, "counted", "counting-owner")
	token := a.signIn(t, "counting-owner").AccessToken
	path := "workspaces/" + counted.ID
	members := func(query string) pageOf[workspaceMember] {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "GET", path+"/members"+query, "", token, 200, "")
		return decoded[pageOf[workspaceMember]](t, b)
	}

	older, newer := a.invite(t, token, counted.ID, "counted-b"), a.invite(t, token, counted.ID, "counted-a")
	b, _ := apiHTTP(t, a.base, "GET", path+"/invitations?limit=1&page=2", "", token, 200, "")
	if page := decoded[pageOf[invitation]](t, b); page.Total != 2 || page.Page != 2 || page.Limit != 1 || len(page.Items) != 1 || page.Items[0].ID != older.ID {
		t.Errorf("second page of invitations = %s, want the older one of 2", b)
	}
	if page := members(""); page.Total != 1 || page.Page != 1 || page.Limit != 20 {
		t.Errorf("members before an acceptance = %+v, want the owner alone on a page of 20", page)
	}
	tokens := map[string]string{"counted-a": a.signIn(t, "counted-a").AccessToken, "counted-b": a.signIn(t, "counted-b").AccessToken}
	a.accept(t, tokens["counted-b"], older.ID, 200, "")
	if page := members(""); page.Total != 2 {
		t.Errorf("%d members after one acceptance, want 2", page.Total)
	}
	a.accept(t, tokens["counted-a"], newer.ID, 200, "")
	page := members("?limit=2")
	if page.Total != 3 || len(page.Items) != 2 {
		t.Fatalf("first page = %+v, want 2 of 3 members", page)
	}
	if got := page.Items[0]; got.ID != a.state.MembershipID(t, counted.ID, first.ID) || got.User.ID != first.ID || got.User.Name != "counted-a" ||
		got.User.Email != "counted-a@people.test" || got.IsOwner || got.JoinedAt.IsZero() {
		t.Errorf("first member = %+v, want counted-a, not the owner", got)
	}
	page = members("?limit=2&page=2")
	if len(page.Items) != 1 || page.Items[0].User.ID != owner.ID || !page.Items[0].IsOwner {
		t.Errorf("second page = %+v, want the owner", page)
	}

	apiHTTP(t, a.base, "DELETE", path+"/members/"+first.ID, "", token, 204, "")
	apiHTTP(t, a.base, "DELETE", path+"/members/"+first.ID, "", token, 404, "NOT_FOUND")
	a.requireMembers(t, token, counted.ID, "counted-b", "counting-owner")
	apiHTTP(t, a.base, "POST", path+"/leave", "", tokens["counted-b"], 204, "")
	apiHTTP(t, a.base, "POST", path+"/leave", "", tokens["counted-b"], 404, "NOT_FOUND")
	a.requireMembers(t, token, counted.ID, "counting-owner")
	for name, member := range tokens {
		b, _ := apiHTTP(t, a.base, "GET", "workspaces", "", member, 200, "")
		if page := decoded[workspacePage](t, b); page.Total != 0 || len(page.Items) != 0 {
			t.Errorf("%s still lists %s", name, b)
		}
	}
	for _, list := range []string{path + "/members", path + "/invitations", "workspace-invitations"} {
		b, _ := apiHTTP(t, a.base, "GET", list+"?limit=101", "", token, 400, "VALIDATION_FAILED")
		requireField(t, b, "limit")
	}
}

func testMembershipAudit(t *testing.T, a identityAdmin) {
	a.create(t, "recorder")
	recorded := a.create(t, "recorded")
	w := a.newWorkspace(t, "recording", "recorder")
	recorder, token := a.signIn(t, "recorder").AccessToken, a.signIn(t, "recorded").AccessToken
	seen := a.audited(t)

	first := a.invite(t, recorder, w.ID, "recorded")
	second := a.invite(t, recorder, w.ID, "recorded")
	apiHTTP(t, a.base, "POST", "workspaces/"+w.ID+"/invitations", `{"email":"recorder@people.test"}`, recorder, 409, "WORKSPACE_MEMBER_EXISTS")
	requireAudit(t, a, seen, "workspace.invitation_issue",
		"success "+w.ID+` {"invitation_id": "`+first.ID+`", "replaced_invitations": 0}`,
		"success "+w.ID+` {"invitation_id": "`+second.ID+`", "replaced_invitations": 1}`,
		"failure WORKSPACE_MEMBER_EXISTS "+w.ID+" {}")

	a.accept(t, token, second.ID, 200, "")
	a.accept(t, token, second.ID, 409, "WORKSPACE_INVITATION_CLOSED")
	a.accept(t, recorder, second.ID, 404, "NOT_FOUND")
	requireAudit(t, a, seen, "workspace.invitation_accept",
		"success "+w.ID+` {"invitation_id": "`+second.ID+`"}`,
		"failure WORKSPACE_INVITATION_CLOSED "+w.ID+` {"invitation_id": "`+second.ID+`"}`,
		"failure NOT_FOUND "+` {"invitation_id": "`+second.ID+`"}`)

	apiHTTP(t, a.base, "DELETE", "workspaces/"+w.ID+"/members/"+recorded.ID, "", recorder, 204, "")
	apiHTTP(t, a.base, "DELETE", "workspaces/"+w.ID+"/members/"+w.OwnerID, "", recorder, 409, "WORKSPACE_OWNER_PROTECTED")
	requireAudit(t, a, seen, "workspace.member_remove",
		"success "+w.ID+` {"user_id": "`+recorded.ID+`"}`,
		"failure WORKSPACE_OWNER_PROTECTED "+w.ID+` {"user_id": "`+w.OwnerID+`"}`)

	third := a.invite(t, recorder, w.ID, "recorded")
	apiHTTP(t, a.base, "DELETE", "workspaces/"+w.ID+"/invitations/"+third.ID, "", recorder, 204, "")
	apiHTTP(t, a.base, "DELETE", "workspaces/"+w.ID+"/invitations/"+third.ID, "", recorder, 404, "NOT_FOUND")
	requireAudit(t, a, seen, "workspace.invitation_withdraw",
		"success "+w.ID+` {"invitation_id": "`+third.ID+`"}`,
		"failure NOT_FOUND "+w.ID+` {"invitation_id": "`+third.ID+`"}`)

	a.accept(t, token, a.invite(t, recorder, w.ID, "recorded").ID, 200, "")
	apiHTTP(t, a.base, "POST", "workspaces/"+w.ID+"/leave", "", token, 204, "")
	apiHTTP(t, a.base, "POST", "workspaces/"+w.ID+"/leave", "", recorder, 409, "WORKSPACE_OWNER_PROTECTED")
	requireAudit(t, a, seen, "workspace.leave", "success "+w.ID+" {}", "failure WORKSPACE_OWNER_PROTECTED "+w.ID+" {}")
}

func testMembershipRaces(t *testing.T, a identityAdmin) {
	a.create(t, "referee")
	runner := a.create(t, "runner")
	w := a.newWorkspace(t, "raced", "referee")
	referee, token := a.signIn(t, "referee").AccessToken, a.signIn(t, "runner").AccessToken
	type change struct {
		method, path, token string
		want                int
	}
	accept := func(i invitation, want int) change {
		return change{"POST", "workspace-invitations/" + i.ID + "/accept", token, want}
	}
	withdraw := func(i invitation, want int) change {
		return change{"DELETE", "workspaces/" + w.ID + "/invitations/" + i.ID, referee, want}
	}
	remove := change{"DELETE", "workspaces/" + w.ID + "/members/" + runner.ID, referee, 204}
	// inOrder makes both changes wait for the workspace, first in front.
	inOrder := func(t *testing.T, first, second change) {
		t.Helper()
		release := a.state.HoldRow(t, "workspaces", w.ID)
		results := make(chan string, 2)
		for i, c := range []change{first, second} {
			go func() {
				status, _, err := tryHTTP(t.Context(), a.base, c.method, c.path, "", c.token)
				switch {
				case err != nil:
					results <- err.Error()
				case status != c.want:
					results <- fmt.Sprintf("%s %s = %d, want %d", c.method, c.path, status, c.want)
				default:
					results <- ""
				}
			}()
			a.state.AwaitBlocked(t, i+1)
		}
		release()
		for range 2 {
			if problem := <-results; problem != "" {
				t.Error(problem)
			}
		}
	}

	t.Run("an acceptance, then the withdrawal", func(t *testing.T) {
		i := a.invite(t, referee, w.ID, "runner")
		inOrder(t, accept(i, 200), withdraw(i, 404))
		a.requireMembers(t, referee, w.ID, "referee", "runner")
		a.requireInvitation(t, referee, w.ID, i.ID, "accepted")
		apiHTTP(t, a.base, remove.method, remove.path, "", referee, 204, "")
	})
	t.Run("a withdrawal, then the acceptance", func(t *testing.T) {
		i := a.invite(t, referee, w.ID, "runner")
		inOrder(t, withdraw(i, 204), accept(i, 409))
		a.requireMembers(t, referee, w.ID, "referee")
		a.requireInvitation(t, referee, w.ID, i.ID, "revoked")
	})
	t.Run("a removal, then the acceptance", func(t *testing.T) {
		i := a.invite(t, referee, w.ID, "runner")
		a.state.AddMember(t, w.ID, runner.ID)
		inOrder(t, remove, accept(i, 409))
		a.requireMembers(t, referee, w.ID, "referee")
		a.requireInvitation(t, referee, w.ID, i.ID, "revoked")
	})
	t.Run("an acceptance, then the removal", func(t *testing.T) {
		i := a.invite(t, referee, w.ID, "runner")
		inOrder(t, accept(i, 200), remove)
		a.requireMembers(t, referee, w.ID, "referee")
		a.requireInvitation(t, referee, w.ID, i.ID, "accepted")
	})
	t.Run("two acceptances", func(t *testing.T) {
		i := a.invite(t, referee, w.ID, "runner")
		inOrder(t, accept(i, 200), accept(i, 409))
		a.requireMembers(t, referee, w.ID, "referee", "runner")
	})
}
