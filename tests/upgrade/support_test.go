package upgrade_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/google/uuid"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"grindstone/tests/support"
)

// extended is a Compose file that takes the database as every environment
// does, on a free port. Append volumes to declare more of them.
const extended = `
services:
    postgres:
        extends:
            file: ${PROJECT_ROOT}/deploy/compose/dependencies.yaml
            service: postgres
        ports: ["127.0.0.1::5432"]
volumes:
    postgres-data:
`

// setup moves the test to the project root and configures the commands and
// the server for the databases the test starts.
func setup(t *testing.T) {
	t.Helper()
	redis, err := tc.Run(t.Context(), support.Image(t, "redis"), tc.WithExposedPorts("6379/tcp"), tc.WithWaitStrategy(wait.ForLog("Ready to accept connections")))
	tc.CleanupContainer(t, redis)
	if err != nil {
		t.Fatal(err)
	}
	redisAddr, err := redis.Endpoint(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir("../..")
	for key, value := range map[string]string{
		"APP_ENV": "test", "REDIS_ADDR": redisAddr, "POSTGRES_DATA": "",
		"DB_NAME": "starter", "DB_USER": "starter", "DB_PASSWORD": databasePassword, "DB_SSLMODE": "disable",
		"JWT_SECRET":            "test-only-generated-project-upgrade-suite",
		"OUTBOX_ENCRYPTION_KEY": "6c0f3e1a9b2d4c58e7f0a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f6",
		"SEED_ADMIN_EMAIL":      adminEmail, "SEED_ADMIN_PASSWORD": adminPassword,
		"EMAIL_VERIFICATION_ENABLED": "true",
		"AUTH_THROTTLE_LOGIN":        "1000/1m",
	} {
		t.Setenv(key, value)
	}
}

// installation is a Compose project of its own with one database.
type installation struct{ project, file string }

// newInstallation prepares a project from the Compose file body and removes
// its containers and volumes when t ends. It starts nothing.
func newInstallation(t *testing.T, body string) installation {
	t.Helper()
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	i := installation{
		project: "upgrade-" + uuid.NewString()[:8],
		file:    filepath.Join(t.TempDir(), "compose.yaml"),
	}
	body = strings.ReplaceAll(body, "${PROJECT_ROOT}", root)
	if err := os.WriteFile(i.file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// t's context has ended and its environment may be restored.
		cmd := exec.Command("docker", "compose", "-p", i.project, "-f", i.file, "down", "--volumes")
		cmd.Env = append(os.Environ(), "DB_PASSWORD="+databasePassword)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("remove %s: %v\n%s", i.project, err, out)
		}
		// Compose leaves the volume that db-restore created. Without --force,
		// the command fails when a test never restored into it.
		_ = exec.Command("docker", "volume", "rm", i.project+"_postgres-data").Run()
	})
	return i
}

func (i installation) compose(t *testing.T, want bool, args ...string) string {
	t.Helper()
	return run(t, want, "docker", append([]string{"compose", "-p", i.project, "-f", i.file}, args...)...)
}

// up starts the database and points the commands and the server at it.
func (i installation) up(t *testing.T) {
	t.Helper()
	i.compose(t, true, "up", "-d", "--wait")
	// Docker chooses another port at each start.
	t.Setenv("DB_ADDR", strings.TrimSpace(i.compose(t, true, "port", "postgres", "5432")))
}

// volume returns the unnamed volume that holds the database.
func (i installation) volume(t *testing.T) string {
	t.Helper()
	id := strings.TrimSpace(i.compose(t, true, "ps", "-aq", "postgres"))
	name := strings.TrimSpace(run(t, true, "docker", "inspect", "-f", "{{range .Mounts}}{{.Name}}{{end}}", id))
	if name == "" {
		t.Fatal("the database has no volume")
	}
	return name
}

// schema returns the definition of every stored object.
func (i installation) schema(t *testing.T) string {
	t.Helper()
	out := i.compose(t, true, "exec", "-T", "postgres", "pg_dump", "-U", "starter", "--schema-only", "starter")
	if !strings.Contains(out, "CREATE TABLE public.outbox_events") {
		t.Fatalf("no schema in:\n%s", out)
	}
	var lines strings.Builder
	for line := range strings.Lines(out) {
		// pg_dump writes a random key into these two lines.
		if !strings.HasPrefix(line, `\restrict `) && !strings.HasPrefix(line, `\unrestrict `) {
			lines.WriteString(line)
		}
	}
	return lines.String()
}

