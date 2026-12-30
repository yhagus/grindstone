package migration_test

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func testSavedReports(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("custom field access", func(t *testing.T) { testReportFieldAccess(t, a) })
	s := a.newWorkplace(t, "analytics-count", "COUNT")
	member := s.roles(t)["Member"]
	ada, reader := s.member(t, "count-ada", member)
	bob, _ := s.member(t, "count-bob", member)
	priorities := s.choices(t, priorityCatalog)
	urgent := `"priorityId":"` + priorities[0].ID + `",`
	high := `"priorityId":"` + priorities[1].ID + `",`
	for _, example := range []struct{ title, details, at string }{
		{"Before", "", "2025-02-28T16:59:59Z"},
		{"First", urgent + assignment(ada, ada, bob), "2025-02-28T17:00:00Z"},
		{"Also", urgent + assignment(ada, ada), "2025-03-01T12:00:00Z"},
		{"Filtered", "", "2025-03-02T12:00:00Z"},
		{"Last", high + assignment(ada, ada), "2025-03-30T16:59:59Z"},
		{"After", "", "2025-03-30T17:00:00Z"},
	} {
		item := s.newItem(t, s.list.ID, example.title, example.details)
		s.state.DateItemCreation(t, item.ID, example.at)
	}
	options := `,"from":"2025-03-01","to":"2025-03-30","timeZone":"Asia/Jakarta","filter":` + allOf(condition("title", "does_not_equal", word("Filtered")))
	count := s.projectReport(t, reader, "count", options)
	if count.Total != 3 || count.From != "2025-03-01" || count.To != "2025-03-30" || len(count.Rows) != 3 ||
		count.Rows[0].Title != "First" || count.Rows[1].Title != "Also" || count.Rows[2].Title != "Last" {
		t.Errorf("count = %+v, want First, Also and Last in 30 local days", count)
	}

	options += `,"groupBy":"assignees","segmentBy":"priority"`
	requireCountBreakdown(t, s.projectReport(t, reader, "count", options))
	query := `{"projectId":"` + s.project.ID + `","measure":"count"` + options + `}`
	reports := s.path("reports")
	var saved string
	for _, presentation := range []string{"table", "bar", "line", "pie", "number"} {
		body := `{"name":"Planning","presentation":"` + presentation + `","query":` + query + `}`
		b, _ := apiHTTP(t, s.base, "POST", reports, body, reader, 201, "")
		saved = reports + "/" + decoded[struct{ ID string }](t, b).ID
		b, _ = apiHTTP(t, s.base, "GET", saved, "", reader, 200, "")
		got := decoded[struct {
			Report struct{ Name, Presentation string }
			Query  struct{ GroupBy, SegmentBy, From, To, TimeZone string }
			Result deliveryReport
		}](t, b)
		if got.Report.Name != "Planning" || got.Report.Presentation != presentation || got.Query.GroupBy != "assignees" || got.Query.SegmentBy != "priority" || got.Query.From != "2025-03-01" || got.Query.To != "2025-03-30" || got.Query.TimeZone != "Asia/Jakarta" || !strings.Contains(string(b), `"text":"Filtered"`) {
			t.Errorf("reopened %s = %s, want the original definition", presentation, b)
		}
		requireCountBreakdown(t, got.Result)
	}
	apiHTTP(t, s.base, "GET", saved, "", s.owner, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "DELETE", saved, "", s.owner, 404, "NOT_FOUND")
	b, _ := apiHTTP(t, s.base, "GET", reports, "", s.owner, 200, "")
	if strings.Contains(string(b), "Planning") {
		t.Errorf("another member saw a personal report: %s", b)
	}
	limited := s.role(t, "Assignments hidden", append(all("folder.view", "work_item.view"), grant("view_field", "ALL", "priority"))...)
	s.assign(t, s.project.ID, ada, limited)
	b, _ = apiHTTP(t, s.base, "GET", saved, "", reader, 400, "VALIDATION_FAILED")
	if !strings.Contains(string(b), `"groupBy"`) || strings.Contains(string(b), "First") || strings.Contains(string(b), "total") || strings.Contains(string(b), "Filtered") {
		t.Errorf("a refused report may name only the invalid position: %s", b)
	}
	plain := s.projectReport(t, reader, "count", "")
	if slices.Contains(plain.GroupFields, "assignees") {
		t.Error("assignees still available after loss of access")
	}
	apiHTTP(t, s.base, "DELETE", saved, "", reader, 204, "")
	apiHTTP(t, s.base, "GET", saved, "", reader, 404, "NOT_FOUND")
}

