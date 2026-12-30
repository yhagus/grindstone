//go:build unix

package browser_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"grindstone/tests/support"
)

const (
	// results holds what failed specs leave behind, a directory per group.
	results = "web/test-results"

	adminEmail    = "admin@acme.internal"
	adminPassword = "test-admin-secret"

	// startLimit is how long a server may take to answer its first request.
	startLimit = 30 * time.Second
	// stopLimit is how long a process may take to end before it is killed.
	stopLimit = 10 * time.Second
	// cleanupTime is kept free before the timeout of go test, which ends the
	// process without cleaning up.
	cleanupTime = 30 * time.Second
)

// site holds the addresses that a browser uses.
type site struct {
	webURL string
	apiURL string
	// storageHost is where browsers transfer files. The server uses 127.0.0.1,
	// so a link that it signed for its own address is noticed.
	storageHost string
	// secondAPIURL is a second replica of the API, for the group that has one.
	secondAPIURL string
}

// app is the web application, served from a fresh static build and packaged as
// its production image, with what the API needs to run: a migrated and seeded
// database, Redis, Mailpit and object storage.
type app struct {
	// ctx ends when the run is interrupted or about to time out.
	ctx        context.Context
	server     string // the built server binary
	webImage   string // the production image of the web application
	static     site
	apiPort    *port // of static
	mailpitURL string
	storage    string // the built storage command, which prepares the bucket
	// storagePort is the port of the object storage on this machine.
	storagePort string
}

// setup checks the web tools first, then starts the infrastructure, builds
// both applications and serves the web build. The browser treats localhost and
// 127.0.0.1 as different sites, so both origins use localhost.
func setup(t *testing.T) *app {
	t.Helper()
	a := &app{ctx: interruptible(t)}
	// pnpm installs outdated dependencies before it runs a script by default.
	t.Setenv("pnpm_config_verify_deps_before_run", "error")
	a.run(t, "sh", "scripts/web-tools.sh", "The browser tests", "chromium")
	if err := os.RemoveAll(results); err != nil {
		t.Fatal(err)
	}
	imageBuilt := a.buildWebImage(t)

	db := support.StartDatabase(t)
	redisAddr := a.startRedis(t)
	mailpit, err := tc.Run(a.ctx, support.Image(t, "mailpit"), tc.WithExposedPorts("1025/tcp", "8025/tcp"),
		tc.WithWaitStrategy(wait.ForHTTP("/livez").WithPort("8025/tcp")))
	tc.CleanupContainer(t, mailpit)
	if err != nil {
		t.Fatal(err)
	}
	smtpAddr, err := mailpit.PortEndpoint(a.ctx, "1025/tcp", "")
	if err != nil {
		t.Fatal(err)
	}
	if a.mailpitURL, err = mailpit.PortEndpoint(a.ctx, "8025/tcp", "http"); err != nil {
		t.Fatal(err)
	}

	webPort := reservePort(t)
	a.apiPort = reservePort(t)
	a.static = site{webURL: "http://localhost:" + webPort.number, apiURL: "http://localhost:" + a.apiPort.number, storageHost: "localhost"}
	for key, value := range db.Env {
		t.Setenv(key, value)
	}
	// Both optional protections are on whatever the project's defaults are,
	// and no throttle stops the many requests from one address.
	for key, value := range map[string]string{
		"APP_ENV": "test", "REDIS_ADDR": redisAddr, "SMTP_ADDR": smtpAddr,
		"JWT_SECRET":            "test-only-generated-project-browser-suite",
		"OUTBOX_ENCRYPTION_KEY": "91c4e7a05d3b8f2619e0c7d4a5b6382f70e1d2c3b4a5968778695a4b3c2d1e0f",
		"WEB_APP_URL":           a.static.webURL, "CORS_ORIGINS": a.static.webURL,
		"SEED_ADMIN_EMAIL": adminEmail, "SEED_ADMIN_PASSWORD": adminPassword,
		"EMAIL_VERIFICATION_ENABLED": "true", "CSRF_ENABLED": "true",
		"THROTTLE_LIMIT": "100000", "AUTH_THROTTLE_REGISTER": "1000/1m", "AUTH_THROTTLE_LOGIN": "1000/1m",
		"AUTH_THROTTLE_MAIL": "1000/1m", "AUTH_THROTTLE_RESET": "1000/1m", "PUBLIC_THROTTLE_READ": "10000/1m",
		"PUBLIC_THROTTLE_SUBMIT": "10000/1m", "PUBLIC_THROTTLE_UPLOAD": "10000/1m", "PUBLIC_THROTTLE_FORM": "10000/1m",
	} {
		t.Setenv(key, value)
	}
	a.run(t, "make", "db-migrate")
	a.run(t, "make", "db-seed")
	a.server, a.storage = filepath.Join(t.TempDir(), "server"), filepath.Join(t.TempDir(), "storage")
	a.run(t, "go", "build", "-o", a.server, "./cmd/server")
	a.run(t, "go", "build", "-o", a.storage, "./cmd/storage")
	a.startStorage(t)
	a.openRegistration(t)
	a.serveWeb(t, webPort)
	imageBuilt()
	return a
}

