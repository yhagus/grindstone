package storage_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestFixtureStaysInTests searches every command that the production image
// ships for the route of the fixture. The Dockerfile builds the same packages.
func TestFixtureStaysInTests(t *testing.T) {
	t.Chdir("../..")
	dir := t.TempDir()
	run(t, true, "go", "build", "-trimpath", "-ldflags=-s -w", "-o", dir+"/", "./cmd/...")
	for _, name := range []string{"server", "migrate", "seed", "setup", "storage", "queue", "healthcheck"} {
		if holdsFixture(t, filepath.Join(dir, name)) {
			t.Errorf("the command %s contains the signed transfer fixture", name)
		}
	}
	// The same search finds the fixture where it is.
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if !holdsFixture(t, self) {
		t.Error("the search does not find the fixture in the test that contains it")
	}
}

func holdsFixture(t *testing.T, binary string) bool {
	t.Helper()
	content, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Contains(content, []byte(fixturePath))
}
