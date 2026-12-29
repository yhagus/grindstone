package migration_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

type datedSeconds struct {
	Date, StartDate string
	Seconds         int
}

type workedTime struct {
	Seconds     int
	Days, Weeks []datedSeconds
}

// String writes the sum and then the days and weeks, such as "60 = 03-02 30, 03-03 30; from 03-02 60"
// in minutes.
func (w workedTime) String() string {
	parts := func(sums []datedSeconds) string {
		texts := make([]string, len(sums))
		for n, s := range sums {
			texts[n] = fmt.Sprintf("%s %g", strings.TrimPrefix(s.Date+s.StartDate, "2026-"), float64(s.Seconds)/60)
		}
		return strings.Join(texts, ", ")
	}
	return fmt.Sprintf("%g = %s; from %s", float64(w.Seconds)/60, parts(w.Days), parts(w.Weeks))
}

type timesheetProject struct{ ID, Name string }

type timesheet struct {
	From, To, TimeZone, FirstWeekday string
	GeneratedAt                      time.Time
	HoursPerDay                      int
	Total                            workedTime
	Rows                             []struct {
		Person  *person
		Project timesheetProject
		Time    workedTime
	}
	People []struct {
		Person *person
		Time   workedTime
	}
	Projects []struct {
		Project timesheetProject
		Time    workedTime
	}
	Items []struct {
		ID, Key, Title           string
		Project                  timesheetProject
		Seconds, RecordedSeconds int
		Estimate                 *struct {
			Label, Unit                string
			Seconds, DifferenceSeconds *int
		}
	}
	CanExport bool
}

// name returns that of p, or "nobody".
func (p *person) name() string {
	if p == nil {
		return "nobody"
	}
	return p.Name
}

func (r timesheet) rows() []string {
	var lines []string
	for _, row := range r.Rows {
		lines = append(lines, row.Person.name()+" "+row.Project.Name+" "+row.Time.String())
	}
	return lines
}

func (r timesheet) people() []string {
	var lines []string
	for _, row := range r.People {
		lines = append(lines, row.Person.name()+" "+row.Time.String())
	}
	return lines
}

func (r timesheet) projects() []string {
	var lines []string
	for _, row := range r.Projects {
		lines = append(lines, row.Project.Name+" "+row.Time.String())
	}
	return lines
}

// items writes each work item in minutes, such as "KEY-1 Ship 30 of 90, 2 HOURS = 120 -30".
func (r timesheet) items() []string {
	var lines []string
	for _, i := range r.Items {
		line := fmt.Sprintf("%s %s %g of %g", i.Key, i.Title, float64(i.Seconds)/60, float64(i.RecordedSeconds)/60)
		if e := i.Estimate; e != nil {
			line += strings.TrimSuffix(", "+e.Label+" "+e.Unit, " ")
			if e.Seconds != nil && e.DifferenceSeconds != nil {
				line += fmt.Sprintf(" = %g %g", float64(*e.Seconds)/60, float64(*e.DifferenceSeconds)/60)
			} else if e.Seconds != nil || e.DifferenceSeconds != nil {
				line += " half a comparison"
			}
		}
		lines = append(lines, line)
	}
	return lines
}

func (s team) timesheet(t *testing.T, token, query string, status int, code string) timesheet {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("timesheet?"+query), "", token, status, code)
	return decoded[timesheet](t, b)
}

func requireLines(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s are\n%s\nwant\n%s", what, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func requireTotal(t *testing.T, what string, got workedTime, want string) {
	t.Helper()
	if got.String() != want {
		t.Errorf("%s is %s, want %s", what, got, want)
	}
}

func (s team) prefer(t *testing.T, token, changes string) {
	t.Helper()
	apiHTTP(t, s.base, "PATCH", "auth/me/preferences", "{"+changes+"}", token, 200, "")
}

const march = "from=2026-03-01&to=2026-03-31"

// testTimesheets reports and exports time on a server of its own. The clean-up looks every
// second.
func testTimesheets(t *testing.T) {
	store := startStorage(t)
	t.Setenv("STORAGE_CLEANUP_INTERVAL", "1s")
	// One server at a time takes the work of a queue, or it is unknown which one does.
	t.Run("a small installation", testSmallTimesheets)
	t.Run("workers", func(t *testing.T) { testTimesheetWorkers(t, store) })
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("days and weeks", func(t *testing.T) { testTimesheetCalendar(t, a) })
	t.Run("sums", func(t *testing.T) { testTimesheetSums(t, a) })
	t.Run("hidden time", func(t *testing.T) { testHiddenTimesheets(t, a) })
	t.Run("estimates", func(t *testing.T) { testTimesheetEstimates(t, a) })
	t.Run("files", func(t *testing.T) { testTimesheetFiles(t, a) })
	t.Run("words in files", func(t *testing.T) { testTimesheetWords(t, a) })
	t.Run("other separators in files", func(t *testing.T) { testTimesheetSeparators(t, a) })
	t.Run("access to files", func(t *testing.T) { testTimesheetFileAccess(t, a) })
	t.Run("the end of files", func(t *testing.T) { testTimesheetExpiry(t, a, store) })
	t.Run("limits", func(t *testing.T) { testTimesheetLimits(t, a) })
}

