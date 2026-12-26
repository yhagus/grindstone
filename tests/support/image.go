package support

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

// Image returns the image that the Compose files pin for service, so the
// tests run the versions that development and deployment run.
func Image(t *testing.T, service string) string {
	t.Helper()
	root := projectRoot(t)
	for _, file := range []string{"deploy/compose/dependencies.yaml", "compose.yaml"} {
		body, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		var project struct {
			Services map[string]struct{ Image string }
		}
		if err := yaml.Unmarshal(body, &project); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if image := project.Services[service].Image; image != "" {
			return image
		}
	}
	t.Fatalf("no Compose file pins an image for %s", service)
	return ""
}

// projectRoot returns the directory of go.mod. Suites start containers both
// before and after they change to it.
func projectRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod above the test")
		}
		dir = parent
	}
}
