package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// recurringItem is a schedule as one reader sees it. Recurrence and Values are JSON.
type recurringItem struct {
	ID, Name string
	List     struct {
		ID, Name, ProjectID string
		IsAvailable         bool
	}
	Recurrence, Values                      map[string]any
	TimeZone, StartDate, EndDate, TimeOfDay string
	HasHiddenValues, IsPaused               bool
	FailedOccurrences                       int
	Next                                    *plannedDate
	Responsible                             *person
	CreatedAt, UpdatedAt                    time.Time
}

// plannedDate is a date of a schedule.
type plannedDate struct {
	LocalTime, UtcOffset string
	At                   time.Time
}

func (d plannedDate) String() string {
	return d.LocalTime + d.UtcOffset + " " + d.At.UTC().Format("2006-01-02T15:04Z")
}

// testRecurringWorkItems plans work that repeats on a server of its own. Its dates are far ahead,
// so that they do not depend on the day of the test.
func testRecurringWorkItems(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("dates", func(t *testing.T) { testRecurringDates(t, a) })
	t.Run("dates from now", func(t *testing.T) { testRecurringDatesFromNow(t, a) })
	t.Run("refused dates", func(t *testing.T) { testRefusedRecurrences(t, a) })
	t.Run("editing", func(t *testing.T) { testRecurringEdits(t, a) })
	t.Run("pausing", func(t *testing.T) { testRecurringPause(t, a) })
	t.Run("refused values", func(t *testing.T) { testRefusedRecurringValues(t, a) })
	t.Run("values that are gone", func(t *testing.T) { testOutdatedRecurringValues(t, a) })
	t.Run("hidden values", func(t *testing.T) { testHiddenRecurringValues(t, a) })
	t.Run("who may plan", func(t *testing.T) { testRecurringAuthority(t, a) })
	t.Run("who is responsible", func(t *testing.T) { testRecurringResponsibility(t, a) })
	t.Run("another list", func(t *testing.T) { testMovedRecurrence(t, a) })
	t.Run("lists that end", func(t *testing.T) { testRecurrenceOfEndedLists(t, a) })
	t.Run("the most schedules", func(t *testing.T) { testRecurringLimit(t, a) })
}

// calendar writes when something recurs as JSON members. recurrence are the members of the pattern.
func calendar(recurrence, start, clock, zone string) string {
	return `"recurrence":{` + recurrence + `},"startDate":"` + start + `","timeOfDay":"` + clock + `","timeZone":"` + zone + `"`
}

// everyDay recurs each morning from the first day of 2040.
var everyDay = calendar(`"pattern":"daily"`, "2040-01-01", "09:00", "UTC")

// upcoming asks for the next dates in the list. members are JSON members.
func (s team) upcoming(t *testing.T, token, listID, members string, status int, code string) ([]string, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("recurring-work-items/preview"), `{"listId":"`+listID+`",`+members+`}`, token, status, code)
	var dates []string
	for _, d := range decoded[struct{ Dates []plannedDate }](t, b).Dates {
		dates = append(dates, d.String())
	}
	return dates, b
}

// recur asks for a schedule. members are JSON members besides the list and the name.
func (s team) recur(t *testing.T, token, listID, name, members string, status int, code string) (recurringItem, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("recurring-work-items"), `{"listId":"`+listID+`","name":"`+name+`",`+members+`}`, token, status, code)
	return decoded[recurringItem](t, b), b
}

// repeat has the owner plan work items called name every day.
func (s team) repeat(t *testing.T, listID, name string) recurringItem {
	t.Helper()
	i, _ := s.recur(t, s.owner, listID, name, everyDay+`,"values":{"title":"`+name+`"}`, 201, "")
	return i
}

// replanRecurring changes the schedule that the owner of token last saw in from.
func (s team) replanRecurring(t *testing.T, token string, from recurringItem, changes string, status int, code string) (recurringItem, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("recurring-work-items/"+from.ID), `{"updatedAt":"`+written(from.UpdatedAt)+`",`+changes+`}`, token, status, code)
	return decoded[recurringItem](t, b), b
}

// halt pauses or resumes the schedule that the owner of token last saw in from.
func (s team) halt(t *testing.T, token, change string, from recurringItem, status int, code string) (recurringItem, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("recurring-work-items/"+from.ID+"/"+change), `{"updatedAt":"`+written(from.UpdatedAt)+`"}`, token, status, code)
	return decoded[recurringItem](t, b), b
}

func (s team) readRecurring(t *testing.T, token, id string, status int, code string) recurringItem {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("recurring-work-items/"+id), "", token, status, code)
	return decoded[recurringItem](t, b)
}

func (s team) dropRecurring(t *testing.T, token, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path("recurring-work-items/"+id), "", token, status, code)
}

// requireRecurring requires the names of the schedules of the list, or of all that the owner of
// token manages when listID is empty.
func (s team) requireRecurring(t *testing.T, token, listID string, want ...string) {
	t.Helper()
	query := ""
	if listID != "" {
		query = "?listId=" + listID
	}
	b, _ := apiHTTP(t, s.base, "GET", s.path("recurring-work-items"+query), "", token, 200, "")
	got := []string{}
	for _, i := range decoded[[]recurringItem](t, b) {
		got = append(got, i.Name)
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the schedules of the list %q are %q, want %q", listID, got, want)
	}
}

func requireNext(t *testing.T, i recurringItem, want string) {
	t.Helper()
	got := "none"
	if i.Next != nil {
		got = i.Next.String()
	}
	if got != want {
		t.Errorf("the next date of %s is %s, want %s", i.Name, got, want)
	}
}

