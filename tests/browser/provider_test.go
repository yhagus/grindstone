//go:build unix

package browser_test

import (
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
	userID := createDualUser(t, "http://127.0.0.1:"+a.apiPort.number)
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
// identities, and returns the ID of the user. base is the origin of the API.
func createDualUser(t *testing.T, base string) string {
	t.Helper()
	administrator := support.SignIn(t, base, adminEmail, adminPassword)
	var roles []struct{ ID string }
	administrator.Call(t, "GET", "roles", nil, 200, &roles)
	var roleIDs []string
	for _, role := range roles {
		roleIDs = append(roleIDs, role.ID)
	}
	var user struct{ ID string }
	administrator.Call(t, "POST", "users", map[string]any{
		"email": twoProvidersEmail, "name": "Two Providers", "password": twoProvidersPassword,
		"roleIds": roleIDs, "emailVerified": true,
	}, 201, &user)
	return user.ID
}
