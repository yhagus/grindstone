package migration_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type workedInterval struct {
	StartedAt time.Time
	EndedAt   *time.Time
}

// timeEntry is work of one person as one reader sees it.
type timeEntry struct {
	ID                                    string
	Person                                *person
	Description, Source, State            string
	Intervals                             []workedInterval
	ElapsedSeconds                        int
	CanEdit, CanPause, CanResume, CanStop bool
	CreatedAt, UpdatedAt                  time.Time
}

// minutes returns how long each interval lasted in whole minutes. Tests let timers count for
// minutes and take seconds themselves.
func (e timeEntry) minutes() string {
	var minutes []string
	for _, i := range e.Intervals {
		text := "open"
		if i.EndedAt != nil {
			text = fmt.Sprint(int(i.EndedAt.Sub(i.StartedAt).Minutes()))
		}
		minutes = append(minutes, text)
	}
	return strings.Join(minutes, " ")
}

// controls names what the reader may do with the entry.
func (e timeEntry) controls() string {
	var names []string
	for _, c := range []struct {
		name string
		can  bool
	}{{"edit", e.CanEdit}, {"pause", e.CanPause}, {"resume", e.CanResume}, {"stop", e.CanStop}} {
		if c.can {
			names = append(names, c.name)
		}
	}
	return strings.Join(names, " ")
}

type timeEntries struct {
	Items                               []timeEntry
	NextCursor                          string
	RecordedSeconds, OwnRecordedSeconds int
	IsTracking, CanTrack                bool
}

// descriptions returns those of the entries on the page in their order.
func (p timeEntries) descriptions() string {
	texts := make([]string, len(p.Items))
	for n, e := range p.Items {
		texts[n] = e.Description
	}
	return strings.Join(texts, ", ")
}

type openTimer struct {
	Item  struct{ ID, Key, Title string }
	Entry timeEntry
}

// testTimeTracking records time on a server of its own.
func testTimeTracking(t *testing.T) {
	startStorage(t)
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("a timer", func(t *testing.T) { testTimer(t, a) })
	t.Run("invalid changes", func(t *testing.T) { testRefusedTimers(t, a) })
	t.Run("two starts at once", func(t *testing.T) { testRacingTimers(t, a) })
	t.Run("entered time", func(t *testing.T) { testEnteredTime(t, a) })
	t.Run("pages", func(t *testing.T) { testTimeEntryPages(t, a) })
	t.Run("time of others", func(t *testing.T) { testTimeOfOthers(t, a) })
	t.Run("the switch of a project", func(t *testing.T) { testTimeTrackingSwitch(t, a) })
	t.Run("work that is set aside", func(t *testing.T) { testTimeSetAside(t, a) })
	t.Run("moved work", func(t *testing.T) { testMovedTime(t, a) })
	t.Run("people who leave", func(t *testing.T) { testTimeOfLeavers(t, a) })
	t.Run("a disabled person", func(t *testing.T) { testTimeOfDisabled(t, a) })
	t.Run("live", func(t *testing.T) { testLiveTime(t, a) })
}

// newTimedWorkplace is newWorkplace with a project that tracks time.
func (a identityAdmin) newTimedWorkplace(t *testing.T, slug, identifier string) workplace {
	t.Helper()
	s := a.newWorkplace(t, slug, identifier)
	s.project, _ = s.patch(t, s.owner, s.project, `"timeTracking":true`, 200, "")
	return s
}

func (s team) startTimer(t *testing.T, token, itemID, body string, status int, code string) timeEntry {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-items/"+itemID+"/timers"), body, token, status, code)
	return decoded[timeEntry](t, b)
}

// clock changes a timer that the owner of token last saw in from: pause, resume or stop.
func (s team) clock(t *testing.T, token, change, itemID string, from timeEntry, status int, code string) timeEntry {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-items/"+itemID+"/time-entries/"+from.ID+"/"+change), `{"updatedAt":"`+written(from.UpdatedAt)+`"}`, token, status, code)
	return decoded[timeEntry](t, b)
}

// span writes a time of work that began at start and lasted for the minutes.
func span(start string, minutes int) string {
	from, err := time.Parse(time.RFC3339, start)
	if err != nil {
		panic(err)
	}
	return `{"startedAt":"` + start + `","endedAt":"` + from.Add(time.Duration(minutes)*time.Minute).Format(time.RFC3339) + `"}`
}

func (s team) enterTime(t *testing.T, token, itemID, description, intervals string, status int, code string) (timeEntry, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-items/"+itemID+"/time-entries"), `{"description":`+jsonOf(description)+`,"intervals":[`+intervals+`]}`, token, status, code)
	return decoded[timeEntry](t, b), b
}

// correct asks for changes, written as JSON members, of the entry that the owner of token last
// saw in from.
func (s team) correct(t *testing.T, token, itemID string, from timeEntry, changes string, status int, code string) (timeEntry, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("work-items/"+itemID+"/time-entries/"+from.ID), `{"updatedAt":"`+written(from.UpdatedAt)+`",`+changes+`}`, token, status, code)
	return decoded[timeEntry](t, b), b
}

