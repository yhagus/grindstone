package deployment_test

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDeploymentOrigins repeats the browser journey on the same data after
// replacing all three applications and changing the public routing.
func TestDeploymentOrigins(t *testing.T) {
	if os.Getenv("GRINDSTONE_CANDIDATE") == "" {
		t.Skip("set GRINDSTONE_CANDIDATE for the packaged release rehearsal")
	}
	i := nameImages(t)
	for _, shape := range []string{"local", "external"} {
		t.Run(shape, func(t *testing.T) {
			services := []string{"api", "postgres", "queue", "redis", "rustfs", "web"}
			var supplied, storage string
			if shape == "external" {
				services = []string{"api", "queue", "web"}
				o := startOperator(t)
				storage = o.port(t, "rustfs", "9000")
				supplied = `
DEPLOY_DEPENDENCIES=external
DB_ADDR=host.docker.internal:` + o.port(t, "postgres", "5432") + `
DB_NAME=projects
DB_USER=operator
DB_PASSWORD=operator-database-pw
DB_SSLMODE=require
REDIS_ADDR=host.docker.internal:` + o.port(t, "redis", "6379") + `
STORAGE_ENDPOINT=http://host.docker.internal:` + storage + `
STORAGE_ACCESS_KEY=operator-access
STORAGE_SECRET_KEY=operator-storage-pw
`
			}
			d := checkOut(t, i)
			if storage == "" {
				for _, setting := range d.env {
					if port, ok := strings.CutPrefix(setting, "STORAGE_PORT="); ok {
						storage = port
					}
				}
			}
			d.make(t, "setup")
			// The independent API sessions used to prepare and edit the item
			// share a client IP with both browser runs.
			settings := d.readEnv(t) + supplied + `
MAIL_MODE=local
THROTTLE_LIMIT=1000
AUTH_THROTTLE_LOGIN=30/1m
STORAGE_PUBLIC_ENDPOINT=https://files.grindstone.test:9000
WEB_APP_URL=https://app.grindstone.test:8000
`
			d.writeEnv(t, settings)
			d.make(t, "up")
			d.requireContainers(t, services...)
			d.make(t, "deploy-db-migrate")
			d.requirePost(t, "register", registration, 403, "AUTH_REGISTRATION_CLOSED")
			d.make(t, "deploy-db-seed")
			d.make(t, "deploy-storage-init")
			web := originProxy(t, d.webURL)
			files := originProxy(t, "http://127.0.0.1:"+storage)
			env := []string{
				"E2E_ORIGIN_STATE=" + filepath.Join(t.TempDir(), "workspace.json"),
				"E2E_WEB_PROXY=" + web.Listener.Addr().String(),
				"E2E_FILE_PROXY=" + files.Listener.Addr().String(),
				"E2E_PROXY_KEYS=" + proxyKey(web) + "," + proxyKey(files),
				"E2E_STORAGE_URL=http://127.0.0.1:" + storage,
			}
			d.releaseBrowser(t, "origins", append(env, "E2E_PUBLIC_API=https://app.grindstone.test:8000")...)
			settings += `
CORS_ORIGINS=https://app.grindstone.test:8000
NUXT_PUBLIC_API_BASE_URL=https://api.grindstone.test:8000
`
			d.writeEnv(t, settings)
			d.make(t, "setup")
			if d.readEnv(t) != settings {
				t.Fatal("repeated setup changed settings")
			}
			d.make(t, "deploy-db-seed")
			d.compose(t, "up", "--detach", "--wait", "--no-deps", "--force-recreate", "web", "api", "queue")
			d.requireContainers(t, services...)
			d.make(t, "deploy-storage-init")
			d.releaseBrowser(t, "origins", append(env, "E2E_PUBLIC_API=https://api.grindstone.test:8000")...)
		})
	}
}

// Terminate TLS on loopback for production cookies. Preserve the public Host,
// including its port, because signed object requests authenticate it.
func originProxy(t *testing.T, address string) *httptest.Server {
	t.Helper()
	target, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httptest.NewTLSServer(&httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		r.SetURL(target)
		r.Out.Host = r.In.Host
		r.SetXForwarded()
	}})
	t.Cleanup(proxy.Close)
	return proxy
}

// Chromium trusts only the test proxies' public keys for this rehearsal.
func proxyKey(proxy *httptest.Server) string {
	digest := sha256.Sum256(proxy.Certificate().RawSubjectPublicKeyInfo)
	return base64.StdEncoding.EncodeToString(digest[:])
}