// testTimesheetCalendar works on either side of midnights in several calendars.
func testTimesheetCalendar(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "sheet-days", "DAYS")
	_, token := s.member(t, "sheet-days-ada", s.roles(t)["Member"])
	item := s.newItem(t, s.list.ID, "Ship", "")
	work := func(start string, minutes int) timeEntry {
		t.Helper()
		entry, _ := s.enterTime(t, token, item.ID, "Work", span(start, minutes), 201, "")
		return entry
	}
	report := func(query, want string) timesheet {
		t.Helper()
		r := s.timesheet(t, token, query, 200, "")
		requireTotal(t, query, r.Total, want)
		return r
	}

	if r := report(march, "0 = ; from "); len(r.Rows)+len(r.People)+len(r.Projects)+len(r.Items) != 0 || r.TimeZone != "UTC" || r.FirstWeekday != "monday" || r.HoursPerDay != 8 {
		t.Errorf("without time the report is %+v", r)
	}
	// Midnight from Tuesday to Wednesday in Jakarta is at 17:00 on Tuesday in UTC.
	first, second := work("2026-03-03T16:30:00Z", 30), work("2026-03-03T17:00:00Z", 30)
	report(march, "60 = 03-03 60; from 03-02 60")
	if r := report(march+"&timeZone=Asia/Jakarta", "60 = 03-03 30, 03-04 30; from 03-02 60"); r.TimeZone != "Asia/Jakarta" {
		t.Errorf("the time zone is %q, want that of the device", r.TimeZone)
	}
	s.prefer(t, token, `"timeZone":"Asia/Jakarta"`)
	report(march+"&timeZone=America/New_York", "60 = 03-03 30, 03-04 30; from 03-02 60")
	// The last day of a period ends at its midnight, and the first begins there.
	report("from=2026-03-01&to=2026-03-03", "30 = 03-03 30; from 03-02 30")
	report("from=2026-03-04&to=2026-03-04", "30 = 03-04 30; from 03-02 30")
	s.dropTime(t, token, item.ID, first.ID, 204, "")
	s.dropTime(t, token, item.ID, second.ID, 204, "")

	// One interval across the midnight from Sunday to Monday, in every calendar.
	night := work("2026-03-08T16:30:00Z", 60)
	for weekday, want := range map[string]string{"monday": "03-02 30, 03-09 30", "sunday": "03-08 60", "saturday": "03-07 60"} {
		s.prefer(t, token, `"firstWeekday":"`+weekday+`"`)
		if r := report(march, "60 = 03-08 30, 03-09 30; from "+want); r.FirstWeekday != weekday {
			t.Errorf("the weeks begin on %q, want %s", r.FirstWeekday, weekday)
		}
	}
	s.dropTime(t, token, item.ID, night.ID, 204, "")

	// The Sunday on which the clocks in Berlin go forward has 23 hours, and the one on which
	// they go back 25. In Cairo the first hour of a Friday is missing, midnight included.
	s.prefer(t, token, `"firstWeekday":"monday","timeZone":"Europe/Berlin"`)
	for _, c := range []struct {
		zone, start, query, want string
		minutes                  int
	}{
		{"Europe/Berlin", "2026-03-28T22:30:00Z", march, "1440 = 03-28 30, 03-29 1380, 03-30 30; from 03-23 1410, 03-30 30", 1440},
		{"Europe/Berlin", "2025-10-25T21:30:00Z", "from=2025-10-01&to=2025-10-31", "1560 = 2025-10-25 30, 2025-10-26 1500, 2025-10-27 30; from 2025-10-20 1530, 2025-10-27 30", 1560},
		{"Africa/Cairo", "2026-04-23T21:30:00Z", "from=2026-04-01&to=2026-04-30", "60 = 04-23 30, 04-24 30; from 04-20 60", 60},
	} {
		s.prefer(t, token, `"timeZone":"`+c.zone+`"`)
		entry := work(c.start, c.minutes)
		report(c.query, c.want)
		s.dropTime(t, token, item.ID, entry.ID, 204, "")
	}

	// Only recorded time counts.
	s.startTimer(t, token, item.ID, "", 201, "")
	today := time.Now().UTC()
	report("from="+today.AddDate(0, 0, -2).Format(time.DateOnly)+"&to="+today.AddDate(0, 0, 2).Format(time.DateOnly), "0 = ; from ")

	for query, field := range map[string]string{
		"from=2026-03-1&to=2026-03-31":        "from",
		"to=2026-03-31":                       "from",
		"from=2026-03-01":                     "to",
		"from=2026-02-01&to=2026-02-30":       "to",
		"from=2026-03-02&to=2026-03-01":       "to",
		"from=2025-01-01&to=2026-01-02":       "to",
		march + "&timeZone=Mars/Base":         "timeZone",
		march + "&projectId=" + "nothing":     "projectId",
		march + "&personId=" + "nothing":      "personId",
		"from=0001-01-01&to=0001-01-01":       "from",
		"from=9999-12-31&to=9999-12-31":       "to",
		"from=2026-03-01T00:00&to=2026-03-02": "from",
	} {
		b, _ := apiHTTP(t, s.base, "GET", s.path("timesheet?"+query), "", token, 400, "VALIDATION_FAILED")
		if !strings.Contains(string(b), `"field":"`+field+`"`) {
			t.Errorf("%s answers %s, want a refusal of %s", query, b, field)
		}
	}
	// 366 days are possible.
	report("from=2025-01-01&to=2026-01-01", "0 = ; from ")
}