func (s team) dropTime(t *testing.T, token, itemID, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path("work-items/"+itemID+"/time-entries/"+id), "", token, status, code)
}

func (s team) time(t *testing.T, token, itemID, query string) timeEntries {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+itemID+"/time-entries"+query), "", token, 200, "")
	return decoded[timeEntries](t, b)
}

func (s team) timers(t *testing.T, token string) []openTimer {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("timers"), "", token, 200, "")
	return decoded[[]openTimer](t, b)
}

// requireTimer requires that the only open timer of the owner of token is in the state.
func (s team) requireTimer(t *testing.T, token, state string) timeEntry {
	t.Helper()
	open := s.timers(t, token)
	if len(open) != 1 || open[0].Entry.State != state {
		t.Fatalf("the open timers are %+v, want one that is %s", open, state)
	}
	return open[0].Entry
}

// testTimer works for 10 minutes, pauses for 5 and works for 15 more.
func testTimer(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "timer", "TIME")
	ada, token := s.member(t, "timer-ada", s.roles(t)["Member"])
	item := s.newItem(t, s.list.ID, "Ship", "")
	if open := s.timers(t, token); len(open) != 0 {
		t.Errorf("the open timers are %+v, want none", open)
	}
	started := s.startTimer(t, token, item.ID, `{"description":" Review "}`, 201, "")
	if started.Person == nil || *started.Person != (person{ada, "timer-ada"}) || started.Description != "Review" || started.Source != "timer" || started.State != "running" ||
		started.minutes() != "open" || started.ElapsedSeconds > 5 || started.controls() != "edit pause stop" {
		t.Errorf("started %+v, want a running timer of Ada", started)
	}
	a.state.PassTime(t, started.ID, 10*time.Minute)
	paused := s.clock(t, token, "pause", item.ID, started, 200, "")
	if paused.State != "paused" || paused.minutes() != "10" || paused.controls() != "edit resume stop" || !paused.UpdatedAt.After(started.UpdatedAt) {
		t.Errorf("paused to %+v, want 10 minutes", paused)
	}
	a.state.PassTime(t, started.ID, 5*time.Minute)
	if left := s.requireTimer(t, token, "paused"); left.ElapsedSeconds != paused.ElapsedSeconds {
		t.Errorf("the pause counts: %d seconds became %d", paused.ElapsedSeconds, left.ElapsedSeconds)
	}
	resumed := s.clock(t, token, "resume", item.ID, paused, 200, "")
	if resumed.State != "running" || resumed.minutes() != "10 open" {
		t.Errorf("resumed to %+v, want a second interval", resumed)
	}
	a.state.PassTime(t, started.ID, 15*time.Minute)

	// Another client finds the timer as it is, and only the server counts.
	reloaded := s.timers(t, token)
	if len(reloaded) != 1 || reloaded[0].Item.ID != item.ID || reloaded[0].Item.Key != "TIME-1" || reloaded[0].Item.Title != "Ship" ||
		reloaded[0].Entry.ID != started.ID || reloaded[0].Entry.State != "running" || reloaded[0].Entry.ElapsedSeconds/60 != 25 {
		t.Errorf("reloaded %+v, want the running timer with 25 minutes", reloaded)
	}
	if page := s.time(t, token, item.ID, ""); page.RecordedSeconds != 0 || page.descriptions() != "Review" || !page.IsTracking || !page.CanTrack {
		t.Errorf("the work item shows %+v, want the timer and nothing recorded", page)
	}
	stopped := s.clock(t, token, "stop", item.ID, resumed, 200, "")
	if stopped.State != "recorded" || stopped.ElapsedSeconds/60 != 25 || stopped.minutes() != "10 15" || stopped.controls() != "edit" {
		t.Errorf("stopped at %+v, want 25 minutes in two intervals", stopped)
	}

	// Neither a repeated stop nor one with a former state adds time.
	a.state.PassTime(t, started.ID, time.Hour)
	want := s.time(t, token, item.ID, "").Items[0]
	for _, from := range []timeEntry{stopped, resumed, started} {
		if again := s.clock(t, token, "stop", item.ID, from, 200, ""); again.ElapsedSeconds != stopped.ElapsedSeconds || !again.UpdatedAt.Equal(stopped.UpdatedAt) || jsonOf(again) != jsonOf(want) {
			t.Errorf("stopped again at %+v, want %+v", again, want)
		}
	}
	if page := s.time(t, token, item.ID, ""); page.RecordedSeconds != stopped.ElapsedSeconds || page.OwnRecordedSeconds != stopped.ElapsedSeconds || len(page.Items) != 1 {
		t.Errorf("the work item shows %+v, want %d recorded seconds", page, stopped.ElapsedSeconds)
	}
	if open := s.timers(t, token); len(open) != 0 {
		t.Errorf("the open timers are %+v, want none", open)
	}
	// Nothing tells the readers of the work item about it.
	if after := s.readItem(t, s.owner, item.ID); !after.UpdatedAt.Equal(item.UpdatedAt) {
		t.Error("the timer changed the work item")
	}
	if entries, _ := s.history(t, s.owner, item.ID, ""); len(entries) != 1 {
		t.Errorf("the history is %+v, want only the creation", entries)
	}
}

