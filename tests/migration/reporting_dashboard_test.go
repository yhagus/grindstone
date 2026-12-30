package migration_test

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

type dashboardHeader struct {
	ID, Name, Scope, ProjectID string
	Revision                   int
	CanEdit                    bool
}

type dashboardView struct {
	Dashboard dashboardHeader
	Widgets   []struct {
		ID, Name, Presentation string
		Width                  int
		Result                 *deliveryReport
	}
}

func testReportingDashboards(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("viewer results", func(t *testing.T) { testDashboardResults(t, a) })
	s := a.newWorkplace(t, "board-owner", "BDS")
	viewerID, reader := s.member(t, "board-peer", s.roles(t)["Member"])
	path := s.path("reporting-dashboards")
	b, _ := apiHTTP(t, s.base, "POST", path, `{"name":"Only mine","scope":"personal","widgets":[]}`, s.owner, 201, "")
	personal := decoded[dashboardHeader](t, b)
	if !personal.CanEdit || personal.Scope != "personal" || personal.Revision != 1 || personal.Name != "Only mine" {
		t.Fatalf("personal dashboard = %+v", personal)
	}
	private := path + "/" + personal.ID
	apiHTTP(t, s.base, "GET", private, "", reader, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "DELETE", private, "", reader, 404, "NOT_FOUND")
	update := `{"name":"Project team","scope":"project","projectId":"` + s.project.ID + `","widgets":[],"revision":1}`
	apiHTTP(t, s.base, "PUT", private, update, s.owner, 200, "")
	apiHTTP(t, s.base, "PUT", private, update, s.owner, 409, "DASHBOARD_CHANGED")
	b, _ = apiHTTP(t, s.base, "GET", private, "", reader, 200, "")
	if d := decoded[dashboardView](t, b).Dashboard; d.Name != "Project team" || d.Scope != "project" || d.ProjectID != s.project.ID || d.Revision != 2 || d.CanEdit {
		t.Errorf("shared project dashboard = %+v", d)
	}
	apiHTTP(t, s.base, "PUT", private, update, reader, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, s.base, "DELETE", private, "", reader, 403, "AUTH_FORBIDDEN")
	s.assign(t, s.project.ID, viewerID, s.role(t, "No access"))
	apiHTTP(t, s.base, "GET", private, "", reader, 404, "NOT_FOUND")
	b, _ = apiHTTP(t, s.base, "GET", path, "", reader, 200, "")
	if strings.Contains(string(b), "Project team") || len(decoded[struct{ Dashboards []dashboardHeader }](t, b).Dashboards) != 0 {
		t.Errorf("project dashboard listed after revocation: %s", b)
	}
	apiHTTP(t, s.base, "DELETE", private, "", s.owner, 204, "")
	apiHTTP(t, s.base, "GET", private, "", s.owner, 404, "NOT_FOUND")
}

// The same seven records support the dashboard, its details and its export.
type overdueDashboard struct {
	workplace
	reader, readerID, dashboardID, widgetID, reportID string
	fourth                                            node
	hidden                                            workspaceRole
}

func newOverdueDashboard(t *testing.T, a identityAdmin, name string) overdueDashboard {
	t.Helper()
	s := a.newWorkplace(t, name, "DUE")
	grants := append(all("folder.view", "work_item.view", "work_item.export"), grant("view_field", "ALL", "due_date"))
	id, reader := s.member(t, name+"-peer", s.role(t, "Reviewer", grants...))
	hidden := s.role(t, "No access")
	finance := s.folder(t, s.project, "Finance", "")
	private := s.team.list(t, s.project, "Invoices", finance.ID)
	fourth := s.folder(t, s.project, "Delivery", "")
	extra := s.team.list(t, s.project, "Documents", fourth.ID)
	cost := s.field(t, "cost", "Cost", "select", `{"options":[{"name":"Classified","color":"#0091ff"}]}`)
	s.enable(t, "projects/"+s.project.ID, activation(cost, true, false, ""))
	overdue := `"dueDate":"2025-01-01",` + setting("cost", `"`+cost.option(t, "Classified")+`"`)
	for i := 1; i <= 6; i++ {
		s.newItem(t, s.list.ID, fmt.Sprintf("Review %d", i), overdue)
	}
	s.newItem(t, extra.ID, "Kirim 日本語", overdue)
	for i := 1; i <= 3; i++ {
		s.newItem(t, private.ID, fmt.Sprintf("Finance %d", i), overdue)
	}
	s.newItem(t, s.list.ID, "No deadline", "")
	s.assign(t, finance.ID, id, hidden)
	filter := allOf(condition("due_date", "before", relative("day", 0)), condition("title", "does_not_equal", word("Private filter operand")))
	body := `{"name":"Overdue","presentation":"number","query":{"measure":"count","projectId":"` + s.project.ID + `","filter":` + filter + `}}`
	b, _ := apiHTTP(t, s.base, "POST", s.path("reports"), body, s.owner, 201, "")
	reportID := decoded[struct{ ID string }](t, b).ID
	path := s.path("reporting-dashboards")
	b, _ = apiHTTP(t, s.base, "POST", path, `{"name":"Deadlines","scope":"workspace","widgets":[{"reportId":"`+reportID+`","width":1}]}`, s.owner, 201, "")
	dashboardID := decoded[dashboardHeader](t, b).ID
	b, _ = apiHTTP(t, s.base, "GET", path+"/"+dashboardID, "", reader, 200, "")
	got := decoded[dashboardView](t, b)
	if len(got.Widgets) != 1 || got.Widgets[0].Result == nil || got.Widgets[0].Result.Total != 7 || len(got.Widgets[0].Result.Rows) != 7 {
		t.Fatalf("reviewer dashboard = %s, want seven overdue items", b)
	}
	return overdueDashboard{workplace: s, reader: reader, readerID: id, dashboardID: dashboardID, widgetID: got.Widgets[0].ID, reportID: reportID, fourth: fourth, hidden: hidden}
}

