package migration_test

import (
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

func (s overdueDashboard) exportSource() string {
	return `"dashboardId":"` + s.dashboardID + `","widgetId":"` + s.widgetID + `"`
}

func testReportExports(t *testing.T) {
	store := startStorage(t)
	t.Setenv("EXPORT_TTL", "2h")
	t.Setenv("STORAGE_CLEANUP_INTERVAL", "1s")
	t.Setenv("RECURRENCE_DISPATCH_INTERVAL", "1s")
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("scheduled runs", func(t *testing.T) { testScheduledReports(t, a, store) })
	t.Run("saved report rights", func(t *testing.T) { testReportExportRights(t, a) })
	s := newOverdueDashboard(t, a, "report-files")
	r := exportRoute{s.base, s.path("report-exports"), s.reader}
	for _, format := range []string{"csv", "xlsx", "pdf"} {
		file, body := r.file(t, `{"format":"`+format+`",`+s.exportSource()+`}`)
		rows := sheetContents(t, format, body)
		contents := strings.Join(rows, "\n")
		if format == "pdf" {
			requireRows(t, format, rows, "Total", "7")
		} else {
			requireRows(t, format, rows, "Total|7")
		}
		for _, visible := range []string{"Overdue", "DUE-1", "DUE-2", "DUE-3", "DUE-4", "DUE-5", "DUE-6", "DUE-7", "Review 1", "Review 6", "Kirim", "日本語"} {
			if !strings.Contains(contents, visible) {
				t.Errorf("%s omitted %q: %s", format, visible, contents)
			}
		}
		if strings.Count(contents, "DUE-") != 7 {
			t.Errorf("%s expected seven details, got %s", format, contents)
		}
		for _, secret := range []string{"DUE-8", "Finance", "No deadline", "Classified", "cost", "Private filter operand"} {
			if strings.Contains(contents, secret) {
				t.Errorf("%s contained %q", format, secret)
			}
		}
		exportRoute{s.base, r.path, s.owner}.link(t, file.ID, 404, "NOT_FOUND")
	}
	// Preserve a schedule when a widget is resized, prune it when removed.
	path := s.path("report-schedules")
	apiHTTP(t, s.base, "POST", path, `{"format":"xlsx","frequency":"daily","timeOfDay":"08:30",`+s.exportSource()+`}`, s.reader, 201, "")
	dashboard := s.path("reporting-dashboards/" + s.dashboardID)
	apiHTTP(t, s.base, "PUT", dashboard, `{"name":"Review","scope":"workspace","revision":1,"widgets":[{"widgetId":"`+s.widgetID+`","width":2}]}`, s.owner, 200, "")
	b, _ := apiHTTP(t, s.base, "GET", path, "", s.reader, 200, "")
	if len(decoded[struct{ Schedules []reportSchedule }](t, b).Schedules) != 1 || strings.Contains(string(b), "Private filter operand") {
		t.Errorf("resizing lost a schedule or revealed a filter: %s", b)
	}
	s.revokeFourth(t)
	for _, file := range r.history(t) {
		r.link(t, file.ID, 409, "EXPORT_OUTDATED")
	}
	fresh, body := r.file(t, `{"format":"csv",`+s.exportSource()+`}`)
	requireRows(t, "after losing one item", sheetContents(t, "csv", body), "Total|6")
	apiHTTP(t, s.base, "PUT", dashboard, `{"name":"Review","scope":"workspace","revision":2,"widgets":[]}`, s.owner, 200, "")
	b, _ = apiHTTP(t, s.base, "GET", path, "", s.reader, 200, "")
	if len(decoded[struct{ Schedules []reportSchedule }](t, b).Schedules) != 0 {
		t.Errorf("widget removed but schedule remains: %s", b)
	}
	r.link(t, fresh.ID, 409, "EXPORT_OUTDATED")
}

type reportSchedule struct {
	ID, ReportID, WidgetID, DashboardID, Format, Frequency, Weekday, TimeOfDay, TimeZone string
	NextAt                                                                               *time.Time
	Paused                                                                               bool
}

func testScheduledReports(t *testing.T, a identityAdmin, store support.Storage) {
	s := newOverdueDashboard(t, a, "report-schedule")
	s.prefer(t, s.reader, `"timeZone":"Asia/Jakarta"`)
	path := s.path("report-schedules")
	r := exportRoute{s.base, s.path("report-exports"), s.reader}
	b, _ := apiHTTP(t, s.base, "POST", path, `{"format":"csv","frequency":"weekly","weekday":"monday","timeOfDay":"09:30","timeZone":"UTC",`+s.exportSource()+`}`, s.reader, 201, "")
	schedule := decoded[reportSchedule](t, b)
	if schedule.WidgetID != s.widgetID || schedule.DashboardID != s.dashboardID || schedule.NextAt == nil || schedule.NextAt.UTC().Format("Monday 15:04") != "Monday 02:30" || schedule.TimeZone != "Asia/Jakarta" || schedule.Paused {
		t.Fatalf("schedule = %s, want Monday at 09:30 in Jakarta", b)
	}
	target := path + "/" + schedule.ID
	apiHTTP(t, s.base, "DELETE", target, "", s.owner, 404, "NOT_FOUND")
	b, _ = apiHTTP(t, s.base, "PATCH", target, `{"paused":true}`, s.reader, 200, "")
	if paused := decoded[reportSchedule](t, b); !paused.Paused || paused.NextAt != nil {
		t.Fatalf("paused schedule = %s, want no next run", b)
	}
	apiHTTP(t, s.base, "PATCH", target, `{"paused":false}`, s.reader, 200, "")
	// A second worker picks up the expired claim while the first still holds its
	// uploaded file. Exactly one completion can reach history.
	_, _, stop := startServer(t, generousLimits...)
	release := s.state.HoldTable(t, "file_export_contents")
	s.state.MakeReportDue(t, schedule.ID)
	s.state.AwaitBlocked(t, 1)
	s.state.ExpireClaim(t, s.state.LatestEventOf(t, "export.generate"))
	s.state.AwaitBlocked(t, 2)
	release()
	files := r.history(t)
	if len(files) != 1 || files[0].WidgetID != s.widgetID || files[0].ScheduleID != schedule.ID || files[0].ExpiresAt.Sub(files[0].CreatedAt) != 2*time.Hour {
		t.Fatalf("scheduled history = %+v, want one file retained for two hours", files)
	}
	e := r.wait(t, files[0].ID)
	stop()
	prefix := "exports/" + s.w.ID + "/" + e.ID + "/"
	support.Poll(t, generationLimit, "one retained file after replay", func() bool { return len(storedKeys(t, store, prefix)) == 1 })
	before := time.Now()
	link := r.link(t, e.ID, 200, "")
	if link.ExpiresAt.Before(before.Add(58*time.Second)) || link.ExpiresAt.After(time.Now().Add(time.Minute)) || !strings.Contains(link.URL, "X-Amz-Expires=60") {
		t.Errorf("report link expires at %s, want 60 seconds", link.ExpiresAt)
	}
	_, body := link.get(t)
	rows := sheetContents(t, "csv", body)
	requireRows(t, "scheduled report", rows, "Total|7")
	requireRows(t, "scheduled details", rows, "DUE-1|Review 1|1", "DUE-2|Review 2|1", "DUE-3|Review 3|1", "DUE-4|Review 4|1", "DUE-5|Review 5|1", "DUE-6|Review 6|1", "DUE-7|Kirim 日本語|1")
	if strings.Count(body, "DUE-") != 7 || len(r.history(t)) != 1 {
		t.Error("expected seven overdue items and one history entry after replay")
	}
	// Keep the only generator busy, dispatch another run, then remove the
	// filter field before the queued run can read any source data.
	release = s.state.HoldTable(t, "file_export_contents")
	r.request(t, `{"format":"csv",`+s.exportSource()+`}`)
	s.state.AwaitBlocked(t, 1)
	s.state.MakeReportDue(t, schedule.ID)
	support.Poll(t, generationLimit, "a scheduled export waiting in the queue", func() bool {
		files = r.history(t)
		return len(files) == 3 && files[0].ScheduleID == schedule.ID && files[0].State == "pending"
	})
	s.edit(t, s.owner, s.roles(t)["Reviewer"], `"grants":`+jsonOf(all("work_item.export", "work_item.view", "folder.view")), 200, "")
	release()
	if failed := r.wait(t, files[0].ID); failed.State != "failed" || failed.Failure != "ACCESS_LOST" {
		t.Errorf("queued run after filter access lost = %+v", failed)
	}
	r.link(t, e.ID, 409, "EXPORT_OUTDATED")
	b, _ = apiHTTP(t, s.base, "GET", path, "", s.reader, 200, "")
	if list := decoded[struct{ Schedules []reportSchedule }](t, b).Schedules; len(list) != 1 || !list[0].Paused || list[0].NextAt != nil {
		t.Errorf("failed schedule should pause: %s", b)
	}
	apiHTTP(t, s.base, "PATCH", target, `{"paused":false}`, s.reader, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "DELETE", target, "", s.reader, 204, "")
	b, _ = apiHTTP(t, s.base, "GET", path, "", s.reader, 200, "")
	if len(decoded[struct{ Schedules []reportSchedule }](t, b).Schedules) != 0 {
		t.Fatalf("deleted schedule still listed: %s", b)
	}
	key := storedKeys(t, store, prefix)[0]
	s.state.ExpireFileExport(t, e.ID)
	r.link(t, e.ID, 404, "NOT_FOUND")
	awaitGone(t, store, key)
}

func testReportExportRights(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "report-rights", "HRS")
	grants := all("folder.view", "work_item.view", "work_item.view_field", "work_item.export", "time_entry.view_others")
	_, reader := s.member(t, "hours-reader", s.role(t, "Reporter", grants...))
	cost := s.field(t, "cost", "Cost", "select", `{"options":[{"name":"Classified","color":"#0091ff"}]}`)
	s.enable(t, "projects/"+s.project.ID, activation(cost, true, false, ""))
	item := s.newItem(t, s.list.ID, "Panduan 日本語", setting("cost", `"`+cost.option(t, "Classified")+`"`))
	s.state.DateItemCreation(t, item.ID, "2026-03-03T12:00:00Z")
	s.enterTime(t, s.owner, item.ID, "Call", span("2026-03-03T16:30:00Z", 60), 201, "")
	r := exportRoute{s.base, s.path("report-exports"), reader}
	makeSource := func(measure, extra string) string {
		t.Helper()
		b, _ := apiHTTP(t, s.base, "POST", s.path("reports"), `{"name":"Maret","presentation":"table","query":{"measure":"`+measure+`","projectId":"`+s.project.ID+`","from":"2026-03-01","to":"2026-03-03","timeZone":"Asia/Jakarta"`+extra+`}}`, reader, 201, "")
		return `"reportId":"` + decoded[struct{ ID string }](t, b).ID + `"`
	}
	effort := makeSource("effort", "")
	group := makeSource("count", `,"groupBy":"cost"`)
	apiHTTP(t, s.base, "POST", r.path, `{"format":"csv",`+effort+`}`, s.owner, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "POST", r.path, `{"format":"csv"}`, reader, 400, "VALIDATION_FAILED")
	apiHTTP(t, s.base, "POST", s.path("report-schedules"), `{"format":"pdf",`+group+`,"frequency":"weekly","timeOfDay":"13:15"}`, reader, 400, "VALIDATION_FAILED")
	grouped, body := r.file(t, `{"format":"csv",`+group+`}`)
	requireRows(t, "grouped", sheetContents(t, "csv", body), "HRS-1|Panduan 日本語|Classified|1")
	var timed fileExport
	for _, format := range []string{"csv", "xlsx", "pdf"} {
		timed, body = r.file(t, `{"format":"`+format+`",`+effort+`}`)
		rows := sheetContents(t, format, body)
		if format == "pdf" {
			requireRows(t, format, rows, "From", "2026-03-01", "To", "2026-03-03", "Unit", "seconds", "Total", "1800")
		} else {
			requireRows(t, format, rows, "From|2026-03-01", "To|2026-03-03", "Unit|seconds", "Total|1800")
			requireRows(t, format, rows, "HRS-1|Panduan 日本語|HRS|actual|1800")
		}
	}
	change := func(next []roleGrant) {
		t.Helper()
		s.edit(t, s.owner, s.roles(t)["Reporter"], `"grants":`+jsonOf(next), 200, "")
	}
	change(all("folder.view", "work_item.view", "work_item.export", "time_entry.view_others"))
	r.link(t, grouped.ID, 409, "EXPORT_OUTDATED")
	apiHTTP(t, s.base, "POST", r.path, `{"format":"csv",`+group+`}`, reader, 404, "NOT_FOUND")
	change(all("folder.view", "work_item.view", "work_item.view_field", "work_item.export"))
	r.link(t, timed.ID, 409, "EXPORT_OUTDATED")
	r.link(t, grouped.ID, 200, "")
	change(all("folder.view", "work_item.view", "work_item.view_field"))
	r.link(t, grouped.ID, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, s.base, "GET", s.path("report-schedules"), "", reader, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, s.base, "POST", r.path, `{"format":"csv",`+effort+`}`, reader, 403, "AUTH_FORBIDDEN")
}
