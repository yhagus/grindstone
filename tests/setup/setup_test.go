// Package setup_test prepares an installation with `make setup` and starts it
// from the environment file that command wrote.
package setup_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/joho/godotenv"
)

// secrets lists what setup generates, with the form of each value.
var secrets = map[string]*regexp.Regexp{
	"JWT_SECRET":            regexp.MustCompile(`^[0-9a-f]{64}$`),
	"OUTBOX_ENCRYPTION_KEY": regexp.MustCompile(`^[0-9a-f]{64}$`),
	"DB_PASSWORD":           regexp.MustCompile(`^[0-9a-f]{64}$`),
	"SEED_ADMIN_PASSWORD":   regexp.MustCompile(`^[0-9a-f]{64}$`),
	"STORAGE_ACCESS_KEY":    regexp.MustCompile(`^[0-9a-f]{20}$`),
	"STORAGE_SECRET_KEY":    regexp.MustCompile(`^[0-9a-f]{40}$`),
}

// validSecrets are an operator's own values for every required secret.
const validSecrets = `JWT_SECRET=operator-signing-key-1f0c8b7a6d5e4f3c
OUTBOX_ENCRYPTION_KEY=6c0f3e1a9b2d4c58e7f0a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f6
DB_PASSWORD=operator-database-pw
SEED_ADMIN_PASSWORD=operator-admin-pw
SEED_ADMIN_EMAIL=ada@acme.io
STORAGE_ACCESS_KEY=operator-access
STORAGE_SECRET_KEY=operator-storage-pw
`

func TestSetupFillsMissingSecrets(t *testing.T) {
	t.Chdir(copyProject(t))
	out := setup(t, true)

	values := environment(t)
	written := readFile(t, ".env")
	restored := written
	var generated []string
	for key, form := range secrets {
		value := values[key]
		if !form.MatchString(value) {
			t.Errorf("%s does not match %s", key, form)
		}
		if slices.Contains(generated, value) {
			t.Errorf("%s repeats another secret", key)
		}
		generated = append(generated, value)
		restored = strings.Replace(restored, key+"="+value, key+"=PLACEHOLDER", 1)
		if !strings.Contains(out, key) {
			t.Errorf("setup does not name %s, which it generated: %s", key, out)
		}
	}
	requireRedacted(t, out, generated...)
	example := regexp.MustCompile(`(?m)=replace-me.*$`).ReplaceAllString(readFile(t, ".env.example"), "=PLACEHOLDER")
	if restored != example {
		t.Errorf("setup changed more than the secrets of .env.example:\n%s", restored)
	}
	requirePrivate(t)

	// The same file starts a local deployment, so the rules of one accept it.
	for _, mode := range []string{"development", "production"} {
		t.Setenv("APP_ENV", mode)
		setup(t, true)
		if readFile(t, ".env") != written {
			t.Errorf("a second run for %s changed .env", mode)
		}
	}
}

func TestSetupPreservesOperatorSettings(t *testing.T) {
	t.Chdir(copyProject(t))
	const jwt, outbox = "operator-signing-key-1f0c8b7a6d5e4f3c", "6c0f3e1a9b2d4c58e7f0a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f6"
	// Every way of writing a line that the server reads, an unknown setting
	// and no newline at the end.
	writeFile(t, ".env", "# Ours\r\nexport JWT_SECRET='"+jwt+"' # signing\r\n\n"+
		"OUTBOX_ENCRYPTION_KEY=\""+outbox+"\"\nDB_PASSWORD=\"\" # generated\n  SEED_ADMIN_PASSWORD = replace-me-later\n"+
		"SEED_ADMIN_EMAIL=ada@acme.io\nCOMPOSE_PROJECT_NAME=ours\nTHROTTLE_LIMIT=7")
	out := setup(t, true)

	values := environment(t)
	want := "# Ours\r\nexport JWT_SECRET='" + jwt + "' # signing\r\n\n" +
		"OUTBOX_ENCRYPTION_KEY=\"" + outbox + "\"\nDB_PASSWORD=" + values["DB_PASSWORD"] + " # generated\n  SEED_ADMIN_PASSWORD =" + values["SEED_ADMIN_PASSWORD"] + "\n" +
		"SEED_ADMIN_EMAIL=ada@acme.io\nCOMPOSE_PROJECT_NAME=ours\nTHROTTLE_LIMIT=7\n" +
		"STORAGE_ACCESS_KEY=" + values["STORAGE_ACCESS_KEY"] + "\nSTORAGE_SECRET_KEY=" + values["STORAGE_SECRET_KEY"] + "\n"
	if got := readFile(t, ".env"); got != want {
		t.Errorf(".env =\n%q\nwant\n%q", got, want)
	}
	for _, key := range []string{"DB_PASSWORD", "SEED_ADMIN_PASSWORD", "STORAGE_ACCESS_KEY", "STORAGE_SECRET_KEY"} {
		if !secrets[key].MatchString(values[key]) {
			t.Errorf("%s was not generated", key)
		}
	}
	requireRedacted(t, out, jwt, outbox, values["DB_PASSWORD"], values["STORAGE_SECRET_KEY"])
	requirePrivate(t)
}

