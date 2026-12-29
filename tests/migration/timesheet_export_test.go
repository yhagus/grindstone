package migration_test

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ledongthuc/pdf"
	"github.com/xuri/excelize/v2"

	"grindstone/tests/support"
)

// generationLimit is how long a test waits for a worker.
const generationLimit = 60 * time.Second

type timesheetExport struct {
	ID, Format, From, To, TimeZone, FirstWeekday, State, Failure string
	ProjectID, PersonID                                          string
	SizeBytes                                                    int
	GeneratedAt                                                  *time.Time
	CreatedAt, ExpiresAt                                         time.Time
}

func (s team) export(t *testing.T, token, members string, status int, code string) timesheetExport {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("timesheet-exports"), "{"+members+"}", token, status, code)
	return decoded[timesheetExport](t, b)
}

func (s team) exports(t *testing.T, token string) []timesheetExport {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("timesheet-exports"), "", token, 200, "")
	return decoded[[]timesheetExport](t, b)
}

func (s team) timesheetLink(t *testing.T, token, id string, status int, code string) download {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("timesheet-exports/"+id+"/download-link"), "", token, status, code)
	return decoded[download](t, b)
}

// settled waits until the export with id is ready or failed.
func (s team) settled(t *testing.T, token, id string) timesheetExport {
	t.Helper()
	var found timesheetExport
	support.Poll(t, generationLimit, "the file of an export", func() bool {
		all := s.exports(t, token)
		n := slices.IndexFunc(all, func(e timesheetExport) bool { return e.ID == id })
		if n < 0 {
			t.Fatalf("the exports %+v lack %s", all, id)
		}
		found = all[n]
		return found.State != "pending"
	})
	return found
}

const inMarch = `"from":"2026-03-01","to":"2026-03-31"`

// exported returns the bytes of a new file about March in the format, with more members of the
// request.
func (s team) exported(t *testing.T, token, format, members string) (timesheetExport, string) {
	t.Helper()
	e := s.settled(t, token, s.export(t, token, `"format":"`+format+`",`+inMarch+members, 201, "").ID)
	if e.State != "ready" {
		t.Fatalf("the export is %+v, want it ready", e)
	}
	res, body := s.timesheetLink(t, token, e.ID, 200, "").get(t)
	if res.StatusCode != 200 || len(body) != e.SizeBytes {
		t.Fatalf("the download answers %d with %d bytes, want the %d of the export", res.StatusCode, len(body), e.SizeBytes)
	}
	return e, body
}

// sheetContents reads a file as other programs do and returns its rows, whose cells have a bar between them.
// A PDF has one row for each cell.
func sheetContents(t *testing.T, format, body string) []string {
	t.Helper()
	switch format {
	case "csv":
		text, marked := strings.CutPrefix(body, "\ufeff")
		if !marked {
			t.Error("the CSV file does not say that it is UTF-8")
		}
		r := csv.NewReader(strings.NewReader(text))
		r.FieldsPerRecord = -1
		records, err := r.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		rows := make([]string, len(records))
		for i, record := range records {
			rows[i] = strings.Join(record, "|")
		}
		return rows
	case "xlsx":
		f, err := excelize.OpenReader(strings.NewReader(body), excelize.Options{RawCellValue: true})
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		var rows []string
		for _, sheet := range f.GetSheetList() {
			rows = append(rows, "# "+sheet)
			lines, err := f.GetRows(sheet)
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range lines {
				rows = append(rows, strings.Join(line, "|"))
			}
		}
		return rows
	default:
		r, err := pdf.NewReader(strings.NewReader(body), int64(len(body)))
		if err != nil {
			t.Fatal(err)
		}
		text, err := r.GetPlainText()
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if _, err := out.ReadFrom(text); err != nil {
			t.Fatal(err)
		}
		return strings.FieldsFunc(out.String(), func(r rune) bool { return r == '\n' })
	}
}

// requireRows requires that the rows follow each other somewhere in the file.
func requireRows(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	for n := range got {
		if n+len(want) <= len(got) && slices.Equal(got[n:n+len(want)], want) {
			return
		}
	}
	t.Errorf("%s has\n%s\nwant in it\n%s", what, strings.Join(got, "\n"), strings.Join(want, "\n"))
}