// openRegistration lets the specs create accounts. The database keeps the
// setting for the servers of every group. A spec that changes it has to set it
// back.
func (a *app) openRegistration(t *testing.T) {
	t.Helper()
	on := reservePort(t)
	on.release(t)
	var log buffer
	url := "http://127.0.0.1:" + on.number
	server := start(t, &log, []string{"HTTP_ADDR=127.0.0.1:" + on.number}, a.server, "api")
	a.waitUntilServed(t, server, &log, url+"/health")
	support.OpenRegistration(t, url, adminEmail, adminPassword)
	server.stop(t)
}

// startRedis runs an empty Redis until t ends and returns its address.
func (a *app) startRedis(t *testing.T) string {
	t.Helper()
	redis, err := tc.Run(a.ctx, support.Image(t, "redis"), tc.WithExposedPorts("6379/tcp"), tc.WithWaitStrategy(wait.ForLog("Ready to accept connections")))
	tc.CleanupContainer(t, redis)
	if err != nil {
		t.Fatal(err)
	}
	addr, err := redis.Endpoint(a.ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	return addr
}

// startStorage runs an object store without a bucket until t ends and points
// the servers at it. prepareStorage makes it usable for a site.
func (a *app) startStorage(t *testing.T) {
	t.Helper()
	store := support.StartStorage(t)
	for key, value := range store.Env {
		t.Setenv(key, value)
	}
	endpoint, err := url.Parse(store.Env["STORAGE_ENDPOINT"])
	if err != nil {
		t.Fatal(err)
	}
	a.storagePort = endpoint.Port()
	t.Setenv("STORAGE_ENDPOINT", "http://127.0.0.1:"+a.storagePort)
}

// prepareStorage lets the pages of s, and no others, transfer files. It
// returns the setting that makes a server sign links for the host of s.
func (a *app) prepareStorage(t *testing.T, s site) string {
	t.Helper()
	public := "STORAGE_PUBLIC_ENDPOINT=" + a.storageURL(s)
	var out buffer
	if err := start(t, &out, []string{public, "WEB_APP_URL=" + s.webURL}, a.storage, "init").wait(a.ctx, t); err != nil {
		t.Fatalf("storage init: %v\n%s", err, &out)
	}
	return public
}

// storageURL is the address of the object storage in the links for s.
func (a *app) storageURL(s site) string { return "http://" + s.storageHost + ":" + a.storagePort }

// serveWeb builds the web application for the address of the API and serves
// the result until t ends. It removes the earlier build first, so a failed one
// cannot leave it in place, and its own at the end, because nobody should
// deploy files that call the API of a finished test.
func (a *app) serveWeb(t *testing.T, on *port) {
	t.Helper()
	removeBuild := func() {
		if err := os.RemoveAll("web/.output"); err != nil {
			t.Error(err)
		}
	}
	removeBuild()
	t.Cleanup(removeBuild)
	t.Setenv("NUXT_PUBLIC_API_BASE_URL", a.static.apiURL)
	a.run(t, "pnpm", "--dir", "web", "build")

	on.release(t)
	var log buffer
	server := start(t, &log, []string{"HOST=127.0.0.1"}, "pnpm", "--dir", "web", "serve:static", on.number)
	a.waitUntilServed(t, server, &log, a.static.webURL)
}

// serveStatic runs the API that the static build was made for.
func (a *app) serveStatic(t *testing.T, g group) site {
	t.Helper()
	a.serveAPI(t, g.name, a.apiPort, append([]string{a.prepareStorage(t, a.static)}, g.settings...)...)
	return a.static
}

// serveReplicas is serveStatic with a second API on the same database and Redis.
func (a *app) serveReplicas(t *testing.T, g group) site {
	t.Helper()
	s := a.serveStatic(t, g)
	second := reservePort(t)
	a.serveAPI(t, g.name+"-second", second, g.settings...)
	s.secondAPIURL = "http://localhost:" + second.number
	return s
}

// serveResourceFixture is serveStatic with a server built with the tag
// resourcefixture, where every permission is available. Its operations on work
// items have no tables here.
func (a *app) serveResourceFixture(t *testing.T, g group) site {
	t.Helper()
	fixture := *a
	fixture.server = filepath.Join(t.TempDir(), "server")
	a.run(t, "go", "build", "-tags", "resourcefixture", "-o", fixture.server, "./cmd/server")
	return fixture.serveStatic(t, g)
}

// serveAPI runs the API and the worker with settings on a port of 127.0.0.1
// until t ends, and returns their log. When t fails, the log is kept in the
// directory name of results.
func (a *app) serveAPI(t *testing.T, name string, on *port, settings ...string) *buffer {
	t.Helper()
	var log buffer
	t.Cleanup(func() {
		if !t.Failed() {
			return
		}
		file := filepath.Join(results, name, "api.log")
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(log.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("API log: %s", file)
	})
	on.release(t)
	env := append([]string{"HTTP_ADDR=127.0.0.1:" + on.number, "GRPC_ADDR=127.0.0.1:0"}, settings...)
	server := start(t, &log, env, a.server)
	a.waitUntilServed(t, server, &log, "http://127.0.0.1:"+on.number+"/health")
	return &log
}

// runSpecs runs the specs of g against s. Playwright's report is part of the
// output of t.
func (a *app) runSpecs(t *testing.T, g group, s site) {
	t.Helper()
	specs := start(t, t.Output(), []string{
		"E2E_WEB_URL=" + s.webURL, "E2E_API_URL=" + s.apiURL, "E2E_MAILPIT_URL=" + a.mailpitURL,
		"E2E_ADMIN_EMAIL=" + adminEmail, "E2E_ADMIN_PASSWORD=" + adminPassword,
		"E2E_STORAGE_URL=" + a.storageURL(s),
		// Without a locale in UTF-8, Chromium on Linux saves no file under a
		// name beyond ASCII.
		"LC_ALL=C.UTF-8",
		"E2E_SECOND_API_URL=" + s.secondAPIURL,
	}, "pnpm", "--dir", "web", "test:e2e", "--output="+filepath.Base(results)+"/"+g.name, g.specs)
	if err := specs.wait(a.ctx, t); err != nil {
		t.Errorf("browser specs: %v. What failed specs showed is in %s/%s, with traces under E2E_TRACE=on", err, results, g.name)
	}
}

// waitUntilServed waits until url answers 200, or fails with the log of the
// server.
func (a *app) waitUntilServed(t *testing.T, server *process, log *buffer, url string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(a.ctx, startLimit)
	defer cancel()
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := http.DefaultClient.Do(req)
		if err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return
			}
			err = errors.New(res.Status)
		}
		select {
		case <-server.done:
			t.Fatalf("the server for %s ended: %v\n%s", url, server.err, log)
		case <-ctx.Done():
			t.Fatalf("%s: %v, last answer: %v\n%s", url, context.Cause(ctx), err, log)
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// run executes a program to its end and stops the test when it fails.
func (a *app) run(t *testing.T, name string, args ...string) {
	t.Helper()
	var out buffer
	if err := start(t, &out, nil, name, args...).wait(a.ctx, t); err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, &out)
	}
}