func testRefusedTimers(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "timer-refusing", "NO")
	_, token := s.member(t, "timer-refusing-ada", s.roles(t)["Member"])
	_, reader := s.member(t, "timer-refusing-reader", s.role(t, "Reader", all("folder.view", "work_item.view")...))
	item, other := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.list.ID, "Test", "")

	s.startTimer(t, reader, item.ID, "", 403, "AUTH_FORBIDDEN")
	s.startTimer(t, token, unknownID, "", 404, "NOT_FOUND")
	if page := s.time(t, reader, item.ID, ""); page.CanTrack || !page.IsTracking || len(page.Items) != 0 {
		t.Errorf("a reader sees %+v, want nothing and no right", page)
	}
	first := s.startTimer(t, token, item.ID, "", 201, "")
	s.startTimer(t, token, item.ID, "", 409, "TIMER_ALREADY_OPEN")
	s.startTimer(t, token, other.ID, "", 409, "TIMER_ALREADY_RUNNING")
	s.clock(t, token, "resume", item.ID, first, 409, "TIMER_NOT_PAUSED")
	s.clock(t, token, "pause", other.ID, first, 404, "NOT_FOUND")
	s.correct(t, token, item.ID, first, `"intervals":[`+span("2026-03-02T09:00:00Z", 30)+`]`, 409, "TIMER_NOT_STOPPED")
	described, _ := s.correct(t, token, item.ID, first, `"description":"Review"`, 200, "")
	for _, change := range []string{"pause", "stop"} {
		s.clock(t, token, change, item.ID, first, 409, "TIME_ENTRY_CHANGED")
	}
	if kept := s.requireTimer(t, token, "running"); kept.Description != "Review" || !kept.UpdatedAt.Equal(described.UpdatedAt) || kept.minutes() != "open" {
		t.Errorf("refused changes left %+v, want %+v", kept, described)
	}
	// Timers of others do not count.
	s.clock(t, s.owner, "stop", item.ID, s.startTimer(t, s.owner, item.ID, "", 201, ""), 200, "")

	paused := s.clock(t, token, "pause", item.ID, described, 200, "")
	s.clock(t, token, "pause", item.ID, paused, 409, "TIMER_NOT_RUNNING")
	s.clock(t, token, "resume", item.ID, described, 409, "TIME_ENTRY_CHANGED")
	s.startTimer(t, token, item.ID, "", 409, "TIMER_ALREADY_OPEN")
	// A paused timer leaves room for another one, but both do not run.
	second := s.startTimer(t, token, other.ID, "", 201, "")
	s.clock(t, token, "resume", item.ID, paused, 409, "TIMER_ALREADY_RUNNING")
	if open := s.timers(t, token); len(open) != 2 || open[0].Entry.ID != second.ID || open[0].Entry.State != "running" || open[1].Entry.State != "paused" {
		t.Errorf("the open timers are %+v, want the running one before the paused one", open)
	}
	s.clock(t, token, "stop", other.ID, second, 200, "")
	recorded := s.clock(t, token, "stop", item.ID, paused, 200, "")
	s.clock(t, token, "pause", item.ID, recorded, 409, "TIMER_NOT_RUNNING")
	s.clock(t, token, "resume", item.ID, recorded, 409, "TIMER_NOT_PAUSED")
}

// testRacingTimers starts timers of one person on several work items at the same moment.
func testRacingTimers(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "timer-racing", "RACE")
	const tabs = 4
	items := make([]workItem, tabs)
	for n := range items {
		items[n] = s.newItem(t, s.list.ID, fmt.Sprint("Item ", n), "")
	}
	statuses := make([]int, tabs)
	var wg sync.WaitGroup
	for n, i := range items {
		wg.Go(func() {
			request, err := http.NewRequestWithContext(t.Context(), "POST", s.base+"/api/v1/"+s.path("work-items/"+i.ID+"/timers"), strings.NewReader("{}"))
			if err != nil {
				t.Error(err)
				return
			}
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("Authorization", "Bearer "+s.owner)
			response, err := http.DefaultClient.Do(request)
			if err != nil {
				t.Error(err)
				return
			}
			defer response.Body.Close()
			statuses[n] = response.StatusCode
		})
	}
	wg.Wait()
	slices.Sort(statuses)
	if !slices.Equal(statuses, []int{201, 409, 409, 409}) {
		t.Errorf("the starts answered %v, want one that works", statuses)
	}
	s.requireTimer(t, s.owner, "running")
}

