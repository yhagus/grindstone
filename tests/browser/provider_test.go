//go:build unix

package browser_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

const (
	twoProvidersEmail    = "two-providers@example.test"
	twoProvidersPassword = "first-password"
	// fixtureRefreshToken enters the session that the user has through the
	// provider "fixture".
	fixtureRefreshToken = "browser-fixture-session"
)

// serveTwoProviders runs the API that the static build was made for. One user
// with both identities has a password there and a session through the provider
// "fixture", which permits Staff alone.
func (a *app) serveTwoProviders(t *testing.T, g group) site {
	t.Helper()
	s := a.serveStatic(t, g)
	userID := createDualUser(t, "http://127.0.0.1:"+a.apiPort.number+"/api/v1/")
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	state := support.OpenState(t, cfg)
	state.PermitIdentities(t, "fixture", "staff")
	state.LinkProvider(t, "fixture", "browser-user", userID)
	state.InsertProviderSession(t, "fixture", userID, fixtureRefreshToken)
	t.Setenv("E2E_TWO_PROVIDERS_EMAIL", twoProvidersEmail)
	t.Setenv("E2E_TWO_PROVIDERS_PASSWORD", twoProvidersPassword)
	t.Setenv("E2E_FIXTURE_REFRESH_TOKEN", fixtureRefreshToken)
	return s
}

// createDualUser gives a new user every role, and with them both
// identities, and returns the ID of the user.
func createDualUser(t *testing.T, api string) string {
	t.Helper()
	var token string
	call := func(method, path string, body, reply any) {
		t.Helper()
		sent, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequestWithContext(t.Context(), method, api+path, bytes.NewReader(sent))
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
		if res.StatusCode >= 300 {
			t.Fatalf("%s %s: %s", method, path, res.Status)
		}
		if err := json.NewDecoder(res.Body).Decode(reply); err != nil {
			t.Fatal(err)
		}
	}
	var login struct{ AccessToken string }
	call("POST", "auth/login", map[string]string{"email": adminEmail, "password": adminPassword}, &login)
	token = login.AccessToken
	var roles []struct{ ID string }
	call("GET", "roles", nil, &roles)
	var roleIDs []string
	for _, role := range roles {
		roleIDs = append(roleIDs, role.ID)
	}
	var user struct{ ID string }
	call("POST", "users", map[string]any{
		"email": twoProvidersEmail, "name": "Two Providers", "password": twoProvidersPassword,
		"roleIds": roleIDs, "emailVerified": true,
	}, &user)
	return user.ID
}
