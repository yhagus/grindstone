package migration_test

import (
	"os/exec"
	"strings"
	"testing"
)

// Report scheduling can be rolled back without discarding older file kinds,
// their authorization manifests or the underlying saved report.
func TestReportExportUpgrade(t *testing.T) {
	const migration = "00055_report_exports.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	startStorage(t)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	addr, _, stop := startServer(t, generousLimits...)
	s := newRoleAdmin(t, addr).newWorkplace(t, "export-upgrade", "OLD")
	s.newItem(t, s.list.ID, "Earlier item", "")
	r := exportRoute{s.base, s.path("work-item-exports"), s.owner}
	earlier, _ := r.file(t, `{"format":"json"}`)
	b, _ := apiHTTP(t, s.base, "POST", s.path("reports"), `{"name":"Earlier report","presentation":"bar","query":{"measure":"count"}}`, s.owner, 201, "")
	id := decoded[struct{ ID string }](t, b).ID
	source := `"reportId":"` + id + `"`
	schedule := `{"format":"pdf","frequency":"daily","timeOfDay":"10:00",` + source + `}`
	apiHTTP(t, s.base, "POST", s.path("report-schedules"), schedule, s.owner, 201, "")
	exportRoute{s.base, s.path("report-exports"), s.owner}.file(t, `{"format":"csv",`+source+`}`)
	stop()
	rollBack()
	migrate("down")
	if state.HasTable(t, "report_schedules") {
		t.Fatal("rollback retained schedules")
	}
	migrate("up")
	migrateAll(t, migration)
	addr, _, _ = startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	r.base, r.token = a.base, a.signIn(t, "export-upgrade").AccessToken
	res, body := r.link(t, earlier.ID, 200, "").get(t)
	if res.StatusCode != 200 || !strings.Contains(body, `"title":"Earlier item"`) {
		t.Fatalf("legacy work item export returned %d: %s", res.StatusCode, body)
	}
	r.path = s.path("report-exports")
	if len(r.history(t)) != 0 {
		t.Error("rollback retained report exports")
	}
	_, body = r.file(t, `{"format":"csv",`+source+`}`)
	requireRows(t, "earlier report", sheetContents(t, "csv", body), "OLD-1|Earlier item|1")
	apiHTTP(t, r.base, "POST", s.path("report-schedules"), schedule, r.token, 201, "")
}
