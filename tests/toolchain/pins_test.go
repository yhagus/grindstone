// Package toolchain_test checks that `make pins-check` notices when two files
// disagree about the version of the same tool or image.
package toolchain_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// pinned names the files and directories that record or repeat a version.
var pinned = []string{
	"go.mod", "Dockerfile", "buf.gen.yaml", "compose.yaml", "deploy", "tests",
	"web/.nvmrc", "web/package.json", "web/Dockerfile", "web/README.md",
}

func TestPins(t *testing.T) {
	t.Chdir("../..")
	checker := filepath.Join(t.TempDir(), "check-pins")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", checker, "scripts/check-pins.go").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	check := func(t *testing.T, root string) (string, error) {
		out, err := exec.CommandContext(t.Context(), checker, root).CombinedOutput()
		return string(out), err
	}

	if out, err := check(t, copyPins(t)); err != nil {
		t.Fatalf("the recorded pins disagree: %v\n%s", err, out)
	}

	// Each case makes one file disagree with the others. The replacements match
	// any version, so an upgrade of the project does not touch this table.
	for _, drift := range []struct{ name, file, pattern, replacement, want string }{
		{"Go image", "Dockerfile", `golang:[\d.]+`, "golang:1.0.0", "Dockerfile has Go 1.0.0"},
		{"Protobuf generator", "buf.gen.yaml", `protoc-gen-go@v[\d.]+`, "protoc-gen-go@v1.0.0", "buf.gen.yaml has protoc-gen-go 1.0.0"},
		{"Kratos generator", "buf.gen.yaml", `(protoc-gen-go-http/v3)@v[\d.]+`, "$1@v3.9.9", "buf.gen.yaml has protoc-gen-go-http 3.9.9"},
		{"Node.js image", "web/Dockerfile", `node:[\d.]+`, "node:1.0.0", "web/Dockerfile has Node.js 1.0.0"},
		{"Node.js engine", "web/package.json", `"node": "[\d.]+"`, `"node": "1.0.0"`, "web/package.json (engines) has Node.js 1.0.0"},
		{"pnpm engine", "web/package.json", `"pnpm": "[\d.]+"`, `"pnpm": "1.0.0"`, "web/package.json (engines) has pnpm 1.0.0"},
		{"pnpm instructions", "web/README.md", `pnpm@[\d.]+`, "pnpm@1.0.0", "web/README.md has pnpm 1.0.0"},
		{"missing version", "Dockerfile", `golang:[\d.]+-alpine`, "golang:alpine", "Dockerfile has no Go version"},
		{"image in Compose", "compose.yaml", `( +)service: redis\n`, "$0\n        image: redis:7-alpine\n", "compose.yaml pins redis:7-alpine"},
		{"image in a deployment", "deploy/compose/compose.deploy.local.yaml", `( +)service: redis\n`, "$0\n        image: redis:7-alpine\n", "compose.deploy.local.yaml pins redis:7-alpine"},
		{"image in a test", "tests/support/database.go", `Image\(t, "postgres"\)`, `"postgres:17-alpine"`, "tests/support/database.go pins postgres:17-alpine"},
	} {
		t.Run(drift.name, func(t *testing.T) {
			root := copyPins(t)
			file := filepath.Join(root, drift.file)
			before, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			after := regexp.MustCompile(drift.pattern).ReplaceAllString(string(before), drift.replacement)
			if after == string(before) {
				t.Fatalf("%s has nothing that matches %s", drift.file, drift.pattern)
			}
			if err := os.WriteFile(file, []byte(after), 0o644); err != nil {
				t.Fatal(err)
			}
			out, err := check(t, root)
			if err == nil || !strings.Contains(out, drift.want) {
				t.Errorf("check = %v, want a failure that says %q:\n%s", err, drift.want, out)
			}
		})
	}
}

// copyPins copies the pinned files, so a case never edits the project.
func copyPins(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range pinned {
		target := filepath.Join(root, name)
		info, err := os.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		if info.IsDir() {
			if err := os.CopyFS(target, os.DirFS(name)); err != nil {
				t.Fatal(err)
			}
			continue
		}
		body, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}
