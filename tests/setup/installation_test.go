package setup_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"grindstone/tests/support"
)

const registration = `{"email":"grace@example.test","password":"correct-horse","name":"Grace"}`

// TestInstallation follows an operator from the environment file that setup
// completes to the first sign-in, without a mail server.
func TestInstallation(t *testing.T) {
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
	t.Chdir(copyProject(t))
	var settings strings.Builder
	for key, value := range db.Env {
		settings.WriteString(key + "=" + value + "\n")
	}
	settings.WriteString("REDIS_ADDR=" + redisAddr + "\nSEED_ADMIN_EMAIL=admin@acme.io\nMAIL_MODE=local\nSMTP_ADDR=\n")
	writeFile(t, ".env", settings.String())
	setup(t, true)
	adminLogin := `{"email":"admin@acme.io","password":"` + environment(t)["SEED_ADMIN_PASSWORD"] + `"}`
	server := filepath.Join(t.TempDir(), "server")
	command(t, "go", "build", "-o", server, "./cmd/server")
	command(t, "make", "db-migrate")

	// Mail works here, so only the missing seed keeps registration closed.
	outage := []string{"MAIL_MODE=smtp", "SMTP_ADDR=" + support.FreeAddr(t)}
	mailing := start(t, server, "api", outage...)
	mailing.waitLive(t)
	mailing.post(t, "register", registration, 403, "AUTH_REGISTRATION_CLOSED")
	mailing.requireAdmission(t, "closed")
	command(t, "make", "db-seed")
	mailing.post(t, "register", registration, 403, "AUTH_REGISTRATION_CLOSED")
	mailing.requireAdmission(t, "invitation_only")

	local := start(t, server, "")
	local.waitLive(t)
	t.Run("the administrator signs in without a mail server", func(t *testing.T) {
		local.post(t, "login", adminLogin, 200, "")
	})
	t.Run("nobody registers without a mail server", func(t *testing.T) {
		local.post(t, "register", registration, 403, "AUTH_REGISTRATION_CLOSED")
	})
	t.Run("mail that cannot leave is reported and never sent later", func(t *testing.T) {
		local.post(t, "password/forgot", `{"email":"admin@acme.io"}`, 202, "")
		local.waitLog(t, "MAIL_MODE=local")
		local.waitLog(t, "reason=undeliverable")
	})
	local.stop() // Its worker would take the mail of the next server.

	// The administrator opens registration although no mail server answers.
	t.Run("an outage keeps the policy and the verification rule", func(t *testing.T) {
		support.OpenRegistration(t, "http://"+mailing.addr, "admin@acme.io", environment(t)["SEED_ADMIN_PASSWORD"])
		mailing.post(t, "register", registration, 201, "")
		start(t, server, "worker", outage...).waitLog(t, "outbox delivery will retry")
		mailing.post(t, "login", `{"email":"grace@example.test","password":"correct-horse"}`, 403, "AUTH_EMAIL_NOT_VERIFIED")
		mailing.requireAdmission(t, "open")
		mailing.post(t, "register", `{"email":"lin@example.test","password":"correct-horse","name":"Lin"}`, 201, "")
		mailing.post(t, "login", `{"email":"lin@example.test","password":"correct-horse"}`, 403, "AUTH_EMAIL_NOT_VERIFIED")
	})

	t.Run("a missing mail server alone does not select local mode", func(t *testing.T) {
		refused := start(t, server, "", "MAIL_MODE=smtp", "SMTP_ADDR=")
		refused.waitRefusal(t, "SMTP_ADDR must name a mail server")
	})
	t.Run("separate roles refuse to run without a shared outbox key", func(t *testing.T) {
		for _, role := range []string{"api", "worker"} {
			refused := start(t, server, role, "JWT_SECRET=", "OUTBOX_ENCRYPTION_KEY=", "DB_PASSWORD=")
			refused.waitRefusal(t, "OUTBOX_ENCRYPTION_KEY")
		}
	})
}

