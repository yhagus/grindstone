package deployment_test

import (
	"bytes"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseIsolation(t *testing.T) {
	if os.Getenv("GRINDSTONE_CANDIDATE") == "" {
		t.Skip("requires a release candidate")
	}
	d := checkOut(t, nameImages(t))
	d.make(t, "setup")
	// Many independent sign-ins from one test host.
	d.writeEnv(t, d.readEnv(t)+"\nAUTH_THROTTLE_LOGIN=100/1m\nTHROTTLE_LIMIT=2000\n")
	d.addReceiver(t)
	d.make(t, "up")
	d.make(t, "deploy-db-migrate")
	d.make(t, "deploy-db-seed")
	d.make(t, "deploy-storage-init")
	d.requireContainers(t, "api", "postgres", "queue", "receiver", "redis", "rustfs", "web")
	d.releaseBrowser(t, "isolation", "E2E_RECEIPTS="+filepath.Join(d.dir, "receipts", "events"))
}

// Only the queue trusts the temporary certificate. The receiver has no
// published ports or access to the application network.
func (d *deployment) addReceiver(t *testing.T) {
	t.Helper()
	cert, key := selfSigned(t, "receiver.test")
	if err := os.Mkdir(filepath.Join(d.dir, "receipts"), 0700); err != nil {
		t.Fatal(err)
	}
	for file, data := range map[string]string{"receiver.crt": cert, "receiver.key": key} {
		if err := os.WriteFile(filepath.Join(d.dir, file), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	// Derive a subnet from the disposable project ID to allow concurrent runs.
	offset := crc32.ChecksumIEEE([]byte(d.project)) % 32 * 8
	node, err := os.ReadFile(filepath.Join(d.dir, "web", ".nvmrc"))
	if err != nil {
		t.Fatal(err)
	}
	d.env = append(d.env, "RECEIVER_NODE="+strings.TrimSpace(string(node)), fmt.Sprintf("RECEIVER_SUBNET=192.31.196.%d/29", offset))

	// Keep the override in effect for the checkout's teardown as well.
	script := filepath.Join(d.dir, "scripts", "deploy.sh")
	data, err := os.ReadFile(script)
	if err != nil {
		t.Fatal(err)
	}
	local := []byte("-f deploy/compose/compose.deploy.local.yaml")
	withReceiver := []byte("-f deploy/compose/compose.deploy.local.yaml -f tests/deployment/testdata/receiver.yaml")
	if err := os.WriteFile(script, bytes.Replace(data, local, withReceiver, 1), 0755); err != nil {
		t.Fatal(err)
	}
}
