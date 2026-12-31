//go:build unix

// Package browser_test runs the Playwright specs in web/tests against the
// static web build or the production image of the web application, the built
// server, the selected database, Redis, Mailpit and object storage. It also checks over HTTP
// what no browser shows. It fails, never skips, when a web tool is missing.
package browser_test

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// group is a set of specs that runs against an API with settings of its own.
type group struct {
	// name also names the directory in web/test-results that receives what
	// failed specs showed and the API log.
	name string
	// specs is a regular expression for the paths of the spec files. The run
	// fails when it selects nothing.
	specs string
	// serve starts what the specs use and returns its addresses. Without it,
	// they use the static build and an API on another port of localhost.
	serve func(*app, *testing.T, group) site
	// settings override the environment that setup prepares for the API.
	settings []string
}

// groups run in turn, because the web build knows a single API address and the
// workers of two APIs would take each other's mail. Specs
// for the default settings go directly in web/tests. To test other settings,
// put the specs in a directory below it and add a group that selects it.
var groups = []group{
	{name: "jobs", specs: `web/tests/jobs/[^/]+\.spec\.ts$`, serve: (*app).serveJobs},
	// Changes retention for every newly created workspace.
	{name: "general", specs: `web/tests/general/[^/]+\.spec\.ts$`},
	{name: "default", specs: `web/tests/[^/]+\.spec\.ts$`},
	// These specs change who may register, so nothing else may run beside them.
	{name: "admission", specs: `web/tests/admission/[^/]+\.spec\.ts$`},
	// These specs leave a single active Administrator, so nothing else may run
	// beside them.
	{name: "last-administrator", specs: `web/tests/last-administrator/[^/]+\.spec\.ts$`},
	// These specs turn public sharing on and off, so nothing else may run beside them.
	{name: "public-sharing", specs: `web/tests/public-sharing/[^/]+\.spec\.ts$`},
	{name: "csrf-off", specs: `web/tests/(session|registration)\.spec\.ts$`, settings: []string{"CSRF_ENABLED=false"}},
	{name: "verification-off", specs: `web/tests/verification-off/[^/]+\.spec\.ts$`, settings: []string{"EMAIL_VERIFICATION_ENABLED=false"}},
	{name: "local-mail", specs: `web/tests/(session|local-mail/[^/]+)\.spec\.ts$`, settings: []string{"MAIL_MODE=local", "SMTP_ADDR="}},
	{name: "short-access-token", specs: `web/tests/short-access-token/[^/]+\.spec\.ts$`, settings: []string{"ACCESS_TOKEN_TTL=3s"}},
	// Two API processes share the database and Redis, as in a deployment with replicas.
	{name: "replicas", specs: `web/tests/replicas/[^/]+\.spec\.ts$`, serve: (*app).serveReplicas},
	{name: "two-providers", specs: `web/tests/two-providers/[^/]+\.spec\.ts$`, serve: (*app).serveTwoProviders},
	{name: "one-origin", specs: `web/tests/(browser-origin|session|session-tabs|attachment-transfer)\.spec\.ts$`, serve: (*app).serveOneOrigin},
	{name: "split-hosts", specs: `web/tests/(browser-origin|session|session-tabs|attachment-transfer)\.spec\.ts$`, serve: (*app).serveSplitHosts},
	// Production marks the refresh cookie Secure. Chromium accepts that over
	// plain HTTP from localhost, which a local installation relies on.
	{name: "one-origin-production", specs: `web/tests/browser-origin\.spec\.ts$`, serve: (*app).serveOneOrigin,
		settings: []string{"APP_ENV=production", "MAIL_MODE=local", "SMTP_ADDR="}},
	// In this build roles can grant what the product does not offer yet, such as
	// permissions with a condition or a field.
	{name: "resource-fixture", specs: `web/tests/resource-fixture/[^/]+\.spec\.ts$`, serve: (*app).serveResourceFixture},
	// Chromium without a window has no push service, so the specs stand in for it. The worker
	// looks for due dates every second instead of every minute.
	{name: "push", specs: `web/tests/push/[^/]+\.spec\.ts$`, settings: []string{
		"VAPID_PRIVATE_KEY=febaa37c5a25015c72015f4393e6d510126f7c901622031e355c9f1994402ca9",
		"VAPID_SUBJECT=mailto:admin@acme.internal", "NOTIFICATION_INTERVAL=1s"}},
	{name: "proxy", specs: `web/tests/proxy/[^/]+\.spec\.ts$`, serve: (*app).serveEcho},
}

func TestBrowser(t *testing.T) {
	t.Chdir("../..")
	requireGroups(t)
	a := setup(t)
	for _, g := range groups {
		t.Run(g.name, func(t *testing.T) {
			serve := g.serve
			if serve == nil {
				serve = (*app).serveStatic
			}
			a.runSpecs(t, g, serve(a, t, g))
		})
	}
	t.Run("one-origin-http", a.testOneOrigin)
	t.Run("trusted-proxy-http", a.testTrustedProxy)
	t.Run("split-hosts-http", a.testSplitHosts)
}

// requireGroups fails for every spec file that no group runs.
func requireGroups(t *testing.T) {
	t.Helper()
	err := filepath.WalkDir("web/tests", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".spec.ts") {
			return err
		}
		if !slices.ContainsFunc(groups, func(g group) bool { return regexp.MustCompile(g.specs).MatchString(path) }) {
			t.Errorf("no group in tests/browser/browser_test.go runs %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
