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
	children := map[string][]string{
		"TestDeployment": {
			"local_dependencies",
			"local_dependencies/setup,_seed_and_new_containers_keep_the_account_and_the_session",
			"local_dependencies/a_stopped_queue_differs_from_an_idle_one",
			"local_dependencies/a_queue_that_hangs_is_unhealthy",
			"local_dependencies/recovers_from_a_stopped_postgres",
			"local_dependencies/recovers_from_a_stopped_redis",
			"local_dependencies/down_keeps_the_data",
			"external_dependencies",
			"external_dependencies/a_stopped_worker_hands_its_delivery_to_the_next_one",
			"external_dependencies/recovers_from_an_unreachable_postgres",
			"external_dependencies/recovers_from_an_unreachable_redis",
			"external_dependencies/the_images_hold_no_fixture",
		},
		"TestDeploymentOrigins": {"local", "external"},
	}
	event := func(name, action, output string) string {
		return `{"Package":"grindstone/tests/deployment","Test":"` + name + `","Action":"` + action + `","Output":"` + output + `"}` + "\n"
	}
	var events strings.Builder
	add := func(name, action, output string) { events.WriteString(event(name, action, output)) }
	for _, name := range []string{"TestDeployment", "TestDeploymentOrigins", "TestProductJourney", "TestReleaseIsolation", "TestReleaseUpgrade"} {
		add(name, "run", "")
		if name == "TestReleaseUpgrade" {
			add(name, "output", "candidate 1.0.0-rc.1 revision rev1 backend api1 web web1")
		}
		add(name, "output", "candidate 1.0.0-rc.2 revision rev2 backend api2 web web2")
		for _, child := range children[name] {
			add(name+"/"+child, "run", "")
			add(name+"/"+child, "pass", "")
		}
		add(name, "pass", "")
	}
	events.WriteString(`{"Package":"grindstone/tests/deployment","Action":"pass"}` + "\n")
	report := events.String()
	localRun := event("TestDeploymentOrigins/local", "run", "")
	wrongImage := event("TestDeploymentOrigins/local", "output", "candidate 1.0.0-rc.2 revision rev2 backend api2 web web1")
	without := func(fragment string) string {
		var filtered strings.Builder
		for line := range strings.Lines(report) {
			if !strings.Contains(line, fragment) {
				filtered.WriteString(line)
			}
		}
		return filtered.String()
	}
	for _, tt := range []struct {
		name, body string
		ok         bool
	}{
		{"matched", report, true},
		{"wrong web", strings.Replace(report, "web2", "web1", 1), false},
		{"wrong source", strings.Replace(report, "api1", "api2", 1), false},
		{"omit external", without("/external"), false},
		{"omit local origins", without("TestDeploymentOrigins/local"), false},
		{"omit queue recovery", without("/a_stopped_worker"), false},
		{"omit setup", without("/setup,"), false},
		{"mixed upgrade", strings.Replace(report, "api1 web web1", "api1 web web2", 1), false},
		{"mixed nested", strings.Replace(report, localRun, localRun+wrongImage, 1), false},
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