func testRecurringDates(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "recurring-dates", "DATES")
	for _, c := range []struct {
		name, members string
		// want are the first dates.
		want []string
	}{
		{"daily past a leap day", calendar(`"pattern":"daily"`, "2040-02-27", "09:00", "UTC"), []string{
			"2040-02-27T09:00+00:00 2040-02-27T09:00Z", "2040-02-28T09:00+00:00 2040-02-28T09:00Z", "2040-02-29T09:00+00:00 2040-02-29T09:00Z", "2040-03-01T09:00+00:00 2040-03-01T09:00Z"}},
		{"weekly", calendar(`"pattern":"weekly","weekdays":["friday","monday"]`, "2040-02-01", "17:45", "Asia/Jakarta"), []string{
			"2040-02-03T17:45+07:00 2040-02-03T10:45Z", "2040-02-06T17:45+07:00 2040-02-06T10:45Z", "2040-02-10T17:45+07:00 2040-02-10T10:45Z", "2040-02-13T17:45+07:00 2040-02-13T10:45Z"}},
		{"monthly on the 31st", calendar(`"pattern":"monthly","day":31`, "2040-01-31", "08:00", "UTC"), []string{
			"2040-01-31T08:00+00:00 2040-01-31T08:00Z", "2040-02-29T08:00+00:00 2040-02-29T08:00Z", "2040-03-31T08:00+00:00 2040-03-31T08:00Z", "2040-04-30T08:00+00:00 2040-04-30T08:00Z"}},
		{"monthly on the 29th without a leap day", calendar(`"pattern":"monthly","day":29`, "2041-01-30", "08:00", "UTC"), []string{
			"2041-02-28T08:00+00:00 2041-02-28T08:00Z", "2041-03-29T08:00+00:00 2041-03-29T08:00Z"}},
		{"quarterly in the second month", calendar(`"pattern":"quarterly","quarterMonth":2,"day":31`, "2040-01-01", "08:00", "UTC"), []string{
			"2040-02-29T08:00+00:00 2040-02-29T08:00Z", "2040-05-31T08:00+00:00 2040-05-31T08:00Z", "2040-08-31T08:00+00:00 2040-08-31T08:00Z",
			"2040-11-30T08:00+00:00 2040-11-30T08:00Z", "2041-02-28T08:00+00:00 2041-02-28T08:00Z"}},
		{"quarterly in the third month", calendar(`"pattern":"quarterly","quarterMonth":3,"day":15`, "2040-03-16", "08:00", "UTC"), []string{
			"2040-06-15T08:00+00:00 2040-06-15T08:00Z", "2040-09-15T08:00+00:00 2040-09-15T08:00Z", "2040-12-15T08:00+00:00 2040-12-15T08:00Z"}},
		{"every 45 days", calendar(`"pattern":"custom","interval":45,"unit":"day"`, "2040-02-01", "08:00", "UTC"), []string{
			"2040-02-01T08:00+00:00 2040-02-01T08:00Z", "2040-03-17T08:00+00:00 2040-03-17T08:00Z", "2040-05-01T08:00+00:00 2040-05-01T08:00Z"}},
		// 4 January 2040 is a Wednesday, so the Monday after it is still in the first week.
		{"every second week from a Wednesday", calendar(`"pattern":"custom","interval":2,"unit":"week","weekdays":["monday","wednesday"]`, "2040-01-04", "08:00", "UTC"), []string{
			"2040-01-04T08:00+00:00 2040-01-04T08:00Z", "2040-01-09T08:00+00:00 2040-01-09T08:00Z", "2040-01-18T08:00+00:00 2040-01-18T08:00Z", "2040-01-23T08:00+00:00 2040-01-23T08:00Z",
			"2040-02-01T08:00+00:00 2040-02-01T08:00Z"}},
		{"every fifth month", calendar(`"pattern":"custom","interval":5,"unit":"month","day":31`, "2040-04-15", "08:00", "UTC"), []string{
			"2040-04-30T08:00+00:00 2040-04-30T08:00Z", "2040-09-30T08:00+00:00 2040-09-30T08:00Z", "2041-02-28T08:00+00:00 2041-02-28T08:00Z", "2041-07-31T08:00+00:00 2041-07-31T08:00Z"}},
		{"the morning in Auckland is the day before in UTC", calendar(`"pattern":"monthly","day":1`, "2040-03-01", "08:00", "Pacific/Auckland"), []string{
			"2040-03-01T08:00+13:00 2040-02-29T19:00Z", "2040-04-01T08:00+12:00 2040-03-31T20:00Z"}},
		{"the evening in Los Angeles is the day after in UTC", calendar(`"pattern":"weekly","weekdays":["wednesday"]`, "2040-02-29", "20:00", "America/Los_Angeles"), []string{
			"2040-02-29T20:00-08:00 2040-03-01T04:00Z", "2040-03-07T20:00-08:00 2040-03-08T04:00Z", "2040-03-14T20:00-07:00 2040-03-15T03:00Z"}},
		{"a time that the clocks skip", calendar(`"pattern":"daily"`, "2040-03-24", "02:30", "Europe/Berlin"), []string{
			"2040-03-24T02:30+01:00 2040-03-24T01:30Z", "2040-03-25T03:30+02:00 2040-03-25T01:30Z", "2040-03-26T02:30+02:00 2040-03-26T00:30Z"}},
		{"a time that comes twice", calendar(`"pattern":"daily"`, "2040-10-27", "02:30", "Europe/Berlin"), []string{
			"2040-10-27T02:30+02:00 2040-10-27T00:30Z", "2040-10-28T02:30+02:00 2040-10-28T00:30Z", "2040-10-29T02:30+01:00 2040-10-29T01:30Z"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, _ := s.upcoming(t, s.owner, s.list.ID, c.members, 200, "")
			if len(got) != 10 || !slices.Equal(got[:len(c.want)], c.want) {
				t.Errorf("the dates are\n%s\nwant ten of them, which begin with\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
			// What is saved begins with the same date.
			i, _ := s.recur(t, s.owner, s.list.ID, c.name, c.members+`,"values":{"title":"Check"}`, 201, "")
			requireNext(t, i, c.want[0])
		})
	}
	// The end is the last day, in the time zone of the schedule.
	got, _ := s.upcoming(t, s.owner, s.list.ID, calendar(`"pattern":"daily"`, "2040-02-28", "20:00", "America/Los_Angeles")+`,"endDate":"2040-02-29"`, 200, "")
	if want := []string{"2040-02-28T20:00-08:00 2040-02-29T04:00Z", "2040-02-29T20:00-08:00 2040-03-01T04:00Z"}; !slices.Equal(got, want) {
		t.Errorf("the dates until the end are %q, want %q", got, want)
	}
}

func testRecurringDatesFromNow(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "recurring-now", "NOW")
	since := time.Now()
	i, _ := s.recur(t, s.owner, s.list.ID, "Old", calendar(`"pattern":"daily"`, "2020-01-01", "12:00", "Asia/Tokyo")+`,"values":{"title":"Old"}`, 201, "")
	if i.Next == nil || !i.Next.At.After(since) || i.Next.At.After(time.Now().Add(24*time.Hour)) || !strings.HasSuffix(i.Next.String(), "T03:00Z") {
		t.Errorf("the next date is %v, want the next noon in Tokyo", i.Next)
	}
	dates, _ := s.upcoming(t, s.owner, s.list.ID, calendar(`"pattern":"daily"`, "2020-01-01", "12:00", "Asia/Tokyo"), 200, "")
	if len(dates) != 10 || i.Next != nil && dates[0] != i.Next.String() && dates[0] != (plannedDate{LocalTime: i.Next.At.Add(33 * time.Hour).UTC().Format("2006-01-02T15:04"), UtcOffset: "+09:00", At: i.Next.At.Add(24 * time.Hour)}).String() {
		t.Errorf("the preview is %q, want it to begin with %v or the day after it", dates, i.Next)
	}
}