func testEnteredTime(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "time-entering", "HAND")
	ada, token := s.member(t, "time-entering-ada", s.roles(t)["Member"])
	_, reader := s.member(t, "time-entering-reader", s.role(t, "Reader", all("folder.view", "work_item.view")...))
	item := s.newItem(t, s.list.ID, "Ship", "")
	entered, _ := s.enterTime(t, token, item.ID, "Call", span("2026-03-02T11:00:00Z", 20)+","+span("2026-03-02T09:00:00Z", 30), 201, "")
	if entered.Source != "manual" || entered.State != "recorded" || *entered.Person != (person{ada, "time-entering-ada"}) || entered.minutes() != "30 20" || entered.ElapsedSeconds != 3000 || entered.controls() != "edit" {
		t.Errorf("entered %+v, want 50 minutes in their order", entered)
	}

	later := time.Now().UTC().Add(time.Hour).Format(time.RFC3339)
	refused := map[string]string{
		"no length":            span("2026-03-02T09:00:00Z", 0),
		"a negative length":    span("2026-03-02T09:00:00Z", -5),
		"an overlap":           span("2026-03-02T09:00:00Z", 30) + "," + span("2026-03-02T09:29:00Z", 30),
		"the future":           span(later, 10),
		"an end in the future": `{"startedAt":"2026-03-02T09:00:00Z","endedAt":"` + later + `"}`,
		"no interval":          "",
	}
	for name, intervals := range refused {
		_, b := s.enterTime(t, token, item.ID, "Refused", intervals, 400, "VALIDATION_FAILED")
		requireField(t, b, "intervals")
		_, b = s.correct(t, token, item.ID, entered, `"intervals":[`+intervals+`]`, 400, "VALIDATION_FAILED")
		if !strings.Contains(string(b), "intervals") {
			t.Errorf("a correction with %s answers %s, want intervals", name, b)
		}
	}
	_, b := s.enterTime(t, token, item.ID, " ", span("2026-03-02T09:00:00Z", 30), 400, "VALIDATION_FAILED")
	requireField(t, b, "description")
	s.enterTime(t, reader, item.ID, "Refused", span("2026-03-02T09:00:00Z", 30), 403, "AUTH_FORBIDDEN")
	s.enterTime(t, token, unknownID, "Refused", span("2026-03-02T09:00:00Z", 30), 404, "NOT_FOUND")
	if page := s.time(t, token, item.ID, ""); page.descriptions() != "Call" || page.RecordedSeconds != 3000 {
		t.Errorf("refused entries left %+v, want the call", page)
	}

	same, _ := s.correct(t, token, item.ID, entered, `"description":"Call","intervals":[`+span("2026-03-02T09:00:00Z", 30)+","+span("2026-03-02T11:00:00Z", 20)+`]`, 200, "")
	if !same.UpdatedAt.Equal(entered.UpdatedAt) {
		t.Error("a correction without a change made another state")
	}
	// Intervals can follow each other without a gap.
	corrected, _ := s.correct(t, token, item.ID, entered, `"description":"Long call","intervals":[`+span("2026-03-02T09:00:00Z", 30)+","+span("2026-03-02T09:30:00Z", 45)+`]`, 200, "")
	if corrected.ElapsedSeconds != 4500 || corrected.Description != "Long call" || corrected.Source != "manual" || !corrected.UpdatedAt.After(entered.UpdatedAt) {
		t.Errorf("corrected to %+v, want 75 minutes", corrected)
	}
	s.correct(t, token, item.ID, entered, `"description":"Late"`, 409, "TIME_ENTRY_CHANGED")
	if page := s.time(t, token, item.ID, ""); jsonOf(page.Items) != jsonOf([]timeEntry{corrected}) || page.RecordedSeconds != 4500 {
		t.Errorf("after the reload there is %+v, want the correction", page)
	}
	s.dropTime(t, token, item.ID, entered.ID, 204, "")
	s.dropTime(t, token, item.ID, entered.ID, 404, "NOT_FOUND")
	if page := s.time(t, token, item.ID, ""); len(page.Items) != 0 || page.RecordedSeconds != 0 {
		t.Errorf("the deletion left %+v, want nothing", page)
	}
}

func testTimeEntryPages(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "time-paging", "PAGE")
	item, other := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.list.ID, "Test", "")
	for _, name := range []string{"one", "two", "three"} {
		s.enterTime(t, s.owner, item.ID, name, span("2026-03-02T09:00:00Z", 10), 201, "")
	}
	first := s.time(t, s.owner, item.ID, "?limit=2")
	if first.descriptions() != "three, two" || first.NextCursor == "" || first.RecordedSeconds != 1800 {
		t.Errorf("the first page is %+v, want the newest two and the sum of all", first)
	}
	if next := s.time(t, s.owner, item.ID, "?limit=2&cursor="+first.NextCursor); next.descriptions() != "one" || next.NextCursor != "" || next.RecordedSeconds != 1800 {
		t.Errorf("the second page is %+v, want the oldest", next)
	}
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+other.ID+"/time-entries?cursor="+first.NextCursor), "", s.owner, 400, "VALIDATION_FAILED")
	requireField(t, b, "cursor")
}