// testTimesheetFiles opens the three files, corrects an entry and opens new ones.
func testTimesheetFiles(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "sheet-files", "FILE")
	_, ada := s.member(t, "sheet-files-ada", s.roles(t)["Member"])
	item := s.newItem(t, s.list.ID, "Ship", "")
	hours, _ := s.scale(t, s.owner, "Time", "HOURS", `[{"label":"2","amount":"2"}]`, 201, "")
	s.chooseScale(t, s.project.ID, hours.ID)
	item, _ = s.editItem(t, s.owner, s.readItem(t, s.owner, item.ID), estimate(hours.value(t, "2")), 200, "")
	s.prefer(t, s.owner, `"timeZone":"Asia/Jakarta","firstWeekday":"sunday"`)
	entry, _ := s.enterTime(t, ada, item.ID, "Work", span("2026-03-08T16:30:00Z", 60), 201, "")

	seen := a.audited(t)
	started := time.Now().Add(-time.Second)
	files := map[string]func(monday, total, difference string) [][]string{
		"csv": func(monday, total, difference string) [][]string {
			return [][]string{
				{"Timesheet", "Workspace|sheet-files", "Period|2026-03-01 – 2026-03-31", "Time zone|Asia/Jakarta", "Weeks start on|Sunday"},
				{"Total hours|" + total, "Total by day", "Date|Hours", "2026-03-08|0.5", "2026-03-09|" + monday, "Total by week", "Week of|Hours", "2026-03-08|" + total,
					"Total by person", "Person|Hours", "sheet-files-ada|" + total, "Total by project", "Project|Hours", "FILE|" + total,
					"Days", "Date|Person|Project|Hours", "2026-03-08|sheet-files-ada|FILE|0.5", "2026-03-09|sheet-files-ada|FILE|" + monday,
					"Weeks", "Week of|Person|Project|Hours", "2026-03-08|sheet-files-ada|FILE|" + total,
					"Estimates", "Work item|Title|Project|Hours|Recorded hours|Estimate|Estimated hours|Difference in hours", "FILE-1|Ship|FILE|" + total + "|" + total + "|2 hours|2|" + difference},
			}
		},
		"xlsx": func(monday, total, difference string) [][]string {
			return [][]string{
				{"# Timesheet", "Workspace|sheet-files", "Period|2026-03-01 – 2026-03-31", "Time zone|Asia/Jakarta", "Weeks start on|Sunday"},
				{"Total hours|" + total, "# Total by day", "Date|Hours", "2026-03-08|0.5", "2026-03-09|" + monday, "# Total by week", "Week of|Hours", "2026-03-08|" + total,
					"# Total by person", "Person|Hours", "sheet-files-ada|" + total, "# Total by project", "Project|Hours", "FILE|" + total,
					"# Days", "Date|Person|Project|Hours", "2026-03-08|sheet-files-ada|FILE|0.5", "2026-03-09|sheet-files-ada|FILE|" + monday,
					"# Weeks", "Week of|Person|Project|Hours", "2026-03-08|sheet-files-ada|FILE|" + total,
					"# Estimates", "Work item|Title|Project|Hours|Recorded hours|Estimate|Estimated hours|Difference in hours", "FILE-1|Ship|FILE|" + total + "|" + total + "|2 hours|2|" + difference},
			}
		},
		"pdf": func(monday, total, difference string) [][]string {
			two := func(number string) string {
				return map[string]string{"0.5": "0.50", "0.75": "0.75", "1": "1.00", "1.25": "1.25", "-1": "-1.00", "-0.75": "-0.75"}[number]
			}
			return [][]string{
				{"Timesheet", "Workspace", "sheet-files", "Period", "2026-03-01 – 2026-03-31", "Time zone", "Asia/Jakarta", "Weeks start on", "Sunday"},
				{"Total hours", total, "Total by day", "Date", "Hours", "2026-03-08", "0.50", "2026-03-09", two(monday), "Total by week", "Week of", "Hours", "2026-03-08", two(total)},
				{"2026-03-09", "sheet-files-ada", "FILE", two(monday)},
				{"FILE-1", "Ship", "FILE", two(total), two(total), "2 hours", "2.00", two(difference)},
			}
		},
	}
	media := map[string]string{"csv": "text/csv; charset=utf-8", "xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "pdf": "application/pdf"}
	former := map[string]timesheetExport{}
	for _, format := range []string{"csv", "xlsx", "pdf"} {
		want := files[format]
		e, body := s.exported(t, s.owner, format, "")
		former[format] = e
		if e.Format != format || e.From != "2026-03-01" || e.To != "2026-03-31" || e.TimeZone != "Asia/Jakarta" || e.FirstWeekday != "sunday" || e.GeneratedAt == nil || e.GeneratedAt.Before(started) || e.ExpiresAt.Sub(e.CreatedAt) != 7*24*time.Hour {
			t.Errorf("the export is %+v", e)
		}
		rows := sheetContents(t, format, body)
		for _, part := range want("0.5", "1", "-1") {
			requireRows(t, format, rows, part...)
		}
		generated := e.GeneratedAt.UTC().Add(7*time.Hour).Format("2006-01-02 15:04:05") + " +07:00"
		if !strings.Contains(strings.Join(rows, "|"), "Generated at|"+generated) {
			t.Errorf("%s has %q, want that it was generated at %s", format, rows[:9], generated)
		}
		res, _ := s.timesheetLink(t, s.owner, e.ID, 200, "").get(t)
		for name, want := range map[string]string{"Content-Type": media[format], "Cache-Control": "private, no-store",
			"Content-Disposition": `attachment; filename="timesheet-2026-03-01-2026-03-31.` + format + `"; filename*=UTF-8''timesheet-2026-03-01-2026-03-31.` + format} {
			if got := res.Header.Get(name); got != want {
				t.Errorf("%s of the %s file is %q, want %q", name, format, got, want)
			}
		}
	}
	audited := func(format string) string {
		return "success " + s.w.ID + ` {"to": "2026-03-31", "from": "2026-03-01", "format": "` + format + `", "export_id": "` + former[format].ID + `"}`
	}
	requireAudit(t, a, seen, "timesheet.export", audited("csv"), audited("xlsx"), audited("pdf"))

	s.correct(t, s.owner, item.ID, entry, `"intervals":[`+span("2026-03-08T16:30:00Z", 75)+`]`, 200, "")
	requireTotal(t, "the corrected report", s.timesheet(t, s.owner, march, 200, "").Total, "75 = 03-08 30, 03-09 45; from 03-08 75")
	for format, want := range files {
		_, body := s.exported(t, s.owner, format, "")
		rows := sheetContents(t, format, body)
		for _, part := range want("0.75", "1.25", "-0.75") {
			requireRows(t, "the corrected "+format, rows, part...)
		}
		// The former file stays as it was.
		_, old := s.timesheetLink(t, s.owner, former[format].ID, 200, "").get(t)
		for _, part := range want("0.5", "1", "-1") {
			requireRows(t, "the former "+format, sheetContents(t, format, old), part...)
		}
	}
	if all := s.exports(t, s.owner); len(all) != 6 || !slices.IsSortedFunc(all, func(a, b timesheetExport) int { return b.CreatedAt.Compare(a.CreatedAt) }) {
		t.Errorf("the exports are %+v, want six and the newest first", all)
	}
}

