package migration_test

import (
	"os/exec"
	"testing"
)

// A closure that predates dated snapshots keeps its final tally through the upgrade.
// There is no record of how a retired category counted on earlier days.
func TestDeliveryHistoryUpgrade(t *testing.T) {
	const migration = "00051_delivery_history.sql"
	startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollback := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	addr, _, stop := startServer(t, generousLimits...)
	s := newRoleAdmin(t, addr).newWorkplace(t, "delivery-upgrade", "OLD")
	done := s.newItem(t, s.list.ID, "Shipped", "")
	s.deliver(t, done, "Done")
	c := s.active(t, s.project.ID, done)
	s.closeCycle(t, s.owner, s.project.ID, c, "", 200, "")
	s.recategorize(t, s.owner, s.categories(t)[3], `"isCompleted":false,"isStarted":true`, 200, "")
	stop()
	rollback()
	migrate("down")
	migrate("up")
	migrateAll(t, migration)
	addr, _, _ = startServer(t, generousLimits...)
	s.identityAdmin = newRoleAdmin(t, addr)
	s.owner = s.signIn(t, "delivery-upgrade").AccessToken
	got := s.deliveryReport(t, s.owner, c, "velocity", "")
	if !got.Closed || got.Total != 1 || len(got.Rows) != 1 || got.Rows[0].Title != "Shipped" || got.Rows[0].Effect != "completed" {
		t.Errorf("legacy closure: %+v, want just Shipped, completed", got)
	}
}