func testRefusedRecurrences(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "recurring-refusing", "WRONG")
	saved := s.repeat(t, s.list.ID, "Saved")
	on := func(recurrence string) string { return calendar(recurrence, "2040-01-01", "09:00", "UTC") }
	for _, c := range []struct {
		name, members string
		fields        []string
	}{
		{"an unknown pattern", on(`"pattern":"yearly"`), []string{"recurrence.pattern"}},
		{"weekly without a day", on(`"pattern":"weekly","weekdays":[]`), []string{"recurrence.weekdays"}},
		{"an unknown weekday", on(`"pattern":"weekly","weekdays":["someday"]`), []string{"recurrence.weekdays"}},
		{"a weekday twice", on(`"pattern":"weekly","weekdays":["monday","monday"]`), []string{"recurrence.weekdays"}},
		{"monthly without a day", on(`"pattern":"monthly"`), []string{"recurrence.day"}},
		{"monthly on the 32nd", on(`"pattern":"monthly","day":32`), []string{"recurrence.day"}},
		{"quarterly without a month", on(`"pattern":"quarterly","day":1`), []string{"recurrence.quarterMonth"}},
		{"quarterly in a fourth month", on(`"pattern":"quarterly","day":1,"quarterMonth":4`), []string{"recurrence.quarterMonth"}},
		{"custom without anything", on(`"pattern":"custom"`), []string{"recurrence.interval", "recurrence.unit"}},
		{"custom without an interval", on(`"pattern":"custom","unit":"day"`), []string{"recurrence.interval"}},
		{"custom with an interval of zero", on(`"pattern":"custom","unit":"day","interval":0`), []string{"recurrence.interval"}},
		{"custom weeks without a day", on(`"pattern":"custom","unit":"week","interval":2`), []string{"recurrence.weekdays"}},
		{"custom months without a day", on(`"pattern":"custom","unit":"month","interval":2`), []string{"recurrence.day"}},
		{"custom days with a weekday", on(`"pattern":"custom","unit":"day","interval":2,"weekdays":["monday"]`), []string{"recurrence.weekdays"}},
		{"daily with everything", on(`"pattern":"daily","weekdays":["monday"],"day":1,"quarterMonth":1,"interval":1,"unit":"day"`),
			[]string{"recurrence.day", "recurrence.interval", "recurrence.quarterMonth", "recurrence.unit", "recurrence.weekdays"}},
		{"an unknown time zone", calendar(`"pattern":"daily"`, "2040-01-01", "09:00", "Mars/Olympus"), []string{"timeZone"}},
		{"the time zone of the server", calendar(`"pattern":"daily"`, "2040-01-01", "09:00", "Local"), []string{"timeZone"}},
		{"no time zone", calendar(`"pattern":"daily"`, "2040-01-01", "09:00", ""), []string{"timeZone"}},
		{"a start that no calendar has", calendar(`"pattern":"daily"`, "2041-02-29", "09:00", "UTC"), []string{"startDate"}},
		{"an end that no calendar has", everyDay + `,"endDate":"2041-02-29"`, []string{"endDate"}},
		{"an end before the start", everyDay + `,"endDate":"2039-12-31"`, []string{"endDate"}},
		{"a time that no clock shows", calendar(`"pattern":"daily"`, "2040-01-01", "24:00", "UTC"), []string{"timeOfDay"}},
		{"an end that is over", calendar(`"pattern":"daily"`, "2020-01-01", "09:00", "UTC") + `,"endDate":"2020-12-31"`, []string{"endDate"}},
		// 1 January 2040 is a Sunday.
		{"an end before the first date", calendar(`"pattern":"weekly","weekdays":["saturday"]`, "2040-01-01", "09:00", "UTC") + `,"endDate":"2040-01-06"`, []string{"endDate"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, b := s.upcoming(t, s.owner, s.list.ID, c.members, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.fields...)
			_, b = s.recur(t, s.owner, s.list.ID, "Refused", c.members+`,"values":{"title":"Refused"}`, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.fields...)
			_, b = s.replanRecurring(t, s.owner, saved, c.members, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.fields...)
		})
	}
	for _, name := range []string{" ", strings.Repeat("n", 101)} {
		_, b := s.recur(t, s.owner, s.list.ID, name, everyDay+`,"values":{"title":"Refused"}`, 400, "VALIDATION_FAILED")
		requireField(t, b, "name")
	}
	s.requireRecurring(t, s.owner, "", "Saved")
	if got := s.readRecurring(t, s.owner, saved.ID, 200, ""); !reflect.DeepEqual(got, saved) {
		t.Errorf("the refusals left %+v, want %+v", got, saved)
	}
}

