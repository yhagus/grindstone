package deployment_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestCandidateRejectsMutableVersion(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "sh", "scripts/candidate.sh", "latest", filepath.Join(t.TempDir(), "candidate.json"))
	cmd.Dir = "../.."
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "expected a release version") {
		t.Fatalf("candidate latest: %v, %s", err, out)
	}
}

// candidate records Docker image IDs. Unpublished builds have no registry digest.
type candidate struct {
	Revision, Version string
	Backend, Web      candidateImage
}
type candidateImage struct{ Tag, Digest string }

func readCandidate(t *testing.T, path string) *candidate {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var c candidate
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(c.Revision) ||
		!regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$`).MatchString(c.Version) {
		t.Fatal("candidate revision or version mismatch")
	}
	for name, image := range map[string]candidateImage{"grindstone": c.Backend, "grindstone-web": c.Web} {
		if image.Tag != name+":"+c.Version+"-"+c.Revision || !regexp.MustCompile(`^sha256:[0-9a-f]{64}$`).MatchString(image.Digest) {
			t.Fatalf("invalid %s candidate identity", name)
		}
		format := `{{.Id}} {{index .Config.Labels "org.opencontainers.image.version"}} {{index .Config.Labels "org.opencontainers.image.revision"}}`
		if got := strings.TrimSpace(run(t, ".", nil, "docker", "image", "inspect", "--format", format, image.Tag)); got != image.Digest+" "+c.Version+" "+c.Revision {
			t.Fatalf("%s does not match the candidate manifest", name)
		}
	}
	t.Logf("candidate %s revision %s backend %s web %s", c.Version, c.Revision, c.Backend.Digest, c.Web.Digest)
	return &c
}