// testTimesheetWords writes names that are hard for one program or another.
func testTimesheetWords(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "sheet-words", "WORD")
	titles := []string{`=HYPERLINK("https://evil.test","Pay")`, "+1+1", "-2+3", "@SUM(A1:A9)", "＝1+1", "Łódź, \"Ünal\"", "山田太郎", "김민수", "สมชาย", "Ship 🚢"}
	for n, title := range titles {
		i := s.newItem(t, s.list.ID, "Item", "")
		i, _ = s.editItem(t, s.owner, i, `"title":`+jsonOf(title), 200, "")
		s.enterTime(t, s.owner, i.ID, "Work", span("2026-03-02T09:00:00Z", n+1), 201, "")
	}
	s.prefer(t, s.owner, `"language":"id"`)

	_, body := s.exported(t, s.owner, "csv", "")
	rows := sheetContents(t, "csv", body)
	requireRows(t, "the CSV file", rows, "Lembar waktu", "Ruang kerja|sheet-words")
	for _, want := range []string{`WORD-1|'=HYPERLINK("https://evil.test","Pay")|WORD|0.0167|0.0167`, "WORD-2|'+1+1|WORD|0.0333|0.0333", "WORD-3|'-2+3|WORD|0.05|0.05",
		"WORD-4|'@SUM(A1:A9)|WORD|0.0667|0.0667", "WORD-5|'＝1+1|WORD|0.0833|0.0833", `WORD-6|Łódź, "Ünal"|WORD|0.1|0.1`, "WORD-7|山田太郎|WORD|0.1167|0.1167", "WORD-10|Ship 🚢|WORD|0.1667|0.1667"} {
		requireRows(t, "the CSV file", rows, want+"|||")
	}

	_, body = s.exported(t, s.owner, "xlsx", "")
	f, err := excelize.OpenReader(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for n, title := range titles {
		cell, _ := excelize.CoordinatesToCellName(2, n+2)
		value, err := f.GetCellValue("Estimasi", cell)
		if err != nil {
			t.Fatal(err)
		}
		formula, _ := f.GetCellFormula("Estimasi", cell)
		kind, _ := f.GetCellType("Estimasi", cell)
		if value != title || formula != "" || kind != excelize.CellTypeInlineString && kind != excelize.CellTypeSharedString {
			t.Errorf("%s holds %q with the formula %q and the type %v, want the text %q", cell, value, formula, kind, title)
		}
	}

	_, body = s.exported(t, s.owner, "pdf", "")
	rows = sheetContents(t, "pdf", body)
	for _, want := range [][]string{{"Lembar waktu"}, {"WORD-2", "+1+1", "WORD", "0.03"}, {"WORD-6", `Łódź, "Ünal"`}, {"WORD-7", "山田太郎"}, {"WORD-8", "김민수"}, {"WORD-9", "สมชาย"}, {"WORD-10", "Ship \uFFFD"}} {
		requireRows(t, "the PDF file", rows, want...)
	}
}