func testReportFieldAccess(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "report-fields", "FLD")
	ada, reader := s.member(t, "report-reader", s.roles(t)["Member"])
	cost := s.field(t, "cost", "Cost", "select", `{"options":[{"name":"Low","color":"#0091ff"},{"name":"High","color":"#0091ff"}]}`)
	s.enable(t, "projects/"+s.project.ID, activation(cost, true, false, ""))
	finance := s.folder(t, s.project, "Finance", "")
	restricted := s.team.list(t, s.project, "Costs", finance.ID)
	inactive := s.team.list(t, s.project, "Other", "")
	s.enable(t, "lists/"+inactive.ID, activation(cost, false, false, ""))
	s.newItem(t, s.list.ID, "Visible", setting("cost", `"`+cost.option(t, "Low")+`"`))
	s.newItem(t, s.list.ID, "Empty", "")
	s.newItem(t, inactive.ID, "Disabled", "")
	s.newItem(t, restricted.ID, "Private", setting("cost", `"`+cost.option(t, "High")+`"`))
	s.assign(t, finance.ID, ada, s.role(t, "Without costs", all("folder.view", "work_item.view")...))
	grouped := s.projectReport(t, reader, "count", `,"groupBy":"cost"`)
	if grouped.Total != 2 || len(grouped.Points) != 2 || len(grouped.Rows) != 2 || grouped.Rows[0].Title != "Empty" || grouped.Rows[0].Group != "" || grouped.Rows[1].Title != "Visible" || grouped.Rows[1].Group != "Low" {
		t.Errorf("cost groups = %+v, want only the visible value and the genuinely empty one", grouped)
	}
	filtered := s.projectReport(t, reader, "count", `,"filter":`+allOf(condition("cost", "is_none_of", word(cost.option(t, "Low")))))
	if filtered.Total != 1 || len(filtered.Rows) != 1 || filtered.Rows[0].Title != "Empty" {
		t.Errorf("negative filter = %+v, want just Empty", filtered)
	}
}

func requireCountBreakdown(t *testing.T, report deliveryReport) {
	t.Helper()
	var points, rows []string
	for _, p := range report.Points {
		points = append(points, fmt.Sprintf("%s/%s=%d", p.Group, p.Breakdown, p.Value))
	}
	for _, r := range report.Rows {
		rows = append(rows, fmt.Sprintf("%s/%s=%s:%d", r.Group, r.Breakdown, r.Title, r.Value))
	}
	if report.Total != 4 || strings.Join(points, ",") != "count-ada/High=1,count-ada/Urgent=2,count-bob/Urgent=1" ||
		strings.Join(rows, ",") != "count-ada/High=Last:1,count-ada/Urgent=First:1,count-ada/Urgent=Also:1,count-bob/Urgent=First:1" {
		t.Errorf("grouped count = %+v, want four contributions across three groups", report)
	}
}

func TestSavedReportUpgrade(t *testing.T) {
	const migration = "00053_saved_reports.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	addr, _, stop := startServer(t, generousLimits...)
	s := newRoleAdmin(t, addr).newWorkplace(t, "report-legacy", "OLD")
	s.newItem(t, s.list.ID, "Before upgrade", "")
	reports := s.path("reports")
	const body = `{"name":"Created","presentation":"table","query":{"measure":"count"}}`
	apiHTTP(t, s.base, "POST", reports, body, s.owner, 201, "")
	stop()
	rollBack()
	migrate("down")
	if state.HasTable(t, "saved_reports") {
		t.Fatal("rollback left saved reports")
	}
	migrate("up")
	migrateAll(t, migration)
	addr, _, _ = startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	token := a.signIn(t, "report-legacy").AccessToken
	b, _ := apiHTTP(t, a.base, "GET", reports, "", token, 200, "")
	if strings.Contains(string(b), "Created") {
		t.Fatal("rollback retained a definition")
	}
	b, _ = apiHTTP(t, a.base, "POST", reports, body, token, 201, "")
	id := decoded[struct{ ID string }](t, b).ID
	b, _ = apiHTTP(t, a.base, "GET", reports+"/"+id, "", token, 200, "")
	if got := decoded[struct{ Result deliveryReport }](t, b).Result; got.Total != 1 || len(got.Rows) != 1 || got.Rows[0].Title != "Before upgrade" {
		t.Errorf("upgraded report = %+v, want the existing item", got)
	}
}
