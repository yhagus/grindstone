package migration_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// cycle is a period of a project as one reader sees it.
type cycle struct {
	ID, Name             string
	Description          *string
	Owner                *person
	StartDate, EndDate   string
	State                string
	StartedAt            *time.Time
	IsLimited            bool
	Progress             json.RawMessage
	CreatedAt, UpdatedAt time.Time
}

// String describes c in one line, as "Name start..end STATE".
func (c cycle) String() string {
	text := c.Name + " " + c.StartDate + ".." + c.EndDate + " " + c.State
	if c.IsLimited {
		text += " limited"
	}
	return text
}

// testCycles plans work in periods on a server of its own.
func testCycles(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("planning", func(t *testing.T) { testPlannedCycles(t, a) })
	t.Run("refused cycles", func(t *testing.T) { testRefusedCycles(t, a) })
	t.Run("owners", func(t *testing.T) { testCycleOwners(t, a) })
	t.Run("overlaps", func(t *testing.T) { testCycleOverlaps(t, a) })
	t.Run("the most", func(t *testing.T) { testCycleLimit(t, a) })
	t.Run("who may manage cycles", func(t *testing.T) { testCycleAuthority(t, a) })
	t.Run("work items", func(t *testing.T) { testCycleItems(t, a) })
	t.Run("one active cycle", func(t *testing.T) { testOneActiveCycle(t, a) })
	t.Run("refused work items", func(t *testing.T) { testRefusedCycleItems(t, a) })
	t.Run("who may choose work items", func(t *testing.T) { testCycleItemAuthority(t, a) })
	t.Run("hidden cycles", func(t *testing.T) { testHiddenCycles(t, a) })
	t.Run("a guest of one folder", func(t *testing.T) { testCyclesOfAGuest(t, a) })
	t.Run("moves", func(t *testing.T) { testMovedCycleItems(t, a) })
	t.Run("the Trash", func(t *testing.T) { testTrashedCycleItems(t, a) })
	t.Run("races", func(t *testing.T) { testCycleRaces(t, a) })
}

func (s team) cyclePath(projectID, rest string) string {
	return s.path("projects/" + projectID + "/cycles" + rest)
}

// cycle asks for a new cycle as the owner of token. members are further JSON members.
func (s team) cycle(t *testing.T, token, projectID, name, start, end, members string, status int, code string) (cycle, []byte) {
	t.Helper()
	body := strings.TrimSuffix(`{"name":"`+name+`","startDate":"`+start+`","endDate":"`+end+`",`+members, ",") + "}"
	b, _ := apiHTTP(t, s.base, "POST", s.cyclePath(projectID, ""), body, token, status, code)
	return decoded[cycle](t, b), b
}

// newCycle has the owner plan a cycle.
func (s team) newCycle(t *testing.T, projectID, name, start, end string) cycle {
	t.Helper()
	c, _ := s.cycle(t, s.owner, projectID, name, start, end, "", 201, "")
	return c
}

// replan asks for changes, written as JSON members, of the cycle that the owner of token last
// saw in from.
func (s team) replan(t *testing.T, token, projectID string, from cycle, changes string, status int, code string) (cycle, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.cyclePath(projectID, "/"+from.ID), `{"updatedAt":"`+written(from.UpdatedAt)+`",`+changes+`}`, token, status, code)
	return decoded[cycle](t, b), b
}

func (s team) readCycle(t *testing.T, token, projectID, id string, status int, code string) cycle {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.cyclePath(projectID, "/"+id), "", token, status, code)
	return decoded[cycle](t, b)
}

func (s team) cycles(t *testing.T, token, projectID string) []cycle {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.cyclePath(projectID, ""), "", token, 200, "")
	return decoded[[]cycle](t, b)
}

// requireCycles requires the cycles that the owner of token finds in order, as String writes
// them.
func (s team) requireCycles(t *testing.T, token, projectID string, want ...string) {
	t.Helper()
	got := []string{}
	for _, c := range s.cycles(t, token, projectID) {
		got = append(got, c.String())
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the cycles are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func (s team) dropCycle(t *testing.T, token, projectID, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.cyclePath(projectID, "/"+id), "", token, status, code)
}

func (s team) startCycle(t *testing.T, token, projectID, id string, status int, code string) (cycle, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.cyclePath(projectID, "/"+id+"/start"), "", token, status, code)
	return decoded[cycle](t, b), b
}