// testTimesheetSums compares people and projects.
func testTimesheetSums(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "sheet-sums", "SUMA")
	other, _ := s.team.project(t, s.owner, "SUMB", selects(s.flow.ID), 201, "")
	other, _ = s.patch(t, s.owner, other, `"timeTracking":true`, 200, "")
	member := s.roles(t)["Member"]
	ada, adaToken := s.member(t, "sheet-sums-ada", member)
	bobID, bob := s.member(t, "sheet-sums-bob", member)
	first, second := s.newItem(t, s.list.ID, "First", ""), s.newItem(t, s.team.list(t, other, "Elsewhere", "").ID, "Second", "")

	hers, _ := s.enterTime(t, adaToken, first.ID, "Call", span("2026-03-02T09:00:00Z", 30)+","+span("2026-03-10T09:00:00Z", 15), 201, "")
	s.enterTime(t, adaToken, second.ID, "Call", span("2026-03-02T10:00:00Z", 60), 201, "")
	s.enterTime(t, bob, first.ID, "Call", span("2026-03-02T09:00:00Z", 20), 201, "")
	s.enterTime(t, bob, first.ID, "Before", span("2026-02-10T09:00:00Z", 100), 201, "")

	r := s.timesheet(t, s.owner, march, 200, "")
	requireTotal(t, "the total", r.Total, "125 = 03-02 110, 03-10 15; from 03-02 110, 03-09 15")
	requireLines(t, "the rows", r.rows(), "sheet-sums-ada SUMA 45 = 03-02 30, 03-10 15; from 03-02 30, 03-09 15",
		"sheet-sums-ada SUMB 60 = 03-02 60; from 03-02 60", "sheet-sums-bob SUMA 20 = 03-02 20; from 03-02 20")
	requireLines(t, "the people", r.people(), "sheet-sums-ada 105 = 03-02 90, 03-10 15; from 03-02 90, 03-09 15", "sheet-sums-bob 20 = 03-02 20; from 03-02 20")
	requireLines(t, "the projects", r.projects(), "SUMA 65 = 03-02 50, 03-10 15; from 03-02 50, 03-09 15", "SUMB 60 = 03-02 60; from 03-02 60")
	requireLines(t, "the work items", r.items(), "SUMA-1 First 65 of 165", "SUMB-1 Second 60 of 60")
	if r.Rows[0].Person.ID != ada || r.Rows[0].Project.ID != s.project.ID || r.Items[1].ID != second.ID || r.Items[1].Project.ID != other.ID {
		t.Errorf("the report names %+v, want the IDs of Ada, the projects and the work items", r)
	}

	r = s.timesheet(t, s.owner, march+"&projectId="+s.project.ID, 200, "")
	requireLines(t, "the rows of a project", r.rows(), "sheet-sums-ada SUMA 45 = 03-02 30, 03-10 15; from 03-02 30, 03-09 15", "sheet-sums-bob SUMA 20 = 03-02 20; from 03-02 20")
	requireLines(t, "the work items of a project", r.items(), "SUMA-1 First 65 of 165")
	r = s.timesheet(t, s.owner, march+"&personId="+strings.ToUpper(bobID), 200, "")
	requireLines(t, "the rows of a person", r.rows(), "sheet-sums-bob SUMA 20 = 03-02 20; from 03-02 20")
	requireLines(t, "the work items of a person", r.items(), "SUMA-1 First 20 of 165")
	r = s.timesheet(t, s.owner, march+"&personId="+bobID+"&projectId="+other.ID, 200, "")
	requireTotal(t, "the time of Bob in the other project", r.Total, "0 = ; from ")

	// A correction counts at once, and archived work still does.
	s.correct(t, s.owner, first.ID, hers, `"intervals":[`+span("2026-03-02T09:00:00Z", 40)+`]`, 200, "")
	s.shelve(t, s.owner, first, true, 200, "")
	requireLines(t, "the corrected people", s.timesheet(t, s.owner, march, 200, "").people(), "sheet-sums-ada 100 = 03-02 100; from 03-02 100", "sheet-sums-bob 20 = 03-02 20; from 03-02 20")

	// The time of deleted accounts comes last, without a name.
	apiHTTP(t, a.base, "DELETE", "users/"+ada, "", a.token, 204, "")
	requireLines(t, "the rows after the deletion", s.timesheet(t, s.owner, march, 200, "").rows(), "sheet-sums-bob SUMA 20 = 03-02 20; from 03-02 20",
		"nobody SUMA 40 = 03-02 40; from 03-02 40", "nobody SUMB 60 = 03-02 60; from 03-02 60")
	// Deleted work is not work any more.
	s.discard(t, s.owner, "work_item", second.ID)
	requireTotal(t, "the total without deleted work", s.timesheet(t, s.owner, march, 200, "").Total, "60 = 03-02 60; from 03-02 60")
}