func TestSetupValidatesSettings(t *testing.T) {
	t.Chdir(copyProject(t))
	const deployed = validSecrets + `DEPLOY_DEPENDENCIES=external
DB_ADDR=db.acme.io:5432
DB_SSLMODE=verify-full
WEB_APP_URL=https://app.acme.io
CORS_ORIGINS=https://app.acme.io
SMTP_ADDR=smtp.acme.io:587
MAIL_FROM=Acme <no-reply@acme.io>
STORAGE_ENDPOINT=https://s3.acme.io
STORAGE_PUBLIC_ENDPOINT=https://s3.acme.io
`
	tests := []struct {
		name, appEnv, settings string
		// want is part of the diagnostic, empty for valid settings.
		want string
	}{
		{"development defaults", "development", validSecrets, ""},
		{"deployment", "production", deployed, ""},
		{"local deployment without a mail server", "production", deployed + "MAIL_MODE=local\nSMTP_ADDR=\nMAIL_FROM=Starter <no-reply@example.test>\nSEED_ADMIN_EMAIL=admin@example.test\nWEB_APP_URL=http://localhost:8000\nSTORAGE_PUBLIC_ENDPOINT=http://localhost:9000\n", ""},
		{"local deployment on its own address", "production", deployed + "MAIL_MODE=local\nWEB_APP_URL=http://localhost:8000\nCORS_ORIGINS=http://localhost:8000\n", ""},
		{"local deployment that trusts another local page", "production", deployed + "MAIL_MODE=local\nWEB_APP_URL=http://localhost:8000\nCORS_ORIGINS=http://localhost:3000\n", "CORS_ORIGINS must list deployed origins"},
		{"deployment that kept the local origin", "production", deployed + "MAIL_MODE=local\nCORS_ORIGINS=http://localhost:8000\n", "CORS_ORIGINS must list deployed origins"},
		{"deployment on another local port", "production", validSecrets + "MAIL_MODE=local\nWEB_PORT=8080\nSTORAGE_PORT=9001\n", ""},
		{"local dependencies whatever the addresses say", "production", validSecrets + "MAIL_MODE=local\nDB_ADDR=db.acme.io:5432\nDB_SSLMODE=disable\n", ""},
		{"unknown dependencies", "production", deployed + "DEPLOY_DEPENDENCIES=remote\n", "DEPLOY_DEPENDENCIES must be local or external"},
		{"production with development defaults", "production", validSecrets, "WEB_APP_URL must name the deployed frontend"},
		{"production without database encryption", "production", deployed + "DB_SSLMODE=disable\n", "DB_SSLMODE must encrypt"},
		{"production with an undeclared database of that name", "production", deployed + "DB_ADDR=postgres:5432\nDB_SSLMODE=disable\n", "DB_SSLMODE must encrypt"},
		{"production that calls its own database bundled", "production", deployed + "DB_BUNDLED=true\nDB_ADDR=postgres:5432\nDB_SSLMODE=disable\n", "DB_SSLMODE must encrypt"},
		{"production on a local address", "production", deployed + "WEB_APP_URL=http://localhost:8000\n", "WEB_APP_URL must name the deployed frontend"},
		{"production with local file links", "production", deployed + "STORAGE_PUBLIC_ENDPOINT=http://localhost:9000\n", "STORAGE_PUBLIC_ENDPOINT must be reachable"},
		{"weak signing key", "development", validSecrets + "JWT_SECRET=short-pw\n", "JWT_SECRET requires at least 32 random bytes"},
		{"placeholder of the operator's own", "development", validSecrets + "DB_PASSWORD=changeme-please\n", "DB_PASSWORD requires a non-default password"},
		{"weak administrator password", "development", validSecrets + "SEED_ADMIN_PASSWORD=short-1\n", "SEED_ADMIN_PASSWORD requires"},
		{"unknown mail mode", "development", validSecrets + "MAIL_MODE=off\n", "MAIL_MODE must be smtp or local"},
		{"missing mail server", "development", validSecrets + "SMTP_ADDR=\n", "set MAIL_MODE=local"},
		{"storage address without a scheme", "development", validSecrets + "STORAGE_ENDPOINT=rustfs:9000\n", "STORAGE_ENDPOINT must be an http or https URL"},
		{"unusable bucket name", "development", validSecrets + "STORAGE_BUCKET=Our Files\n", "STORAGE_BUCKET must"},
		{"default storage credentials", "development", validSecrets + "STORAGE_SECRET_KEY=rustfsadmin\n", "STORAGE_SECRET_KEY requires"},
		{"timesheet without a row", "development", validSecrets + "TIMESHEET_MAX_ROWS=0\n", "TIMESHEET_MAX_ROWS must be a whole number from 1 to 100000"},
		{"timesheets that never expire", "development", validSecrets + "TIMESHEET_EXPORT_TTL=never\n", "TIMESHEET_EXPORT_TTL must be a positive whole-second duration"},
		{"file limit of nothing", "development", validSecrets + "STORAGE_MAX_FILE_MB=0\n", "STORAGE_MAX_FILE_MB must be a whole number from 1 to 5000"},
		{"file limit above one request", "development", validSecrets + "STORAGE_MAX_FILE_MB=5001\n", "STORAGE_MAX_FILE_MB must be a whole number from 1 to 5000"},
		{"file quota with a unit", "development", validSecrets + "STORAGE_WORKSPACE_QUOTA_MB=10GB\n", "STORAGE_WORKSPACE_QUOTA_MB must be a whole number"},
		{"largest limits and one type", "development", validSecrets + "STORAGE_MAX_FILE_MB=5000\nSTORAGE_WORKSPACE_QUOTA_MB=1000000000\nSTORAGE_ALLOWED_TYPES=text/plain\nSTORAGE_UPLOAD_EXPIRY=24h\nSTORAGE_CLEANUP_INTERVAL=1s\n", ""},
		{"every kind of image", "development", validSecrets + "STORAGE_ALLOWED_TYPES=image/*\n", "STORAGE_ALLOWED_TYPES must list exact media types"},
		{"no file type", "development", validSecrets + "STORAGE_ALLOWED_TYPES=\n", "STORAGE_ALLOWED_TYPES must list exact media types"},
		{"upload that lasts too long", "development", validSecrets + "STORAGE_UPLOAD_EXPIRY=25h\n", "STORAGE_UPLOAD_EXPIRY must be a whole-second duration from 1s to 24h"},
		{"reminders without a pause", "development", validSecrets + "REMINDER_DISPATCH_INTERVAL=0s\n", "REMINDER_DISPATCH_INTERVAL must be a whole-second duration from 1s to 1h"},
		{"schedules without a pause", "development", validSecrets + "RECURRENCE_DISPATCH_INTERVAL=0s\n", "RECURRENCE_DISPATCH_INTERVAL must be a whole-second duration from 1s to 1h"},
		{"cleanup without a pause", "development", validSecrets + "STORAGE_CLEANUP_INTERVAL=0s\n", "STORAGE_CLEANUP_INTERVAL must be a whole-second duration from 1s to 24h"},
		{"unknown environment", "staging", validSecrets, "APP_ENV must be development or production"},
		{"unreadable syntax", "development", validSecrets + "JWT SECRET! operator-pw\n", "cannot read .env"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writeFile(t, ".env", tt.settings)
			t.Setenv("APP_ENV", tt.appEnv)
			out := setup(t, tt.want == "")
			if !strings.Contains(out, tt.want) {
				t.Errorf("setup does not explain %q: %s", tt.want, out)
			}
			requireRedacted(t, out, "operator-", "changeme-please", "short-pw", "short-1", "rustfsadmin")
			if readFile(t, ".env") != tt.settings {
				t.Error("setup changed complete settings")
			}
		})
	}
}

