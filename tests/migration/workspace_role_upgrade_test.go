package migration_test

import (
	"os/exec"
	"reflect"
	"slices"
	"testing"

	"github.com/alexedwards/argon2id"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// TestWorkspaceRoleUpgrade takes a workspace from before roles of workspaces
// through the migration, its rollback and the migration again, and then uses it
// before and after the seed that adds the presets.
func TestWorkspaceRoleUpgrade(t *testing.T) {
	db := support.StartDatabase(t)
	redis, err := tc.Run(t.Context(), support.Image(t, "redis"), tc.WithExposedPorts("6379/tcp"), tc.WithWaitStrategy(wait.ForLog("Ready to accept connections")))
	tc.CleanupContainer(t, redis)
	if err != nil {
		t.Fatal(err)
	}
	redisAddr, err := redis.Endpoint(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range db.Env {
		t.Setenv(key, value)
	}
	for key, value := range map[string]string{
		"APP_ENV": "test", "REDIS_ADDR": redisAddr,
		"JWT_SECRET":            "test-only-generated-project-migration-suite",
		"OUTBOX_ENCRYPTION_KEY": "fff80767a763047985c08028be3f4c7a488a049aee555e67d098934c15933163",
		"SEED_ADMIN_EMAIL":      "admin@example.test", "SEED_ADMIN_PASSWORD": adminPassword,
	} {
		t.Setenv(key, value)
	}
	t.Chdir("../..")
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	state := support.OpenState(t, cfg)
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
	seed(t)
	if got := state.ScopedRoles(t, workspaceID); !slices.Equal(got, []string{"legacy-owner " + workspaceID + " Owner"}) {
		t.Errorf("the seed assigned %q, want Owner to the owner alone", got)
	}
	state.InsertWorkspaceInvitation(t, conferringInvitation, workspaceID, "legacy-conferred@people.test")
	state.InsertInvitationRole(t, conferringInvitation, "Admin")
	migrate("down")
	requireUnchanged("after the rollback")
	if state.HasTable(t, "access_scopes") {
		t.Error("the rollback left the scopes")
	}
	migrate("up")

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