func testRecurringEdits(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "recurring-editing", "PLAN")
	seen := a.audited(t)
	bug := s.choices(t, typeCatalog)[1].ID
	s.field(t, "effort", "Effort", "number", "")
	effort := s.customFields(t, s.owner)[0]
	s.enable(t, "projects/"+s.project.ID, activation(effort, true, false, ""))
	api, _ := s.label(t, s.owner, s.project.ID, `{"name":"API","color":"#0091ff"}`, 201, "")
	values := `{"title":"Check the servers","statusId":"` + s.flow.status(t, "Pending") + `","typeId":"` + bug + `","priorityId":"","description":"Steps","labelIds":["` + api.ID + `"],` +
		assignment(s.w.OwnerID, s.w.OwnerID) + `,"startDate":"2026-01-01","dueDate":"2026-01-02","reviewLink":"https://example.test","customFields":{"effort":"1.5"}}`
	made, _ := s.recur(t, s.owner, strings.ToUpper(s.list.ID), " Servers ",
		calendar(`"pattern":"custom","interval":2,"unit":"week","weekdays":["friday","monday"]`, "2040-02-01", "07:05", "Europe/Berlin")+`,"endDate":"2040-12-31","values":`+values, 201, "")
	want := made
	want.Name, want.TimeZone, want.StartDate, want.EndDate, want.TimeOfDay = "Servers", "Europe/Berlin", "2040-02-01", "2040-12-31", "07:05"
	want.List.ID, want.List.Name, want.List.ProjectID, want.List.IsAvailable = s.list.ID, "List", s.project.ID, true
	want.Recurrence = decoded[map[string]any](t, []byte(`{"pattern":"custom","interval":2,"unit":"week","weekdays":["monday","friday"]}`))
	want.Values = decoded[map[string]any](t, []byte(values))
	want.Responsible = &person{s.w.OwnerID, "recurring-editing"}
	want.IsPaused, want.HasHiddenValues = false, false
	if !reflect.DeepEqual(made, want) || made.CreatedAt.IsZero() || made.UpdatedAt.IsZero() {
		t.Errorf("saved %+v, want %+v", made, want)
	}
	requireNext(t, made, "2040-02-03T07:05+01:00 2040-02-03T06:05Z")
	if got := s.readRecurring(t, s.owner, strings.ToUpper(made.ID), 200, ""); !reflect.DeepEqual(got, made) {
		t.Errorf("reopened %+v, want %+v", got, made)
	}
	other := s.repeat(t, s.list.ID, "Backups")
	s.requireRecurring(t, s.owner, strings.ToUpper(s.list.ID), "Backups", "Servers")

	// Only what is named changes.
	renamed, _ := s.replanRecurring(t, s.owner, made, `"name":"Machines"`, 200, "")
	want.Name, want.UpdatedAt = "Machines", renamed.UpdatedAt
	if !reflect.DeepEqual(renamed, want) || !renamed.UpdatedAt.After(made.UpdatedAt) {
		t.Errorf("renamed to %+v, want %+v and a later update", renamed, want)
	}
	s.replanRecurring(t, s.owner, made, `"name":"Late"`, 409, "RECURRING_WORK_ITEM_CHANGED")
	shifted, _ := s.replanRecurring(t, s.owner, renamed, `"recurrence":{"pattern":"monthly","day":31},"timeZone":"UTC","startDate":"2041-02-01","endDate":"","timeOfDay":"10:00","values":{"title":"Look"}`, 200, "")
	want.Recurrence, want.Values = map[string]any{"pattern": "monthly", "day": 31.0, "weekdays": []any{}}, map[string]any{"title": "Look", "customFields": map[string]any{}}
	want.TimeZone, want.StartDate, want.EndDate, want.TimeOfDay = "UTC", "2041-02-01", "", "10:00"
	want.Next, want.UpdatedAt = shifted.Next, shifted.UpdatedAt
	if !reflect.DeepEqual(shifted, want) {
		t.Errorf("changed to %+v, want %+v", shifted, want)
	}
	requireNext(t, shifted, "2041-02-28T10:00+00:00 2041-02-28T10:00Z")
	// What the reader got can be sent back.
	s.replanRecurring(t, s.owner, shifted, `"recurrence":`+jsonOf(shifted.Recurrence)+`,"values":`+jsonOf(shifted.Values), 200, "")

	s.dropRecurring(t, s.owner, made.ID, 204, "")
	s.dropRecurring(t, s.owner, made.ID, 404, "NOT_FOUND")
	s.replanRecurring(t, s.owner, shifted, `"name":"Gone"`, 404, "NOT_FOUND")
	s.halt(t, s.owner, "pause", shifted, 404, "NOT_FOUND")
	s.readRecurring(t, s.owner, made.ID, 404, "NOT_FOUND")
	s.requireRecurring(t, s.owner, "", "Backups")

	target := " " + s.w.ID + " "
	requireAudit(t, a, seen, "recurring_work_item.create", "success"+target+`{"name": "Servers", "list_id": "`+s.list.ID+`", "schedule_id": "`+made.ID+`"}`,
		"success"+target+`{"name": "Backups", "list_id": "`+s.list.ID+`", "schedule_id": "`+other.ID+`"}`)
	requireAudit(t, a, seen, "recurring_work_item.update", "success"+target+`{"name": "Machines", "schedule_id": "`+made.ID+`"}`,
		"failure RECURRING_WORK_ITEM_CHANGED"+target+`{"name": "Late", "schedule_id": "`+made.ID+`"}`,
		"success"+target+`{"schedule_id": "`+made.ID+`", "dates_changed": true, "values_changed": true}`,
		"success"+target+`{"schedule_id": "`+made.ID+`", "dates_changed": true, "values_changed": true}`,
		"failure NOT_FOUND"+target+`{"name": "Gone", "schedule_id": "`+made.ID+`"}`)
	requireAudit(t, a, seen, "recurring_work_item.pause", "failure NOT_FOUND"+target+`{"schedule_id": "`+made.ID+`"}`)
	requireAudit(t, a, seen, "recurring_work_item.delete", "success"+target+`{"name": "Machines", "schedule_id": "`+made.ID+`"}`,
		"failure NOT_FOUND"+target+`{"schedule_id": "`+made.ID+`"}`)
}

