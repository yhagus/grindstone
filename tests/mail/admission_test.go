package mail_test

import (
	"reflect"
	"testing"

	"grindstone/tests/support"
)

// testAdmissionOutage takes the SMTP server away from an installation that
// visitors can join. The mode stays, and so does the proof of the address: an
// outage must not admit anybody unverified.
func testAdmissionOutage(t *testing.T, s *suite) {
	api := start(t, s.binary, "api")
	api.waitHealthy(t)
	administrator := support.SignIn(t, "http://"+api.addr, "admin@acme.internal", "test-admin-secret")
	// Nothing listens at this address.
	cut := "SMTP_ADDR=" + freeAddr(t)
	offline := start(t, s.binary, "api", cut)
	offline.waitHealthy(t)
	start(t, s.binary, "worker", cut)
	// The other groups register freely.
	defer support.OpenRegistration(t, "http://"+api.addr, "admin@acme.internal", "test-admin-secret")

	for _, saved := range []support.Admission{
		{RegistrationMode: "open", ApprovedDomains: []string{}, LocalSignInEnabled: true},
		{RegistrationMode: "approved_domains", ApprovedDomains: []string{"example.test"}, LocalSignInEnabled: true},
	} {
		t.Run(saved.RegistrationMode, func(t *testing.T) {
			administrator.Call(t, "PUT", "settings/admission", saved, 200, nil)

			addr := newAddress()
			id := s.register(t, offline, addr, "Ada")
			s.waitRow(t, id, func(r row) bool { return r.Attempts == 1 && r.State == "pending" && r.LastError == "send_failed" })
			call(t, "POST", offline.auth()+"/login", `{"email":"`+addr+`","password":"`+accountPassword+`"}`, 403, "AUTH_EMAIL_NOT_VERIFIED", nil)

			var kept support.Admission
			support.Client{Base: "http://" + offline.addr, Token: administrator.Token}.Call(t, "GET", "settings/admission", nil, 200, &kept)
			if !reflect.DeepEqual(kept, saved) {
				t.Errorf("settings during the outage = %+v, want %+v", kept, saved)
			}
			var public struct{ RegistrationMode string }
			call(t, "GET", offline.auth()+"/admission", "", 200, "", &public)
			if public.RegistrationMode != saved.RegistrationMode {
				t.Errorf("visitors see mode %q, want %q", public.RegistrationMode, saved.RegistrationMode)
			}
		})
	}
}
