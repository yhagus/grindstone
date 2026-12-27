package migration_test

import (
	"fmt"
	"os/exec"
	"testing"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// testLockOrder lets two changes that need the same rows meet in the middle.
// A third transaction holds a row until both wait, so the outcome does not
// depend on timing. Changes that lock in different orders deadlock: PostgreSQL
// aborts one, which then answers 500.
func testLockOrder(t *testing.T) {
	addr, _, _ := startServer(t, append([]string{"MAIL_MODE=local", "SMTP_ADDR="}, generousLimits...)...)
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	a := identityAdmin{base: "http://" + addr, state: support.OpenState(t, cfg)}
	admin, _ := a.state.Role(t, "admin")
	a.adminRole = admin.ID
	seeded := signInAs(t, a.base, "admin@example.test", adminPassword)
	a.token = seeded.AccessToken

	request := func(method, path, body, token string, want int) func() error {
		return func() error {
			status, _, err := tryHTTP(t.Context(), a.base, method, path, body, token)
			if err == nil && status != want {
				err = fmt.Errorf("%s %s = %d, want %d", method, path, status, want)
			}
			return err
		}
	}
	seed := func() error {
		if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
			return fmt.Errorf("seed: %w\n%s", err, out)
		}
		return nil
	}
	// meet starts first, then second, while the row with id is held.
	meet := func(t *testing.T, table, id string, first, second func() error) {
		t.Helper()
		release := a.state.HoldRow(t, table, id)
		results := make(chan error, 2)
		for i, change := range []func() error{first, second} {
			go func() { results <- change() }()
			a.state.AwaitBlocked(t, i+1)
		}
		release()
		for range 2 {
			if err := <-results; err != nil {
				t.Error(err)
			}
		}
	}
	const rounds = 3

	for round := range rounds {
		// Each issuer replaces an invitation of their own, which their deletion
		// has to change as well.
		issuer := func(t *testing.T, name string) (id, token, invitationID, body string) {
			t.Helper()
			name = fmt.Sprintf("%s%d", name, round)
			u := a.create(t, name, a.adminRole)
			token = a.signIn(t, name).AccessToken
			body = `{"email":"` + name + `@invited.test"}`
			b, _ := apiHTTP(t, a.base, "POST", "invitations", body, token, 201, "")
			return u.ID, token, decoded[issued](t, b).Invitation.ID, body
		}
		t.Run("an invitation, then the deletion of its issuer", func(t *testing.T) {
			id, token, invitationID, body := issuer(t, "issuing")
			meet(t, "invitations", invitationID,
				request("POST", "invitations", body, token, 201), request("DELETE", "users/"+id, "", a.token, 204))
		})
		t.Run("the deletion of an issuer, then their invitation", func(t *testing.T) {
			id, token, invitationID, body := issuer(t, "deleted")
			meet(t, "invitations", invitationID,
				request("DELETE", "users/"+id, "", a.token, 204), request("POST", "invitations", body, token, 401))
		})
		t.Run("a role assignment, then the seed", func(t *testing.T) {
			assign := request("PATCH", "users/"+seeded.User.ID, `{"roleIds":["`+a.adminRole+`"]}`, a.token, 200)
			meet(t, "users", seeded.User.ID, assign, seed)
		})
		t.Run("a role assignment, then a first grant", func(t *testing.T) {
			b, _ := apiHTTP(t, a.base, "POST", "roles", fmt.Sprintf(`{"name":"assigned%d","permissions":[]}`, round), a.token, 201, "")
			role := decoded[account](t, b).ID
			u := a.create(t, fmt.Sprintf("assigned%d", round), role)
			meet(t, "users", u.ID,
				request("PATCH", "users/"+u.ID, `{"roleIds":["`+role+`"]}`, a.token, 200),
				request("PATCH", "roles/"+role, `{"permissions":["users:read"]}`, a.token, 200))
			if got, want := decoded[account](t, a.read(t, u)).held(), fmt.Sprintf("administrator[assigned%d] staff[]", round); got != want {
				t.Errorf("user holds %s, want %s", got, want)
			}
		})
		// A workspace must not get an owner who stops being eligible meanwhile.
		t.Run("the end of an owner, then a workspace for them", func(t *testing.T) {
			for name, end := range map[string]func(id string) func() error{
				"disabled": func(id string) func() error {
					return request("PUT", "users/"+id+"/identities/staff", `{"enabled":false}`, a.token, 200)
				},
				"deleted": func(id string) func() error { return request("DELETE", "users/"+id, "", a.token, 204) },
			} {
				name = fmt.Sprintf("owner-%s-%d", name, round)
				u := a.create(t, name)
				meet(t, "users", u.ID, end(u.ID), request("POST", "workspaces", workspaceBody(name, name), a.token, 409))
			}
		})
		t.Run("a new holder, then a first grant", func(t *testing.T) {
			name := fmt.Sprintf("joining%d", round)
			b, _ := apiHTTP(t, a.base, "POST", "roles", `{"name":"`+name+`","permissions":[]}`, a.token, 201, "")
			role := decoded[account](t, b).ID
			meet(t, "roles", role,
				request("POST", "users", `{"email":"`+name+`@people.test","name":"`+name+`","password":"`+managedPassword+`","roleIds":["`+role+`"]}`, a.token, 201),
				request("PATCH", "roles/"+role, `{"permissions":["users:read"]}`, a.token, 200))
			b, _ = apiHTTP(t, a.base, "GET", "users?search="+name+"%40", "", a.token, 200, "")
			if got, want := decoded[struct{ Items []account }](t, b).Items[0].held(), "administrator["+name+"] staff[]"; got != want {
				t.Errorf("user holds %s, want %s", got, want)
			}
		})
	}
}