// testTimesheetSeparators opens a CSV file as spreadsheet programs do whose lists are separated by
// something else than a comma.
func testTimesheetSeparators(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "sheet-separators", "LIST")
	s.project, _ = s.patch(t, s.owner, s.project, `"name":"Build;=1+1"`, 200, "")
	ada, token := s.member(t, "sheet-separators-ada", s.roles(t)["Member"])
	apiHTTP(t, a.base, "PATCH", "users/"+ada, `{"name":"Ada; @SUM(A1)"}`, a.token, 200, "")
	titles := []string{`Ship;=HYPERLINK("https://evil.test")`, `Cut;"=1+1;+2`, "Tab\t=1+1", "Plan; a = b, c-d"}
	for _, title := range titles {
		i := s.newItem(t, s.list.ID, "Item", "")
		s.editItem(t, s.owner, i, `"title":`+jsonOf(title), 200, "")
		s.enterTime(t, token, i.ID, "Work", span("2026-03-02T09:00:00Z", 15), 201, "")
	}

	_, body := s.exported(t, s.owner, "csv", "")
	rows := sheetContents(t, "csv", body)
	for _, want := range []string{"2026-03-02|Ada; '@SUM(A1)|Build;'=1+1|1", "Ada; '@SUM(A1)|1", "Build;'=1+1|1",
		`LIST-1|Ship;'=HYPERLINK("https://evil.test")|Build;'=1+1|0.25|0.25|||`, `LIST-2|Cut;"'=1+1;'+2|Build;'=1+1|0.25|0.25|||`,
		"LIST-3|Tab =1+1|Build;'=1+1|0.25|0.25|||", "LIST-4|Plan; a = b, c-d|Build;'=1+1|0.25|0.25|||"} {
		requireRows(t, "the CSV file", rows, want)
	}
	for _, separator := range []string{";", "\t"} {
		for line := range strings.Lines(strings.TrimPrefix(body, "\ufeff")) {
			for cell := range strings.SplitSeq(line, separator) {
				if strings.IndexAny(strings.TrimLeft(cell, ` "`), "=+-@") == 0 {
					t.Errorf("with %q as the separator %q has the formula %q", separator, line, cell)
				}
			}
		}
	}
}