// interruptible returns a context that ends on Ctrl+C, on termination and
// shortly before go test times out. The test then fails and cleans up, instead
// of leaving processes behind.
func interruptible(t *testing.T) context.Context {
	t.Helper()
	ctx, stop := signal.NotifyContext(t.Context(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	t.Cleanup(stop)
	// When go test itself is killed, nobody reads the output any more. By
	// default the next write would then end this process at once.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	if deadline, ok := t.Deadline(); ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadlineCause(ctx, deadline.Add(-cleanupTime), errors.New("go test is about to time out"))
		t.Cleanup(cancel)
	}
	return ctx
}

// process is a program that ends with everything it started, such as Node.js
// below pnpm. Its own process group keeps Ctrl+C from reaching it before the
// test decides what to stop.
type process struct {
	cmd *exec.Cmd
	// done closes once the program has ended. err is its result and may be
	// read after that.
	done chan struct{}
	err  error
}

// start runs a program with env added to the environment. It ends with t at
// the latest.
func start(t *testing.T, out io.Writer, env []string, name string, args ...string) *process {
	t.Helper()
	p := &process{cmd: exec.Command(name, args...), done: make(chan struct{})}
	p.cmd.Env = append(p.cmd.Environ(), env...)
	p.cmd.Stdout, p.cmd.Stderr = out, out
	p.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	p.cmd.WaitDelay = stopLimit // for a child that keeps the output open
	if err := p.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		p.err = p.cmd.Wait()
		close(p.done)
	}()
	t.Cleanup(func() { p.stop(t) })
	return p
}

