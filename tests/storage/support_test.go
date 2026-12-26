package storage_test

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"grindstone/tests/support"
)

const (
	// The form that make setup generates: 20 and 40 hexadecimal digits.
	accessKey = "7c1e94b0a35d28f6e013"
	secretKey = "e4a19d5c70b83f26a1d94e07c5b6f8023d7e91ac"

	bucket = "grindstone-files"
)

// extended is a Compose file that takes the object storage as every
// environment does, on the host port of the test.
const extended = `
services:
    rustfs:
        extends:
            file: ${PROJECT_ROOT}/deploy/compose/dependencies.yaml
            service: rustfs
        ports: ["127.0.0.1:${STORAGE_PORT}:9000"]
volumes:
    storage-data:
`

// installation is a Compose project of its own that runs only object storage.
type installation struct{ project, file string }

// start runs object storage on location, a value of STORAGE_DATA, and points
// the commands at it. The server side uses 127.0.0.1 and browsers use
// localhost, so a link signed for the wrong address is noticed. Everything is
// removed when t ends.
func start(t *testing.T, location string) installation {
	t.Helper()
	port := freePort(t)
	for key, value := range map[string]string{
		"APP_ENV": "test", "DB_PASSWORD": "test-pg-secret",
		"JWT_SECRET":            "test-only-generated-project-storage-suite",
		"OUTBOX_ENCRYPTION_KEY": "3f8e1c7a5b2d904e6f0a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f67",
		"STORAGE_ENDPOINT":      "http://127.0.0.1:" + port, "STORAGE_PUBLIC_ENDPOINT": "http://localhost:" + port,
		"STORAGE_REGION": "eu-central-1", "STORAGE_BUCKET": bucket,
		"STORAGE_ACCESS_KEY": accessKey, "STORAGE_SECRET_KEY": secretKey,
		"STORAGE_DATA": location, "STORAGE_PORT": port,
	} {
		t.Setenv(key, value)
	}
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	i := installation{project: "storage-" + uuid.NewString()[:8], file: filepath.Join(t.TempDir(), "compose.yaml")}
	body := strings.ReplaceAll(extended, "${PROJECT_ROOT}", root)
	if err := os.WriteFile(i.file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// t's context has ended by now.
		cmd := exec.Command("docker", "compose", "-p", i.project, "-f", i.file, "down", "--volumes")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("remove %s: %v\n%s", i.project, err, out)
		}
	})
	i.compose(t, "up", "-d", "--wait")
	return i
}

func (i installation) compose(t *testing.T, args ...string) string {
	t.Helper()
	return run(t, true, "docker", append([]string{"compose", "-p", i.project, "-f", i.file}, args...)...)
}

// recreate replaces the container and keeps only its data location.
func (i installation) recreate(t *testing.T) {
	t.Helper()
	before := i.compose(t, "ps", "-q", "rustfs")
	i.compose(t, "up", "-d", "--wait", "--force-recreate")
	if after := i.compose(t, "ps", "-q", "rustfs"); after == before {
		t.Fatalf("the container %s was not replaced", strings.TrimSpace(before))
	}
}

// hostDirectory returns an empty host directory that belongs to root, as
// Docker leaves one that it creates for a missing path. The server owns the
// files it writes there, so a container has to remove them.
func hostDirectory(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	inContainer := func(command string, args ...string) ([]byte, error) {
		return exec.Command("docker", append([]string{"run", "--rm", "--user", "root", "--mount", "type=bind,source=" + dir + ",target=/data",
			"--entrypoint", command, support.Image(t, "rustfs")}, args...)...).CombinedOutput()
	}
	if out, err := inContainer("chown", "root:root", "/data"); err != nil {
		t.Fatalf("give %s to root: %v\n%s", dir, err, out)
	}
	t.Cleanup(func() {
		if out, err := inContainer("find", "/data", "-mindepth", "1", "-delete"); err != nil {
			t.Errorf("empty %s: %v\n%s", dir, err, out)
		}
	})
	return dir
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

func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	_, port, err := net.SplitHostPort(l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return port
}

func requireText(t *testing.T, out, want string) {
	t.Helper()
	if !strings.Contains(out, want) {
		t.Errorf("output does not say %q:\n%s", want, out)
	}
}

// requireNoSecret fails when text holds the permanent secret key.
func requireNoSecret(t *testing.T, source, text string) {
	t.Helper()
	if strings.Contains(text, secretKey) {
		t.Errorf("%s contains the secret key", source)
	}
}