// testTimesheetFileAccess takes rights away before the file is asked for, generated and read.
func testTimesheetFileAccess(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "sheet-access", "GATE")
	member := s.roles(t)["Member"]
	ada, adaToken := s.member(t, "sheet-access-ada", member)
	full := append(all("folder.view", "work_item.view", "time_entry.create", "time_entry.view_others", "timesheet.export"), roleGrant{Permission: "work_item.view_field", Condition: "ALL"})
	reviewer := s.role(t, "Reviewer", full...)
	bobID, bob := s.member(t, "sheet-access-bob", reviewer)
	_, limited := s.member(t, "sheet-access-limited", s.role(t, "Limited", all("folder.view", "work_item.view", "time_entry.create", "timesheet.export")...))
	scale, _ := s.scale(t, s.owner, "Time", "HOURS", `[{"label":"77","amount":"77"}]`, 201, "")
	s.chooseScale(t, s.project.ID, scale.ID)
	item := s.newItem(t, s.list.ID, "Ship", estimate(scale.value(t, "77")))
	s.enterTime(t, adaToken, item.ID, "Hers", span("2026-03-10T09:00:00Z", 66), 201, "")
	s.enterTime(t, limited, item.ID, "Own", span("2026-03-03T09:00:00Z", 30), 201, "")
	csvFile := `"format":"csv",` + inMarch

	// Whoever may not export gets nothing, and an export belongs to one person.
	seen := a.audited(t)
	s.export(t, adaToken, csvFile, 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "timesheet.export", "failure AUTH_FORBIDDEN "+s.w.ID+` {"to": "2026-03-31", "from": "2026-03-01", "format": "csv"}`)
	apiHTTP(t, s.base, "GET", s.path("timesheet-exports"), "", adaToken, 403, "AUTH_FORBIDDEN")
	if !s.timesheet(t, bob, march, 200, "").CanExport || s.timesheet(t, adaToken, march, 200, "").CanExport {
		t.Error("canExport is not about the right to export")
	}
	his, _ := s.exported(t, bob, "csv", `,"projectId":"`+s.project.ID+`","personId":"`+ada+`"`)
	if his.ProjectID != s.project.ID || his.PersonID != ada {
		t.Errorf("the export is %+v, want the chosen project and person", his)
	}
	s.timesheetLink(t, s.owner, his.ID, 404, "NOT_FOUND")
	s.timesheetLink(t, adaToken, his.ID, 403, "AUTH_FORBIDDEN")
	s.timesheetLink(t, bob, unknownID, 404, "NOT_FOUND")
	if len(s.exports(t, s.owner)) != 0 {
		t.Error("the owner sees the exports of Bob")
	}
	other := a.newTimedWorkplace(t, "sheet-access-other", "ELSE")
	other.timesheetLink(t, other.owner, his.ID, 404, "NOT_FOUND")

	// A restricted person finds only their own time in any file, and no estimate.
	for _, format := range []string{"csv", "xlsx", "pdf"} {
		_, body := s.exported(t, limited, format, "")
		rows := sheetContents(t, format, body)
		text := strings.Join(rows, "|")
		for _, hidden := range []string{"sheet-access-ada", "77", "1.1", "1.6", "2026-03-10"} {
			if strings.Contains(text, hidden) {
				t.Errorf("the %s file of a restricted person tells %q in %s", format, hidden, text)
			}
		}
		for _, own := range []string{"sheet-access-limited", "2026-03-03", "GATE-1"} {
			if !strings.Contains(text, own) {
				t.Errorf("the %s file of a restricted person lacks %q", format, own)
			}
		}
	}

	// Each right that Bob loses closes the file, and a new file leaves out what he lost.
	file, _ := s.exported(t, bob, "csv", "")
	without := func(permission string) []roleGrant {
		return slices.DeleteFunc(slices.Clone(full), func(g roleGrant) bool { return g.Permission == permission })
	}
	become := func(grants []roleGrant) {
		t.Helper()
		reviewer = s.roles(t)["Reviewer"]
		s.edit(t, s.owner, reviewer, `"grants":`+jsonOf(grants), 200, "")
	}
	for permission, code := range map[string]string{"timesheet.export": "AUTH_FORBIDDEN", "time_entry.view_others": "TIMESHEET_EXPORT_OUTDATED",
		"work_item.view_field": "TIMESHEET_EXPORT_OUTDATED", "work_item.view": "TIMESHEET_EXPORT_OUTDATED"} {
		become(without(permission))
		status := 409
		if code == "AUTH_FORBIDDEN" {
			status = 403
		}
		s.timesheetLink(t, bob, file.ID, status, code)
		if permission == "time_entry.view_others" {
			_, body := s.exported(t, bob, "csv", "")
			if strings.Contains(body, "sheet-access-ada") {
				t.Errorf("a new file tells of hidden time: %s", body)
			}
		}
		become(full)
		s.timesheetLink(t, bob, file.ID, 200, "")
	}
	deletion := s.discard(t, s.owner, "work_item", item.ID)
	s.timesheetLink(t, bob, file.ID, 409, "TIMESHEET_EXPORT_OUTDATED")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.timesheetLink(t, bob, file.ID, 200, "")

	// A worker looks at the rights of the moment in which it generates the file.
	release := s.state.HoldTable(t, "timesheet_export_items")
	first := s.export(t, bob, csvFile, 201, "")
	s.state.AwaitBlocked(t, 1)
	s.timesheetLink(t, bob, first.ID, 409, "TIMESHEET_EXPORT_NOT_READY")
	late := s.export(t, bob, csvFile, 201, "")
	become(without("timesheet.export"))
	release()
	support.Poll(t, generationLimit, "the end of the second export", func() bool { return s.state.TimesheetState(t, late.ID) != "pending" })
	become(full)
	if e := s.settled(t, bob, late.ID); e.State != "failed" || e.Failure != "ACCESS_LOST" || e.GeneratedAt != nil {
		t.Errorf("the export of somebody who lost the right is %+v, want it failed", e)
	}
	s.timesheetLink(t, bob, late.ID, 409, "TIMESHEET_EXPORT_NOT_READY")

	// A file does not outlive the account that it names, or the membership of its owner.
	apiHTTP(t, a.base, "DELETE", "users/"+ada, "", a.token, 204, "")
	s.timesheetLink(t, bob, file.ID, 409, "TIMESHEET_EXPORT_OUTDATED")
	apiHTTP(t, s.base, "DELETE", s.path("members/"+bobID), "", s.owner, 204, "")
	s.timesheetLink(t, bob, file.ID, 404, "NOT_FOUND")
	s.state.AddMember(t, s.w.ID, bobID)
	s.assign(t, s.w.ID, bobID, s.roles(t)["Reviewer"])
	s.timesheetLink(t, bob, file.ID, 404, "NOT_FOUND")
}