// cycleSettings is how a project plans cycles.
type cycleSettings struct {
	AllowsParallelCycles bool
	UpdatedAt            time.Time
}

func (s team) cycleSettings(t *testing.T, token, projectID string) cycleSettings {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("projects/"+projectID+"/cycle-settings"), "", token, 200, "")
	return decoded[cycleSettings](t, b)
}

func parallelBody(from time.Time, allowed bool) string {
	body, _ := json.Marshal(map[string]any{"updatedAt": written(from), "allowsParallelCycles": allowed})
	return string(body)
}

// allowParallel asks for parallel cycles in the project as it is now, or for their end.
func (s team) allowParallel(t *testing.T, token, projectID string, allowed bool, status int, code string) cycleSettings {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PUT", s.path("projects/"+projectID+"/cycle-settings"), parallelBody(s.cycleSettings(t, s.owner, projectID).UpdatedAt, allowed), token, status, code)
	return decoded[cycleSettings](t, b)
}

func testPlannedCycles(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "cycle-planning", "PLAN")
	p := s.project.ID
	ada, _ := s.member(t, "cycle-ada", s.roles(t)["Member"])
	seen := a.audited(t)
	s.requireCycles(t, s.owner, p)
	january, b := s.cycle(t, s.owner, p, " January ", "2027-01-04", "2027-01-15", `"description":" Sign in and roles ","ownerId":"`+strings.ToUpper(ada)+`"`, 201, "")
	if january.String() != "January 2027-01-04..2027-01-15 PLANNED" || january.Description == nil || *january.Description != "Sign in and roles" ||
		january.Owner == nil || *january.Owner != (person{ada, "cycle-ada"}) || january.StartedAt != nil {
		t.Errorf("created %s, want what was asked for", b)
	}
	if parsed, err := uuid.Parse(january.ID); err != nil || parsed.Version() != 7 || january.CreatedAt.IsZero() || january.UpdatedAt.IsZero() {
		t.Errorf("created %s, want a UUIDv7 and its dates", b)
	}
	if !sameJSON(t, january.Progress, `{"total":0,"notStarted":0,"inProgress":0,"completed":0,"cancelled":0}`) {
		t.Errorf("the progress is %s, want nothing", january.Progress)
	}
	// The creator owns it unless somebody else is named, and one day is a period too.
	december := s.newCycle(t, p, "December", "2026-12-24", "2026-12-24")
	if december.Owner == nil || december.Owner.ID != s.w.OwnerID || *december.Description != "" {
		t.Errorf("created %+v, want its creator as the owner and no description", december)
	}
	s.requireCycles(t, s.owner, p, "December 2026-12-24..2026-12-24 PLANNED", "January 2027-01-04..2027-01-15 PLANNED")

	changed, _ := s.replan(t, s.owner, p, january, `"name":"First","description":"","ownerId":"","startDate":"2027-01-05","endDate":"2027-01-16"`, 200, "")
	if changed.String() != "First 2027-01-05..2027-01-16 PLANNED" || *changed.Description != "" || changed.Owner != nil || !changed.UpdatedAt.After(january.UpdatedAt) {
		t.Errorf("changed to %+v, want every new value", changed)
	}
	s.replan(t, s.owner, p, january, `"name":"Late"`, 409, "CYCLE_CHANGED")
	if got := s.readCycle(t, s.owner, p, strings.ToUpper(january.ID), 200, ""); got.String() != changed.String() || !got.UpdatedAt.Equal(changed.UpdatedAt) {
		t.Errorf("reads %+v, want %+v", got, changed)
	}
	s.dropCycle(t, s.owner, p, december.ID, 204, "")
	s.dropCycle(t, s.owner, p, december.ID, 404, "NOT_FOUND")
	s.readCycle(t, s.owner, p, december.ID, 404, "NOT_FOUND")
	s.replan(t, s.owner, p, december, `"name":"Gone"`, 404, "NOT_FOUND")
	s.requireCycles(t, s.owner, p, "First 2027-01-05..2027-01-16 PLANNED")

	// Another project does not know it.
	other, _ := s.team.project(t, s.owner, "OTHER", "", 201, "")
	s.requireCycles(t, s.owner, other.ID)
	s.readCycle(t, s.owner, other.ID, january.ID, 404, "NOT_FOUND")
	s.dropCycle(t, s.owner, other.ID, january.ID, 404, "NOT_FOUND")

	requireAudit(t, a, seen, "cycle.create",
		"success "+s.w.ID+` {"name": "January", "cycle_id": "`+january.ID+`", "end_date": "2027-01-15", "owner_id": "`+ada+`", "project_id": "`+p+`", "start_date": "2027-01-04"}`,
		"success "+s.w.ID+` {"name": "December", "cycle_id": "`+december.ID+`", "end_date": "2026-12-24", "owner_id": "`+s.w.OwnerID+`", "project_id": "`+p+`", "start_date": "2026-12-24"}`)
	requireAudit(t, a, seen, "cycle.update",
		"success "+s.w.ID+` {"name": "First", "cycle_id": "`+january.ID+`", "end_date": "2027-01-16", "owner_id": "", "project_id": "`+p+`", "start_date": "2027-01-05", "description_changed": true}`,
		"failure CYCLE_CHANGED "+s.w.ID+` {"name": "Late", "cycle_id": "`+january.ID+`", "project_id": "`+p+`"}`,
		"failure NOT_FOUND "+s.w.ID+` {"name": "Gone", "cycle_id": "`+december.ID+`", "project_id": "`+p+`"}`)
	requireAudit(t, a, seen, "cycle.delete",
		"success "+s.w.ID+` {"name": "December", "cycle_id": "`+december.ID+`", "project_id": "`+p+`"}`,
		"failure NOT_FOUND "+s.w.ID+` {"cycle_id": "`+december.ID+`", "project_id": "`+p+`"}`,
		"failure NOT_FOUND "+s.w.ID+` {"cycle_id": "`+january.ID+`", "project_id": "`+other.ID+`"}`)

	aside := s.archive(t, s.owner, s.readProject(t, p), true, 200, "")
	s.cycle(t, s.owner, p, "Late", "2028-01-01", "2028-01-02", "", 409, "PROJECT_ARCHIVED")
	s.replan(t, s.owner, p, changed, `"name":"Late"`, 409, "PROJECT_ARCHIVED")
	s.startCycle(t, s.owner, p, changed.ID, 409, "PROJECT_ARCHIVED")
	s.dropCycle(t, s.owner, p, changed.ID, 409, "PROJECT_ARCHIVED")
	s.allowParallel(t, s.owner, p, true, 409, "PROJECT_ARCHIVED")
	s.requireCycles(t, s.owner, p, "First 2027-01-05..2027-01-16 PLANNED")
	s.discard(t, s.owner, "project", aside.ID)
	apiHTTP(t, a.base, "GET", s.cyclePath(p, ""), "", s.owner, 404, "NOT_FOUND")
}