// testHiddenTimesheets compares what people see who may view more and less.
func testHiddenTimesheets(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "sheet-hidden", "OPEN")
	member := s.roles(t)["Member"]
	ada, adaToken := s.member(t, "sheet-hidden-ada", member)
	bobID, bob := s.member(t, "sheet-hidden-bob", member)
	_, viewer := s.member(t, "sheet-hidden-viewer", s.role(t, "Viewer", append(all("folder.view", "work_item.view", "time_entry.view_others"), roleGrant{Permission: "work_item.view_field", Condition: "ALL"})...))
	_, own := s.member(t, "sheet-hidden-own", s.role(t, "Own work", append(all("folder.view", "time_entry.view_others"), roleGrant{Permission: "work_item.view", Condition: "CREATED_BY_ME"})...))
	secret, _ := s.team.project(t, s.owner, "SECRET", selects(s.flow.ID)+`,"visibility":"private"`, 201, "")
	secret, _ = s.patch(t, s.owner, secret, `"timeTracking":true`, 200, "")
	s.assign(t, secret.ID, ada, member)
	item, hidden := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.team.list(t, secret, "Inside", "").ID, "Plot", "")
	s.enterTime(t, adaToken, item.ID, "Hers", span("2026-03-02T09:00:00Z", 60), 201, "")
	s.enterTime(t, adaToken, hidden.ID, "Hers", span("2026-03-03T09:00:00Z", 45), 201, "")
	before, _ := apiHTTP(t, s.base, "GET", s.path("timesheet?"+march), "", bob, 200, "")
	s.enterTime(t, bob, item.ID, "His", span("2026-03-04T09:00:00Z", 30), 201, "")

	r := s.timesheet(t, s.owner, march, 200, "")
	requireLines(t, "the rows of the owner", r.rows(), "sheet-hidden-ada OPEN 60 = 03-02 60; from 03-02 60",
		"sheet-hidden-ada SECRET 45 = 03-03 45; from 03-02 45", "sheet-hidden-bob OPEN 30 = 03-04 30; from 03-02 30")
	requireLines(t, "the work items of the owner", r.items(), "OPEN-1 Ship 90 of 90", "SECRET-1 Plot 45 of 45")

	r = s.timesheet(t, viewer, march, 200, "")
	requireTotal(t, "the total of a viewer", r.Total, "90 = 03-02 60, 03-04 30; from 03-02 90")
	requireLines(t, "the projects of a viewer", r.projects(), "OPEN 90 = 03-02 60, 03-04 30; from 03-02 90")
	requireLines(t, "the work items of a viewer", r.items(), "OPEN-1 Ship 90 of 90")
	requireTotal(t, "the hidden project of a viewer", s.timesheet(t, viewer, march+"&projectId="+secret.ID, 200, "").Total, "0 = ; from ")

	r = s.timesheet(t, bob, march, 200, "")
	requireTotal(t, "the total of Bob", r.Total, "30 = 03-04 30; from 03-02 30")
	requireLines(t, "the rows of Bob", r.rows(), "sheet-hidden-bob OPEN 30 = 03-04 30; from 03-02 30")
	requireLines(t, "the people of Bob", r.people(), "sheet-hidden-bob 30 = 03-04 30; from 03-02 30")
	requireLines(t, "the projects of Bob", r.projects(), "OPEN 30 = 03-04 30; from 03-02 30")
	requireLines(t, "the work items of Bob", r.items(), "OPEN-1 Ship 30 of 30")
	if r.CanExport {
		t.Error("a member without the right can export")
	}
	// Asking for Ada tells him no more than asking for somebody who does not exist.
	for _, id := range []string{ada, unknownID} {
		r := s.timesheet(t, bob, march+"&personId="+id, 200, "")
		if len(r.Rows)+len(r.People)+len(r.Projects)+len(r.Items)+r.Total.Seconds != 0 {
			t.Errorf("Bob learns %+v about %s", r, id)
		}
	}
	if strings.Contains(string(before), "sheet-hidden") || strings.Contains(string(before), "Ship") {
		t.Errorf("without time of his own Bob sees %s", before)
	}
	requireTotal(t, "the total of somebody who views their own work", s.timesheet(t, own, march, 200, "").Total, "0 = ; from ")

	// Bob loses the project with his time in it.
	s.replace(t, s.owner, s.w.ID, bobID, []workspaceRole{s.role(t, "Folders", all("folder.view")...)}, []workspaceRole{member}, 200, "")
	requireTotal(t, "the total without a view of the work", s.timesheet(t, bob, march, 200, "").Total, "0 = ; from ")
	a.create(t, "sheet-hidden-outsider")
	s.timesheet(t, a.signIn(t, "sheet-hidden-outsider").AccessToken, march, 404, "NOT_FOUND")
}

