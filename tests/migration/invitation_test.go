package migration_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// invitation is an invitation as the API shows it.
type invitation struct {
	ID, Email, Status     string
	CreatedAt, ExpiresAt  time.Time
	AcceptedAt, RevokedAt *time.Time
}

// issued is the reply that hands out an invitation.
type issued struct {
	Invitation invitation
	Token      string
}

// spanBodies collects the trace exports of a server as they arrive.
type spanBodies struct {
	mu  sync.Mutex
	all strings.Builder
}

func (s *spanBodies) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "bad export", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.all.Write(body)
}

func (s *spanBodies) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.all.String()
}

// testInvitations onboards Staff users without a mail server. base serves an
// installation that sends mail and token belongs to its administrator.
func testInvitations(t *testing.T, base, token string) {
	t.Helper()
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	state := support.OpenState(t, cfg)
	started := state.Now(t)
	spans := &spanBodies{}
	collector := httptest.NewServer(spans)
	t.Cleanup(collector.Close)
	addr, _, stop := startServer(t, append([]string{"MAIL_MODE=local", "SMTP_ADDR=", "EMAIL_VERIFICATION_ENABLED=true",
		"LOG_LEVEL=debug", "OTEL_EXPORTER_OTLP_ENDPOINT=" + collector.URL}, generousLimits...)...)
	defer stop() // Its worker would take the mail of later servers.
	local := "http://" + addr
	const password = "invited-secret"

	var secrets []string
	issue := func(t *testing.T, email string) issued {
		t.Helper()
		b, _ := apiHTTP(t, local, "POST", "invitations", `{"email":"`+email+`"}`, token, 201, "")
		got := decoded[issued](t, b)
		if len(got.Token) != 43 || got.Invitation.ID == "" || got.Invitation.Status != "open" {
			t.Fatalf("issued %+v, want an open invitation with a token of 32 bytes", got.Invitation)
		}
		secrets = append(secrets, got.Token)
		return got
	}
	acceptance := func(secret, password string) string {
		return `{"token":"` + secret + `","name":"Invited","password":"` + password + `"}`
	}
	accept := func(t *testing.T, base, secret string, want int, code string) []byte {
		t.Helper()
		b, _ := authHTTP(t, base, "POST", "invitations/accept", acceptance(secret, password), "", want, code)
		return b
	}
	revoke := func(t *testing.T, id string, want int, code string) {
		t.Helper()
		apiHTTP(t, local, "DELETE", "invitations/"+id, "", token, want, code)
	}
	list := func(t *testing.T, base string) map[string]invitation {
		t.Helper()
		b, _ := apiHTTP(t, base, "GET", "invitations?limit=100", "", token, 200, "")
		byID := map[string]invitation{}
		for _, i := range decoded[struct{ Items []invitation }](t, b).Items {
			byID[i.ID] = i
		}
		return byID
	}
	requireStatus := func(t *testing.T, id, want string) {
		t.Helper()
		if got := list(t, local)[id].Status; got != want {
			t.Errorf("invitation is %q, want %q", got, want)
		}
	}
	accounts := func(t *testing.T, email string) int {
		t.Helper()
		b, _ := apiHTTP(t, local, "GET", "users?search="+email, "", token, 200, "")
		return decoded[struct{ Total int }](t, b).Total
	}

	t.Run("an invited colleague signs in as Staff without mail", func(t *testing.T) {
		invited := issue(t, " Colleague@Invited.Test ")
		if invited.Invitation.Email != "colleague@invited.test" || invited.Invitation.ExpiresAt.Sub(invited.Invitation.CreatedAt) != 168*time.Hour {
			t.Errorf("issued %+v, want the normalized address for 7 days", invited.Invitation)
		}
		b := accept(t, local, invited.Token, 201, "")
		view := decoded[struct {
			Email, Name   string
			EmailVerified bool
			account
		}](t, b)
		if view.Email != "colleague@invited.test" || view.Name != "Invited" || view.EmailVerified || view.held() != "staff[user]" || len(view.Permissions) != 0 {
			t.Errorf("created %s, want an unverified Staff user with the role user", b)
		}
		login := signInAs(t, local, "colleague@invited.test", password)
		requireIdentity(t, login.User.ActiveIdentity, login.User.AvailableIdentities, "staff", "staff")
		apiHTTP(t, local, "GET", "users", "", login.AccessToken, 403, "AUTH_FORBIDDEN")

		accept(t, local, invited.Token, 400, "AUTH_INVALID_TOKEN")
		revoke(t, invited.Invitation.ID, 404, "NOT_FOUND")
		if got := list(t, local)[invited.Invitation.ID]; got.Status != "accepted" || got.AcceptedAt == nil || got.RevokedAt != nil {
			t.Errorf("used invitation = %+v, want it accepted", got)
		}
	})

	t.Run("the exemption from verification covers invited users only", func(t *testing.T) {
		apiHTTP(t, local, "POST", "users", `{"email":"created@invited.test","name":"Created","password":"`+password+`"}`, token, 201, "")
		authHTTP(t, local, "POST", "login", `{"email":"created@invited.test","password":"`+password+`"}`, "", 403, "AUTH_EMAIL_NOT_VERIFIED")
	})

	t.Run("an installation with mail keeps its verification rule through an outage", func(t *testing.T) {
		open := issue(t, "outage@invited.test")
		addr, _, _ := startServer(t, append([]string{"MAIL_MODE=smtp", "SMTP_ADDR=" + support.FreeAddr(t), "EMAIL_VERIFICATION_ENABLED=true"}, generousLimits...)...)
		mailing := "http://" + addr
		authHTTP(t, mailing, "POST", "login", `{"email":"colleague@invited.test","password":"`+password+`"}`, "", 403, "AUTH_EMAIL_NOT_VERIFIED")
		apiHTTP(t, mailing, "POST", "invitations", `{"email":"other@invited.test"}`, token, 409, "INVITATION_UNAVAILABLE")
		accept(t, mailing, open.Token, 409, "INVITATION_UNAVAILABLE")
		if got := accounts(t, "outage@invited.test"); got != 0 {
			t.Errorf("a refused acceptance left %d accounts", got)
		}
		// What is left of local mode can still be inspected and ended.
		if got := list(t, mailing)[open.Invitation.ID].Status; got != "open" {
			t.Errorf("invitation is %q, want open", got)
		}
		apiHTTP(t, mailing, "DELETE", "invitations/"+open.Invitation.ID, "", token, 204, "")
	})

	t.Run("only an active Administrator manages invitations", func(t *testing.T) {
		open := issue(t, "guarded@invited.test")
		createDual(t, base, token, state, "inviter")
		staff := signInAs(t, local, "colleague@invited.test", password).AccessToken
		undecided := signInAs(t, local, "inviter@selection.test", dualPassword).AccessToken
		for _, caller := range []struct {
			access, code string
			status       int
		}{{staff, "AUTH_FORBIDDEN", 403}, {undecided, "AUTH_IDENTITY_REQUIRED", 403}, {"", "AUTH_UNAUTHENTICATED", 401}} {
			apiHTTP(t, local, "GET", "invitations", "", caller.access, caller.status, caller.code)
			apiHTTP(t, local, "POST", "invitations", `{"email":"refused@invited.test"}`, caller.access, caller.status, caller.code)
			apiHTTP(t, local, "DELETE", "invitations/"+open.Invitation.ID, "", caller.access, caller.status, caller.code)
		}
		requireStatus(t, open.Invitation.ID, "open")
		for _, i := range list(t, local) {
			if i.Email == "refused@invited.test" {
				t.Errorf("a refused caller issued %+v", i)
			}
		}
	})

	t.Run("a revoked, replaced, expired or unknown invitation admits nobody", func(t *testing.T) {
		revoked := issue(t, "revoked@invited.test")
		revoke(t, revoked.Invitation.ID, 204, "")
		revoke(t, revoked.Invitation.ID, 404, "NOT_FOUND")
		revoke(t, "01930000-0000-7000-8000-00000000dead", 404, "NOT_FOUND")
		replaced := issue(t, "replaced@invited.test")
		current := issue(t, "Replaced@invited.test")
		expired := issue(t, "expired@invited.test")
		state.ExpireInvitation(t, expired.Invitation.ID)
		revoke(t, expired.Invitation.ID, 404, "NOT_FOUND")

		for _, secret := range []string{revoked.Token, replaced.Token, expired.Token, "unknown-token"} {
			accept(t, local, secret, 400, "AUTH_INVALID_TOKEN")
		}
		for _, email := range []string{"revoked@invited.test", "replaced@invited.test", "expired@invited.test"} {
			if got := accounts(t, email); got != 0 {
				t.Errorf("%s has %d accounts, want none", email, got)
			}
		}
		requireStatus(t, revoked.Invitation.ID, "revoked")
		requireStatus(t, replaced.Invitation.ID, "revoked")
		requireStatus(t, current.Invitation.ID, "open")
		requireStatus(t, expired.Invitation.ID, "expired")
		// An invitation that ran out stays expired beside its successor.
		again := issue(t, "expired@invited.test")
		requireStatus(t, expired.Invitation.ID, "expired")
		accept(t, local, again.Token, 201, "")
		accept(t, local, current.Token, 201, "")
	})

	t.Run("an existing account stays as it is", func(t *testing.T) {
		early := issue(t, "holder@invited.test")
		apiHTTP(t, local, "POST", "users", `{"email":"holder@invited.test","name":"Holder","password":"holder-secret","emailVerified":true}`, token, 201, "")
		before, _ := state.User(t, "holder@invited.test")
		identities := state.Identities(t, before.ID)

		accept(t, local, early.Token, 409, "USER_EMAIL_TAKEN")
		apiHTTP(t, local, "POST", "invitations", `{"email":" HOLDER@invited.test"}`, token, 409, "USER_EMAIL_TAKEN")
		apiHTTP(t, local, "POST", "invitations", `{"email":"admin@example.test"}`, token, 409, "USER_EMAIL_TAKEN")

		if after, found := state.User(t, "holder@invited.test"); !found || !reflect.DeepEqual(after, before) {
			t.Errorf("account = %+v, want it unchanged as %+v", after, before)
		}
		if got := state.Identities(t, before.ID); !slices.Equal(identities, []string{"staff"}) || !slices.Equal(got, identities) {
			t.Errorf("identities = %v after %v, want staff alone", got, identities)
		}
		signInAs(t, local, "holder@invited.test", "holder-secret")
		authHTTP(t, local, "POST", "login", `{"email":"holder@invited.test","password":"`+password+`"}`, "", 401, "AUTH_INVALID_CREDENTIALS")
	})

	t.Run("a recipient cannot choose roles, an identity or an address", func(t *testing.T) {
		admin, _ := state.Role(t, "admin")
		invited := issue(t, "ambitious@invited.test")
		for field, value := range map[string]string{
			"roleIds": `["` + admin.ID + `"]`, "identityType": `"administrator"`, "identities": `["administrator"]`,
			"email": `"else@invited.test"`, "emailVerified": `true`,
		} {
			body := strings.TrimSuffix(acceptance(invited.Token, password), "}") + `,"` + field + `":` + value + `}`
			b, _ := authHTTP(t, local, "POST", "invitations/accept", body, "", 400, "VALIDATION_FAILED")
			requireField(t, b, field)
			b, _ = apiHTTP(t, local, "POST", "invitations", `{"email":"else@invited.test","`+strings.Replace(field, "email", "sender", 1)+`":`+value+`}`, token, 400, "VALIDATION_FAILED")
			requireField(t, b, strings.Replace(field, "email", "sender", 1))
		}
		if got := decoded[account](t, accept(t, local, invited.Token, 201, "")).held(); got != "staff[user]" {
			t.Errorf("invited user holds %s, want Staff with the role user", got)
		}
	})

	t.Run("two redemptions at once create one account", func(t *testing.T) {
		for round := range 5 {
			email := fmt.Sprintf("race%d@invited.test", round)
			invited := issue(t, email)
			passwords := []string{"first-secret", "second-secret"}
			statuses := make([]int, len(passwords))
			var wg sync.WaitGroup
			for i, chosen := range passwords {
				wg.Go(func() {
					var err error
					statuses[i], _, err = tryHTTP(t.Context(), local, "POST", "auth/invitations/accept", acceptance(invited.Token, chosen), "")
					if err != nil {
						t.Error(err)
					}
				})
			}
			wg.Wait()
			winner := slices.Index(statuses, 201)
			if winner < 0 || statuses[1-winner] != 400 {
				t.Fatalf("round %d: redemptions = %v, want one 201 and one 400", round, statuses)
			}
			if got := accounts(t, email); got != 1 {
				t.Errorf("round %d: %d accounts, want 1", round, got)
			}
			signInAs(t, local, email, passwords[winner])
			authHTTP(t, local, "POST", "login", `{"email":"`+email+`","password":"`+passwords[1-winner]+`"}`, "", 401, "AUTH_INVALID_CREDENTIALS")
		}
	})

	t.Run("an invitation is either accepted or revoked", func(t *testing.T) {
		for round := range 10 {
			email := fmt.Sprintf("withdrawn%d@invited.test", round)
			invited := issue(t, email)
			var accepted, revoked int
			var acceptErr, revokeErr error
			var wg sync.WaitGroup
			wg.Go(func() {
				accepted, _, acceptErr = tryHTTP(t.Context(), local, "POST", "auth/invitations/accept", acceptance(invited.Token, password), "")
			})
			wg.Go(func() {
				// Hashing the password delays the acceptance.
				time.Sleep(time.Duration(round) * 10 * time.Millisecond)
				revoked, _, revokeErr = tryHTTP(t.Context(), local, "DELETE", "invitations/"+invited.Invitation.ID, "", token)
			})
			wg.Wait()
			if acceptErr != nil || revokeErr != nil {
				t.Fatal(acceptErr, revokeErr)
			}
			status, members := "accepted", 1
			if accepted != 201 {
				status, members = "revoked", 0
			}
			if got := [2]int{accepted, revoked}; got != [2]int{201, 404} && got != [2]int{400, 204} {
				t.Fatalf("round %d: acceptance and revocation = %v, want exactly one to succeed", round, got)
			}
			requireStatus(t, invited.Invitation.ID, status)
			if got := accounts(t, email); got != members {
				t.Errorf("round %d: %s invitation left %d accounts, want %d", round, status, got, members)
			}
		}
	})

	t.Run("two invitations at once leave one open", func(t *testing.T) {
		for round := range 5 {
			email := fmt.Sprintf("twice%d@invited.test", round)
			var wg sync.WaitGroup
			for range 2 {
				wg.Go(func() {
					status, _, err := tryHTTP(t.Context(), local, "POST", "invitations", `{"email":"`+email+`"}`, token)
					if err != nil || status != 201 {
						t.Errorf("round %d: issuing = %d: %v", round, status, err)
					}
				})
			}
			wg.Wait()
			var got []string
			for _, i := range list(t, local) {
				if i.Email == email {
					got = append(got, i.Status)
				}
			}
			if slices.Sort(got); !slices.Equal(got, []string{"open", "revoked"}) {
				t.Errorf("round %d: invitations are %v, want one open and one revoked", round, got)
			}
		}
	})

	t.Run("the list is paged with the newest first", func(t *testing.T) {
		older, newer := issue(t, "older@invited.test"), issue(t, "newer@invited.test")
		type page struct {
			Items              []invitation
			Total, Page, Limit int
		}
		read := func(query string) page {
			t.Helper()
			b, _ := apiHTTP(t, local, "GET", "invitations"+query, "", token, 200, "")
			return decoded[page](t, b)
		}
		first, second := read("?limit=1"), read("?limit=1&page=2")
		if len(first.Items) != 1 || first.Items[0].ID != newer.Invitation.ID || len(second.Items) != 1 || second.Items[0].ID != older.Invitation.ID {
			t.Errorf("pages of one = %+v and %+v, want the newest invitation, then the one before", first, second)
		}
		if first.Total < 20 || second.Page != 2 || second.Limit != 1 {
			t.Errorf("second page = %+v, want page 2 of at least 20", second)
		}
		if standard := read(""); len(standard.Items) != 20 || standard.Page != 1 || standard.Limit != 20 {
			t.Errorf("default page holds %d of limit %d, want 20", len(standard.Items), standard.Limit)
		}
		b, _ := apiHTTP(t, local, "GET", "invitations?limit=101", "", token, 400, "VALIDATION_FAILED")
		requireField(t, b, "limit")
	})

	t.Run("no invitation leads to a sign-in that is switched off", func(t *testing.T) {
		open := issue(t, "stranded@invited.test")
		administrator := createDual(t, base, token, state, "federated-inviter")
		state.PermitIdentities(t, "invitation-fixture", "administrator")
		state.LinkProvider(t, "invitation-fixture", "inviter-1", administrator.ID)
		apiHTTP(t, local, "PUT", "settings/admission", providerOnly, token, 200, "")
		apiHTTP(t, local, "POST", "invitations", `{"email":"other@invited.test"}`, token, 403, "AUTH_LOCAL_SIGN_IN_DISABLED")
		accept(t, local, open.Token, 403, "AUTH_LOCAL_SIGN_IN_DISABLED")
		apiHTTP(t, local, "PUT", "settings/admission", invitationOnly, token, 200, "")
		accept(t, local, open.Token, 201, "")
	})

	t.Run("invitations are audited", func(t *testing.T) {
		b, _ := authHTTP(t, local, "GET", "me", "", token, 200, "")
		administrator := decoded[account](t, b).ID
		since := state.Now(t)
		first := issue(t, "audited@invited.test").Invitation.ID
		second := issue(t, "audited@invited.test")
		member := decoded[account](t, accept(t, local, second.Token, 201, "")).ID
		accept(t, local, second.Token, 400, "AUTH_INVALID_TOKEN")
		third := issue(t, "audited-too@invited.test").Invitation.ID
		revoke(t, third, 204, "")
		var got []support.AuditEvent
		for _, e := range state.AuditEvents(t, since) {
			// The database clock that since comes from may lag behind the server's.
			if slices.Contains([]string{first, second.Invitation.ID, third}, e.Target) {
				got = append(got, support.AuditEvent{Action: e.Action, Outcome: e.Outcome, Reason: e.Reason, Actor: e.Actor, TargetType: e.TargetType, Target: e.Target, Details: e.Details})
			}
		}
		want := []support.AuditEvent{
			{Action: "invitation.issue", Outcome: "success", Actor: administrator, TargetType: "invitation", Target: first, Details: `{"replaced_invitations": 0}`},
			{Action: "invitation.issue", Outcome: "success", Actor: administrator, TargetType: "invitation", Target: second.Invitation.ID, Details: `{"replaced_invitations": 1}`},
			{Action: "invitation.accept", Outcome: "success", TargetType: "invitation", Target: second.Invitation.ID, Details: `{"user_id": "` + member + `"}`},
			{Action: "invitation.accept", Outcome: "failure", Reason: "AUTH_INVALID_TOKEN", TargetType: "invitation", Target: second.Invitation.ID, Details: `{}`},
			{Action: "invitation.issue", Outcome: "success", Actor: administrator, TargetType: "invitation", Target: third, Details: `{"replaced_invitations": 0}`},
			{Action: "invitation.revoke", Outcome: "success", Actor: administrator, TargetType: "invitation", Target: third, Details: `{}`},
		}
		if !slices.Equal(got, want) {
			t.Errorf("audit events = %+v\nwant %+v", got, want)
		}
	})

	t.Run("no secret is logged, traced or audited", func(t *testing.T) {
		// Clients that send the token in the wrong place must not leak it.
		misplaced := issue(t, "misplaced@invited.test").Token
		authHTTP(t, local, "POST", "invitations/accept?token="+misplaced, acceptance(misplaced, password), "", 400, "VALIDATION_FAILED")
		authHTTP(t, local, "POST", "invitations/accept", `{"token":"`+misplaced+`"`, "", 400, "BAD_REQUEST")

		logs, trail := stop(), fmt.Sprintf("%+v", state.AuditEvents(t, started))
		for place, content := range map[string]string{"log": logs, "audit trail": trail, "traces": spans.String()} {
			// Each place did record the operations it must keep the token out of.
			evidence := map[string]string{"log": "InvitationService/AcceptInvitation", "audit trail": "invitation.accept", "traces": "InvitationService/AcceptInvitation"}[place]
			if !strings.Contains(content, evidence) {
				t.Errorf("the %s does not mention %s", place, evidence)
			}
			for _, secret := range append([]string{password}, secrets...) {
				if strings.Contains(content, secret) {
					t.Errorf("the %s holds a password or an invitation token", place)
				}
			}
		}
	})
}