// fingerprint returns a checksum of every file in volume with its owner, mode
// and modification time.
func fingerprint(t *testing.T, volume string) string {
	t.Helper()
	return run(t, true, "docker", "run", "--rm", "--mount", "type=volume,source="+volume+",target=/data,readonly",
		"--entrypoint", "sh", "postgres:16-alpine", "-c",
		"cd /data && { find . | sort | xargs stat -c '%n %u %a %Y %s'; find . -type f | sort | xargs sha256sum; } | sha256sum")
}

// dataDirectory returns an empty host directory for a database. The server
// owns the files it writes there, so a container has to remove them.
func dataDirectory(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	image := support.Image(t, "postgres")
	t.Cleanup(func() {
		out, err := exec.Command("docker", "run", "--rm", "--mount", "type=bind,source="+dir+",target=/data",
			"--entrypoint", "find", image, "/data", "-mindepth", "1", "-delete").CombinedOutput()
		if err != nil {
			t.Errorf("empty %s: %v\n%s", dir, err, out)
		}
	})
	return dir
}

func copyBackup(t *testing.T, backup string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "backup")
	if err := os.CopyFS(dir, os.DirFS(backup)); err != nil {
		t.Fatal(err)
	}
	return dir
}

// api is a running server without background workers, so mail stays pending.
type api struct {
	addr string
	cmd  *exec.Cmd
	logs *bytes.Buffer
}

// startAPI builds and starts the server and waits until it reaches the
// database.
func startAPI(t *testing.T) *api {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "server.exe")
	run(t, true, "go", "build", "-o", binary, "./cmd/server")
	a := &api{addr: freeAddr(t), cmd: exec.Command(binary, "api"), logs: &bytes.Buffer{}}
	a.cmd.Env = append(os.Environ(), "HTTP_ADDR="+a.addr)
	a.cmd.Stdout, a.cmd.Stderr = a.logs, a.logs
	if err := a.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.stop)
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		res, err := http.Get("http://" + a.addr + "/readyz")
		if err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return a
			}
		}
		if time.Now().After(deadline) {
			a.stop()
			t.Fatalf("server did not become ready: %v\n%s", err, a.logs)
		}
	}
}

// stop ends the server with SIGTERM, or a kill when it ignores that. It does
// nothing the second time.
func (a *api) stop() {
	if a.cmd.ProcessState != nil {
		return
	}
	kill := time.AfterFunc(10*time.Second, func() { _ = a.cmd.Process.Kill() })
	defer kill.Stop()
	_ = a.cmd.Process.Signal(syscall.SIGTERM)
	_ = a.cmd.Wait() // The tests read what the server did, not its exit.
}

// post calls an authentication operation, requires the status want and
// returns the response body.
func (a *api) post(t *testing.T, operation, body string, want int) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+a.addr+"/api/v1/auth/"+operation, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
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
		t.Fatalf("%s = %d, want %d: %s", operation, res.StatusCode, want, got)
	}
	return got
}

// login signs in and returns the ID of the account.
func (a *api) login(t *testing.T, email, password string) string {
	t.Helper()
	var login struct{ User struct{ ID string } }
	if err := json.Unmarshal(a.post(t, "login", `{"email":"`+email+`","password":"`+password+`"}`, 200), &login); err != nil {
		t.Fatal(err)
	}
	return login.User.ID
}

// run executes a command, whose success must match want, and returns its
// output.
func run(t *testing.T, want bool, name string, args ...string) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), name, args...).CombinedOutput()
	if (err == nil) != want {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return string(out)
}

func requireText(t *testing.T, out, want string) {
	t.Helper()
	if !strings.Contains(out, want) {
		t.Errorf("output does not say %q:\n%s", want, out)
	}
}

// requireNoSecrets fails when out holds a password or the digest of one.
func requireNoSecrets(t *testing.T, out string) {
	t.Helper()
	for _, secret := range []string{databasePassword, "SCRAM-SHA-256", "$argon2id$"} {
		if strings.Contains(out, secret) {
			t.Errorf("output contains %q:\n%s", secret, out)
		}
	}
}

func requireAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("%s exists after a refused command: %v", path, err)
	}
}

func requireEmpty(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("%s holds %v after a failed restore, want nothing", dir, entries)
	}
}

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}