// testTimesheetEstimates compares time with estimates in every kind of scale.
func testTimesheetEstimates(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "sheet-estimates", "SIZE")
	_, blind := s.member(t, "sheet-estimates-blind", s.role(t, "Blind", all("folder.view", "work_item.view", "time_entry.view_others")...))
	item, bare := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.list.ID, "Bare", "")
	s.enterTime(t, s.owner, item.ID, "Before", span("2026-02-02T09:00:00Z", 60), 201, "")
	s.enterTime(t, s.owner, item.ID, "Work", span("2026-03-02T09:00:00Z", 30), 201, "")
	s.enterTime(t, s.owner, bare.ID, "Work", span("2026-03-02T10:00:00Z", 30), 201, "")
	for _, c := range []struct{ kind, values, label, want string }{
		{"HOURS", `[{"label":"An hour and a half","amount":"1.5"},{"label":"Two","amount":"2"}]`, "An hour and a half", ", An hour and a half HOURS = 90 0"},
		{"HOURS", `[{"label":"Two","amount":"2"}]`, "Two", ", Two HOURS = 120 -30"},
		{"HOURS", `[{"label":"Third","amount":"0.333333"}]`, "Third", ", Third HOURS = 20 70"},
		{"DAYS", `[{"label":"Half a day","amount":"0.5"}]`, "Half a day", ", Half a day DAYS = 240 -150"},
		{"FIBONACCI", `[{"label":"1","amount":"1"},{"label":"2","amount":"2"}]`, "2", ", 2 POINTS"},
		{"LINEAR", `[{"label":"1","amount":"1"},{"label":"2","amount":"2"}]`, "1", ", 1 POINTS"},
		{"T_SHIRT", `[{"label":"L"}]`, "L", ", L"},
		{"CUSTOM", `[{"label":"3 hours","amount":"3"}]`, "3 hours", ", 3 hours"},
	} {
		scale, _ := s.scale(t, s.owner, c.kind+" "+c.label, c.kind, c.values, 201, "")
		s.chooseScale(t, s.project.ID, scale.ID)
		item, _ = s.editItem(t, s.owner, s.readItem(t, s.owner, item.ID), estimate(scale.value(t, c.label)), 200, "")
		requireLines(t, "the work items with "+c.kind, s.timesheet(t, s.owner, march, 200, "").items(), "SIZE-1 Ship 30 of 90"+c.want, "SIZE-2 Bare 30 of 30")
		// A hidden estimate looks like none.
		requireLines(t, "the work items without a view of "+c.kind, s.timesheet(t, blind, march, 200, "").items(), "SIZE-1 Ship 30 of 90", "SIZE-2 Bare 30 of 30")
	}
}