func testRecurringPause(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "recurring-pausing", "PAUSE")
	made := s.repeat(t, s.list.ID, "Daily")
	requireNext(t, made, "2040-01-01T09:00+00:00 2040-01-01T09:00Z")
	paused, _ := s.halt(t, s.owner, "pause", made, 200, "")
	want := made
	want.IsPaused, want.Next, want.UpdatedAt = true, nil, paused.UpdatedAt
	if !reflect.DeepEqual(paused, want) || !paused.UpdatedAt.After(made.UpdatedAt) {
		t.Errorf("paused to %+v, want %+v and a later update", paused, want)
	}
	s.halt(t, s.owner, "pause", made, 409, "RECURRING_WORK_ITEM_CHANGED")
	s.halt(t, s.owner, "resume", made, 409, "RECURRING_WORK_ITEM_CHANGED")
	if again, _ := s.halt(t, s.owner, "pause", paused, 200, ""); !reflect.DeepEqual(again, paused) {
		t.Errorf("paused again to %+v, want %+v as before", again, paused)
	}
	// An edit does not end the pause, but has to leave a date.
	edited, _ := s.replanRecurring(t, s.owner, paused, `"timeOfDay":"10:00"`, 200, "")
	if !edited.IsPaused || edited.Next != nil {
		t.Errorf("edited to %+v, want a paused schedule", edited)
	}
	_, b := s.replanRecurring(t, s.owner, edited, `"startDate":"2020-01-01","endDate":"2020-01-02"`, 400, "VALIDATION_FAILED")
	requireField(t, b, "endDate")
	resumed, _ := s.halt(t, s.owner, "resume", edited, 200, "")
	want.IsPaused, want.TimeOfDay, want.Next, want.UpdatedAt = false, "10:00", resumed.Next, resumed.UpdatedAt
	if !reflect.DeepEqual(resumed, want) {
		t.Errorf("resumed to %+v, want %+v", resumed, want)
	}
	requireNext(t, resumed, "2040-01-01T10:00+00:00 2040-01-01T10:00Z")
	if again, _ := s.halt(t, s.owner, "resume", resumed, 200, ""); !reflect.DeepEqual(again, resumed) {
		t.Errorf("resumed again to %+v, want %+v as before", again, resumed)
	}

	// Nothing that was due before the pause or the edit comes later.
	old, _ := s.recur(t, s.owner, s.list.ID, "Old", calendar(`"pattern":"daily"`, "2020-01-01", "12:00", "UTC")+`,"values":{"title":"Old"}`, 201, "")
	a.state.MakeOccurrenceDue(t, old.ID)
	old, _ = s.halt(t, s.owner, "pause", old, 200, "")
	old, _ = s.halt(t, s.owner, "resume", old, 200, "")
	if old.Next == nil || !old.Next.At.After(time.Now()) {
		t.Errorf("the next date after the pause is %v, want one to come", old.Next)
	}
	a.state.MakeOccurrenceDue(t, old.ID)
	old, _ = s.replanRecurring(t, s.owner, old, `"name":"Older"`, 200, "")
	if old.Next == nil || !old.Next.At.After(time.Now()) {
		t.Errorf("the next date after the edit is %v, want one to come", old.Next)
	}
}

func testRefusedRecurringValues(t *testing.T, a identityAdmin) {
	s, other := a.newWorkplace(t, "recurring-strict", "STRICT"), a.newWorkplace(t, "recurring-strict-elsewhere", "AWAY")
	types := s.choices(t, typeCatalog)
	s.restrictTypes(t, s.owner, s.project.ID, s.project.UpdatedAt, []string{types[0].ID}, 200, "")
	neighbor, _ := s.team.project(t, s.owner, "NEXT", "", 201, "")
	foreign, _ := s.label(t, s.owner, neighbor.ID, `{"name":"Foreign","color":"#0091ff"}`, 201, "")
	blank, _ := s.member(t, "recurring-blank")
	effort, needs, need := s.field(t, "effort", "Effort", "number", `{"max":"10"}`), s.field(t, "needs", "Needs", "work_items", ""), s.field(t, "need", "Need", "text", "")
	s.field(t, "unused", "Unused", "text", "")
	place := "projects/" + s.project.ID
	s.enable(t, place, activation(effort, true, false, ""), activation(needs, true, false, ""))
	item := s.newItem(t, s.list.ID, "Item", "")
	saved := s.repeat(t, s.list.ID, "Saved")
	refused := func(t *testing.T, values string, fields ...string) {
		t.Helper()
		_, b := s.upcoming(t, s.owner, s.list.ID, everyDay+`,"values":{`+values+`}`, 400, "VALIDATION_FAILED")
		requireFields(t, b, fields...)
		_, b = s.recur(t, s.owner, s.list.ID, "Refused", everyDay+`,"values":{`+values+`}`, 400, "VALIDATION_FAILED")
		requireFields(t, b, fields...)
		_, b = s.replanRecurring(t, s.owner, saved, `"values":{`+values+`}`, 400, "VALIDATION_FAILED")
		requireFields(t, b, fields...)
	}
	for _, c := range []struct{ name, values, field string }{
		{"a type that the project does not offer", `"typeId":"` + types[1].ID + `"`, "values.typeId"},
		{"a priority of another workspace", `"priorityId":"` + other.choices(t, priorityCatalog)[0].ID + `"`, "values.priorityId"},
		{"a label of another project", `"labelIds":["` + foreign.ID + `"]`, "values.labelIds"},
		{"a status in which no work starts", `"statusId":"` + s.flow.status(t, "Done") + `"`, "values.statusId"},
		{"a status of another workspace", `"statusId":"` + other.flow.status(t, "Pending") + `"`, "values.statusId"},
		{"somebody who could not be assigned", `"assignees":["` + blank + `"]`, "values.assignees"},
		{"dates in the wrong order", `"startDate":"2026-03-02","dueDate":"2026-03-01"`, "values.dueDate"},
		{"a wrong link", `"reviewLink":"example"`, "values.reviewLink"},
		{"an estimate without a scale", `"estimateId":"` + unknownID + `"`, "values.estimateId"},
		{"a parent", `"parentId":"` + item.ID + `"`, "values.parentId"},
		{"an unknown field", `"customFields":{"missing":"1"}`, "values.customFields.missing"},
		{"a field that the list does not use", `"customFields":{"unused":"Text"}`, "values.customFields.unused"},
		{"a number above the limit", `"customFields":{"effort":"11"}`, "values.customFields.effort"},
		{"a work item", `"customFields":{"needs":["` + item.ID + `"]}`, "values.customFields.needs"},
	} {
		t.Run(c.name, func(t *testing.T) { refused(t, `"title":"Refused",`+c.values, c.field) })
	}
	refused(t, `"description":"Without a title"`, "values.title")
	refused(t, `"title":" "`, "values.title")
	refused(t, `"title":"Large","customFields":{"effort":"`+strings.Repeat("1", 300000)+`"}`, "values")
	refused(t, `"customFields":{"needs":["`+item.ID+`"],"effort":"11"}`, "values.customFields.effort", "values.customFields.needs", "values.title")
	// A required field has to be filled in, as for any new work item.
	s.enable(t, place, activation(effort, true, false, ""), activation(need, true, true, ""))
	refused(t, `"title":"Refused"`, "values.customFields.need")
	s.recur(t, s.owner, s.list.ID, "Refused", everyDay, 400, "VALIDATION_FAILED")

	for _, id := range []string{unknownID, other.list.ID} {
		s.upcoming(t, s.owner, id, everyDay, 404, "NOT_FOUND")
		s.recur(t, s.owner, id, "Refused", everyDay+`,"values":{"title":"Refused"}`, 404, "NOT_FOUND")
	}
	without := s.team.list(t, neighbor, "Without a workflow", "")
	s.upcoming(t, s.owner, without.ID, everyDay, 409, "LIST_WITHOUT_WORKFLOW")
	s.recur(t, s.owner, without.ID, "Refused", everyDay+`,"values":{"title":"Refused"}`, 409, "LIST_WITHOUT_WORKFLOW")
	if got := s.readRecurring(t, s.owner, saved.ID, 200, ""); !reflect.DeepEqual(got, saved) {
		t.Errorf("the refusals left %+v, want %+v", got, saved)
	}
	s.requireRecurring(t, s.owner, "", "Saved")
}