func testTimeOfOthers(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "time-sharing", "OURS")
	member := s.roles(t)["Member"]
	ada, adaToken := s.member(t, "time-sharing-ada", member)
	_, bob := s.member(t, "time-sharing-bob", member)
	_, viewer := s.member(t, "time-sharing-viewer", s.role(t, "Viewer", all("folder.view", "work_item.view", "time_entry.view_others")...))
	_, keeper := s.member(t, "time-sharing-keeper", s.role(t, "Keeper", all("folder.view", "work_item.view", "time_entry.view_others", "time_entry.edit_others")...))
	_, blind := s.member(t, "time-sharing-blind", s.role(t, "Blind", all("folder.view", "work_item.view", "time_entry.edit_others")...))
	item := s.newItem(t, s.list.ID, "Ship", "")
	hers, _ := s.enterTime(t, adaToken, item.ID, "Hers", span("2026-03-02T09:00:00Z", 60), 201, "")
	s.enterTime(t, bob, item.ID, "His", span("2026-03-02T09:00:00Z", 30), 201, "")

	// Nothing shows Bob that there is more than his own time.
	for name, token := range map[string]string{"Bob": bob, "blind": blind} {
		page := s.time(t, token, item.ID, "")
		want, seconds := "His", 1800
		if name == "blind" {
			want, seconds = "", 0
		}
		if page.descriptions() != want || page.RecordedSeconds != seconds || page.OwnRecordedSeconds != seconds {
			t.Errorf("%s sees %+v, want %q and %d seconds", name, page, want, seconds)
		}
		s.correct(t, token, item.ID, hers, `"description":"Mine"`, 404, "NOT_FOUND")
		s.clock(t, token, "stop", item.ID, hers, 404, "NOT_FOUND")
		s.dropTime(t, token, item.ID, hers.ID, 404, "NOT_FOUND")
	}

	seen := a.audited(t)
	page := s.time(t, viewer, item.ID, "")
	if page.descriptions() != "His, Hers" || page.RecordedSeconds != 5400 || page.OwnRecordedSeconds != 0 || page.CanTrack || page.Items[1].controls() != "" || page.Items[1].Person.ID != ada {
		t.Errorf("a viewer sees %+v, want both entries without a control", page)
	}
	s.correct(t, viewer, item.ID, hers, `"description":"Seen"`, 403, "AUTH_FORBIDDEN")
	s.dropTime(t, viewer, item.ID, hers.ID, 403, "AUTH_FORBIDDEN")
	s.enterTime(t, keeper, item.ID, "Own", span("2026-03-02T09:00:00Z", 30), 403, "AUTH_FORBIDDEN")
	if after := s.time(t, adaToken, item.ID, ""); jsonOf(after.Items) != jsonOf([]timeEntry{hers}) {
		t.Errorf("refused changes left %+v, want %+v", after.Items, hers)
	}
	kept, _ := s.correct(t, keeper, item.ID, hers, `"intervals":[`+span("2026-03-02T09:00:00Z", 45)+`]`, 200, "")
	if kept.ElapsedSeconds != 2700 || kept.Description != "Hers" || kept.Person.ID != ada || kept.controls() != "edit" {
		t.Errorf("corrected to %+v, want 45 minutes of Ada", kept)
	}
	// The timer of somebody else can only be ended.
	running := s.startTimer(t, adaToken, item.ID, "", 201, "")
	s.clock(t, viewer, "stop", item.ID, running, 403, "AUTH_FORBIDDEN")
	s.clock(t, keeper, "pause", item.ID, running, 403, "AUTH_FORBIDDEN")
	s.clock(t, keeper, "stop", item.ID, running, 200, "")
	s.dropTime(t, keeper, item.ID, running.ID, 204, "")

	about := " " + s.w.ID + " "
	details := func(id, person string) string {
		return `{"item_id": "` + item.ID + `", ` + person + `"time_entry_id": "` + id + `"}`
	}
	person := `"person_id": "` + ada + `", `
	requireAudit(t, a, seen, "time_entry.update", "failure AUTH_FORBIDDEN"+about+details(hers.ID, ""), "success"+about+details(hers.ID, person))
	requireAudit(t, a, seen, "time_entry.stop", "failure AUTH_FORBIDDEN"+about+details(running.ID, ""), "success"+about+details(running.ID, person))
	requireAudit(t, a, seen, "time_entry.delete", "failure AUTH_FORBIDDEN"+about+details(hers.ID, ""), "success"+about+details(running.ID, person))

	// Without the right to record time, one's own stays readable and a timer can end.
	running = s.startTimer(t, adaToken, item.ID, "", 201, "")
	s.replace(t, s.owner, s.w.ID, ada, []workspaceRole{s.role(t, "Reader", all("folder.view", "work_item.view")...)}, []workspaceRole{member}, 200, "")
	if mine := s.requireTimer(t, adaToken, "running"); mine.controls() != "pause stop" {
		t.Errorf("Ada may %q with her timer, want pause and stop", mine.controls())
	}
	s.clock(t, adaToken, "stop", item.ID, running, 200, "")
	s.correct(t, adaToken, item.ID, kept, `"description":"Late"`, 403, "AUTH_FORBIDDEN")
	if page := s.time(t, adaToken, item.ID, ""); len(page.Items) != 2 || page.CanTrack {
		t.Errorf("Ada sees %+v, want her two entries", page)
	}
}