// wait returns the result of the program, or stops it when ctx ends.
func (p *process) wait(ctx context.Context, t *testing.T) error {
	t.Helper()
	select {
	case <-p.done:
		return p.err
	case <-ctx.Done():
		p.stop(t)
		return context.Cause(ctx)
	}
}

// stop asks the program and everything below it to end, and kills what still
// runs after stopLimit. pnpm gives its scripts a process group of their own,
// so signalling one group would miss them.
func (p *process) stop(t *testing.T) {
	t.Helper()
	select {
	case <-p.done:
		return
	default:
	}
	pids := running(t, []int{p.cmd.Process.Pid})
	signalAll(pids, syscall.SIGTERM)
	for deadline := time.Now().Add(stopLimit); len(pids) > 0 && time.Now().Before(deadline); pids = running(t, pids) {
		time.Sleep(50 * time.Millisecond)
	}
	signalAll(pids, syscall.SIGKILL)
	_ = p.cmd.Process.Kill() // in case the processes could not be listed
	<-p.done
}

// signalAll ignores processes that ended in the meantime.
func signalAll(pids []int, signal syscall.Signal) {
	for _, pid := range pids {
		_ = syscall.Kill(pid, signal)
	}
}

// running lists those of the given processes that still run, and all
// processes below them.
func running(t *testing.T, given []int) []int {
	t.Helper()
	out, err := exec.Command("ps", "-A", "-o", "pid=,ppid=,stat=").Output()
	if err != nil {
		t.Errorf("list processes: %v", err)
		return nil
	}
	children := map[int][]int{}
	alive := map[int]bool{}
	for line := range strings.Lines(string(out)) {
		var pid, parent int
		var state string
		if _, err := fmt.Sscan(line, &pid, &parent, &state); err == nil && !strings.HasPrefix(state, "Z") {
			alive[pid] = true
			children[parent] = append(children[parent], pid)
		}
	}
	var found []int
	for next := slices.Clone(given); len(next) > 0; next = next[1:] {
		if pid := next[0]; alive[pid] && !slices.Contains(found, pid) {
			found = append(found, pid)
			next = append(next, children[pid]...)
		}
	}
	return found
}

// port is a free port that no other process can take before it is released.
type port struct {
	number   string
	listener net.Listener // nil once released
}

func reservePort(t *testing.T) *port {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, number, err := net.SplitHostPort(l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	p := &port{number: number, listener: l}
	t.Cleanup(func() { p.release(t) })
	return p
}

// release frees the port for the server that is about to listen on it.
func (p *port) release(t *testing.T) {
	t.Helper()
	if p.listener == nil {
		return
	}
	if err := p.listener.Close(); err != nil {
		t.Fatal(err)
	}
	p.listener = nil
}

// buffer collects the output of a program that may still be writing.
type buffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *buffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *buffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
