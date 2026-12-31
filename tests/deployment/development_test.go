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
	Environment         map[string]string
	// Scale is how many containers start, nil for one.
	Scale *int
}

// development resolves compose.yaml with the given profiles and settings. It
// starts nothing.
func development(t *testing.T, profiles string, settings ...string) map[string]developmentService {
	t.Helper()
	env := []string{"COMPOSE_DISABLE_ENV_FILE=1", "DB_PASSWORD=test-pg-secret", "COMPOSE_PROFILES=" + profiles,
		"LOCAL_DEPENDENCIES=", "DEV_DB_ADDR=", "DEV_REDIS_ADDR=", "DEV_STORAGE_ENDPOINT="}
	out := run(t, "../..", append(env, settings...), "docker", "compose", "--file", "compose.yaml", "config", "--format", "json")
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

// TestDevelopmentDependencies reads which PostgreSQL, Redis and object storage
// the API gets: containers of its own, or services that the machine shares. The
// container also says that it is for development, which make db-reset requires.
func TestDevelopmentDependencies(t *testing.T) {
	for _, tt := range []struct {
		name       string
		settings   []string
		containers int
		addresses  []string
	}{
		{"of its own", nil, 1, []string{
			"APP_ENV=development", "DB_ADDR=postgres:5432", "REDIS_ADDR=redis:6379", "STORAGE_ENDPOINT=http://rustfs:9000",
		}},
		{"shared", []string{
			"LOCAL_DEPENDENCIES=0", "DEV_DB_ADDR=host.docker.internal:15432",
			"DEV_REDIS_ADDR=host.docker.internal:16379", "DEV_STORAGE_ENDPOINT=http://host.docker.internal:19000",
		}, 0, []string{
			"DB_ADDR=host.docker.internal:15432", "REDIS_ADDR=host.docker.internal:16379", "STORAGE_ENDPOINT=http://host.docker.internal:19000",
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			services := development(t, "", tt.settings...)
			for _, name := range []string{"postgres", "redis", "rustfs"} {
				got := 1
				if scale := services[name].Scale; scale != nil {
					got = *scale
				}
				if got != tt.containers {
					t.Errorf("starts %d containers of %s, want %d", got, name, tt.containers)
				}
			}
			for _, address := range tt.addresses {
				key, want, _ := strings.Cut(address, "=")
				if got := services["app"].Environment[key]; got != want {
					t.Errorf("%s = %q, want %q", key, got, want)
				}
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