func testTimeTrackingSwitch(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "time-switching", "SWITCH")
	_, token := s.member(t, "time-switching-ada", s.roles(t)["Member"])
	item := s.newItem(t, s.list.ID, "Ship", "")
	if s.refreshed(t, s.project).TimeTracking {
		t.Error("a new project tracks time")
	}
	if page := s.time(t, token, item.ID, ""); page.IsTracking || page.CanTrack {
		t.Errorf("the work item shows %+v, want no tracking", page)
	}
	s.startTimer(t, token, item.ID, "", 409, "TIME_TRACKING_DISABLED")
	s.enterTime(t, token, item.ID, "Call", span("2026-03-02T09:00:00Z", 30), 409, "TIME_TRACKING_DISABLED")
	s.patch(t, token, s.project, `"timeTracking":true`, 403, "AUTH_FORBIDDEN")
	seen := a.audited(t)
	enabled, _ := s.patch(t, s.owner, s.project, `"timeTracking":true`, 200, "")
	requireAudit(t, a, seen, "project.update", "success "+s.w.ID+` {"project_id": "`+s.project.ID+`", "time_tracking": true}`)
	s.patch(t, s.owner, s.project, `"timeTracking":false`, 409, "PROJECT_CHANGED")
	if renamed, _ := s.patch(t, s.owner, enabled, `"name":"Renamed"`, 200, ""); !renamed.TimeTracking {
		t.Error("another change ended the tracking")
	}

	entered, _ := s.enterTime(t, token, item.ID, "Call", span("2026-03-02T09:00:00Z", 30), 201, "")
	running := s.startTimer(t, token, item.ID, "", 201, "")
	owned := s.startTimer(t, s.owner, item.ID, "", 201, "")
	a.state.PassTime(t, running.ID, 10*time.Minute)
	disabled, _ := s.patch(t, s.owner, s.refreshed(t, s.project), `"timeTracking":false`, 200, "")
	if disabled.TimeTracking {
		t.Error("the project still tracks time")
	}
	paused := s.requireTimer(t, token, "paused")
	if paused.minutes() != "10" || !paused.UpdatedAt.After(running.UpdatedAt) || paused.controls() != "edit stop" {
		t.Errorf("the timer is %+v, want 10 minutes and no way to resume", paused)
	}
	s.requireTimer(t, s.owner, "paused")
	s.clock(t, token, "resume", item.ID, paused, 409, "TIME_TRACKING_DISABLED")
	s.startTimer(t, token, item.ID, "", 409, "TIME_TRACKING_DISABLED")
	s.enterTime(t, token, item.ID, "Late", span("2026-03-02T09:00:00Z", 30), 409, "TIME_TRACKING_DISABLED")

	// What is there can still be finished, corrected and read.
	s.clock(t, token, "stop", item.ID, paused, 200, "")
	s.correct(t, token, item.ID, entered, `"description":"Long call"`, 200, "")
	page := s.time(t, token, item.ID, "")
	if page.IsTracking || page.CanTrack || page.RecordedSeconds/60 != 40 || len(page.Items) != 2 || page.Items[1].Description != "Long call" {
		t.Errorf("the work item shows %+v, want 40 minutes in two entries", page)
	}
	s.patch(t, s.owner, disabled, `"timeTracking":true`, 200, "")
	if again := s.requireTimer(t, s.owner, "paused"); again.ID != owned.ID || again.controls() != "edit resume stop" {
		t.Errorf("the timer is %+v, want one to resume", again)
	}
}

