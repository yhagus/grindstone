package deployment_test

import (
	"archive/tar"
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

// Exercise the same inspection command as the build. Stand in only for Docker's
// inspect and save commands, with a deleted secret in the first of two layers.
func TestCandidateRejectsDeletedSecret(t *testing.T) {
	dir := t.TempDir()
	docker := `#!/bin/sh
case "$2" in
    inspect) echo '[{"Config":{"Labels":{"org.opencontainers.image.revision":"rev","org.opencontainers.image.version":"1.0.0"}},"Id":"image"}]' ;;
    save) cat "$0.tar" ;;
    *) exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(docker), 0700); err != nil {
		t.Fatal(err)
	}
	archive := func(files map[string]string) string {
		t.Helper()
		var buf strings.Builder
		w := tar.NewWriter(&buf)
		for name, body := range files {
			if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0600, Size: int64(len(body))}); err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write([]byte(body)); err != nil {
				t.Fatal(err)
			}
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	saved := archive(map[string]string{
		"manifest.json": `[{"Config":"config","Layers":["early.tar","late.tar"]}]`,
		"config":        "{}",
		"early.tar":     archive(map[string]string{"app/config": "JWT_SECRET=synthetic-canary"}),
		"late.tar":      archive(map[string]string{"app/.wh.config": ""}),
	})
	if err := os.WriteFile(filepath.Join(dir, "docker.tar"), []byte(saved), 0600); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(dir, "candidate.json")
	cmd := exec.CommandContext(t.Context(), "python3", "../../scripts/inspect-candidate.py", "1.0.0", "rev", "backend", "web", manifest)
	cmd.Env = append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err == nil || strings.TrimSpace(string(out)) != "candidate rejected: possible embedded secret" {
		t.Fatal("inspection must reject a superseded secret without printing it")
	}
	if _, err := os.Stat(manifest); !os.IsNotExist(err) {
		t.Fatal("inspection left a manifest")
	}
}
