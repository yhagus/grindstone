package deployment_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A green run on another image must never count towards this release.
func TestReleaseEvidence(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	manifest := write("candidate.json", `{"version":"1.0.0-rc.2","revision":"rev2","backend":{"digest":"api2"},"web":{"digest":"web2"}}`)
	source := write("source.json", `{"version":"1.0.0-rc.1","revision":"rev1","backend":{"digest":"api1"},"web":{"digest":"web1"}}`)
	var events strings.Builder
	for _, name := range []string{"TestDeployment", "TestDeploymentOrigins", "TestProductJourney", "TestReleaseIsolation", "TestReleaseUpgrade"} {
		add := func(action, output string) {
			events.WriteString(`{"Package":"grindstone/tests/deployment","Test":"` + name + `","Action":"` + action + `","Output":"` + output + `"}` + "\n")
		}
		add("run", "")
		if name == "TestReleaseUpgrade" {
			add("output", "candidate 1.0.0-rc.1 revision rev1 backend api1 web web1")
		}
		add("output", "candidate 1.0.0-rc.2 revision rev2 backend api2 web web2")
		add("pass", "")
	}
	events.WriteString(`{"Package":"grindstone/tests/deployment","Action":"pass"}` + "\n")
	report := events.String()
	for _, tt := range []struct {
		name, body string
		ok         bool
	}{
		{"matched", report, true},
		{"wrong web", strings.Replace(report, "web2", "web1", 1), false},
		{"wrong source", strings.Replace(report, "api1", "api2", 1), false},
		{"skipped", strings.Replace(report, "pass", "skip", 1), false},
		{"missing", strings.ReplaceAll(report, "TestProductJourney", "TestOther"), false},
		{"truncated", report[:strings.LastIndex(report, "{")], false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), "python3", "../../scripts/check-rehearsal.py", manifest, source, write("events.jsonl", tt.body))
			if out, err := cmd.CombinedOutput(); (err == nil) != tt.ok {
				t.Fatalf("check rehearsal: %v %s", err, out)
			}
		})
	}
}