// testOutdatedRecurringValues changes and resumes a schedule after what it names is gone.
func testOutdatedRecurringValues(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "recurring-aging", "AGING")
	old, _ := s.label(t, s.owner, s.project.ID, `{"name":"Old","color":"#0091ff"}`, 201, "")
	gone := s.field(t, "gone", "Gone", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(gone, true, false, ""))
	made, _ := s.recur(t, s.owner, s.list.ID, "Aging", everyDay+`,"values":{"title":"Aging","labelIds":["`+old.ID+`"],"customFields":{"gone":"Text"}}`, 201, "")
	s.unlabel(t, s.owner, s.project.ID, old.ID, 204, "")
	s.enable(t, "projects/"+s.project.ID)
	s.undefine(t, s.owner, gone.ID, 204, "")
	// The label stays visible for whoever repairs it, and nobody can do anything about the field.
	paused, _ := s.halt(t, s.owner, "pause", made, 200, "")
	if want := map[string]any{"title": "Aging", "labelIds": []any{old.ID}, "customFields": map[string]any{}}; !reflect.DeepEqual(paused.Values, want) || paused.HasHiddenValues {
		t.Errorf("holds %v, hidden ones %t, want %v and none", paused.Values, paused.HasHiddenValues, want)
	}
	_, b := s.halt(t, s.owner, "resume", paused, 400, "VALIDATION_FAILED")
	requireField(t, b, "values.labelIds")
	_, b = s.replanRecurring(t, s.owner, paused, `"name":"Older"`, 400, "VALIDATION_FAILED")
	requireField(t, b, "values.labelIds")
	repaired, _ := s.replanRecurring(t, s.owner, paused, `"values":{"title":"Older"}`, 200, "")
	s.halt(t, s.owner, "resume", repaired, 200, "")
}

func testHiddenRecurringValues(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "recurring-hiding", "HUSH")
	salary := s.field(t, "salary", "Salary", "number", `{"max":"10"}`)
	place := "projects/" + s.project.ID
	s.enable(t, place, activation(salary, true, false, ""))
	made, _ := s.recur(t, s.owner, s.list.ID, "Hiring", everyDay+`,"values":{"title":"Hire","description":"Quiet","customFields":{"salary":"9"}}`, 201, "")
	needed := all("folder.view", "work_item.view", "work_item.create", "recurring_work_item.manage")
	_, narrow := s.member(t, "recurring-narrow", s.role(t, "Narrow", append(slices.Clone(needed), grant("view_field", "ALL", "description"), grant("edit_field", "ALL", "description"))...))
	_, blind := s.member(t, "recurring-blind", s.role(t, "Blind", append(slices.Clone(needed), grant("view_field", "ALL", "description"), grant("edit_field", "ALL", ""))...))
	for _, token := range []string{narrow, blind} {
		got := s.readRecurring(t, token, made.ID, 200, "")
		if want := map[string]any{"title": "Hire", "description": "Quiet", "customFields": map[string]any{}}; !reflect.DeepEqual(got.Values, want) || !got.HasHiddenValues {
			t.Errorf("shows %v, hidden ones %t, want %v and some", got.Values, got.HasHiddenValues, want)
		}
	}
	// It would create work items with a value that they may not set.
	s.replanRecurring(t, narrow, made, `"name":"Refused"`, 403, "AUTH_FORBIDDEN")
	s.replanRecurring(t, narrow, made, `"values":{"title":"Refused"}`, 403, "AUTH_FORBIDDEN")
	paused, _ := s.halt(t, narrow, "pause", made, 200, "")
	s.halt(t, narrow, "resume", paused, 403, "AUTH_FORBIDDEN")
	// Whoever may set it keeps it without a view of it, but cannot carry it to another list.
	changed, _ := s.replanRecurring(t, blind, paused, `"values":{"title":"Recruit"}`, 200, "")
	if want := map[string]any{"title": "Recruit", "customFields": map[string]any{}}; !reflect.DeepEqual(changed.Values, want) || !changed.HasHiddenValues {
		t.Errorf("changed to %v, hidden ones %t, want %v and some", changed.Values, changed.HasHiddenValues, want)
	}
	s.replanRecurring(t, blind, changed, `"listId":"`+s.team.list(t, s.project, "Second", "").ID+`"`, 403, "AUTH_FORBIDDEN")
	if got, want := s.readRecurring(t, s.owner, made.ID, 200, ""), map[string]any{"title": "Recruit", "customFields": map[string]any{"salary": "9"}}; !reflect.DeepEqual(got.Values, want) || got.HasHiddenValues {
		t.Errorf("holds %v, hidden ones %t, want %v and none", got.Values, got.HasHiddenValues, want)
	}
	// One that became impossible is not named to them.
	s.redefine(t, s.owner, salary, `"config":{"max":"5"}`, 200, "")
	s.halt(t, blind, "resume", changed, 403, "AUTH_FORBIDDEN")
	_, b := s.replanRecurring(t, blind, changed, `"values":{"title":"Recruit","description":"Loud","reviewLink":"example"}`, 400, "VALIDATION_FAILED")
	requireField(t, b, "values.reviewLink")
	_, b = s.recur(t, blind, s.list.ID, "Refused", everyDay+`,"values":{"title":"Refused","customFields":{"salary":"6"}}`, 400, "VALIDATION_FAILED")
	requireField(t, b, "values.customFields.salary")
	_, b = s.halt(t, s.owner, "resume", changed, 400, "VALIDATION_FAILED")
	requireField(t, b, "values.customFields.salary")
}

