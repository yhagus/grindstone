package deployment_test

import (
	"strings"
	"testing"
)

// releaseBrowser runs one packaged journey against this disposable installation.
// The shared account helpers require a mail address even when mail is disabled.
func (d *deployment) releaseBrowser(t *testing.T, journey string, overrides ...string) {
	t.Helper()
	settings := d.settings(t)
	var storage string
	for _, setting := range d.env {
		if port, ok := strings.CutPrefix(setting, "STORAGE_PORT="); ok {
			storage = "http://localhost:" + port
		}
	}
	env := []string{
		"E2E_ADMIN_EMAIL=" + settings["SEED_ADMIN_EMAIL"],
		"E2E_ADMIN_PASSWORD=" + settings["SEED_ADMIN_PASSWORD"],
		"E2E_WEB_URL=" + d.webURL,
		"E2E_API_URL=" + d.webURL,
		"E2E_STORAGE_URL=" + storage,
		"E2E_MAILPIT_URL=http://mail.invalid",
		"E2E_TRACE=off",
	}
	t.Log(run(t, "../..", append(env, overrides...), "pnpm", "--dir", "web", "test:e2e",
		"--config=playwright.release.config.ts", "--output="+t.TempDir(), journey+".release.ts"))
}
