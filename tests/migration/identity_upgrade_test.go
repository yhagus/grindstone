package migration_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/alexedwards/argon2id"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

const (
	legacyPassword = "legacy-secret"

	legacyAdminRole   = "01930000-0000-7000-8000-0000000000a1"
	legacyUserRole    = "01930000-0000-7000-8000-0000000000a2"
	legacyAuditorRole = "01930000-0000-7000-8000-0000000000a3" // users:read
	legacyLabelRole   = "01930000-0000-7000-8000-0000000000a4" // no grants
)

// legacyAccount is an account stored before identities existed and what the
// upgrade makes of it.
type legacyAccount struct {
	name  string
	id    string
	roles []string

	identities  []string
	active      string // of its session and of a new sign-in
	permissions []string
}

var allPermissions = []string{
	"audit:export", "invitations:create", "invitations:read", "invitations:revoke",
	"roles:create", "roles:delete", "roles:read", "roles:update", "sessions:read", "sessions:revoke",
	"settings:read", "settings:update", "storage:read", "users:create", "users:delete", "users:read", "users:update",
	"workspaces:create", "workspaces:read",
}

// legacyPermissions are those that existed before the upgrade.
var legacyPermissions = []string{
	"roles:create", "roles:delete", "roles:read", "roles:update", "sessions:read",
	"sessions:revoke", "users:create", "users:delete", "users:read", "users:update",
}

var legacyAccounts = []legacyAccount{
	{name: "admin", id: "01930000-0000-7000-8000-0000000000b1", roles: []string{legacyAdminRole},
		identities: []string{"administrator"}, active: "administrator", permissions: allPermissions},
	{name: "member", id: "01930000-0000-7000-8000-0000000000b2", roles: []string{legacyUserRole},
		identities: []string{"staff"}, active: "staff", permissions: []string{}},
	{name: "both", id: "01930000-0000-7000-8000-0000000000b3", roles: []string{legacyAdminRole, legacyUserRole},
		identities: []string{"administrator", "staff"}, active: "", permissions: []string{}},
	{name: "none", id: "01930000-0000-7000-8000-0000000000b4",
		identities: []string{"staff"}, active: "staff", permissions: []string{}},
	{name: "auditor", id: "01930000-0000-7000-8000-0000000000b5", roles: []string{legacyAuditorRole},
		identities: []string{"administrator"}, active: "administrator", permissions: []string{"users:read"}},
	{name: "label", id: "01930000-0000-7000-8000-0000000000b6", roles: []string{legacyLabelRole},
		identities: []string{"staff"}, active: "staff", permissions: []string{}},
}