// command runs a program that must succeed.
func command(t *testing.T, name string, args ...string) {
	t.Helper()
	if out, err := exec.CommandContext(t.Context(), name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
}

// process is a running server.
type process struct {
	cmd  *exec.Cmd
	addr string
	out  output
	// done closes once the process has exited with err.
	done chan struct{}
	err  error
}

// start runs the server in role, empty for both roles, with the settings of
// .env and env on top. It ends with t.
func start(t *testing.T, server, role string, env ...string) *process {
	t.Helper()
	p := &process{addr: support.FreeAddr(t), done: make(chan struct{})}
	p.cmd = exec.Command(server, strings.Fields(role)...)
	p.cmd.Env = append(append(os.Environ(), "HTTP_ADDR="+p.addr), env...)
	p.cmd.Stdout, p.cmd.Stderr = &p.out, &p.out
	if err := p.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		p.err = p.cmd.Wait()
		close(p.done)
	}()
	t.Cleanup(p.stop)
	return p
}

// stop ends the server. SIGTERM lets a coverage-instrumented one write its
// counters.
func (p *process) stop() {
	_ = p.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-p.done:
	case <-time.After(20 * time.Second):
		_ = p.cmd.Process.Kill()
		<-p.done
	}
}

func (p *process) waitLive(t *testing.T) {
	t.Helper()
	p.poll(t, "a live server", func() bool {
		res, err := http.Get("http://" + p.addr + "/livez")
		if err != nil {
			return false
		}
		res.Body.Close()
		return res.StatusCode == http.StatusOK
	})
}

// waitLog waits until the server logged text.
func (p *process) waitLog(t *testing.T, text string) {
	t.Helper()
	p.poll(t, "the log to say "+text, func() bool { return strings.Contains(p.out.String(), text) })
}

// poll waits for done and shows the log of the server when that fails.
func (p *process) poll(t *testing.T, what string, done func() bool) {
	t.Helper()
	defer func() {
		if t.Failed() {
			t.Logf("server log:\n%s", p.out.String())
		}
	}()
	support.Poll(t, 20*time.Second, what, done)
}

// waitRefusal waits until the server ended with an error that contains reason.
func (p *process) waitRefusal(t *testing.T, reason string) {
	t.Helper()
	select {
	case <-p.done:
	case <-time.After(20 * time.Second):
		t.Fatalf("the server still runs:\n%s", p.out.String())
	}
	if p.err == nil || !strings.Contains(p.out.String(), reason) {
		t.Errorf("the server ended with %v and does not explain %q:\n%s", p.err, reason, p.out.String())
	}
}

// requireAdmission checks what the server tells visitors about registration.
func (p *process) requireAdmission(t *testing.T, mode string) {
	t.Helper()
	res, err := http.Get("http://" + p.addr + "/api/v1/auth/admission")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var got struct{ RegistrationMode string }
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil || got.RegistrationMode != mode {
		t.Fatalf("registration mode = %d %q, want %q: %v", res.StatusCode, got.RegistrationMode, mode, err)
	}
}

// post sends body to an operation below /api/v1/auth and checks the status and
// error code of the answer.
func (p *process) post(t *testing.T, operation, body string, want int, code string) {
	t.Helper()
	res, err := http.Post("http://"+p.addr+"/api/v1/auth/"+operation, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var problem struct{ ErrorCode string }
	_ = json.Unmarshal(data, &problem) // An empty body has no error code.
	if res.StatusCode != want || problem.ErrorCode != code {
		t.Fatalf("%s = %d %q, want %d %q\n%s", operation, res.StatusCode, problem.ErrorCode, want, code, p.out.String())
	}
}

// output collects what a process writes while the test reads it.
type output struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (o *output) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.buf.Write(p)
}

func (o *output) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.buf.String()
}
