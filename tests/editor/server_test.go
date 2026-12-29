package editor_test

import (
	"bytes"
	"net/http"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"

	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

const (
	adminEmail     = "admin@acme.internal"
	adminPassword  = "test-admin-secret"
	memberPassword = "test-member-secret"

	// patience is how long a test waits for something that has to happen. A tab that lost its
	// connection several times can take most of it to try again.
	patience = 45 * time.Second
	// stopLimit is how long the server may take to end before it is killed.
	stopLimit = 15 * time.Second
)

// installation is a migrated and seeded database and an empty Redis, which the environment names, with the
// built server for them.
type installation struct {
	server string
	state  *support.State
}

func install(t *testing.T) installation {
	t.Helper()
	for key, value := range support.StartDatabase(t).Env {
		t.Setenv(key, value)
	}
	redis, err := tc.Run(t.Context(), support.Image(t, "redis"), tc.WithExposedPorts("6379/tcp"), tc.WithWaitStrategy(wait.ForLog("Ready to accept connections")))
	tc.CleanupContainer(t, redis)
	if err != nil {
		t.Fatal(err)
	}
	redisAddr, err := redis.Endpoint(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{
		"APP_ENV": "test", "REDIS_ADDR": redisAddr,
		"JWT_SECRET":            "test-only-generated-project-editor-suite",
		"OUTBOX_ENCRYPTION_KEY": "5d0c9b8a7f6e4d3c2b1a09f8e7d6c5b4a39281706f5e4d3c2b1a0f9e8d7c6b5a",
		"SEED_ADMIN_EMAIL":      adminEmail, "SEED_ADMIN_PASSWORD": adminPassword,
		"THROTTLE_LIMIT": "100000", "AUTH_THROTTLE_LOGIN": "100000/1m", "AUTH_THROTTLE_MAIL": "100000/1m",
	} {
		t.Setenv(key, value)
	}
	run(t, "make", "db-migrate")
	run(t, "make", "db-seed")
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	return installation{server: build(t, ""), state: support.OpenState(t, cfg)}
}

// build returns the path of a server with the build tags.
func build(t *testing.T, tags string) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "server")
	run(t, "go", "build", "-tags", tags, "-o", binary, "./cmd/server")
	return binary
}

func run(t *testing.T, name string, args ...string) {
	t.Helper()
	if out, err := exec.CommandContext(t.Context(), name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
}

// api is a running API with its worker.
type api struct {
	addr, base string
	stop       func()
}

// startAPI runs the server on a free port until t ends.
func startAPI(t *testing.T, binary string, settings ...string) api {
	t.Helper()
	return startAPIAt(t, support.FreeAddr(t), binary, settings...)
}

// startAPIAt is startAPI at an address, for the return of an API that was stopped.
func startAPIAt(t *testing.T, addr, binary string, settings ...string) api {
	t.Helper()
	var log bytes.Buffer
	cmd := exec.Command(binary)
	cmd.Env = append(cmd.Environ(), slices.Concat([]string{"HTTP_ADDR=" + addr, "GRPC_ADDR=127.0.0.1:0"}, settings)...)
	cmd.Stdout, cmd.Stderr = &log, &log
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	a := api{addr: addr, base: "http://" + addr, stop: sync.OnceFunc(func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		kill := time.AfterFunc(stopLimit, func() { _ = cmd.Process.Kill() })
		defer kill.Stop()
		_ = cmd.Wait() // The log tells more than its result.
	})}
	t.Cleanup(func() {
		if a.stop(); t.Failed() {
			t.Logf("the log of the API:\n%s", &log)
		}
	})
	support.Poll(t, patience, "the API to start", func() bool {
		res, err := http.Get(a.base + "/livez")
		if err != nil {
			return false
		}
		res.Body.Close()
		return res.StatusCode == http.StatusOK
	})
	return a
}
