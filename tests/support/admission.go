package support

import "testing"

// Admission is the policy of an installation as the API exchanges it.
type Admission struct {
	RegistrationMode   string   `json:"registrationMode"`
	ApprovedDomains    []string `json:"approvedDomains"`
	LocalSignInEnabled bool     `json:"localSignInEnabled"`
}

// OpenRegistration lets visitors of the API at base, such as
// "http://127.0.0.1:8000", create accounts. An installation admits by
// invitation only until an Administrator changes that, so it signs in with
// email and password, saves the setting and signs out. The API needs
// MAIL_MODE=smtp.
func OpenRegistration(t *testing.T, base, email, password string) {
	t.Helper()
	administrator := SignIn(t, base, email, password)
	administrator.Call(t, "PUT", "settings/admission", Admission{RegistrationMode: "open", ApprovedDomains: []string{}, LocalSignInEnabled: true}, 200, nil)
	administrator.Call(t, "POST", "auth/logout", nil, 204, nil)
}