// testTimesheetExpiry waits for the clean-up of a file whose time is over, and of one that no
// record names.
func testTimesheetExpiry(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newTimedWorkplace(t, "sheet-expiry", "OVER")
	gone, _ := s.exported(t, s.owner, "csv", "")
	kept, _ := s.exported(t, s.owner, "csv", "")
	key := s.state.TimesheetObject(t, gone.ID)
	s.state.ExpireTimesheetExport(t, gone.ID)
	s.timesheetLink(t, s.owner, gone.ID, 404, "NOT_FOUND")
	awaitGone(t, store, key)
	support.Poll(t, generationLimit, "the removal of the record", func() bool { return s.state.TimesheetExports(t, s.w.ID) == 1 })
	if all := s.exports(t, s.owner); len(all) != 1 || all[0].ID != kept.ID {
		t.Errorf("the exports are %+v, want the one that did not expire", all)
	}
	if res, _ := s.timesheetLink(t, s.owner, kept.ID, 200, "").get(t); res.StatusCode != http.StatusOK {
		t.Errorf("the kept file answers %d, want 200", res.StatusCode)
	}

	// An export waits as long as something holds its worker up, and is ready afterwards.
	release := s.state.HoldTable(t, "timesheet_export_items")
	s.enterTime(t, s.owner, s.newItem(t, s.list.ID, "Ship", "").ID, "Work", span("2026-03-02T09:00:00Z", 30), 201, "")
	stuck := s.export(t, s.owner, `"format":"pdf",`+inMarch, 201, "")
	s.state.AwaitBlocked(t, 1)
	if e := s.exports(t, s.owner)[0]; e.ID != stuck.ID || e.State != "pending" {
		t.Errorf("the export is %+v, want it pending", e)
	}
	release()
	if e := s.settled(t, s.owner, stuck.ID); e.State != "ready" {
		t.Errorf("the export is %+v, want it ready", e)
	}
}

