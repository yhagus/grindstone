package deployment_test

import (
	"os"
	"testing"
)

// TestProductJourney uses the same images as TestDeployment and the concurrent
// page recovery rehearsal, each with its own installation.
func TestProductJourney(t *testing.T) {
	if os.Getenv("GRINDSTONE_CANDIDATE") == "" {
		t.Skip("set GRINDSTONE_CANDIDATE to rehearse a packaged release")
	}
	d := checkOut(t, nameImages(t))
	d.make(t, "setup")
	// All four browser journeys and their API clients share one loopback address.
	d.writeEnv(t, d.readEnv(t)+"\nTHROTTLE_LIMIT=2000\nAUTH_THROTTLE_LOGIN=200/1m\n")
	d.make(t, "up")
	d.requireContainers(t, "api", "postgres", "queue", "redis", "rustfs", "web")
	d.make(t, "deploy-db-migrate")
	d.make(t, "deploy-db-seed")
	d.make(t, "deploy-storage-init")
	d.releaseBrowser(t, "product")
}
