package migration_test

import (
	"os/exec"
	"reflect"
	"slices"
	"testing"

	"github.com/alexedwards/argon2id"

	"grindstone/tests/support"
)

// TestWorkspaceRoleUpgrade takes a workspace from before roles of workspaces
// through the migration, its rollback and the migration again, and then uses it
// before and after the seed that adds the presets.
func TestWorkspaceRoleUpgrade(t *testing.T) {
	state := startUpgrade(t, "admin@example.test", adminPassword)
	olderMigrations(t, "00012_workspace_invitations.sql")("up")

	const workspaceID = "01930000-0000-7000-8000-0000000000c1"
	digest, err := argon2id.CreateHash(managedPassword, argon2id.DefaultParams)
	if err != nil {
		t.Fatal(err)
	}
	owner := support.User{ID: "01930000-0000-7000-8000-0000000000b1", Email: "legacy-owner@people.test", Name: "legacy-owner", PasswordDigest: digest, EmailVerified: true}
	member := support.User{ID: "01930000-0000-7000-8000-0000000000b2", Email: "legacy-member@people.test", Name: "legacy-member", PasswordDigest: digest, EmailVerified: true}
	state.InsertUser(t, owner)
	state.InsertUser(t, member)
	state.InsertRole(t, legacyLabelRole, "label")
	state.ReplaceGrants(t, "label", "users:read", "workspaces:create")
	state.InsertWorkspace(t, workspaceID, "legacy", owner.ID)
	state.AddMember(t, workspaceID, member.ID)
	invited := support.User{ID: "01930000-0000-7000-8000-0000000000b3", Email: "legacy-invited@people.test", Name: "legacy-invited", PasswordDigest: digest, EmailVerified: true}
	state.InsertUser(t, invited)
	const openInvitation, conferringInvitation = "01930000-0000-7000-8000-0000000000d1", "01930000-0000-7000-8000-0000000000d2"
	state.InsertWorkspaceInvitation(t, openInvitation, workspaceID, invited.Email)

	migrate := olderMigrations(t, "00013_workspace_roles.sql")
	requireUnchanged := func(when string) {
		t.Helper()
		if got, _ := state.Role(t, "label"); got.ID != legacyLabelRole || !slices.Equal(got.Permissions, []string{"users:read", "workspaces:create"}) {
			t.Errorf("%s the role label is %+v, want its two grants", when, got)
		}
		for _, u := range []support.User{owner, member} {
			if got, _ := state.User(t, u.Email); !reflect.DeepEqual(got, u) {
				t.Errorf("%s the account is %+v, want %+v", when, got, u)
			}
		}
		if got := state.WorkspaceRows(t); got != (support.WorkspaceRows{Workspaces: 1, Memberships: 2, Slugs: 1}) {
			t.Errorf("%s the records are %+v, want the workspace with two members", when, got)
		}
	}
	migrate("up")
	requireUnchanged("after the upgrade")

	seed := func(t *testing.T) {
		t.Helper()
		if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
			t.Fatalf("seed: %v\n%s", err, out)
		}
	}
	// A rollback with roles of the workspace in use leaves the installation alone.
	ownerRole := support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e1", Name: "Owner", Preset: "owner", Permissions: []string{"workspace.update"}}
	state.InsertWorkspaceRole(t, workspaceID, ownerRole)
	state.InsertWorkspaceRole(t, workspaceID, support.StoredRole{ID: "01930000-0000-7000-8000-0000000000e2", Name: "Admin", Preset: "admin"})
	state.AssignRole(t, workspaceID, workspaceID, owner.ID, ownerRole.ID)
	state.InsertWorkspaceInvitation(t, conferringInvitation, workspaceID, "legacy-conferred@people.test")
	state.InsertInvitationRole(t, conferringInvitation, "Admin")
	migrate("down")
	requireUnchanged("after the rollback")
	if state.HasTable(t, "access_scopes") {
		t.Error("the rollback left the scopes")
	}
	migrate("up")
	// The server needs the later migrations too.
	if out, err := exec.CommandContext(t.Context(), "make", "db-migrate").CombinedOutput(); err != nil {
		t.Fatalf("migrate: %v\n%s", err, out)
	}

	addr, _, _ := startServer(t, generousLimits...)
	a := identityAdmin{base: "http://" + addr, state: state}
	s := team{identityAdmin: a, owner: a.signIn(t, "legacy-owner").AccessToken}
	b, _ := apiHTTP(t, a.base, "GET", "workspaces/"+workspaceID, "", s.owner, 200, "")
	s.w = decoded[workspace](t, b)
	rename := func(t *testing.T, name string, status int, code string) {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "PATCH", "workspaces/"+workspaceID, changeBody(s.w, `"name":"`+name+`"`), s.owner, status, code)
		if status == 200 {
			s.w = decoded[workspace](t, b)
		}
	}

	t.Run("before the seed", func(t *testing.T) {
		if got := s.roles(t); len(got) != 0 {
			t.Errorf("roles = %+v, want none", got)
		}
		s.requireHeld(t)
		rename(t, "Too early", 403, "AUTH_FORBIDDEN")
	})
	custom := s.role(t, "Guest", all("membership.invite")...)
	t.Run("after the seed", func(t *testing.T) {
		seed(t)
		roles := s.roles(t)
		if len(roles) != 4 || roles["Owner"].Preset != "owner" || roles["Admin"].Preset != "admin" || roles["Member"].Preset != "member" {
			t.Errorf("roles = %+v, want the presets Owner, Admin and Member beside Guest", roles)
		}
		requireGrants(t, roles["Owner"], ownerGrants)
		s.requireRole(t, custom)
		s.requireHeld(t, "legacy-owner "+workspaceID+" Owner")
		rename(t, "Seeded", 200, "")
	})
	t.Run("invitations from before", func(t *testing.T) {
		list := s.invitations(t)
		if len(list) != 2 {
			t.Fatalf("invitations = %+v, want both", list)
		}
		for _, i := range list {
			if i.Status != "open" || len(i.Assignments) != 0 {
				t.Errorf("the invitation is %+v, want it open without roles", i)
			}
		}
		token := a.signIn(t, "legacy-invited").AccessToken
		a.accept(t, token, openInvitation, 200, "")
		s.requireHeld(t, "legacy-owner "+workspaceID+" Owner")
		apiHTTP(t, a.base, "GET", s.path("roles"), "", token, 403, "AUTH_FORBIDDEN")
	})
	t.Run("a second seed", func(t *testing.T) {
		roles := s.roles(t)
		s.edit(t, s.owner, roles["Owner"], `"name":"Boss"`, 200, "")
		s.edit(t, s.owner, roles["Admin"], `"grants":[]`, 200, "")
		apiHTTP(t, a.base, "DELETE", s.path("roles/"+roles["Member"].ID), "", s.owner, 204, "")
		s.replace(t, s.owner, workspaceID, owner.ID, []workspaceRole{custom}, []workspaceRole{roles["Owner"]}, 200, "")
		customized := s.roles(t)
		seed(t)
		if got := s.roles(t); !reflect.DeepEqual(got, customized) {
			t.Errorf("after the seed the roles are %+v, want %+v", got, customized)
		}
		s.requireHeld(t, "legacy-owner "+workspaceID+" Guest")
	})
}
