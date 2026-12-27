package migration_test

import (
	"encoding/json"
	"strings"
	"testing"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// Admission settings as an Administrator sends them.
const (
	invitationOnly = `{"registrationMode":"invitation_only","approvedDomains":[],"localSignInEnabled":true}`
	openToAll      = `{"registrationMode":"open","approvedDomains":[],"localSignInEnabled":true}`
	providerOnly   = `{"registrationMode":"invitation_only","approvedDomains":[],"localSignInEnabled":false}`
)

func approvedDomains(domains ...string) string {
	list, _ := json.Marshal(domains) // Strings always encode.
	return `{"registrationMode":"approved_domains","approvedDomains":` + string(list) + `,"localSignInEnabled":true}`
}

// requireAdmission compares both views of the policy: what an Administrator
// reads and what a visitor learns.
func requireAdmission(t *testing.T, base, token, settings, public string) {
	t.Helper()
	if b, _ := apiHTTP(t, base, "GET", "settings/admission", "", token, 200, ""); !sameJSON(t, b, settings) {
		t.Errorf("admission settings = %s, want %s", b, settings)
	}
	if b, _ := authHTTP(t, base, "GET", "admission", "", "", 200, ""); !sameJSON(t, b, public) {
		t.Errorf("public admission = %s, want %s", b, public)
	}
}

func sameJSON(t *testing.T, got []byte, want string) bool {
	t.Helper()
	normal := func(data []byte) string {
		var value any
		if err := json.Unmarshal(data, &value); err != nil {
			t.Fatalf("%v in %s", err, data)
		}
		out, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	return normal(got) == normal([]byte(want))
}

// testAdmission changes who may register and how users sign in. token belongs
// to the administrator of a freshly seeded installation. It leaves the
// settings at their defaults.
func testAdmission(t *testing.T, base, token string) {
	t.Helper()
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	state := support.OpenState(t, cfg)
	adminRole, _ := state.Role(t, "admin")
	const password = "admission-secret"
	save := func(t *testing.T, settings string, want int, code string) []byte {
		t.Helper()
		b, _ := apiHTTP(t, base, "PUT", "settings/admission", settings, token, want, code)
		return b
	}
	register := func(t *testing.T, base, email string, want int, code string) {
		t.Helper()
		authHTTP(t, base, "POST", "register", `{"email":"`+email+`","password":"`+password+`","name":"Visitor"}`, "", want, code)
	}
	create := func(t *testing.T, name string, verified bool) account {
		t.Helper()
		emailVerified := "false"
		if verified {
			emailVerified = "true"
		}
		b, _ := apiHTTP(t, base, "POST", "users", `{"email":"`+name+`@admission.test","name":"`+name+`","password":"`+password+`","emailVerified":`+emailVerified+`}`, token, 201, "")
		return decoded[account](t, b)
	}
	promote := func(t *testing.T, u account) {
		t.Helper()
		apiHTTP(t, base, "PATCH", "users/"+u.ID, `{"roleIds":["`+adminRole.ID+`"]}`, token, 200, "")
	}

	t.Run("a new installation admits by invitation only", func(t *testing.T) {
		requireAdmission(t, base, token, invitationOnly, `{"registrationMode":"invitation_only","localSignInEnabled":true}`)
		register(t, base, "early@admission.test", 403, "AUTH_REGISTRATION_CLOSED")
	})

	t.Run("open registration admits any domain", func(t *testing.T) {
		if b := save(t, openToAll, 200, ""); !sameJSON(t, b, openToAll) {
			t.Errorf("saved %s, want %s", b, openToAll)
		}
		requireAdmission(t, base, token, openToAll, `{"registrationMode":"open","localSignInEnabled":true}`)
		register(t, base, "open@anywhere.test", 201, "")
		save(t, invitationOnly, 200, "")
		register(t, base, "late@anywhere.test", 403, "AUTH_REGISTRATION_CLOSED")
	})

	t.Run("approved domains admit exactly their addresses", func(t *testing.T) {
		stored := approvedDomains("acme.test", "xn--bcher-kva.example")
		if b := save(t, approvedDomains(" ACME.Test ", "xn--bcher-kva.example"), 200, ""); !sameJSON(t, b, stored) {
			t.Errorf("saved %s, want %s", b, stored)
		}
		// A visitor learns the mode but not the domains.
		requireAdmission(t, base, token, stored, `{"registrationMode":"approved_domains","localSignInEnabled":true}`)
		register(t, base, "ada@acme.test", 201, "")
		register(t, base, " Grace@ACME.test ", 201, "")
		register(t, base, "lin@xn--bcher-kva.example", 201, "")
		for _, email := range []string{
			"eve@other.test", "eve@sub.acme.test", "eve@evilacme.test", "eve@acme.test.evil.test",
			"acme.test@other.test", "eve@test",
		} {
			register(t, base, email, 403, "AUTH_EMAIL_DOMAIN_NOT_ALLOWED")
		}
		if _, found := state.User(t, "eve@other.test"); found {
			t.Error("a refused registration left an account")
		}
	})

	t.Run("invalid settings change nothing", func(t *testing.T) {
		kept := approvedDomains("acme.test", "xn--bcher-kva.example")
		tooMany := make([]string, 101)
		for i := range tooMany {
			tooMany[i] = "d" + strings.Repeat("x", i%50) + string(rune('a'+i/50)) + ".test"
		}
		for _, domain := range []string{
			"", "acme", "@acme.test", "ada@acme.test", "*.acme.test", ".acme.test", "acme.test.", "acme..test", "-acme.test",
			"acme-.test", "ac me.test", "ac,me.test", "https://acme.test", "192.168.1.10", "b\u00fccher.example", strings.Repeat("a", 64) + ".test",
			strings.Repeat("a.", 130) + "test",
		} {
			t.Run("domain "+domain, func(t *testing.T) {
				requireField(t, save(t, approvedDomains("fine.test", domain), 400, "VALIDATION_FAILED"), "approvedDomains")
			})
		}
		for name, tc := range map[string]struct{ settings, field string }{
			"no domains":        {approvedDomains([]string{}...), "approvedDomains"},
			"repeated domain":   {approvedDomains("fine.test", "FINE.test"), "approvedDomains"},
			"too many domains":  {approvedDomains(tooMany...), "approvedDomains"},
			"unknown mode":      {strings.Replace(openToAll, "open", "closed", 1), "registrationMode"},
			"missing mode":      {`{"approvedDomains":[],"localSignInEnabled":true}`, "registrationMode"},
			"missing domains":   {`{"registrationMode":"open","localSignInEnabled":true}`, "approvedDomains"},
			"missing sign-in":   {`{"registrationMode":"open","approvedDomains":[]}`, "localSignInEnabled"},
			"unspecified field": {`{"registrationMode":"open","approvedDomains":[],"localSignInEnabled":true,"extra":1}`, "extra"},
		} {
			t.Run(name, func(t *testing.T) {
				requireField(t, save(t, tc.settings, 400, "VALIDATION_FAILED"), tc.field)
			})
		}
		requireAdmission(t, base, token, kept, `{"registrationMode":"approved_domains","localSignInEnabled":true}`)
	})

	t.Run("a mode needs the mail settings that support it", func(t *testing.T) {
		addr, _, _ := startServer(t, append([]string{"MAIL_MODE=local", "SMTP_ADDR="}, generousLimits...)...)
		withoutMail := "http://" + addr
		addr, _, _ = startServer(t, append([]string{"EMAIL_VERIFICATION_ENABLED=false"}, generousLimits...)...)
		unverified := "http://" + addr
		stored := approvedDomains("acme.test", "xn--bcher-kva.example")
		for _, refused := range []struct{ base, settings string }{
			{withoutMail, openToAll}, {withoutMail, approvedDomains("acme.test")}, {unverified, approvedDomains("acme.test")},
		} {
			apiHTTP(t, refused.base, "PUT", "settings/admission", refused.settings, token, 409, "REGISTRATION_MODE_UNAVAILABLE")
		}
		// Neither configuration rewrites the policy, and neither can prove
		// whose address it admits, so both keep visitors out.
		for _, restarted := range []string{withoutMail, unverified} {
			requireAdmission(t, restarted, token, stored, `{"registrationMode":"invitation_only","localSignInEnabled":true}`)
			register(t, restarted, "new@acme.test", 403, "AUTH_REGISTRATION_CLOSED")
		}
		apiHTTP(t, withoutMail, "PUT", "settings/admission", invitationOnly, token, 200, "")
		apiHTTP(t, unverified, "PUT", "settings/admission", openToAll, token, 200, "")
		register(t, unverified, "unverified@anywhere.test", 201, "")
	})

	t.Run("only an active Administrator reads and changes the settings", func(t *testing.T) {
		create(t, "staff", true)
		promote(t, create(t, "undecided", true))
		for name, code := range map[string]string{"staff": "AUTH_FORBIDDEN", "undecided": "AUTH_IDENTITY_REQUIRED"} {
			access := signInAs(t, base, name+"@admission.test", password).AccessToken
			apiHTTP(t, base, "GET", "settings/admission", "", access, 403, code)
			apiHTTP(t, base, "PUT", "settings/admission", invitationOnly, access, 403, code)
		}
		apiHTTP(t, base, "GET", "settings/admission", "", "", 401, "AUTH_UNAUTHENTICATED")
		apiHTTP(t, base, "PUT", "settings/admission", invitationOnly, "", 401, "AUTH_UNAUTHENTICATED")
		requireAdmission(t, base, token, openToAll, `{"registrationMode":"open","localSignInEnabled":true}`)
	})

	t.Run("a change is audited", func(t *testing.T) {
		b, _ := authHTTP(t, base, "GET", "me", "", token, 200, "")
		actor := decoded[account](t, b).ID
		since := support.AuditStart()
		save(t, approvedDomains("acme.test"), 200, "")
		save(t, providerOnly, 409, "SIGN_IN_PROVIDER_REQUIRED")
		var got []support.AuditEvent
		for _, e := range state.AuditEvents(t, since) {
			if e.Action == "settings.admission_update" {
				got = append(got, e)
			}
		}
		if len(got) != 2 {
			t.Fatalf("audit events = %+v, want one per change", got)
		}
		for i, want := range []support.AuditEvent{
			{Outcome: "success", Details: `{"approved_domains": ["acme.test"], "registration_mode": "approved_domains", "local_sign_in_enabled": true}`},
			{Outcome: "failure", Reason: "SIGN_IN_PROVIDER_REQUIRED", Details: `{"approved_domains": [], "registration_mode": "invitation_only", "local_sign_in_enabled": false}`},
		} {
			e := got[i]
			if e.Outcome != want.Outcome || e.Reason != want.Reason || e.Details != want.Details || e.Actor != actor || e.TargetType != "settings" || e.Target != "admission" {
				t.Errorf("audit event = %+v, want %+v by %s on settings admission", e, want, actor)
			}
		}
	})

	t.Run("local sign-in stops only when an Administrator can use another provider", func(t *testing.T) {
		save(t, openToAll, 200, "")
		refused := func(why string) {
			t.Helper()
			if b := save(t, providerOnly, 409, "SIGN_IN_PROVIDER_REQUIRED"); len(b) == 0 {
				t.Errorf("%s: empty refusal", why)
			}
			requireAdmission(t, base, token, openToAll, `{"registrationMode":"open","localSignInEnabled":true}`)
		}
		refused("no other provider")
		u := create(t, "federated", false)
		state.PermitIdentities(t, "fixture", "administrator", "staff")
		refused("nobody is linked")
		state.LinkProvider(t, "fixture", "admission-1", u.ID)
		refused("the linked user is Staff")
		promote(t, u)
		refused("the linked Administrator has an unverified address")
		apiHTTP(t, base, "PATCH", "users/"+u.ID, `{"emailVerified":true}`, token, 200, "")
		state.SetIdentityEnabled(t, u.ID, "administrator", false)
		refused("the linked Administrator is disabled")
		state.SetIdentityEnabled(t, u.ID, "administrator", true)
		state.PermitIdentities(t, "fixture", "staff")
		refused("the provider permits Staff only")
		state.PermitIdentities(t, "fixture", "administrator")
		state.SetProviderEnabled(t, "fixture", false)
		refused("the provider is disabled")
		state.SetProviderEnabled(t, "fixture", true)

		local := signInAs(t, base, "staff@admission.test", password)
		save(t, providerOnly, 200, "")
		requireAdmission(t, base, token, providerOnly, `{"registrationMode":"invitation_only","localSignInEnabled":false}`)
		authHTTP(t, base, "POST", "login", `{"email":"staff@admission.test","password":"`+password+`"}`, "", 403, "AUTH_LOCAL_SIGN_IN_DISABLED")
		authHTTP(t, base, "POST", "login", `{"email":"staff@admission.test","password":"wrong-password"}`, "", 403, "AUTH_LOCAL_SIGN_IN_DISABLED")
		authHTTP(t, base, "POST", "password/forgot", `{"email":"staff@admission.test"}`, "", 403, "AUTH_LOCAL_SIGN_IN_DISABLED")
		authHTTP(t, base, "POST", "password/reset", `{"token":"any-token","password":"`+password+`"}`, "", 403, "AUTH_LOCAL_SIGN_IN_DISABLED")
		save(t, strings.Replace(openToAll, "true", "false", 1), 200, "")
		register(t, base, "stranded@anywhere.test", 403, "AUTH_LOCAL_SIGN_IN_DISABLED")

		// Sessions opened with a password go on, so nobody loses their work.
		authHTTP(t, base, "GET", "me", "", local.AccessToken, 200, "")
		refreshed(t, base, local.RefreshToken)

		// The Administrator of the other provider can undo it.
		state.InsertProviderSession(t, "fixture", u.ID, "fixture-admission")
		federated := refreshed(t, base, "fixture-admission")
		requireIdentity(t, federated.ActiveIdentity, federated.AvailableIdentities, "administrator", "administrator")
		apiHTTP(t, base, "PUT", "settings/admission", invitationOnly, federated.AccessToken, 200, "")
		signInAs(t, base, "staff@admission.test", password)
	})
	requireAdmission(t, base, token, invitationOnly, `{"registrationMode":"invitation_only","localSignInEnabled":true}`)
}

// requireField requires that the validation failure names field alone.
func requireField(t *testing.T, body []byte, field string) {
	t.Helper()
	failure := decoded[struct{ Details []struct{ Field string } }](t, body)
	if len(failure.Details) != 1 || failure.Details[0].Field != field {
		t.Errorf("failure %s, want only field %s", body, field)
	}
}