func (d overdueDashboard) revokeFourth(t *testing.T) {
	t.Helper()
	d.assign(t, d.fourth.ID, d.readerID, d.hidden)
}

func testDashboardResults(t *testing.T, a identityAdmin) {
	s := newOverdueDashboard(t, a, "overdue")
	path := s.path("reporting-dashboards/" + s.dashboardID)
	reports := s.path("reports")
	b, _ := apiHTTP(t, s.base, "GET", path, "", s.owner, 200, "")
	owner := decoded[dashboardView](t, b)
	if len(owner.Widgets) != 1 || owner.Widgets[0].Result == nil || owner.Widgets[0].Result.Total != 10 || len(owner.Widgets[0].Result.Rows) != 10 {
		t.Fatalf("owner dashboard = %s, want ten overdue items", b)
	}
	apiHTTP(t, s.base, "POST", s.path("reporting-dashboards"), `{"name":"Copy","scope":"personal","widgets":[{"reportId":"`+s.reportID+`","width":1}]}`, s.reader, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "DELETE", reports+"/"+s.reportID, "", s.owner, 204, "")
	b, _ = apiHTTP(t, s.base, "POST", reports, `{"name":"Cost analysis","presentation":"pie","query":{"measure":"count","groupBy":"cost"}}`, s.owner, 201, "")
	cost := decoded[struct{ ID string }](t, b).ID
	apiHTTP(t, s.base, "PUT", path, `{"name":"Deadlines","scope":"workspace","revision":1,"widgets":[{"reportId":"`+cost+`","width":1},{"widgetId":"`+s.widgetID+`","width":2}]}`, s.owner, 200, "")
	b, _ = apiHTTP(t, s.base, "GET", path, "", s.owner, 200, "")
	if !strings.Contains(string(b), "Classified") {
		t.Errorf("owner grouping missing: %s", b)
	}
	check := func() *deliveryReport {
		t.Helper()
		b, _ := apiHTTP(t, s.base, "GET", path, "", s.reader, 200, "")
		d := decoded[dashboardView](t, b)
		if d.Dashboard.CanEdit || len(d.Widgets) != 2 || d.Widgets[0].Result != nil || d.Widgets[0].Width != 1 || d.Widgets[1].ID != s.widgetID || d.Widgets[1].Width != 2 || d.Widgets[1].Name != "Overdue" || d.Widgets[1].Presentation != "number" || d.Widgets[1].Result == nil {
			t.Fatalf("reopened layout = %s", b)
		}
		for _, secret := range []string{"Private filter operand", "Finance", "cost", "Classified", "Cost analysis", s.reportID, `"query"`} {
			if strings.Contains(string(b), secret) {
				t.Errorf("shared dashboard exposed %s", secret)
			}
		}
		return d.Widgets[1].Result
	}
	if got := check(); got.Total != 7 || len(got.Rows) != 7 || got.Rows[6].Title != "Kirim 日本語" || got.Rows[6].Key != "DUE-7" {
		t.Errorf("reader = %+v, want seven rows ending at DUE-7", got)
	}
	s.revokeFourth(t)
	if got := check(); got.Total != 6 || len(got.Rows) != 6 || got.Rows[5].Key != "DUE-6" {
		t.Errorf("reader after revocation = %+v, want six rows ending at DUE-6", got)
	}
	other := a.newWorkplace(t, "other-board", "DIFF")
	apiHTTP(t, s.base, "GET", other.path("reporting-dashboards/"+s.dashboardID), "", other.owner, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "POST", other.path("reporting-dashboards"), `{"name":"Wrong project","scope":"project","projectId":"`+s.project.ID+`","widgets":[]}`, other.owner, 404, "NOT_FOUND")
}

func TestReportingDashboardUpgrade(t *testing.T) {
	const migration = "00054_reporting_dashboards.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	addr, _, stop := startServer(t, generousLimits...)
	s := newRoleAdmin(t, addr).newWorkplace(t, "dashboard-legacy", "OLD")
	s.newItem(t, s.list.ID, "Before upgrade", "")
	b, _ := apiHTTP(t, s.base, "POST", s.path("reports"), `{"name":"Earlier report","presentation":"bar","query":{"measure":"count"}}`, s.owner, 201, "")
	reportID := decoded[struct{ ID string }](t, b).ID
	path := s.path("reporting-dashboards")
	body := `{"name":"Review","scope":"workspace","widgets":[{"reportId":"` + reportID + `","width":1}]}`
	apiHTTP(t, s.base, "POST", path, body, s.owner, 201, "")
	stop()
	rollBack()
	migrate("down")
	if state.HasTable(t, "reporting_dashboards") {
		t.Fatal("rollback retained dashboards")
	}
	migrate("up")
	migrateAll(t, migration)
	addr, _, _ = startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	token := a.signIn(t, "dashboard-legacy").AccessToken
	b, _ = apiHTTP(t, a.base, "POST", path, body, token, 201, "")
	b, _ = apiHTTP(t, a.base, "GET", path+"/"+decoded[dashboardHeader](t, b).ID, "", token, 200, "")
	d := decoded[dashboardView](t, b)
	if len(d.Widgets) != 1 || d.Widgets[0].Name != "Earlier report" || d.Widgets[0].Result == nil || d.Widgets[0].Result.Total != 1 || len(d.Widgets[0].Result.Rows) != 1 || d.Widgets[0].Result.Rows[0].Title != "Before upgrade" {
		t.Errorf("legacy dashboard = %s, want existing report and item", b)
	}
}