// testSmallTimesheets asks for more than an installation allows that allows little.
func testSmallTimesheets(t *testing.T) {
	addr, _, stop := startServer(t, append([]string{"TIMESHEET_MAX_ROWS=3", "TIMESHEET_EXPORT_TTL=2h"}, generousLimits...)...)
	defer stop()
	s := newRoleAdmin(t, addr).newTimedWorkplace(t, "sheet-small", "FEW")
	item := s.newItem(t, s.list.ID, "Ship", "")
	s.enterTime(t, s.owner, item.ID, "Work", span("2026-03-02T09:00:00Z", 30)+","+span("2026-03-03T09:00:00Z", 30), 201, "")
	// Two days and the work item are three rows.
	requireTotal(t, "the largest report", s.timesheet(t, s.owner, march, 200, "").Total, "60 = 03-02 30, 03-03 30; from 03-02 60")
	if e, _ := s.exported(t, s.owner, "pdf", ""); e.ExpiresAt.Sub(e.CreatedAt) != 2*time.Hour {
		t.Errorf("the export lasts %s, want two hours", e.ExpiresAt.Sub(e.CreatedAt))
	}
	s.enterTime(t, s.owner, item.ID, "Work", span("2026-03-04T09:00:00Z", 30), 201, "")
	s.timesheet(t, s.owner, march, 409, "TIMESHEET_TOO_LARGE")
	requireTotal(t, "a shorter report", s.timesheet(t, s.owner, "from=2026-03-03&to=2026-03-04", 200, "").Total, "60 = 03-03 30, 03-04 30; from 03-02 60")
	if e := s.settled(t, s.owner, s.export(t, s.owner, `"format":"pdf",`+inMarch, 201, "").ID); e.State != "failed" || e.Failure != "TOO_LARGE" {
		t.Errorf("the export is %+v, want it refused for its size", e)
	}
}

// testTimesheetLimits asks for many exports, and for impossible ones.
func testTimesheetLimits(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "sheet-limits", "MANY")
	s.enterTime(t, s.owner, s.newItem(t, s.list.ID, "Ship", "").ID, "Work", span("2026-03-02T09:00:00Z", 30), 201, "")

	// Five exports can wait, and more come once these are settled.
	release := s.state.HoldTable(t, "timesheet_export_items")
	var waiting []string
	for range 5 {
		waiting = append(waiting, s.export(t, s.owner, `"format":"csv",`+inMarch, 201, "").ID)
	}
	s.state.AwaitBlocked(t, 1)
	s.export(t, s.owner, `"format":"csv",`+inMarch, 409, "TIMESHEET_EXPORT_LIMIT")
	// The worker has locked the first one.
	for _, id := range waiting[1:] {
		s.state.AgeTimesheetExport(t, id)
	}
	if e := s.settled(t, s.owner, waiting[4]); e.State != "failed" || e.Failure != "GENERATION_FAILED" {
		t.Errorf("an export that waited for an hour is %+v, want it failed", e)
	}
	last := s.export(t, s.owner, `"format":"csv",`+inMarch, 201, "")
	release()
	if e := s.settled(t, s.owner, last.ID); e.State != "ready" {
		t.Errorf("the last export is %+v, want it ready", e)
	}
	// The newest twenty stay.
	for range 20 {
		last = s.settled(t, s.owner, s.export(t, s.owner, `"format":"csv",`+inMarch, 201, "").ID)
	}
	if all := s.exports(t, s.owner); len(all) != 20 || all[0].ID != last.ID || s.state.TimesheetExports(t, s.w.ID) != 20 {
		t.Errorf("%d exports stay, want the newest 20", len(all))
	}

	for what, refused := range map[string]string{"format": `"format":"ods",` + inMarch, "from": `"format":"csv","to":"2026-03-31"`, "to": `"format":"csv","from":"2026-03-01","to":"2027-03-02"`,
		"timeZone": `"format":"csv",` + inMarch + `,"timeZone":"Mars/Base"`} {
		b, _ := apiHTTP(t, s.base, "POST", s.path("timesheet-exports"), "{"+refused+"}", s.owner, 400, "VALIDATION_FAILED")
		if !strings.Contains(string(b), `"field":"`+what+`"`) {
			t.Errorf("%s answers %s, want a refusal of %s", refused, b, what)
		}
	}

	// Without object storage the report stays, and nobody can have a file.
	bare, _, _ := startServer(t, append([]string{"STORAGE_ACCESS_KEY=", "STORAGE_SECRET_KEY=", "OUTBOX_DISPATCH_INTERVAL=1h"}, generousLimits...)...)
	small := s.team
	small.base = "http://" + bare
	if small.timesheet(t, s.owner, march, 200, "").CanExport {
		t.Error("a file is offered without object storage")
	}
	small.export(t, s.owner, `"format":"csv",`+inMarch, 503, "SERVICE_UNAVAILABLE")
	small.timesheetLink(t, s.owner, last.ID, 503, "SERVICE_UNAVAILABLE")
}

