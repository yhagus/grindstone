package support

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// OpenRegistration lets visitors of the API at base, such as
// "http://127.0.0.1:8000", create accounts. An installation admits by
// invitation only until an Administrator changes that, so it signs in with
// email and password, saves the setting and signs out. The API needs
// MAIL_MODE=smtp.
func OpenRegistration(t *testing.T, base, email, password string) {
	t.Helper()
	call := func(method, path, token string, body any, want int) []byte {
		t.Helper()
		sent, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequestWithContext(t.Context(), method, base+"/api/v1/"+path, strings.NewReader(string(sent)))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		got, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != want {
			t.Fatalf("open registration: %s %s = %d %s, want %d", method, path, res.StatusCode, got, want)
		}
		return got
	}
	var login struct{ AccessToken string }
	if err := json.Unmarshal(call("POST", "auth/login", "", map[string]string{"email": email, "password": password}, 200), &login); err != nil {
		t.Fatal(err)
	}
	call("PUT", "settings/admission", login.AccessToken,
		map[string]any{"registrationMode": "open", "approvedDomains": []string{}, "localSignInEnabled": true}, 200)
	call("POST", "auth/logout", login.AccessToken, map[string]string{}, 204)
}