func (s team) readProject(t *testing.T, id string) project {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("projects/"+id), "", s.owner, 200, "")
	return decoded[project](t, b)
}

func testRefusedCycles(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "cycle-refusals", "NOPE")
	p := s.project.ID
	planned := s.newCycle(t, p, "Planned", "2027-03-01", "2027-03-31")
	for _, r := range []struct{ body, field string }{
		{`{"name":" ","startDate":"2027-01-01","endDate":"2027-01-02"}`, "name"},
		{`{"name":"` + strings.Repeat("n", 101) + `","startDate":"2027-01-01","endDate":"2027-01-02"}`, "name"},
		{`{"name":"New","endDate":"2027-01-02"}`, "startDate"},
		{`{"name":"New","startDate":"2027-01-01"}`, "endDate"},
		{`{"name":"New","startDate":"","endDate":"2027-01-02"}`, "startDate"},
		{`{"name":"New","startDate":"2027-02-30","endDate":"2027-03-02"}`, "startDate"},
		{`{"name":"New","startDate":"2027-01-01","endDate":"next week"}`, "endDate"},
		{`{"name":"New","startDate":"2027-01-02","endDate":"2027-01-01"}`, "endDate"},
		{`{"name":"New","startDate":"2027-01-01","endDate":"2027-01-02","description":"` + strings.Repeat("d", 50001) + `"}`, "description"},
		{`{"name":"New","startDate":"2027-01-01","endDate":"2027-01-02","state":"ACTIVE"}`, "state"},
	} {
		b, _ := apiHTTP(t, a.base, "POST", s.cyclePath(p, ""), r.body, s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, r.field)
	}
	for _, r := range []struct{ changes, field string }{
		{`"name":""`, "name"},
		{`"startDate":""`, "startDate"},
		{`"startDate":"2027-04-01"`, "endDate"},
		{`"endDate":"2027-02-28"`, "endDate"},
	} {
		_, b := s.replan(t, s.owner, p, planned, r.changes, 400, "VALIDATION_FAILED")
		requireField(t, b, r.field)
	}
	b, _ := apiHTTP(t, a.base, "PATCH", s.cyclePath(p, "/"+planned.ID), `{"name":"Blind"}`, s.owner, 400, "VALIDATION_FAILED")
	requireField(t, b, "updatedAt")
	apiHTTP(t, a.base, "GET", s.cyclePath(p, "/first"), "", s.owner, 400, "BAD_REQUEST")
	s.requireCycles(t, s.owner, p, "Planned 2027-03-01..2027-03-31 PLANNED")
}