// testTimesheetWorkers stops a worker while it records a file, and lets two others generate the
// same one.
func testTimesheetWorkers(t *testing.T, store support.Storage) {
	addr, _, process, stop := startProcess(t, "", generousLimits...)
	s := newRoleAdmin(t, addr).newTimedWorkplace(t, "sheet-workers", "WORK")
	s.enterTime(t, s.owner, s.newItem(t, s.list.ID, "Ship", "").ID, "Work", span("2026-03-02T09:00:00Z", 30), 201, "")
	stored := func(id string) int { return len(storedKeys(t, store, "exports/"+s.w.ID+"/"+id+"/")) }

	release := s.state.HoldTable(t, "timesheet_export_items")
	interrupted := s.export(t, s.owner, `"format":"csv",`+inMarch, 201, "")
	s.state.AwaitBlocked(t, 1)
	if err := process.Kill(); err != nil {
		t.Fatal(err)
	}
	stop()
	release()
	if state, files := s.state.TimesheetState(t, interrupted.ID), stored(interrupted.ID); state != "pending" || files != 1 {
		t.Fatalf("the interrupted export is %s with %d files, want it pending with the lost one", state, files)
	}
	s.state.ExpireClaim(t, s.state.LatestEventOf(t, "timesheet.generate"))

	first, _, stopFirst := startServer(t, generousLimits...)
	_, _, stopSecond := startServer(t, generousLimits...)
	defer stopFirst()
	defer stopSecond()
	s.base = "http://" + first
	if e := s.settled(t, s.owner, interrupted.ID); e.State != "ready" {
		t.Errorf("the interrupted export is %+v, want it ready", e)
	}

	release = s.state.HoldTable(t, "timesheet_export_items")
	shared := s.export(t, s.owner, `"format":"csv",`+inMarch, 201, "")
	s.state.AwaitBlocked(t, 1)
	s.state.ExpireClaim(t, s.state.LatestEventOf(t, "timesheet.generate"))
	s.state.AwaitBlocked(t, 2)
	release()
	if e := s.settled(t, s.owner, shared.ID); e.State != "ready" {
		t.Errorf("the export of two workers is %+v, want it ready", e)
	}
	support.Poll(t, generationLimit, "the removal of the second file", func() bool { return stored(shared.ID) == 1 })
	// The clean-up finds the file that the stopped worker left, once it is old enough.
	support.Poll(t, 3*time.Minute, "the removal of the lost file", func() bool { return stored(interrupted.ID) == 1 })
	for _, id := range []string{interrupted.ID, shared.ID} {
		if keys := storedKeys(t, store, "exports/"+s.w.ID+"/"+id+"/"); !slices.Equal(keys, []string{s.state.TimesheetObject(t, id)}) {
			t.Errorf("the storage holds %q, want the file of the export", keys)
		}
		res, body := s.timesheetLink(t, s.owner, id, 200, "").get(t)
		if res.StatusCode != http.StatusOK {
			t.Errorf("the download answers %d, want 200", res.StatusCode)
		}
		requireRows(t, "the file", sheetContents(t, "csv", body), "WORK-1|Ship|WORK|0.5|0.5|||")
	}
}