// The operator needs Docker and make, not Go.
func TestSetupWithoutGo(t *testing.T) {
	t.Chdir(copyProject(t))
	tools := t.TempDir()
	for _, name := range []string{"docker", "make", "sh", "id"} {
		path, err := exec.LookPath(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(path, filepath.Join(tools, name)); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", tools)
	setup(t, true)
	for key, form := range secrets {
		if !form.MatchString(environment(t)[key]) {
			t.Errorf("%s was not generated", key)
		}
	}
	requirePrivate(t)
}

// copyProject copies what setup and the database commands need, so a test
// never reads or writes the .env of this checkout.
func copyProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"api", "cmd", "configs", "deploy", "internal", "migrations", "scripts"} {
		if err := os.CopyFS(filepath.Join(dir, name), os.DirFS(filepath.Join("../..", name))); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"go.mod", "go.sum", "Makefile", "Dockerfile", ".dockerignore", ".env.example", "compose.deploy.yaml", "compose.deploy.local.yaml"} {
		writeFile(t, filepath.Join(dir, name), readFile(t, filepath.Join("../..", name)))
	}
	return dir
}

// setup runs `make setup`, whose success must match want, and returns its
// output.
func setup(t *testing.T, want bool) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "make", "setup").CombinedOutput()
	if (err == nil) != want {
		t.Fatalf("make setup: %v\n%s", err, out)
	}
	return string(out)
}

// environment returns the settings in .env as the server reads them.
func environment(t *testing.T) map[string]string {
	t.Helper()
	values, err := godotenv.Read(".env")
	if err != nil {
		t.Fatal(err)
	}
	return values
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// requirePrivate fails when anyone but the owner can open .env.
func requirePrivate(t *testing.T) {
	t.Helper()
	info, err := os.Stat(".env")
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf(".env has mode %o, want 600", got)
	}
}

// requireRedacted fails when out contains any of the secret values.
func requireRedacted(t *testing.T, out string, values ...string) {
	t.Helper()
	for _, value := range values {
		if strings.Contains(out, value) {
			t.Errorf("output contains the secret %q:\n%s", value, out)
		}
	}
}