func testCycleOwners(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "cycle-owners")
	p, _ := s.project(t, s.owner, "SHUT", `"visibility":"private"`, 201, "")
	leaderID, leader := s.member(t, "cycle-leader")
	s.assign(t, p.ID, leaderID, s.roles(t)["Admin"])
	outsideID, _ := s.member(t, "cycle-outside", s.roles(t)["Member"])
	stranger := a.create(t, "cycle-stranger").ID
	c, _ := s.cycle(t, leader, p.ID, "Led", "2027-01-01", "2027-01-31", "", 201, "")
	if c.Owner == nil || c.Owner.ID != leaderID {
		t.Errorf("the owner is %+v, want the creator", c.Owner)
	}
	for _, id := range []string{outsideID, stranger, unknownID} {
		_, b := s.cycle(t, s.owner, p.ID, "New", "2027-02-01", "2027-02-02", `"ownerId":"`+id+`"`, 400, "VALIDATION_FAILED")
		requireField(t, b, "ownerId")
		_, b = s.replan(t, s.owner, p.ID, c, `"ownerId":"`+id+`"`, 400, "VALIDATION_FAILED")
		requireField(t, b, "ownerId")
	}
	// The cycle outlives the membership of its owner, and their account.
	apiHTTP(t, a.base, "POST", s.path("leave"), "", leader, 204, "")
	if got := s.readCycle(t, s.owner, p.ID, c.ID, 200, ""); got.Owner != nil || got.Name != "Led" {
		t.Errorf("after the owner left the cycle is %+v, want it without an owner", got)
	}
	goneID, _ := s.member(t, "cycle-gone")
	s.assign(t, p.ID, goneID, s.roles(t)["Admin"])
	c, _ = s.replan(t, s.owner, p.ID, c, `"ownerId":"`+goneID+`"`, 200, "")
	apiHTTP(t, a.base, "DELETE", "users/"+goneID, "", a.token, 204, "")
	if got := s.readCycle(t, s.owner, p.ID, c.ID, 200, ""); got.Owner != nil {
		t.Errorf("after the end of the account the owner is %+v, want nobody", got.Owner)
	}
}