func testRecurringAuthority(t *testing.T, a identityAdmin) {
	s, other := a.newWorkplace(t, "recurring-authority", "AUTH"), a.newTeam(t, "recurring-authority-elsewhere")
	open := s.repeat(t, s.list.ID, "Open")
	closed := s.folder(t, s.project, "Closed", "")
	hiddenList := s.team.list(t, s.project, "Hidden", closed.ID)
	s.restrict(t, s.owner, closed, true, 200, "")
	hidden := s.repeat(t, hiddenList.ID, "Hidden")

	_, admin := s.member(t, "recurring-admin", s.roles(t)["Admin"])
	_, member := s.member(t, "recurring-member", s.roles(t)["Member"])
	_, manager := s.member(t, "recurring-manager", s.role(t, "Manager", all("folder.view", "work_item.view", "recurring_work_item.manage")...))
	leaderID, leader := s.member(t, "recurring-leader", s.roles(t)["Guest"])
	s.assign(t, s.project.ID, leaderID, s.role(t, "Leader", all("folder.view", "work_item.view", "work_item.create", "recurring_work_item.manage")...))
	_, blank := s.member(t, "recurring-outsider")

	s.requireRecurring(t, s.owner, "", "Hidden", "Open")
	for _, token := range []string{admin, manager, leader} {
		s.requireRecurring(t, token, "", "Open")
		s.requireRecurring(t, token, s.list.ID, "Open")
		apiHTTP(t, a.base, "GET", s.path("recurring-work-items?listId="+hiddenList.ID), "", token, 404, "NOT_FOUND")
	}
	seen := a.audited(t)
	for _, c := range []struct {
		token  string
		of     recurringItem
		status int
		code   string
	}{
		{member, open, 403, "AUTH_FORBIDDEN"}, {member, hidden, 404, "NOT_FOUND"}, {admin, hidden, 404, "NOT_FOUND"}, {leader, hidden, 404, "NOT_FOUND"}, {blank, open, 404, "NOT_FOUND"},
		{other.owner, open, 404, "NOT_FOUND"}, {"", open, 401, "AUTH_UNAUTHENTICATED"}, {a.token, open, 403, "AUTH_FORBIDDEN"},
	} {
		apiHTTP(t, a.base, "GET", s.path("recurring-work-items?listId="+c.of.List.ID), "", c.token, c.status, c.code)
		s.readRecurring(t, c.token, c.of.ID, c.status, c.code)
		s.upcoming(t, c.token, c.of.List.ID, everyDay, c.status, c.code)
		s.recur(t, c.token, c.of.List.ID, "Refused", everyDay+`,"values":{"title":"Refused"}`, c.status, c.code)
		s.replanRecurring(t, c.token, c.of, `"name":"Refused"`, c.status, c.code)
		s.halt(t, c.token, "pause", c.of, c.status, c.code)
		s.halt(t, c.token, "resume", c.of, c.status, c.code)
		s.dropRecurring(t, c.token, c.of.ID, c.status, c.code)
	}
	if after := a.audited(t); after < seen+6*5 {
		t.Errorf("the refusals left %d audit events, want one for each change of a member and of the other owner", after-seen)
	}
	apiHTTP(t, a.base, "GET", s.path("recurring-work-items"), "", member, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", s.path("recurring-work-items"), "", blank, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", s.path("recurring-work-items?listId=list"), "", s.owner, 400, "VALIDATION_FAILED")

	// Whoever could not create the work items can stop a schedule, but not make one.
	s.upcoming(t, manager, s.list.ID, everyDay, 403, "AUTH_FORBIDDEN")
	s.recur(t, manager, s.list.ID, "Refused", everyDay+`,"values":{"title":"Refused"}`, 403, "AUTH_FORBIDDEN")
	s.replanRecurring(t, manager, open, `"name":"Refused"`, 403, "AUTH_FORBIDDEN")
	paused, _ := s.halt(t, manager, "pause", open, 200, "")
	s.halt(t, manager, "resume", paused, 403, "AUTH_FORBIDDEN")
	s.dropRecurring(t, manager, open.ID, 204, "")
	// Nor can they use a value that they may not set.
	s.recur(t, leader, s.list.ID, "Refused", everyDay+`,"values":{"title":"Refused","description":"Text"}`, 403, "AUTH_FORBIDDEN")
	s.upcoming(t, leader, s.list.ID, everyDay+`,"values":{"title":"Refused","description":"Text"}`, 403, "AUTH_FORBIDDEN")
	s.recur(t, leader, s.list.ID, "Led", everyDay+`,"values":{"title":"Led"}`, 201, "")
	s.requireRecurring(t, s.owner, "", "Hidden", "Led")
}