func testTimeSetAside(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "time-aside", "SIDE")
	item := s.newItem(t, s.list.ID, "Ship", "")
	entered, _ := s.enterTime(t, s.owner, item.ID, "Call", span("2026-03-02T09:00:00Z", 30), 201, "")
	timer := s.startTimer(t, s.owner, item.ID, "", 201, "")
	requireClosed := func(code string) {
		t.Helper()
		paused := s.requireTimer(t, s.owner, "paused")
		if page := s.time(t, s.owner, item.ID, ""); page.CanTrack || page.Items[0].controls() != "" || page.Items[1].controls() != "" || page.RecordedSeconds != 1800 {
			t.Errorf("with %s the owner sees %+v, want everything without a control", code, page)
		}
		s.startTimer(t, s.owner, item.ID, "", 409, code)
		s.enterTime(t, s.owner, item.ID, "Late", span("2026-03-02T09:00:00Z", 30), 409, code)
		s.clock(t, s.owner, "resume", item.ID, paused, 409, code)
		s.clock(t, s.owner, "stop", item.ID, paused, 409, code)
		s.correct(t, s.owner, item.ID, entered, `"description":"Late"`, 409, code)
		s.dropTime(t, s.owner, item.ID, entered.ID, 409, code)
	}
	resume := func() {
		t.Helper()
		timer = s.clock(t, s.owner, "resume", item.ID, s.requireTimer(t, s.owner, "paused"), 200, "")
	}
	item, _ = s.shelve(t, s.owner, item, true, 200, "")
	requireClosed("WORK_ITEM_ARCHIVED")
	item, _ = s.shelve(t, s.owner, item, false, 200, "")
	resume()
	p := s.archive(t, s.owner, s.project, true, 200, "")
	requireClosed("PROJECT_ARCHIVED")
	s.archive(t, s.owner, p, false, 200, "")
	resume()

	gone := func() {
		t.Helper()
		if open := s.timers(t, s.owner); len(open) != 0 {
			t.Errorf("the open timers are %+v, want none on work in the Trash", open)
		}
		s.startTimer(t, s.owner, item.ID, "", 404, "NOT_FOUND")
		s.clock(t, s.owner, "stop", item.ID, timer, 404, "NOT_FOUND")
	}
	// The deletion of the work item, and of the list around it.
	for kind, id := range map[string]string{"work_item": item.ID, "list": s.list.ID} {
		deletion := s.discard(t, s.owner, kind, id)
		gone()
		s.restore(t, s.owner, deletion, "", 204, "")
		resume()
	}
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", item.ID), 204, "")
	gone()
	// The timer went along, so nothing keeps another one from running.
	s.startTimer(t, s.owner, s.newItem(t, s.list.ID, "Next", "").ID, "", 201, "")
}

func testMovedTime(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "time-moving", "FROM")
	quiet, _ := s.team.project(t, s.owner, "QUIET", selects(s.flow.ID), 201, "")
	away := s.team.list(t, quiet, "Away", "")
	item := s.newItem(t, s.list.ID, "Ship", "")
	s.enterTime(t, s.owner, item.ID, "Call", span("2026-03-02T09:00:00Z", 30), 201, "")
	s.startTimer(t, s.owner, item.ID, "", 201, "")
	item = s.moveOne(t, s.team.list(t, s.project, "Near", "").ID, item)
	s.requireTimer(t, s.owner, "running")
	s.moveOne(t, away.ID, item)
	paused := s.requireTimer(t, s.owner, "paused")
	s.clock(t, s.owner, "resume", item.ID, paused, 409, "TIME_TRACKING_DISABLED")
	if page := s.time(t, s.owner, item.ID, ""); page.IsTracking || page.RecordedSeconds != 1800 || len(page.Items) != 2 {
		t.Errorf("the moved work item shows %+v, want its time", page)
	}
}

func testTimeOfLeavers(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "time-leaving", "LEFT")
	member := s.roles(t)["Member"]
	ada, token := s.member(t, "time-leaving-ada", member)
	open, _ := s.team.project(t, s.owner, "OPEN", selects(s.flow.ID)+`,"visibility":"private"`, 201, "")
	open, _ = s.patch(t, s.owner, open, `"timeTracking":true`, 200, "")
	s.assign(t, open.ID, ada, member)
	secret := s.newItem(t, s.team.list(t, open, "Inside", "").ID, "Secret", "")
	item := s.newItem(t, s.list.ID, "Ship", "")

	// A timer on work that Ada may no longer view stands in the way of nothing.
	s.startTimer(t, token, secret.ID, "", 201, "")
	s.replace(t, s.owner, open.ID, ada, nil, []workspaceRole{member}, 200, "")
	if timers := s.timers(t, token); len(timers) != 0 {
		t.Errorf("Ada sees %+v, want no hidden work", timers)
	}
	s.startTimer(t, token, item.ID, "", 201, "")
	s.requireTimer(t, token, "running")
	s.assign(t, open.ID, ada, member)
	if timers := s.timers(t, token); len(timers) != 2 || timers[0].Item.ID != item.ID || timers[1].Item.ID != secret.ID || timers[1].Entry.State != "paused" {
		t.Errorf("Ada sees %+v, want the former timer paused", timers)
	}

	apiHTTP(t, s.base, "DELETE", s.path("members/"+ada), "", s.owner, 204, "")
	left := s.time(t, s.owner, item.ID, "").Items[0]
	if left.State != "paused" || left.Person == nil || left.Person.ID != ada || left.controls() != "edit stop" {
		t.Errorf("a former member left %+v, want a paused timer that the owner can end", left)
	}
	s.state.AddMember(t, s.w.ID, ada)
	s.assign(t, s.w.ID, ada, member)
	s.clock(t, token, "resume", item.ID, s.timersOn(t, token, item.ID), 200, "")

	apiHTTP(t, a.base, "DELETE", "users/"+ada, "", a.token, 204, "")
	left = s.time(t, s.owner, item.ID, "").Items[0]
	if left.State != "paused" || left.Person != nil {
		t.Errorf("a deleted account left %+v, want a paused timer without a person", left)
	}
	if ended := s.clock(t, s.owner, "stop", item.ID, left, 200, ""); ended.State != "recorded" {
		t.Errorf("ended %+v, want it recorded", ended)
	}
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", item.ID), 204, "")
}