func testCycleOverlaps(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "cycle-overlaps", "OVER")
	p := s.project.ID
	if got := s.cycleSettings(t, s.owner, p); got.AllowsParallelCycles || got.UpdatedAt.IsZero() {
		t.Errorf("a new project has the settings %+v, want no parallel cycles", got)
	}
	middle := s.newCycle(t, p, "Middle", "2027-02-10", "2027-02-20")
	for _, dates := range [][2]string{{"2027-02-12", "2027-02-14"}, {"2027-02-01", "2027-02-28"}, {"2027-02-01", "2027-02-10"}, {"2027-02-20", "2027-02-28"}, {"2027-02-10", "2027-02-20"}} {
		s.cycle(t, s.owner, p, "Clash", dates[0], dates[1], "", 409, "CYCLES_OVERLAP")
	}
	before, after := s.newCycle(t, p, "Before", "2027-02-01", "2027-02-09"), s.newCycle(t, p, "After", "2027-02-21", "2027-02-28")
	s.replan(t, s.owner, p, before, `"endDate":"2027-02-10"`, 409, "CYCLES_OVERLAP")
	// A cycle does not get in its own way.
	s.replan(t, s.owner, p, middle, `"startDate":"2027-02-11"`, 200, "")
	other, _ := s.team.project(t, s.owner, "FREE", "", 201, "")
	s.newCycle(t, other.ID, "Elsewhere", "2027-02-10", "2027-02-20")

	seen := a.audited(t)
	stale := s.cycleSettings(t, s.owner, p)
	if got := s.allowParallel(t, s.owner, p, true, 200, ""); !got.AllowsParallelCycles || !got.UpdatedAt.After(stale.UpdatedAt) {
		t.Errorf("the settings are %+v, want parallel cycles and a later update", got)
	}
	apiHTTP(t, a.base, "PUT", s.path("projects/"+p+"/cycle-settings"), parallelBody(stale.UpdatedAt, false), s.owner, 409, "PROJECT_CHANGED")
	mobile := s.newCycle(t, p, "Mobile", "2027-02-15", "2027-02-25")
	s.requireCycles(t, s.owner, p, "Before 2027-02-01..2027-02-09 PLANNED", "Middle 2027-02-11..2027-02-20 PLANNED", "Mobile 2027-02-15..2027-02-25 PLANNED", "After 2027-02-21..2027-02-28 PLANNED")
	s.allowParallel(t, s.owner, p, false, 409, "PARALLEL_CYCLES_IN_USE")
	if !s.cycleSettings(t, s.owner, p).AllowsParallelCycles {
		t.Error("the refused change ended the parallel cycles")
	}

	// Without an overlap two active cycles are still parallel.
	s.dropCycle(t, s.owner, p, mobile.ID, 204, "")
	s.startCycle(t, s.owner, p, before.ID, 200, "")
	started, _ := s.startCycle(t, s.owner, p, after.ID, 200, "")
	if started.State != "ACTIVE" || started.StartedAt == nil {
		t.Errorf("started %+v, want it active since now", started)
	}
	s.startCycle(t, s.owner, p, after.ID, 409, "CYCLE_NOT_PLANNED")
	s.dropCycle(t, s.owner, p, after.ID, 409, "CYCLE_NOT_PLANNED")
	s.allowParallel(t, s.owner, p, false, 409, "PARALLEL_CYCLES_IN_USE")
	requireAudit(t, a, seen, "project.cycle_settings",
		"success "+s.w.ID+` {"project_id": "`+p+`", "allows_parallel_cycles": true}`,
		"failure PROJECT_CHANGED "+s.w.ID+` {"project_id": "`+p+`", "allows_parallel_cycles": false}`,
		"failure PARALLEL_CYCLES_IN_USE "+s.w.ID+` {"project_id": "`+p+`", "allows_parallel_cycles": false}`,
		"failure PARALLEL_CYCLES_IN_USE "+s.w.ID+` {"project_id": "`+p+`", "allows_parallel_cycles": false}`)

	// By default one cycle is active at a time, whatever its dates are.
	first, second := s.cycles(t, s.owner, other.ID)[0], s.newCycle(t, other.ID, "Later", "2027-03-01", "2027-03-31")
	s.startCycle(t, s.owner, other.ID, second.ID, 200, "")
	s.startCycle(t, s.owner, other.ID, first.ID, 409, "CYCLE_ALREADY_ACTIVE")
	s.requireCycles(t, s.owner, other.ID, "Elsewhere 2027-02-10..2027-02-20 PLANNED", "Later 2027-03-01..2027-03-31 ACTIVE")
	requireAudit(t, a, seen, "cycle.start",
		"success "+s.w.ID+` {"cycle_id": "`+before.ID+`", "project_id": "`+p+`"}`,
		"success "+s.w.ID+` {"cycle_id": "`+after.ID+`", "project_id": "`+p+`"}`,
		"failure CYCLE_NOT_PLANNED "+s.w.ID+` {"cycle_id": "`+after.ID+`", "project_id": "`+p+`"}`,
		"success "+s.w.ID+` {"cycle_id": "`+second.ID+`", "project_id": "`+other.ID+`"}`,
		"failure CYCLE_ALREADY_ACTIVE "+s.w.ID+` {"cycle_id": "`+first.ID+`", "project_id": "`+other.ID+`"}`)

	// A closed cycle is a record. Its dates bind nobody, and nobody changes it.
	s.closeCycle(t, s.owner, other.ID, second, "", 200, "")
	s.newCycle(t, other.ID, "Again", "2027-03-01", "2027-03-31")
	s.startCycle(t, s.owner, other.ID, first.ID, 200, "")
	closed := s.readCycle(t, s.owner, other.ID, second.ID, 200, "")
	if closed.State != "CLOSED" {
		t.Errorf("the cycle is %s, want CLOSED", closed.State)
	}
	s.replan(t, s.owner, other.ID, closed, `"name":"Rewritten"`, 409, "CYCLE_CLOSED")
	s.dropCycle(t, s.owner, other.ID, closed.ID, 409, "CYCLE_NOT_PLANNED")
}

