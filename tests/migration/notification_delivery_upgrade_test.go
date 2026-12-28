package migration_test

import (
	"os/exec"
	"slices"
	"testing"
	"time"

	"grindstone/tests/support"
)

// TestNotificationDeliveryUpgrade takes an inbox from before the choices of delivery through the
// migration, its rollback with filled tables and the migration again.
func TestNotificationDeliveryUpgrade(t *testing.T) {
	const migration = "00028_notification_delivery.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	service := startPushService(t)
	serve := func() (a identityAdmin, stop func() string) {
		t.Helper()
		addr, _, stop := startServer(t, append([]string{"NOTIFICATION_INTERVAL=1s", "VAPID_PRIVATE_KEY=" + vapidKey}, generousLimits...)...)
		return newRoleAdmin(t, addr), stop
	}
	const muted = `{"events":[{"event":"followed_items","inbox":false,"email":"off","push":"off"}]}`

	var s workplace
	var item workItem
	func() {
		a, stop := serve()
		defer stop()
		s = a.newWorkplace(t, "delivery-legacy", "OLD")
		ada, token := s.member(t, "delivery-legacy-ada", s.roles(t)["Member"])
		item = s.newItem(t, s.list.ID, "Ship", assignment("", ada)+`,"dueDate":"`+inDays(1)+`"`)
		support.Poll(t, 30*time.Second, "the due date", func() bool { return slices.Contains(s.arrived(t, token), "due OLD-1") })
		s.settings(t, token, muted)
		apiHTTP(t, s.base, "PUT", s.path("notification-settings/projects/"+s.project.ID), muted, token, 200, "")
		apiHTTP(t, s.base, "PUT", "auth/push-subscription", service.subscription("/ada"), token, 204, "")
		s.settle(t)
	}()

	requireTables := func(when string, migrated bool) {
		t.Helper()
		for _, table := range []string{"notification_settings", "notification_choices", "push_subscriptions"} {
			if got := state.HasTable(t, table); got != migrated {
				t.Errorf("%s the table %s exists = %t, want %t", when, table, got, migrated)
			}
		}
	}
	rollBack()
	migrate("down")
	requireTables("after the rollback", false)
	migrate("up")
	requireTables("after the second upgrade", true)
	migrateAll(t, migration)

	a, _ := serve()
	s.identityAdmin, s.owner = a, a.signIn(t, "delivery-legacy").AccessToken
	ada := a.signIn(t, "delivery-legacy-ada").AccessToken
	// The assignment stayed, the due date is told again, and the choices are the defaults.
	support.Poll(t, 30*time.Second, "the due date after the upgrade", func() bool { return slices.Contains(s.arrived(t, ada), "due OLD-1") })
	s.editItem(t, s.owner, s.readItem(t, s.owner, item.ID), `"title":"Shipped"`, 200, "")
	s.settle(t)
	s.requireArrived(t, ada, "assigned_item OLD-1", "due OLD-1", "subscribed OLD-1")
}
