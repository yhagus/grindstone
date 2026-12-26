package setup_test

import (
	"encoding/json"
	"maps"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// guide is where an operator finds the settings of each installation.
const guide = "../../docs/installation.md"

// TestDocumentedInstallations writes the settings of docs/installation.md for
// each installation that it describes. Setup must accept them, and the server
// must start with what the containers then get.
func TestDocumentedInstallations(t *testing.T) {
	external := guideSettings(t, "Install with your own dependencies")
	mail := guideSettings(t, "Send mail")
	server := filepath.Join(t.TempDir(), "server")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", server, "./cmd/server")
	build.Dir = "../.."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for _, tt := range []struct{ name, settings, webAppURL string }{
		{"local", "", "http://localhost:8000"},
		{"local with mail", mail, "https://grindstone.acme.io"},
		{"external", external, "http://localhost:8000"},
		{"external with mail", external + mail, "https://grindstone.acme.io"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(copyProject(t))
			command(t, "make", "setup")
			writeFile(t, ".env", readFile(t, ".env")+tt.settings)
			command(t, "make", "setup", "APP_ENV=production")

			containers := containerSettings(t)
			api, queue := containers["api"], containers["queue"]
			if !maps.Equal(api, queue) {
				t.Errorf("the queue gets other settings than the API")
			}
			if got := api["WEB_APP_URL"]; got != tt.webAppURL {
				t.Errorf("WEB_APP_URL = %q, want %q", got, tt.webAppURL)
			}
			delete(api, "HTTP_ADDR") // The test listens on a free port.
			var env []string
			for key, value := range api {
				env = append(env, key+"="+value)
			}
			start(t, server, "api", env...).waitLive(t)
		})
	}
}

func TestTrustedProxiesReachTheWebContainer(t *testing.T) {
	proxies := guideSettings(t, "Behind your own proxy")
	t.Chdir(copyProject(t))
	command(t, "make", "setup")
	if got, found := containerSettings(t)["web"]["TRUSTED_PROXIES"]; !found || got != "" {
		t.Errorf("TRUSTED_PROXIES = %q, want it empty by default", got)
	}
	writeFile(t, ".env", readFile(t, ".env")+proxies)
	if got := containerSettings(t)["web"]["TRUSTED_PROXIES"]; got != "172.20.0.1" {
		t.Errorf("TRUSTED_PROXIES = %q, want 172.20.0.1", got)
	}
}

// guideSettings returns the settings that section of the guide tells an
// operator to write, with a domain and secrets of the operator's own.
func guideSettings(t *testing.T, section string) string {
	t.Helper()
	_, text, found := strings.Cut(readFile(t, guide), "\n## "+section+"\n")
	if !found {
		t.Fatalf("%s has no section %q", guide, section)
	}
	block := regexp.MustCompile("(?s)```sh\n(.*?)```").FindStringSubmatch(text)
	if block == nil || !strings.Contains(block[1], "=") {
		t.Fatalf("the section %q starts with no settings", section)
	}
	var settings strings.Builder
	for line := range strings.Lines(block[1]) {
		key, value, found := strings.Cut(strings.TrimSpace(line), "=")
		if !found {
			continue
		}
		if value == "..." {
			value = "operator-own-" + strings.ToLower(key)
		}
		settings.WriteString(key + "=" + strings.ReplaceAll(value, "example.com", "acme.io") + "\n")
	}
	return settings.String()
}

// containerSettings returns the environment that Compose resolves for each
// service of the deployment in this directory.
func containerSettings(t *testing.T) map[string]map[string]string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "sh", "scripts/deploy.sh", "config", "--format", "json").Output()
	if err != nil {
		t.Fatal(err)
	}
	var project struct {
		Services map[string]struct{ Environment map[string]string }
	}
	if err := json.Unmarshal(out, &project); err != nil {
		t.Fatal(err)
	}
	settings := map[string]map[string]string{}
	for name, service := range project.Services {
		settings[name] = service.Environment
	}
	return settings
}