func testCycleLimit(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "cycle-limit", "MANY")
	p := s.project.ID
	first := s.newCycle(t, p, "First", "2027-01-01", "2027-01-01")
	s.startCycle(t, s.owner, p, first.ID, 200, "")
	day := time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)
	for n := range 199 {
		date := day.AddDate(0, 0, n).Format(time.DateOnly)
		s.newCycle(t, p, fmt.Sprintf("Cycle %d", n), date, date)
	}
	_, b := s.cycle(t, s.owner, p, "One too many", "2028-01-01", "2028-01-31", "", 400, "VALIDATION_FAILED")
	requireField(t, b, "name")
	if got := len(s.cycles(t, s.owner, p)); got != 200 {
		t.Errorf("the project has %d cycles, want 200", got)
	}
	// A closed cycle takes no room.
	s.closeCycle(t, s.owner, p, first, "", 200, "")
	s.newCycle(t, p, "Room", "2028-01-01", "2028-01-31")
}

func testCycleAuthority(t *testing.T, a identityAdmin) {
	s, elsewhere := a.newWorkplace(t, "cycle-rights", "RIGHT"), a.newTeam(t, "cycle-rights-elsewhere")
	p := s.project.ID
	hidden, _ := s.team.project(t, s.owner, "HIDDEN", `"visibility":"private"`, 201, "")
	c, secret := s.newCycle(t, p, "Cycle", "2027-01-01", "2027-01-31"), s.newCycle(t, hidden.ID, "Secret", "2027-01-01", "2027-01-31")
	attempt := func(token, projectID string, c cycle, status int, code string) {
		t.Helper()
		s.cycle(t, token, projectID, "Refused", "2027-05-01", "2027-05-31", "", status, code)
		s.replan(t, token, projectID, c, `"name":"Refused"`, status, code)
		s.startCycle(t, token, projectID, c.ID, status, code)
		s.dropCycle(t, token, projectID, c.ID, status, code)
	}
	read := func(token, projectID, id string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.cyclePath(projectID, ""), "", token, status, code)
		s.readCycle(t, token, projectID, id, status, code)
		apiHTTP(t, a.base, "GET", s.path("projects/"+projectID+"/cycle-settings"), "", token, status, code)
	}
	_, member := s.member(t, "cycle-rights-member", s.roles(t)["Member"])
	attempt(member, p, c, 403, "AUTH_FORBIDDEN")
	read(member, p, c.ID, 200, "")
	s.allowParallel(t, member, p, true, 403, "AUTH_FORBIDDEN")
	for _, outsider := range []struct {
		token, project string
		cycle          cycle
		status         int
		code           string
	}{{member, hidden.ID, secret, 404, "NOT_FOUND"}, {elsewhere.owner, p, c, 404, "NOT_FOUND"}, {a.token, p, c, 403, "AUTH_FORBIDDEN"}, {"", p, c, 401, "AUTH_UNAUTHENTICATED"}} {
		attempt(outsider.token, outsider.project, outsider.cycle, outsider.status, outsider.code)
		read(outsider.token, outsider.project, outsider.cycle.ID, outsider.status, outsider.code)
	}
	s.requireCycles(t, s.owner, p, "Cycle 2027-01-01..2027-01-31 PLANNED")

	// The two rights are apart, and one in a project is enough.
	plannerID, planner := s.member(t, "cycle-rights-planner")
	s.assign(t, p, plannerID, s.role(t, "Planner", all("folder.view", "cycle.manage")...))
	leadID, lead := s.member(t, "cycle-rights-lead")
	s.assign(t, p, leadID, s.role(t, "Lead", all("folder.view", "project.update")...))
	attempt(lead, p, c, 403, "AUTH_FORBIDDEN")
	s.allowParallel(t, planner, p, true, 403, "AUTH_FORBIDDEN")
	s.allowParallel(t, lead, p, true, 200, "")
	added, _ := s.cycle(t, planner, p, "Added", "2027-01-15", "2027-02-15", "", 201, "")
	added, _ = s.replan(t, planner, p, added, `"name":"Changed"`, 200, "")
	s.dropCycle(t, planner, p, added.ID, 204, "")
	s.startCycle(t, planner, p, c.ID, 200, "")
	if !slices.Contains(s.readProject(t, p).Permissions, "cycle.manage") {
		t.Error("the project does not tell its owner that they may manage cycles")
	}
}
