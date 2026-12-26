package deployment_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// developmentService is a service of compose.yaml as Compose resolves it.
type developmentService struct {
	Build struct{ Context, Target string }
	// Command and Entrypoint replace those of the image.
	Command, Entrypoint []string
	Volumes             []struct{ Type, Source, Target string }
}

// development resolves compose.yaml with the given profiles. It starts nothing.
func development(t *testing.T, profiles string) map[string]developmentService {
	t.Helper()
	out := run(t, "../..", []string{"COMPOSE_DISABLE_ENV_FILE=1", "DB_PASSWORD=test-pg-secret", "COMPOSE_PROFILES=" + profiles},
		"docker", "compose", "--file", "compose.yaml", "config", "--format", "json")
	var project struct{ Services map[string]developmentService }
	if err := json.Unmarshal([]byte(out), &project); err != nil {
		t.Fatal(err)
	}
	return project.Services
}

// TestDevelopmentProfiles reads what `docker compose up` starts in development,
// with and without the optional tools.
func TestDevelopmentProfiles(t *testing.T) {
	for _, tt := range []struct {
		profiles string
		want     []string
	}{
		{"", []string{"app", "postgres", "redis", "rustfs", "web"}},
		{"mail", []string{"app", "mailpit", "postgres", "redis", "rustfs", "web"}},
		{"observability", []string{"app", "grafana", "jaeger", "otel-collector", "postgres", "prometheus", "redis", "rustfs", "web"}},
	} {
		t.Run("profile "+tt.profiles, func(t *testing.T) {
			var got []string
			for name := range development(t, tt.profiles) {
				got = append(got, name)
			}
			slices.Sort(got)
			if !slices.Equal(got, tt.want) {
				t.Errorf("development starts %v, want %v", got, tt.want)
			}
		})
	}
}

// TestDevelopmentReloads requires that both applications run the sources of the
// checkout with a command that follows their changes.
func TestDevelopmentReloads(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	services := development(t, "")
	for _, tt := range []struct{ service, dir, target, command string }{
		{"app", root, "/app", `CMD ["air", "--build.poll", "true", "--build.poll_interval", "500"]`},
		{"web", filepath.Join(root, "web"), "/app/web", `CMD ["sh", "/app/scripts/web-container.sh"]`},
	} {
		t.Run(tt.service, func(t *testing.T) {
			s := services[tt.service]
			if s.Build.Context != tt.dir || s.Build.Target != "dev" {
				t.Errorf("builds stage %q of %s, want dev of %s", s.Build.Target, s.Build.Context, tt.dir)
			}
			if len(s.Command) != 0 || len(s.Entrypoint) != 0 {
				t.Errorf("replaces the command of the image with %v %v", s.Entrypoint, s.Command)
			}
			if got := stageCommand(t, filepath.Join(tt.dir, "Dockerfile"), "dev"); got != tt.command {
				t.Errorf("runs %s, want %s", got, tt.command)
			}
			mounted := false
			for _, v := range s.Volumes {
				mounted = mounted || v.Type == "bind" && v.Source == tt.dir && v.Target == tt.target
			}
			if !mounted {
				t.Errorf("mounts %+v, want %s at %s", s.Volumes, tt.dir, tt.target)
			}
		})
	}
}

// stageCommand returns the last CMD of a stage in dockerfile.
func stageCommand(t *testing.T, dockerfile, stage string) string {
	t.Helper()
	body, err := os.ReadFile(dockerfile)
	if err != nil {
		t.Fatal(err)
	}
	command, inStage := "", false
	for line := range strings.Lines(string(body)) {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "FROM "):
			inStage = strings.HasSuffix(line, " AS "+stage)
		case inStage && strings.HasPrefix(line, "CMD "):
			command = line
		}
	}
	return command
}