// testTimeOfDisabled disables the Staff identity of somebody whose timers run in two workspaces.
func testTimeOfDisabled(t *testing.T, a identityAdmin) {
	s, other := a.newTimedWorkplace(t, "time-disabled", "HERE"), a.newTimedWorkplace(t, "time-disabled-too", "THERE")
	ada, token := s.member(t, "time-disabled-ada", s.roles(t)["Member"])
	s.state.AddMember(t, other.w.ID, ada)
	other.assign(t, other.w.ID, ada, other.roles(t)["Member"])
	_, bob := s.member(t, "time-disabled-bob", s.roles(t)["Member"])
	item, there := s.newItem(t, s.list.ID, "Ship", ""), other.newItem(t, other.list.ID, "Ship", "")
	timer := s.startTimer(t, token, item.ID, "", 201, "")
	other.startTimer(t, token, there.ID, "", 201, "")
	s.startTimer(t, bob, item.ID, "", 201, "")
	s.startTimer(t, s.owner, item.ID, "", 201, "")
	a.state.PassTime(t, timer.ID, 10*time.Minute)

	// What leaves the person able to work leaves the timer alone.
	set := func(id, identity string, enabled bool, by string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "PUT", "users/"+id+"/identities/"+identity, enabledBody(enabled), by, status, code)
	}
	set(ada, "administrator", false, a.token, 200, "")
	set(ada, "staff", false, bob, 403, "AUTH_FORBIDDEN")
	set(s.w.OwnerID, "staff", false, a.token, 409, "WORKSPACE_OWNER_PROTECTED")
	s.requireTimer(t, token, "running")
	s.requireTimer(t, s.owner, "running")

	set(ada, "staff", false, a.token, 200, "")
	for what, left := range map[string]timeEntries{"one workspace": s.time(t, s.owner, item.ID, ""), "the other one": other.time(t, other.owner, there.ID, "")} {
		n := slices.IndexFunc(left.Items, func(e timeEntry) bool { return e.Person != nil && e.Person.ID == ada })
		if n < 0 || left.Items[n].State != "paused" {
			t.Errorf("%s has %+v, want the timer of Ada paused", what, left.Items)
		}
	}
	s.requireTimer(t, bob, "running")

	set(ada, "staff", true, a.token, 200, "")
	token = a.signIn(t, "time-disabled-ada").AccessToken
	other.requireTimer(t, token, "paused")
	paused := s.requireTimer(t, token, "paused")
	if paused.minutes() != "10" {
		t.Errorf("the timer is %+v, want the 10 minutes before the end of the identity", paused)
	}
	s.clock(t, token, "resume", item.ID, paused, 200, "")
}

// timersOn returns the open timer of the owner of token on the work item.
func (s team) timersOn(t *testing.T, token, itemID string) timeEntry {
	t.Helper()
	timers := s.timers(t, token)
	n := slices.IndexFunc(timers, func(o openTimer) bool { return o.Item.ID == itemID })
	if n < 0 {
		t.Fatalf("the open timers are %+v, want one on %s", timers, itemID)
	}
	return timers[n].Entry
}

// testLiveTime tells the person whose time changed, and nobody else, that there are hours.
func testLiveTime(t *testing.T, a identityAdmin) {
	s := a.newTimedWorkplace(t, "time-live", "LIVE")
	_, token := s.member(t, "time-live-ada", s.roles(t)["Member"])
	_, bob := s.member(t, "time-live-bob", s.roles(t)["Member"])
	item, marker := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.list.ID, "Marker", "")
	hers, his := watch(t, a.base, token, s.w.ID), watch(t, a.base, bob, s.w.ID)
	timer := s.startTimer(t, token, item.ID, "", 201, "")
	hers.expectChanged(t, s.team, item)
	timer = s.clock(t, token, "pause", item.ID, timer, 200, "")
	hers.expectChanged(t, s.team, item)
	timer, _ = s.correct(t, s.owner, item.ID, timer, `"description":"Review"`, 200, "")
	hers.expectChanged(t, s.team, item)
	s.dropTime(t, token, item.ID, timer.ID, 204, "")
	hers.expectChanged(t, s.team, item)
	his.expectNoneBefore(t, s, marker)
}
