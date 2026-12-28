//go:build unix

package browser_test

import (
	"io"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// buildWebImage starts to build the production image of the web application
// and returns a function that waits for it. The image is removed when t ends.
func (a *app) buildWebImage(t *testing.T) (wait func()) {
	t.Helper()
	a.webImage = "grindstone-web:test-" + uuid.NewString()
	t.Cleanup(func() {
		// Without --force it cannot take away an image that is still in use.
		if out, err := exec.Command("docker", "image", "rm", a.webImage).CombinedOutput(); err != nil {
			t.Logf("remove the web image: %v\n%s", err, out)
		}
	})
	var out buffer
	build := start(t, &out, nil, "make", "web-image", "WEB_IMAGE="+a.webImage)
	return func() {
		t.Helper()
		if err := build.wait(a.ctx, t); err != nil {
			t.Fatalf("make web-image: %v\n%s", err, &out)
		}
	}
}

// packagedWeb is a running container of the web image.
type packagedWeb struct {
	container tc.Container
	port      string // on this machine
}

// startWebImage runs the web image until t ends. It forwards /api to upstream,
// a port of this machine that may still be closed, and tells the browser that
// the API is at apiURL. Empty means the address of the application. It believes
// what trustedProxies say about their clients.
func (a *app) startWebImage(t *testing.T, upstream *port, apiURL string, trustedProxies ...string) *packagedWeb {
	t.Helper()
	number, err := strconv.Atoi(upstream.number)
	if err != nil {
		t.Fatal(err)
	}
	container, err := tc.Run(a.ctx, a.webImage,
		// Opens a tunnel to the port, on Linux as well as from a virtual machine.
		tc.WithHostPortAccess(number), tc.WithExposedPorts("8080/tcp"),
		tc.WithEnv(map[string]string{"NUXT_PUBLIC_API_BASE_URL": apiURL, "TRUSTED_PROXIES": strings.Join(trustedProxies, ",")}),
		// The tunnel gets its address when the container starts and has a name in
		// /etc/hosts only, where nginx does not look.
		tc.WithEntrypoint("sh", "-c", `API_UPSTREAM="$(getent hosts `+tc.HostInternal+` | cut -d ' ' -f 1):$0" exec /docker-entrypoint.sh "$@"`),
		tc.WithCmd(upstream.number, "nginx", "-g", "daemon off;"),
		tc.WithWaitStrategy(wait.ForHTTP("/").WithPort("8080/tcp")))
	tc.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	published, err := container.MappedPort(a.ctx, "8080/tcp")
	if err != nil {
		t.Fatal(err)
	}
	return &packagedWeb{container: container, port: published.Port()}
}

// log returns what the container has written so far.
func (w *packagedWeb) log(t *testing.T) string {
	t.Helper()
	logs, err := w.container.Logs(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer logs.Close()
	text, err := io.ReadAll(logs)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// startOneOrigin runs the web image with one address for the application and
// the API. The API itself is not started.
func (a *app) startOneOrigin(t *testing.T, apiPort *port) (*packagedWeb, site) {
	t.Helper()
	web := a.startWebImage(t, apiPort, "")
	origin := "http://localhost:" + web.port
	return web, site{webURL: origin, apiURL: origin, storageHost: "localhost"}
}

// startSplitHosts runs the web image with a host each for the application, the
// API and the files on the same site. The API itself is not started.
func (a *app) startSplitHosts(t *testing.T, apiPort *port) (*packagedWeb, site) {
	t.Helper()
	apiURL := "http://api.grindstone.localhost:" + apiPort.number
	web := a.startWebImage(t, apiPort, apiURL)
	return web, site{webURL: "http://app.grindstone.localhost:" + web.port, apiURL: apiURL, storageHost: "files.grindstone.localhost"}
}

// oneOriginSettings trusts no other origin, because the application needs none.
func oneOriginSettings(s site) []string {
	return []string{"WEB_APP_URL=" + s.webURL, "CORS_ORIGINS="}
}

func splitHostSettings(s site) []string {
	return []string{"WEB_APP_URL=" + s.webURL, "CORS_ORIGINS=" + s.webURL}
}

func (a *app) serveOneOrigin(t *testing.T, g group) site {
	t.Helper()
	apiPort := reservePort(t)
	_, s := a.startOneOrigin(t, apiPort)
	a.serveAPI(t, g.name, apiPort, slices.Concat(oneOriginSettings(s), []string{a.prepareStorage(t, s)}, g.settings)...)
	return s
}

func (a *app) serveSplitHosts(t *testing.T, g group) site {
	t.Helper()
	apiPort := reservePort(t)
	_, s := a.startSplitHosts(t, apiPort)
	a.serveAPI(t, g.name, apiPort, slices.Concat(splitHostSettings(s), []string{a.prepareStorage(t, s)}, g.settings)...)
	return s
}

// serveEcho puts the echo fixture where the API would be.
func (a *app) serveEcho(t *testing.T, _ group) site {
	t.Helper()
	echoPort := reservePort(t)
	_, s := a.startOneOrigin(t, echoPort)
	echoPort.release(t)
	var log buffer
	echo := start(t, &log, []string{"HOST=127.0.0.1"}, "node", "web/tests/support/echoUpstream.ts", echoPort.number)
	a.waitUntilServed(t, echo, &log, "http://127.0.0.1:"+echoPort.number)
	return s
}