// testRecurringResponsibility keeps who answers for the work items of a schedule: whoever saved or
// resumed it last.
func testRecurringResponsibility(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "recurring-responsible", "WHO")
	ada, adaToken := s.member(t, "recurring-ada", s.roles(t)["Admin"])
	i := s.repeat(t, s.list.ID, "Daily")
	requireResponsible := func(when string, i recurringItem, want string) {
		t.Helper()
		if got := fmt.Sprint(i.Responsible); got != want {
			t.Errorf("%s %s is responsible, want %s", when, got, want)
		}
	}
	owner, adaNamed := "&{"+s.w.OwnerID+" recurring-responsible}", "&{"+ada+" recurring-ada}"
	i, _ = s.replanRecurring(t, adaToken, i, `"name":"Nightly"`, 200, "")
	requireResponsible("after her edit", i, adaNamed)
	i, _ = s.halt(t, s.owner, "pause", i, 200, "")
	requireResponsible("after a pause of the owner", i, adaNamed)
	i, _ = s.halt(t, s.owner, "resume", i, 200, "")
	requireResponsible("after the owner resumed it", i, owner)
	i, _ = s.replanRecurring(t, adaToken, i, `"name":"Daily"`, 200, "")
	apiHTTP(t, a.base, "DELETE", "users/"+ada, "", a.token, 204, "")
	i = s.readRecurring(t, s.owner, i.ID, 200, "")
	requireResponsible("after the deletion of her account", i, "<nil>")
	i, _ = s.replanRecurring(t, s.owner, i, `"name":"Kept"`, 200, "")
	requireResponsible("after an edit of the owner", i, owner)
}

func testMovedRecurrence(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "recurring-moving", "HERE")
	neighbor, _ := s.team.project(t, s.owner, "THERE", selects(s.flow.ID), 201, "")
	there := s.team.list(t, neighbor, "There", "")
	label, _ := s.label(t, s.owner, s.project.ID, `{"name":"API","color":"#0091ff"}`, 201, "")
	made, _ := s.recur(t, s.owner, s.list.ID, "Moving", everyDay+`,"values":{"title":"Moving","labelIds":["`+label.ID+`"]}`, 201, "")
	leaderID, leader := s.member(t, "recurring-mover", s.roles(t)["Member"])
	s.assign(t, s.project.ID, leaderID, s.roles(t)["Admin"])
	s.replanRecurring(t, leader, made, `"listId":"`+there.ID+`","values":{"title":"Moving"}`, 403, "AUTH_FORBIDDEN")
	s.replanRecurring(t, s.owner, made, `"listId":"`+unknownID+`"`, 404, "NOT_FOUND")
	_, b := s.replanRecurring(t, s.owner, made, `"listId":"`+there.ID+`"`, 400, "VALIDATION_FAILED")
	requireField(t, b, "values.labelIds")
	moved, _ := s.replanRecurring(t, s.owner, made, `"listId":"`+strings.ToUpper(there.ID)+`","values":{"title":"Moving"}`, 200, "")
	if moved.List.ID != there.ID || moved.List.ProjectID != neighbor.ID || moved.List.Name != "There" {
		t.Errorf("moved to %+v, want the list There", moved.List)
	}
	s.requireRecurring(t, s.owner, s.list.ID)
	s.requireRecurring(t, s.owner, there.ID, "Moving")
	s.readRecurring(t, leader, made.ID, 403, "AUTH_FORBIDDEN")
}

func testRecurrenceOfEndedLists(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "recurring-ending", "ENDING")
	second := s.team.list(t, s.project, "Second", "")
	made := s.repeat(t, second.ID, "Daily")
	// A list in the Trash is still named, so that somebody can choose another one.
	deletion := s.discard(t, s.owner, "list", second.ID)
	found := s.readRecurring(t, s.owner, made.ID, 200, "")
	want := made
	want.List.IsAvailable = false
	if !reflect.DeepEqual(found, want) {
		t.Errorf("without its list it is %+v, want %+v", found, want)
	}
	s.requireRecurring(t, s.owner, "", "Daily")
	s.replanRecurring(t, s.owner, made, `"name":"Refused"`, 404, "NOT_FOUND")
	s.restore(t, s.owner, deletion, "", 204, "")
	made, _ = s.replanRecurring(t, s.owner, made, `"name":"Restored"`, 200, "")
	s.discard(t, s.owner, "list", second.ID)
	made, _ = s.replanRecurring(t, s.owner, made, `"listId":"`+s.list.ID+`"`, 200, "")

	archived := s.archive(t, s.owner, s.project, true, 200, "")
	s.upcoming(t, s.owner, s.list.ID, everyDay, 409, "PROJECT_ARCHIVED")
	s.recur(t, s.owner, s.list.ID, "Refused", everyDay+`,"values":{"title":"Refused"}`, 409, "PROJECT_ARCHIVED")
	s.replanRecurring(t, s.owner, made, `"name":"Refused"`, 409, "PROJECT_ARCHIVED")
	s.dropRecurring(t, s.owner, made.ID, 409, "PROJECT_ARCHIVED")
	// It could only fail there, so a pause is possible.
	made, _ = s.halt(t, s.owner, "pause", made, 200, "")
	s.halt(t, s.owner, "resume", made, 409, "PROJECT_ARCHIVED")
	s.archive(t, s.owner, archived, false, 200, "")

	deletion = s.discard(t, s.owner, "project", s.project.ID)
	s.readRecurring(t, s.owner, made.ID, 404, "NOT_FOUND")
	s.requireRecurring(t, s.owner, "")
	s.restore(t, s.owner, deletion, "", 204, "")
	if got := s.readRecurring(t, s.owner, made.ID, 200, ""); !reflect.DeepEqual(got, made) {
		t.Errorf("restored %+v, want %+v", got, made)
	}
	s.purge(t, s.owner, s.discard(t, s.owner, "list", s.list.ID), 204, "")
	s.readRecurring(t, s.owner, made.ID, 404, "NOT_FOUND")
}

func testRecurringLimit(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "recurring-many", "CROWD")
	second := s.team.list(t, s.project, "Second", "")
	for i := range 100 {
		s.repeat(t, s.list.ID, fmt.Sprintf("Schedule %d", i))
	}
	_, b := s.recur(t, s.owner, s.list.ID, "One more", everyDay+`,"values":{"title":"One more"}`, 400, "VALIDATION_FAILED")
	requireField(t, b, "name")
	// Each list has room of its own.
	elsewhere := s.repeat(t, second.ID, "Elsewhere")
	_, b = s.replanRecurring(t, s.owner, elsewhere, `"listId":"`+s.list.ID+`"`, 400, "VALIDATION_FAILED")
	requireField(t, b, "name")
	s.requireRecurring(t, s.owner, second.ID, "Elsewhere")
}