// TestIdentityUpgrade takes accounts stored before user identities through the
// migration, its rollback and the migration again, then signs them in.
func TestIdentityUpgrade(t *testing.T) {
	state := startUpgrade(t, "admin@legacy.test", "another-secret")
	migrate := olderMigrations(t, "00007_audit_events.sql")
	migrate("up")

	state.InsertSystemRole(t, legacyAdminRole, "admin")
	state.InsertSystemRole(t, legacyUserRole, "user")
	state.InsertRole(t, legacyAuditorRole, "auditor")
	state.InsertRole(t, legacyLabelRole, "label")
	state.ReplaceGrants(t, "admin", legacyPermissions...)
	state.ReplaceGrants(t, "auditor", "users:read")
	digest, err := argon2id.CreateHash(legacyPassword, argon2id.DefaultParams)
	if err != nil {
		t.Fatal(err)
	}
	users := map[string]support.User{}
	for _, account := range legacyAccounts {
		u := support.User{ID: account.id, Email: account.name + "@legacy.test", Name: account.name,
			PasswordDigest: digest, EmailVerified: true, RoleIDs: account.roles}
		state.InsertAccountBeforeIdentities(t, u, "legacy-session-"+account.name)
		users[account.name] = u
	}
	// A rollback has no place for a disabled identity, so these lose the roles
	// they could not use.
	suspended := support.User{ID: "01930000-0000-7000-8000-0000000000c1", Email: "suspended@legacy.test", Name: "Suspended",
		PasswordDigest: digest, EmailVerified: true, RoleIDs: []string{legacyAdminRole, legacyUserRole}}
	deactivated := support.User{ID: "01930000-0000-7000-8000-0000000000c2", Email: "deactivated@legacy.test", Name: "Deactivated",
		PasswordDigest: digest, EmailVerified: true, RoleIDs: []string{legacyAdminRole, legacyLabelRole}}
	for _, u := range []support.User{suspended, deactivated} {
		state.InsertAccountBeforeIdentities(t, u, "legacy-session-"+u.Name)
	}
	unchanged := func(when string) {
		t.Helper()
		for name, want := range users {
			if got, ok := state.User(t, want.Email); !ok || !reflect.DeepEqual(got, want) {
				t.Errorf("%s %s: stored %+v, want %+v", name, when, got, want)
			}
		}
	}

	migrate = olderMigrations(t, "00008_user_identities.sql")
	migrate("up")
	unchanged("after the upgrade")
	for _, account := range legacyAccounts {
		if got := state.Identities(t, account.id); !slices.Equal(got, account.identities) {
			t.Errorf("%s has identities %v, want %v", account.name, got, account.identities)
		}
	}

	state.SetIdentityEnabled(t, suspended.ID, "administrator", false)
	state.SetIdentityEnabled(t, deactivated.ID, "administrator", false)
	state.SetIdentityEnabled(t, deactivated.ID, "staff", false)
	migrate("down")
	unchanged("after the rollback")
	for email, want := range map[string][]string{suspended.Email: {legacyUserRole}, deactivated.Email: nil} {
		if got, _ := state.User(t, email); !slices.Equal(got.RoleIDs, want) {
			t.Errorf("%s has roles %v after the rollback, want %v", email, got.RoleIDs, want)
		}
	}

	// An installation that extended the user role keeps those permissions too.
	state.ReplaceGrants(t, "user", "users:read")
	migrate("up")
	if got := state.Identities(t, users["member"].ID); !slices.Equal(got, []string{"administrator", "staff"}) {
		t.Errorf("holder of a user role with grants has identities %v, want both", got)
	}
	migrate("down")
	unchanged("after the second rollback")
	state.ReplaceGrants(t, "user")

	for _, target := range []string{"db-migrate", "db-seed", "db-seed"} {
		if target == "db-seed" {
			// The migration grants the new permissions, so an Administrator
			// need not wait for a seed.
			if role, _ := state.Role(t, "admin"); !slices.Equal(role.Permissions, allPermissions) {
				t.Errorf("upgraded admin role grants %v, want %v", role.Permissions, allPermissions)
			}
		}
		if out, err := exec.CommandContext(t.Context(), "make", target).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", target, err, out)
		}
	}
	unchanged("after migrating and seeding twice")

	addr, _, _ := startServer(t, "AUTH_THROTTLE_LOGIN=1000/1m")
	base := "http://" + addr
	t.Run("registration becomes invitation only", func(t *testing.T) {
		administrator := signInAs(t, base, "admin@legacy.test", legacyPassword)
		requireAdmission(t, base, administrator.AccessToken, invitationOnly, `{"registrationMode":"invitation_only","localSignInEnabled":true}`)
		authHTTP(t, base, "POST", "register", `{"email":"visitor@legacy.test","password":"visitor-secret","name":"Visitor"}`, "", 403, "AUTH_REGISTRATION_CLOSED")
	})
	t.Run("an earlier account can own a workspace", func(t *testing.T) {
		administrator := signInAs(t, base, "admin@legacy.test", legacyPassword)
		b, _ := apiHTTP(t, base, "POST", "workspaces", `{"name":"Upgraded","slug":"upgraded","ownerEmail":"member@legacy.test"}`, administrator.AccessToken, 201, "")
		created := decoded[workspace](t, b)
		member := signInAs(t, base, "member@legacy.test", legacyPassword)
		b, _ = apiHTTP(t, base, "GET", "workspace-addresses/upgraded", "", member.AccessToken, 200, "")
		if got := decoded[workspace](t, b); got != created || got.OwnerID != users["member"].ID {
			t.Errorf("the owner reads %+v, want %+v", got, created)
		}
	})
	t.Run("an earlier account has preferences", func(t *testing.T) {
		a := identityAdmin{base: base}
		member := signInAs(t, base, "member@legacy.test", legacyPassword).AccessToken
		a.requirePreferences(t, member, defaultPreferences)
		a.prefer(t, member, `{"theme":"dark"}`, with(t, defaultPreferences, `{"theme":"dark"}`))
	})
	for _, account := range legacyAccounts {
		t.Run(account.name, func(t *testing.T) {
			b, _ := authHTTP(t, base, "POST", "refresh", `{"refreshToken":"legacy-session-`+account.name+`"}`, "", 200, "")
			var pair struct {
				ActiveIdentity      string
				AvailableIdentities []string
			}
			if err := json.Unmarshal(b, &pair); err != nil {
				t.Fatal(err)
			}
			if pair.ActiveIdentity != account.active || !slices.Equal(pair.AvailableIdentities, account.identities) {
				t.Errorf("session continued as %+v, want active %q of %v", pair, account.active, account.identities)
			}
			got := signInAs(t, base, account.name+"@legacy.test", legacyPassword).User
			if got.ID != account.id || got.ActiveIdentity != account.active || !slices.Equal(got.AvailableIdentities, account.identities) || !slices.Equal(got.Permissions, account.permissions) {
				t.Errorf("signed in as %+v, want %+v", got, account)
			}
		})
	}
}

// startUpgrade starts an empty database and Redis for the commands of an
// installation, whose seed creates an Administrator with email and password. It
// makes the root of the project the working directory.
func startUpgrade(t *testing.T, email, password string) *support.State {
	t.Helper()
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
		"SEED_ADMIN_EMAIL":      email, "SEED_ADMIN_PASSWORD": password,
	} {
		t.Setenv(key, value)
	}
	t.Chdir("../..")
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	return support.OpenState(t, cfg)
}

// olderMigrations returns the migrate command for the migrations up to last,
// so that later ones do not take part.
func olderMigrations(t *testing.T, last string) func(command string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(filepath.Join(dir, "configs"), os.DirFS("configs")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "migrations"), 0o755); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob("migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if filepath.Base(file) > last {
			continue
		}
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, file), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	binary := filepath.Join(dir, "migrate.exe")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "./cmd/migrate").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return func(command string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), binary, command)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("migrate %s to %s: %v\n%s", command, last, err, out)
		}
	}
}

// migrateAll applies every migration, which the server needs, and returns how to
// roll back those that come after last.
func migrateAll(t *testing.T, last string) (rollBack func()) {
	t.Helper()
	run := func(target string) {
		t.Helper()
		if out, err := exec.CommandContext(t.Context(), "make", target).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", target, err, out)
		}
	}
	run("db-migrate")
	files, err := filepath.Glob("migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	return func() {
		t.Helper()
		for _, file := range files {
			if filepath.Base(file) > last {
				run("db-rollback")
			}
		}
	}
}
