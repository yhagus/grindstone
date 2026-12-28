package migration_test

import (
	"fmt"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// estimationScale is a scale as every member of its workspace sees it.
type estimationScale struct {
	ID, Name, Kind       string
	Unit                 *string
	Values               []estimationValue
	CreatedAt, UpdatedAt time.Time
}

type estimationValue struct {
	ID, Label string
	Amount    *string
}

// String describes s in one line, without its IDs, as "Name KIND UNIT: label=amount …".
func (s estimationScale) String() string {
	parts := []string{s.Name, s.Kind}
	if s.Unit != nil {
		parts = append(parts, *s.Unit)
	}
	text := strings.Join(parts, " ") + ":"
	for _, v := range s.Values {
		text += " " + v.Label
		if v.Amount != nil {
			text += "=" + *v.Amount
		}
	}
	return text
}

// value returns the ID of the value with the label.
func (s estimationScale) value(t *testing.T, label string) string {
	t.Helper()
	i := slices.IndexFunc(s.Values, func(v estimationValue) bool { return v.Label == label })
	if i < 0 {
		t.Fatalf("the scale is %s, want a value %s", s, label)
	}
	return s.Values[i].ID
}

// seededScales are those of a new workspace.
var seededScales = []string{
	"Fibonacci FIBONACCI POINTS: 1=1 2=2 3=3 5=5 8=8 13=13 21=21",
	"Linear LINEAR POINTS: 1=1 2=2 3=3 4=4 5=5 6=6 7=7 8=8 9=9 10=10",
	"T-shirt sizes T_SHIRT: XS S M L XL XXL",
	"Hours HOURS HOURS: 0.5=0.5 1=1 2=2 4=4 8=8 16=16 24=24 40=40",
	"Days DAYS DAYS: 0.5=0.5 1=1 2=2 3=3 5=5 10=10",
}

// testEstimation configures scales, estimates work and sums it up on a server of its own.
func testEstimation(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("new workspaces", func(t *testing.T) { testSeededScales(t, a) })
	t.Run("editing scales", func(t *testing.T) { testScaleEdits(t, a) })
	t.Run("refused scales", func(t *testing.T) { testRefusedScales(t, a) })
	t.Run("the most scales", func(t *testing.T) { testScaleLimit(t, a) })
	t.Run("who may change scales", func(t *testing.T) { testScaleAuthority(t, a) })
	t.Run("scales of projects", func(t *testing.T) { testChosenScales(t, a) })
	t.Run("who may choose a scale", func(t *testing.T) { testScaleChoosers(t, a) })
	t.Run("estimates", func(t *testing.T) { testEstimates(t, a) })
	t.Run("values in use", func(t *testing.T) { testUsedScales(t, a) })
	t.Run("another scale and back", func(t *testing.T) { testFormerScale(t, a) })
	t.Run("moves", func(t *testing.T) { testMovedEstimates(t, a) })
	t.Run("drafts and templates", func(t *testing.T) { testSavedEstimates(t, a) })
	t.Run("a required estimate", func(t *testing.T) { testRequiredEstimate(t, a) })
	t.Run("hidden estimates", func(t *testing.T) { testHiddenEstimates(t, a) })
	t.Run("progress", func(t *testing.T) { testProjectProgress(t, a) })
	t.Run("progress of what one may view", func(t *testing.T) { testVisibleProgress(t, a) })
	t.Run("races", func(t *testing.T) { testEstimationRaces(t, a) })
}

func (s team) scales(t *testing.T) []estimationScale {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("estimation-scales"), "", s.owner, 200, "")
	return decoded[[]estimationScale](t, b)
}

// requireScales requires the scales of the workspace in order, as String writes them.
func (s team) requireScales(t *testing.T, want ...string) {
	t.Helper()
	got := []string{}
	for _, scale := range s.scales(t) {
		got = append(got, scale.String())
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the scales are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// scale asks for a new scale as the owner of token. values is the JSON of its values.
func (s team) scale(t *testing.T, token, name, kind, values string, status int, code string) (estimationScale, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("estimation-scales"), `{"name":"`+name+`","kind":"`+kind+`","values":`+values+`}`, token, status, code)
	return decoded[estimationScale](t, b), b
}

// rescale asks for changes, written as JSON members, of the scale that the owner of token
// last saw in from.
func (s team) rescale(t *testing.T, token string, from estimationScale, changes string, status int, code string) (estimationScale, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("estimation-scales/"+from.ID), `{"updatedAt":"`+written(from.UpdatedAt)+`",`+changes+`}`, token, status, code)
	return decoded[estimationScale](t, b), b
}

func (s team) dropScale(t *testing.T, token, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path("estimation-scales/"+id), "", token, status, code)
}

// chooseScale has the owner choose the scale of the project, or none for an empty ID.
func (s team) chooseScale(t *testing.T, projectID, scaleID string) projectOffer {
	t.Helper()
	b := s.selectScale(t, s.owner, projectID, s.offers(t, projectID).UpdatedAt, scaleID, 200, "")
	return decoded[projectOffer](t, b)
}

func (s team) selectScale(t *testing.T, token, projectID string, from time.Time, scaleID string, status int, code string) []byte {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PUT", s.path("projects/"+projectID+"/estimation"), `{"updatedAt":"`+written(from)+`","scaleId":"`+scaleID+`"}`, token, status, code)
	return b
}

func estimate(id string) string { return `"estimateId":"` + id + `"` }

// estimated describes the estimate as its reader sees it: its label, "none", or "absent".
func (i workItem) estimated() string {
	switch {
	case i.EstimateID == nil || i.EstimateLabel == nil:
		return "absent"
	case *i.EstimateID == "":
		return "none" + *i.EstimateLabel
	default:
		return *i.EstimateLabel
	}
}

func (s team) requireEstimate(t *testing.T, token, itemID, want string) workItem {
	t.Helper()
	i := s.readItem(t, token, itemID)
	if got := i.estimated(); got != want {
		t.Errorf("the estimate is %s, want %s", got, want)
	}
	return i
}

// requireProgress requires how far the project is for the owner of token. counts holds the
// work items that are not started, in progress, completed and cancelled.
func (s team) requireProgress(t *testing.T, token, projectID string, counts [4]int, estimates string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("projects/"+projectID+"/progress"), "", token, 200, "")
	total := counts[0] + counts[1] + counts[2] + counts[3]
	want := fmt.Sprintf(`{"total":%d,"notStarted":%d,"inProgress":%d,"completed":%d,"cancelled":%d`, total, counts[0], counts[1], counts[2], counts[3])
	if estimates != "" {
		want += `,"estimates":` + estimates
	}
	if !sameJSON(t, b, want+"}") {
		t.Errorf("the progress is %s, want %s}", b, want)
	}
}

func testSeededScales(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "estimation-new")
	s.requireScales(t, seededScales...)
	for _, scale := range s.scales(t) {
		if parsed, err := uuid.Parse(scale.ID); err != nil || parsed.Version() != 7 || scale.CreatedAt.IsZero() || scale.UpdatedAt.IsZero() {
			t.Errorf("%+v, want a UUIDv7 and its dates", scale)
		}
	}
	// A later seed respects what the team made of them.
	scales := s.scales(t)
	s.dropScale(t, s.owner, scales[1].ID, 204, "")
	s.rescale(t, s.owner, scales[2], `"name":"Sizes"`, 200, "")
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	s.requireScales(t, seededScales[0], "Sizes T_SHIRT: XS S M L XL XXL", seededScales[3], seededScales[4])
}

func testScaleEdits(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "estimation-edits")
	seen := a.audited(t)
	risk, b := s.scale(t, s.owner, " Risk ", "CUSTOM", `[{"label":" Low ","amount":"1.50"},{"label":"High","amount":"010"}]`, 201, "")
	if risk.String() != "Risk CUSTOM: Low=1.5 High=10" {
		t.Errorf("created %s, want the values in one form", b)
	}
	moods, _ := s.scale(t, s.owner, "Moods", "CUSTOM", `[{"label":"Good"},{"label":"Bad"}]`, 201, "")
	s.requireScales(t, append(slices.Clone(seededScales), "Risk CUSTOM: Low=1.5 High=10", "Moods CUSTOM: Good Bad")...)
	low, high := risk.value(t, "Low"), risk.value(t, "High")

	// Two values exchange their labels and places, and a new one comes between them.
	turned, b := s.rescale(t, s.owner, risk, `"values":[{"id":"`+strings.ToUpper(high)+`","label":"Low","amount":"10"},{"label":"Medium","amount":"5"},{"id":"`+low+`","label":"High","amount":"1.5"}]`, 200, "")
	if turned.String() != "Risk CUSTOM: Low=10 Medium=5 High=1.5" || turned.value(t, "Low") != high || turned.value(t, "High") != low || !turned.UpdatedAt.After(risk.UpdatedAt) {
		t.Errorf("changed to %s, want the same values under other labels", b)
	}
	renamed, _ := s.rescale(t, s.owner, turned, `"name":"Danger"`, 200, "")
	if renamed.String() != "Danger CUSTOM: Low=10 Medium=5 High=1.5" || !reflect.DeepEqual(renamed.Values, turned.Values) {
		t.Errorf("renamed to %+v, want the values as they were", renamed)
	}
	s.rescale(t, s.owner, turned, `"name":"Late"`, 409, "ESTIMATION_SCALE_CHANGED")
	s.rescale(t, s.owner, renamed, `"name":"Moods"`, 409, "ESTIMATION_SCALE_NAME_TAKEN")
	s.scale(t, s.owner, "Moods", "HOURS", `[{"label":"1","amount":"1"}]`, 409, "ESTIMATION_SCALE_NAME_TAKEN")
	s.dropScale(t, s.owner, moods.ID, 204, "")
	s.dropScale(t, s.owner, moods.ID, 404, "NOT_FOUND")
	s.rescale(t, s.owner, moods, `"name":"Gone"`, 404, "NOT_FOUND")
	s.requireScales(t, append(slices.Clone(seededScales), "Danger CUSTOM: Low=10 Medium=5 High=1.5")...)

	requireAudit(t, a, seen, "estimation_scale.create",
		"success "+s.w.ID+` {"kind": "CUSTOM", "name": "Risk", "values": ["Low", "High"], "scale_id": "`+risk.ID+`"}`,
		"success "+s.w.ID+` {"kind": "CUSTOM", "name": "Moods", "values": ["Good", "Bad"], "scale_id": "`+moods.ID+`"}`,
		"failure ESTIMATION_SCALE_NAME_TAKEN "+s.w.ID+` {"kind": "HOURS", "name": "Moods", "values": ["1"]}`)
	requireAudit(t, a, seen, "estimation_scale.update",
		"success "+s.w.ID+` {"values": ["Low", "Medium", "High"], "scale_id": "`+risk.ID+`"}`,
		"success "+s.w.ID+` {"name": "Danger", "scale_id": "`+risk.ID+`"}`,
		"failure ESTIMATION_SCALE_CHANGED "+s.w.ID+` {"name": "Late", "scale_id": "`+risk.ID+`"}`,
		"failure ESTIMATION_SCALE_NAME_TAKEN "+s.w.ID+` {"name": "Moods", "scale_id": "`+risk.ID+`"}`,
		"failure NOT_FOUND "+s.w.ID+` {"name": "Gone", "scale_id": "`+moods.ID+`"}`)
	requireAudit(t, a, seen, "estimation_scale.delete",
		"success "+s.w.ID+` {"name": "Moods", "scale_id": "`+moods.ID+`"}`,
		"failure NOT_FOUND "+s.w.ID+` {"scale_id": "`+moods.ID+`"}`)
}

func testRefusedScales(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "estimation-refusals")
	many := func(n int) string {
		values := make([]string, n)
		for i := range values {
			values[i] = fmt.Sprintf(`{"label":"Value %d"}`, i)
		}
		return "[" + strings.Join(values, ",") + "]"
	}
	for _, r := range []struct{ name, kind, values, field string }{
		{" ", "CUSTOM", `[{"label":"A"}]`, "name"},
		{strings.Repeat("n", 101), "CUSTOM", `[{"label":"A"}]`, "name"},
		{"New", "ROMAN", `[{"label":"A"}]`, "kind"},
		{"New", "CUSTOM", `[]`, "values"},
		{"New", "CUSTOM", many(51), "values"},
		{"New", "CUSTOM", `[{"label":" "}]`, "values"},
		{"New", "CUSTOM", `[{"label":"` + strings.Repeat("l", 51) + `"}]`, "values"},
		{"New", "CUSTOM", `[{"label":"A"},{"label":"B"},{"label":"A"}]`, "values.2.label"},
		{"New", "CUSTOM", `[{"label":"A","amount":"1"},{"label":"B"}]`, "values.1.amount"},
		{"New", "CUSTOM", `[{"label":"A"},{"label":"B","amount":"1"}]`, "values.1.amount"},
		{"New", "FIBONACCI", `[{"label":"A","amount":"1"},{"label":"B"}]`, "values.1.amount"},
		{"New", "HOURS", `[{"label":"A","amount":"-1"}]`, "values.0.amount"},
		{"New", "DAYS", `[{"label":"A","amount":"half"}]`, "values.0.amount"},
		{"New", "LINEAR", `[{"label":"A","amount":"0.1234567"}]`, "values.0.amount"},
		{"New", "T_SHIRT", `[{"label":"A","amount":"1"}]`, "values.0.amount"},
		{"New", "CUSTOM", `[{"id":"` + unknownID + `","label":"A"}]`, "values.0.id"},
	} {
		_, b := s.scale(t, s.owner, r.name, r.kind, r.values, 400, "VALIDATION_FAILED")
		requireField(t, b, r.field)
	}
	sizes, points := s.scales(t)[2], s.scales(t)[0]
	first := sizes.Values[0].ID
	for _, r := range []struct{ changes, field string }{
		{`"name":""`, "name"},
		{`"values":[]`, "values"},
		{`"values":[{"id":"` + points.Values[0].ID + `","label":"1"}]`, "values.0.id"},
		{`"values":[{"id":"` + first + `","label":"A"},{"id":"` + first + `","label":"B"}]`, "values.1.id"},
		{`"values":[{"id":"` + first + `","label":"A","amount":"1"}]`, "values.0.amount"},
		{`"kind":"CUSTOM"`, "kind"},
	} {
		_, b := s.rescale(t, s.owner, sizes, r.changes, 400, "VALIDATION_FAILED")
		requireField(t, b, r.field)
	}
	b, _ := apiHTTP(t, a.base, "PATCH", s.path("estimation-scales/"+sizes.ID), `{"name":"Blind"}`, s.owner, 400, "VALIDATION_FAILED")
	requireField(t, b, "updatedAt")
	apiHTTP(t, a.base, "DELETE", s.path("estimation-scales/first"), "", s.owner, 400, "BAD_REQUEST")
	s.requireScales(t, seededScales...)
}

func testScaleLimit(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "estimation-limit")
	for i := range 45 {
		s.scale(t, s.owner, fmt.Sprintf("Scale %d", i), "CUSTOM", `[{"label":"A"}]`, 201, "")
	}
	_, b := s.scale(t, s.owner, "One more", "CUSTOM", `[{"label":"A"}]`, 400, "VALIDATION_FAILED")
	requireField(t, b, "name")
}

func testScaleAuthority(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "estimation-rights"), a.newTeam(t, "estimation-rights-elsewhere")
	scales := s.scales(t)
	attempt := func(token string, status int, code string) {
		t.Helper()
		s.scale(t, token, "Refused", "CUSTOM", `[{"label":"A"}]`, status, code)
		s.rescale(t, token, scales[0], `"name":"Refused"`, status, code)
		s.dropScale(t, token, scales[0].ID, status, code)
	}
	read := func(token string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.path("estimation-scales"), "", token, status, code)
	}
	_, designer := s.member(t, "estimation-rights-designer", s.role(t, "Designer", all("workflow.manage", "workspace.update", "project.update")...))
	attempt(designer, 403, "AUTH_FORBIDDEN")
	read(designer, 200, "")
	for _, outsider := range []struct {
		token  string
		status int
		code   string
	}{{other.owner, 404, "NOT_FOUND"}, {a.token, 403, "AUTH_FORBIDDEN"}, {"", 401, "AUTH_UNAUTHENTICATED"}} {
		attempt(outsider.token, outsider.status, outsider.code)
		read(outsider.token, outsider.status, outsider.code)
	}
	// One of theirs is unknown here, also to somebody who manages both.
	theirs := other.scales(t)[0]
	s.rescale(t, s.owner, theirs, `"name":"Taken"`, 404, "NOT_FOUND")
	s.dropScale(t, s.owner, theirs.ID, 404, "NOT_FOUND")
	s.requireScales(t, seededScales...)
	other.requireScales(t, seededScales...)

	_, configurer := s.member(t, "estimation-rights-configurer", s.role(t, "Configurer", all("work_item.configure")...))
	s.rescale(t, configurer, scales[0], `"name":"Points"`, 200, "")
	s.scale(t, configurer, "Added", "CUSTOM", `[{"label":"A"}]`, 201, "")
	s.dropScale(t, configurer, scales[1].ID, 204, "")
}

// testChosenScales gives two projects different scales and disables estimation in a third.
func testChosenScales(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "estimation-choices"), a.newTeam(t, "estimation-choices-elsewhere")
	w := s.delivery(t, "Delivery")
	scales := s.scales(t)
	points, sizes := scales[0], scales[2]
	pointed, sized, silent := s.itemsIn(t, "PTS", w), s.itemsIn(t, "SIZE", w), s.itemsIn(t, "NONE", w)
	if got := s.offers(t, pointed.project.ID); got.EstimationScale != nil {
		t.Errorf("a new project estimates with %s, want nothing", got.EstimationScale)
	}
	seen := a.audited(t)
	before := s.offers(t, pointed.project.ID)
	saved := s.chooseScale(t, pointed.project.ID, strings.ToUpper(points.ID))
	if !reflect.DeepEqual(saved.EstimationScale, &points) || !saved.UpdatedAt.After(before.UpdatedAt) {
		t.Errorf("estimates with %+v, want Fibonacci and a later update", saved)
	}
	s.chooseScale(t, sized.project.ID, sizes.ID)
	theirs := other.scales(t)[0]
	for _, unknown := range []string{unknownID, theirs.ID} {
		requireField(t, s.selectScale(t, s.owner, pointed.project.ID, saved.UpdatedAt, unknown, 400, "VALIDATION_FAILED"), "scaleId")
	}
	s.selectScale(t, s.owner, pointed.project.ID, before.UpdatedAt, sizes.ID, 409, "PROJECT_CHANGED")
	requireAudit(t, a, seen, "project.estimation_select",
		"success "+s.w.ID+` {"scale_id": "`+points.ID+`", "project_id": "`+pointed.project.ID+`"}`,
		"success "+s.w.ID+` {"scale_id": "`+sizes.ID+`", "project_id": "`+sized.project.ID+`"}`,
		"failure UNKNOWN_ESTIMATION_SCALE "+s.w.ID+` {"scale_id": "`+unknownID+`", "project_id": "`+pointed.project.ID+`"}`,
		"failure UNKNOWN_ESTIMATION_SCALE "+s.w.ID+` {"scale_id": "`+theirs.ID+`", "project_id": "`+pointed.project.ID+`"}`,
		"failure PROJECT_CHANGED "+s.w.ID+` {"scale_id": "`+sizes.ID+`", "project_id": "`+pointed.project.ID+`"}`)

	five, medium := points.value(t, "5"), sizes.value(t, "M")
	for _, place := range []struct {
		stockedList
		scale            *estimationScale
		accepted, reads  string
		refused, offered []string
	}{
		{pointed, &points, five, "5", []string{medium, theirs.value(t, "5"), unknownID}, []string{"title", "description", "type", "priority", "estimate", "labels", "assignees", "primary_assignee", "start_date", "due_date", "review_link"}},
		{sized, &sizes, medium, "M", []string{five, theirs.value(t, "5"), unknownID}, []string{"title", "description", "type", "priority", "estimate", "labels", "assignees", "primary_assignee", "start_date", "due_date", "review_link"}},
		{silent, nil, "", "absent", []string{five, medium, unknownID}, []string{"title", "description", "type", "priority", "labels", "assignees", "primary_assignee", "start_date", "due_date", "review_link"}},
	} {
		// The editor offers what the API accepts.
		form := s.form(t, s.owner, place.list.ID, 200, "")
		if !reflect.DeepEqual(form.EstimationScale, place.scale) || !reflect.DeepEqual(s.offers(t, place.project.ID).EstimationScale, place.scale) || !slices.Equal(form.EditableFields, place.offered) {
			t.Errorf("%s offers %+v, want the scale %v", place.project.Identifier, form, place.scale)
		}
		item := s.newItem(t, place.list.ID, "Accepted", estimate(place.accepted))
		if got := item.estimated(); got != place.reads {
			t.Errorf("%s holds the estimate %s, want %s", place.project.Identifier, got, place.reads)
		}
		if got := append(slices.Insert(slices.Clone(place.offered), slices.Index(place.offered, "labels")+1, "cycles", "modules"), "list"); !slices.Equal(item.EditableFields, got) {
			t.Errorf("in %s somebody can edit %q, want %q", place.project.Identifier, item.EditableFields, got)
		}
		for _, id := range place.refused {
			_, b := s.addItem(t, s.owner, place.list.ID, "Refused", estimate(id), 400, "VALIDATION_FAILED")
			requireField(t, b, "estimateId")
			_, b = s.editItem(t, s.owner, item, estimate(id), 400, "VALIDATION_FAILED")
			requireField(t, b, "estimateId")
		}
		s.requireEstimate(t, s.owner, item.ID, place.reads)
	}
}

func testScaleChoosers(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "estimation-choosers"), a.newTeam(t, "estimation-choosers-elsewhere")
	p, _ := s.project(t, s.owner, "OPEN", "", 201, "")
	hidden, _ := s.project(t, s.owner, "SHUT", `"visibility":"private"`, 201, "")
	scale := s.scales(t)[0]
	// To configure the scales is no right to choose one.
	_, configurer := s.member(t, "estimation-configurer", s.role(t, "Configurer", all("folder.view", "work_item.configure")...))
	leadID, lead := s.member(t, "estimation-lead")
	s.assign(t, p.ID, leadID, s.role(t, "Lead", all("folder.view", "project.update")...))
	s.selectScale(t, configurer, p.ID, p.UpdatedAt, scale.ID, 403, "AUTH_FORBIDDEN")
	s.selectScale(t, configurer, hidden.ID, hidden.UpdatedAt, scale.ID, 404, "NOT_FOUND")
	s.selectScale(t, other.owner, p.ID, p.UpdatedAt, scale.ID, 404, "NOT_FOUND")
	saved := decoded[projectOffer](t, s.selectScale(t, lead, p.ID, p.UpdatedAt, scale.ID, 200, ""))
	b, _ := apiHTTP(t, a.base, "PUT", s.path("projects/"+p.ID+"/estimation"), `{}`, lead, 400, "VALIDATION_FAILED")
	requireFields(t, b, "scaleId", "updatedAt")

	p.UpdatedAt = saved.UpdatedAt
	aside := s.archive(t, s.owner, p, true, 200, "")
	s.selectScale(t, lead, p.ID, aside.UpdatedAt, "", 409, "PROJECT_ARCHIVED")
	if got := s.offers(t, p.ID).EstimationScale; got == nil || got.ID != scale.ID {
		t.Errorf("the archived project estimates with %v, want its scale", got)
	}
}

func testEstimates(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "estimation-items", "EST")
	points := s.scales(t)[0]
	s.chooseScale(t, s.project.ID, points.ID)
	three, eight := points.value(t, "3"), points.value(t, "8")
	item := s.newItem(t, s.list.ID, "Item", estimate(strings.ToUpper(three)))
	if item.estimated() != "3" || *item.EstimateID != three {
		t.Errorf("created with %+v, want 3", item)
	}
	if plain := s.newItem(t, s.list.ID, "Plain", ""); plain.estimated() != "none" {
		t.Errorf("without a choice the estimate is %s, want none", plain.estimated())
	}
	item, _ = s.editItem(t, s.owner, item, estimate(eight), 200, "")
	// A change of something else leaves the estimate alone.
	item, _ = s.editItem(t, s.owner, item, `"title":"Renamed"`, 200, "")
	if item.estimated() != "8" {
		t.Errorf("the estimate is %s, want 8", item.estimated())
	}

	// Another label keeps the estimate, and the history the names of its time.
	values := []string{}
	for _, v := range points.Values {
		label := v.Label
		if v.ID == eight {
			label = "Huge"
		}
		values = append(values, `{"id":"`+v.ID+`","label":"`+label+`","amount":"`+*v.Amount+`"}`)
	}
	s.rescale(t, s.owner, points, `"values":[`+strings.Join(values, ",")+`]`, 200, "")
	if got := s.requireEstimate(t, s.owner, item.ID, "Huge"); *got.EstimateID != eight || !got.UpdatedAt.Equal(item.UpdatedAt) {
		t.Errorf("after another label the work item is %+v, want the same estimate", got)
	}
	if listed := s.foundItems(t, s.owner, "query=Renamed"); len(listed) != 1 || listed[0].estimated() != "Huge" {
		t.Errorf("listed as %+v, want the new label", listed)
	}
	item, _ = s.editItem(t, s.owner, item, estimate(""), 200, "")
	if item.estimated() != "none" {
		t.Errorf("the estimate is %s, want none", item.estimated())
	}
	entries, _ := s.history(t, s.owner, item.ID, "limit=100")
	if got := entries[0].describe(); got != "updated by estimation-items: estimate "+reference(eight, "Huge")+" to null" {
		t.Errorf("the last entry is %s, want the estimate gone", got)
	}
	if got := entries[2].describe(); got != "updated by estimation-items: estimate "+reference(three, "3")+" to "+reference(eight, "8") {
		t.Errorf("the entry is %s, want 3 to 8", got)
	}

	// The field has a right of its own.
	_, titled := s.member(t, "estimation-titled", s.role(t, "Titled", append(all("folder.view", "work_item.view", "work_item.view_field", "work_item.create"), grant("edit_field", "ALL", "title"))...))
	_, estimator := s.member(t, "estimation-estimator", s.role(t, "Estimator", append(all("folder.view", "work_item.view", "work_item.view_field"), grant("edit_field", "ALL", "estimate"))...))
	s.editItem(t, titled, item, estimate(three), 403, "AUTH_FORBIDDEN")
	s.addItem(t, titled, s.list.ID, "Refused", estimate(three), 403, "AUTH_FORBIDDEN")
	if got, _ := s.editItem(t, estimator, item, estimate(three), 200, ""); got.estimated() != "3" || !slices.Equal(got.EditableFields, []string{"estimate"}) {
		t.Errorf("changed to %+v, want 3 and only the estimate to edit", got)
	}
}

// testUsedScales keeps what work items and projects need, also in the Trash.
func testUsedScales(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "estimation-used", "USED")
	scale, _ := s.scale(t, s.owner, "Risk", "CUSTOM", `[{"label":"Low","amount":"1"},{"label":"High","amount":"2"}]`, 201, "")
	low, high := scale.value(t, "Low"), scale.value(t, "High")
	s.chooseScale(t, s.project.ID, scale.ID)
	s.dropScale(t, s.owner, scale.ID, 409, "ESTIMATION_SCALE_IN_USE")
	item := s.newItem(t, s.list.ID, "Item", estimate(low))
	refuse := func() {
		t.Helper()
		s.rescale(t, s.owner, scale, `"values":[{"id":"`+high+`","label":"High","amount":"2"}]`, 409, "ESTIMATION_VALUE_IN_USE")
		s.rescale(t, s.owner, scale, `"values":[{"id":"`+low+`","label":"Low","amount":"3"},{"id":"`+high+`","label":"High","amount":"2"}]`, 409, "ESTIMATION_VALUE_IN_USE")
		s.rescale(t, s.owner, scale, `"values":[{"id":"`+low+`","label":"Low"},{"id":"`+high+`","label":"High"}]`, 409, "ESTIMATION_VALUE_IN_USE")
		s.dropScale(t, s.owner, scale.ID, 409, "ESTIMATION_SCALE_IN_USE")
	}
	refuse()
	s.requireEstimate(t, s.owner, item.ID, "Low")
	// Nobody has the other value, and the same amount can be written in another way.
	scale, _ = s.rescale(t, s.owner, scale, `"values":[{"id":"`+high+`","label":"Highest","amount":"20"},{"id":"`+low+`","label":"Lowest","amount":"1.0"}]`, 200, "")
	if scale.String() != "Risk CUSTOM: Highest=20 Lowest=1" {
		t.Errorf("changed to %s, want other labels and the amount of the unused value", scale)
	}
	s.requireEstimate(t, s.owner, item.ID, "Lowest")
	// Without a project the estimate alone needs the value.
	s.chooseScale(t, s.project.ID, "")
	refuse()
	deletion := s.discard(t, s.owner, "work_item", item.ID)
	refuse()
	s.purge(t, s.owner, deletion, 204, "")
	scale, _ = s.rescale(t, s.owner, scale, `"values":[{"id":"`+high+`","label":"High","amount":"2"}]`, 200, "")

	s.chooseScale(t, s.project.ID, scale.ID)
	deletion = s.discard(t, s.owner, "project", s.project.ID)
	s.dropScale(t, s.owner, scale.ID, 409, "ESTIMATION_SCALE_IN_USE")
	s.purge(t, s.owner, deletion, 204, "")
	s.dropScale(t, s.owner, scale.ID, 204, "")
}

func testFormerScale(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "estimation-former", "BACK")
	scales := s.scales(t)
	points, sizes := scales[0], scales[2]
	s.chooseScale(t, s.project.ID, points.ID)
	waiting, revised := s.newItem(t, s.list.ID, "Waiting", estimate(points.value(t, "5"))), s.newItem(t, s.list.ID, "Revised", estimate(points.value(t, "8")))

	s.chooseScale(t, s.project.ID, sizes.ID)
	s.requireEstimate(t, s.owner, waiting.ID, "none")
	s.requireProgress(t, s.owner, s.project.ID, [4]int{2, 0, 0, 0}, `{"unestimatedCount":2}`)
	revised, _ = s.editItem(t, s.owner, s.requireEstimate(t, s.owner, revised.ID, "none"), estimate(sizes.value(t, "L")), 200, "")
	s.editItem(t, s.owner, waiting, `"title":"Still waiting"`, 200, "")

	s.chooseScale(t, s.project.ID, "")
	s.requireEstimate(t, s.owner, revised.ID, "absent")
	s.requireProgress(t, s.owner, s.project.ID, [4]int{2, 0, 0, 0}, "")
	s.editItem(t, s.owner, revised, `"title":"Revised twice"`, 200, "")

	s.chooseScale(t, s.project.ID, points.ID)
	s.requireEstimate(t, s.owner, waiting.ID, "5")
	s.requireEstimate(t, s.owner, revised.ID, "8")
	s.requireProgress(t, s.owner, s.project.ID, [4]int{2, 0, 0, 0}, `{"unit":"POINTS","total":"13","completed":"0","unestimatedCount":0}`)
	s.chooseScale(t, s.project.ID, sizes.ID)
	s.requireEstimate(t, s.owner, revised.ID, "L")
	// Another choice changes no work item, so their histories do not tell of one.
	entries, _ := s.history(t, s.owner, waiting.ID, "limit=100")
	if len(entries) != 2 || entries[0].describe() != `updated by estimation-former: title "Waiting" to "Still waiting"` {
		t.Errorf("the history is %+v, want only the title after the creation", entries)
	}
}

func testMovedEstimates(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "estimation-moves")
	w := s.delivery(t, "Delivery")
	scales := s.scales(t)
	points, sizes := scales[0], scales[2]
	from, same, unlike, silent := s.itemsIn(t, "FROM", w), s.itemsIn(t, "SAME", w), s.itemsIn(t, "OTHER", w), s.itemsIn(t, "NONE", w)
	s.chooseScale(t, from.project.ID, points.ID)
	s.chooseScale(t, same.project.ID, points.ID)
	s.chooseScale(t, unlike.project.ID, sizes.ID)
	five := points.value(t, "5")
	kept := s.newItem(t, from.list.ID, "Kept", estimate(five))
	if near := s.moveOne(t, s.list(t, from.project, "Near", "").ID, kept); near.estimated() != "5" {
		t.Errorf("within the project the estimate became %s, want 5", near.estimated())
	}
	kept = s.moveOne(t, same.list.ID, s.readItem(t, s.owner, kept.ID))
	s.requireEstimate(t, s.owner, kept.ID, "5")

	lost, plain := s.newItem(t, from.list.ID, "Lost", estimate(five)), s.newItem(t, from.list.ID, "Plain", "")
	for _, to := range []stockedList{unlike, silent} {
		if impact, b := s.foreseeMove(t, s.owner, to.list.ID, 200, "", lost, plain); impact.String() != "lost estimate 5 1; hidden 0" {
			t.Errorf("the impact is %s, want one lost estimate", b)
		}
	}
	requireFields(t, s.refuseMapping(t, s.owner, unlike.list.ID, "", 409, "MOVE_MAPPING_REQUIRED", lost), "acceptDiscarded")
	stale, _ := s.foreseeMove(t, s.owner, unlike.list.ID, 200, "", lost)
	s.chooseScale(t, unlike.project.ID, points.ID)
	apiHTTP(t, a.base, "POST", s.path("work-item-moves"), relocationBody(unlike.list.ID, stale.Revision, acceptingLoss, lost), s.owner, 409, "IMPACT_CHANGED")
	s.chooseScale(t, unlike.project.ID, sizes.ID)
	s.relocate(t, s.owner, unlike.list.ID, acceptingLoss, 200, "", lost)
	s.requireEstimate(t, s.owner, lost.ID, "none")
	entries, _ := s.history(t, s.owner, lost.ID, "limit=1")
	if got := entries[0].describe(); !strings.HasSuffix(got, "; estimate "+reference(five, "5")+" to null") {
		t.Errorf("the entry is %s, want the lost estimate", got)
	}
	// It is gone, and not waiting for the scale.
	s.chooseScale(t, unlike.project.ID, points.ID)
	s.requireEstimate(t, s.owner, lost.ID, "none")

	// One in a former scale, which nobody sees, does not come up in another project.
	waiting := s.newItem(t, from.list.ID, "Waiting", estimate(five))
	s.chooseScale(t, from.project.ID, "")
	waiting = s.moveOne(t, same.list.ID, s.readItem(t, s.owner, waiting.ID))
	s.requireEstimate(t, s.owner, waiting.ID, "none")
}

func testSavedEstimates(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "estimation-saved", "SAVE")
	scales := s.scales(t)
	points, sizes := scales[0], scales[2]
	s.chooseScale(t, s.project.ID, points.ID)
	five, medium := points.value(t, "5"), sizes.value(t, "M")

	template, _ := s.template(t, s.owner, "Bug", `"projectId":"`+s.project.ID+`","values":{`+estimate(five)+`}`, 201, "")
	requireTemplateValues(t, template, `{"estimateId":"`+five+`","customFields":{}}`)
	_, b := s.template(t, s.owner, "Wrong", `"projectId":"`+s.project.ID+`","values":{`+estimate(medium)+`}`, 400, "VALIDATION_FAILED")
	requireField(t, b, "values.estimateId")
	// A template of the whole workspace belongs to no scale.
	_, b = s.template(t, s.owner, "Everywhere", `"values":{`+estimate(five)+`}`, 400, "VALIDATION_FAILED")
	requireField(t, b, "values.estimateId")
	draft := s.newDraft(t, s.owner, s.list.ID, `"title":"Later",`+estimate(five))
	requireDraftValues(t, draft, `{"title":"Later","estimateId":"`+five+`","customFields":{}}`)
	s.requireStart(t, s.owner, s.list.ID, "templateId="+template.ID, `{"estimateId":"`+five+`","customFields":{}}`)
	s.requireStart(t, s.owner, s.list.ID, "draftId="+draft.ID, `{"title":"Later","estimateId":"`+five+`","customFields":{}}`)

	for _, scale := range []string{sizes.ID, ""} {
		s.chooseScale(t, s.project.ID, scale)
		s.requireStart(t, s.owner, s.list.ID, "templateId="+template.ID, `{"customFields":{}}`, "estimate")
		s.requireStart(t, s.owner, s.list.ID, "draftId="+draft.ID, `{"title":"Later","customFields":{}}`, "estimate")
	}
	s.chooseScale(t, s.project.ID, points.ID)
	created := s.newItem(t, s.list.ID, "Later", estimate(five)+`,"draftId":"`+draft.ID+`"`)
	if created.estimated() != "5" {
		t.Errorf("created from the draft with %s, want 5", created.estimated())
	}
}

func testRequiredEstimate(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "estimation-required")
	w, edge := s.draw(t, s.delivery(t, "Delivery"), "Pending", "Ready to Test")
	w = s.require(t, w, edge, `{"kind":"field","key":"estimate"}`)
	place := s.itemsIn(t, "NEED", w)
	points := s.scales(t)[0]
	s.chooseScale(t, place.project.ID, points.ID)
	_, token := s.worker(t, "estimation-required-worker", w, edge)
	item := s.newItem(t, place.list.ID, "Item", "")
	b := s.refuseSubmission(t, token, item, edge, "", 409, "TRANSITION_REQUIREMENTS_UNMET")
	if !strings.Contains(string(b), `"key":"estimate"`) {
		t.Errorf("the refusal is %s, want the estimate in it", b)
	}
	item, _ = s.editItem(t, s.owner, item, estimate(points.value(t, "2")), 200, "")
	if done, _ := s.submit(t, token, item, edge, "", 200, ""); done.Status.Name != "Ready to Test" {
		t.Errorf("the status is %s, want Ready to Test", done.Status.Name)
	}

	// Without a scale nothing meets the requirement, not even an estimate from before. A field
	// that the list does not enable is no different, and the answers name both.
	s.field(t, "outcome", "Outcome", "text", "")
	w = s.require(t, s.reread(t, w), edge, `{"kind":"field","key":"estimate"}`, `{"kind":"custom_field","key":"outcome"}`)
	sized := s.newItem(t, place.list.ID, "Sized", estimate(points.value(t, "3")))
	s.chooseScale(t, place.project.ID, "")
	b = s.refuseSubmission(t, token, s.readItem(t, s.owner, sized.ID), edge, "", 409, "TRANSITION_REQUIREMENTS_UNMET")
	if !strings.Contains(string(b), `"key":"estimate"`) || !strings.Contains(string(b), `"key":"outcome"`) {
		t.Errorf("the refusal is %s, want the estimate and the custom field in it", b)
	}
	s.requireCheck(t, token, w, "Pending", "Ready to Test", `"listId":"`+place.list.ID+`"`, `{}`, "refused; -field estimate; -custom_field outcome Outcome")
}

// testHiddenEstimates keeps the estimate from readers in every place that could tell it.
func testHiddenEstimates(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "estimation-hidden", "HIDE")
	elsewhere := s.itemsIn(t, "AWAY", s.flow)
	points := s.scales(t)[0]
	s.chooseScale(t, s.project.ID, points.ID)
	thirteen := points.value(t, "13")
	reader := s.role(t, "Reader", append(all("folder.view", "work_item.view", "work_item.create"), grant("view_field", "ALL", "description"),
		grant("edit_field", "ALL", "title"), grant("edit_field", "ALL", "list"))...)
	_, token := s.member(t, "estimation-hidden-reader", reader)
	item := s.newItem(t, s.list.ID, "Item", estimate(thirteen))
	item, _ = s.editItem(t, s.owner, item, estimate(points.value(t, "21")), 200, "")

	if got := s.requireEstimate(t, token, item.ID, "absent"); slices.Contains(got.EditableFields, "estimate") {
		t.Errorf("somebody without the field can edit %q", got.EditableFields)
	}
	if listed := s.foundItems(t, token, ""); len(listed) != 1 || listed[0].estimated() != "absent" {
		t.Errorf("listed as %+v, want no estimate", listed)
	}
	s.requireItemHistory(t, token, item.ID, `created by estimation-hidden: title null to "Item"; status null to `+reference(item.StatusID, "Pending"))
	s.requireProgress(t, token, s.project.ID, [4]int{1, 0, 0, 0}, "")
	// Nor does naming the value tell whether it is right.
	for _, id := range []string{thirteen, points.value(t, "21"), ""} {
		s.editItem(t, token, item, estimate(id), 403, "AUTH_FORBIDDEN")
	}
	if impact, b := s.foreseeMove(t, token, elsewhere.list.ID, 200, "", item); impact.String() != "hidden 1" {
		t.Errorf("the impact is %s, want one hidden loss", b)
	}

	// Somebody can see the estimates of their own work alone.
	id, own := s.member(t, "estimation-hidden-own", s.role(t, "Own", append(all("folder.view", "work_item.view"), grant("view_field", "ASSIGNED_TO_ME", "estimate"))...))
	mine := s.newItem(t, s.list.ID, "Mine", estimate(thirteen)+","+assignment(id, id))
	s.newItem(t, s.list.ID, "Mine without", assignment(id, id))
	s.requireEstimate(t, own, mine.ID, "13")
	s.requireEstimate(t, own, item.ID, "absent")
	s.requireProgress(t, own, s.project.ID, [4]int{3, 0, 0, 0}, `{"unit":"POINTS","total":"13","completed":"0","unestimatedCount":1}`)
	s.requireProgress(t, s.owner, s.project.ID, [4]int{3, 0, 0, 0}, `{"unit":"POINTS","total":"34","completed":"0","unestimatedCount":1}`)
}

func testProjectProgress(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "estimation-progress")
	categories := s.categories(t)
	w, _ := s.design(t, s.owner, `{"name":"Whole","statuses":[`+newStatus("Pending", "#8b8d98", categories[1].ID)+","+newStatus("Doing", "#0091ff", categories[2].ID)+","+
		newStatus("Done", "#30a46c", categories[3].ID)+","+newStatus("Dropped", "#c62a2f", categories[4].ID)+`]}`, 201, "")
	scales := s.scales(t)
	place := s.itemsIn(t, "PROG", w)
	id := place.project.ID
	s.requireProgress(t, s.owner, id, [4]int{0, 0, 0, 0}, "")
	hours, sizes := scales[3], scales[2]
	s.chooseScale(t, id, hours.ID)
	half, two, eight := estimate(hours.value(t, "0.5")), estimate(hours.value(t, "2")), estimate(hours.value(t, "8"))
	place.placed(t, w, "Pending", half)
	place.placed(t, w, "Doing", two)
	place.placed(t, w, "Doing", "")
	done := place.placed(t, w, "Done", half)
	place.placed(t, w, "Done", half)
	place.placed(t, w, "Done", eight)
	// Cancelled work counts, but its estimate does not.
	place.placed(t, w, "Dropped", eight)
	place.placed(t, w, "Dropped", "")
	s.requireProgress(t, s.owner, id, [4]int{1, 2, 3, 2}, `{"unit":"HOURS","total":"11.5","completed":"9","unestimatedCount":1}`)

	// Neither archived work nor that in the Trash or in other projects counts.
	apiHTTP(t, a.base, "POST", s.path("work-items/"+done.ID+"/archive"), `{"updatedAt":"`+written(done.UpdatedAt)+`"}`, s.owner, 200, "")
	s.discard(t, s.owner, "work_item", place.placed(t, w, "Done", eight).ID)
	other := s.itemsIn(t, "PROG2", w)
	s.chooseScale(t, other.project.ID, hours.ID)
	other.placed(t, w, "Done", eight)
	s.requireProgress(t, s.owner, id, [4]int{1, 2, 2, 2}, `{"unit":"HOURS","total":"11","completed":"8.5","unestimatedCount":1}`)

	// Sizes have no sum, and custom values one without a unit when they have amounts.
	s.chooseScale(t, id, sizes.ID)
	place.placed(t, w, "Done", estimate(sizes.value(t, "XL")))
	s.requireProgress(t, s.owner, id, [4]int{1, 2, 3, 2}, `{"unestimatedCount":5}`)
	coins, _ := s.scale(t, s.owner, "Coins", "CUSTOM", `[{"label":"Few","amount":"0"},{"label":"Many","amount":"100"}]`, 201, "")
	s.chooseScale(t, id, coins.ID)
	place.placed(t, w, "Doing", estimate(coins.value(t, "Many")))
	place.placed(t, w, "Done", estimate(coins.value(t, "Few")))
	s.requireProgress(t, s.owner, id, [4]int{1, 3, 4, 2}, `{"total":"100","completed":"0","unestimatedCount":6}`)
}

// testVisibleProgress counts for each reader only what they may view.
func testVisibleProgress(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "estimation-viewers")
	w := s.delivery(t, "Delivery")
	place := s.itemsIn(t, "VIEW", w)
	points := s.scales(t)[0]
	s.chooseScale(t, place.project.ID, points.ID)
	closed := s.folder(t, place.project, "Closed", "")
	secret := s.list(t, place.project, "Secret", closed.ID)
	_, guest := s.member(t, "estimation-guest", s.roles(t)["Guest"])
	branchID, branch := s.member(t, "estimation-branch")
	s.assign(t, closed.ID, branchID, s.roles(t)["Guest"])
	_, stranger := s.member(t, "estimation-stranger")

	place.placed(t, w, "Done", estimate(points.value(t, "5")))
	place.placed(t, w, "Pending", estimate(points.value(t, "3")))
	hidden := s.newItem(t, secret.ID, "Hidden", estimate(points.value(t, "21")))
	s.state.PlaceWorkItem(t, hidden.ID, secret.ID, w.status(t, "Done"))
	whole := `{"unit":"POINTS","total":"29","completed":"26","unestimatedCount":0}`
	s.requireProgress(t, s.owner, place.project.ID, [4]int{1, 0, 2, 0}, whole)
	s.requireProgress(t, guest, place.project.ID, [4]int{1, 0, 2, 0}, whole)
	s.restrict(t, s.owner, closed, true, 200, "")
	s.requireProgress(t, s.owner, place.project.ID, [4]int{1, 0, 2, 0}, whole)
	s.requireProgress(t, guest, place.project.ID, [4]int{1, 0, 1, 0}, `{"unit":"POINTS","total":"8","completed":"5","unestimatedCount":0}`)

	// Whoever does not reach the project learns nothing of it, as from the project itself.
	for _, token := range []string{branch, stranger} {
		apiHTTP(t, a.base, "GET", s.path("projects/"+place.project.ID+"/progress"), "", token, 404, "NOT_FOUND")
	}
	apiHTTP(t, a.base, "GET", s.path("projects/"+unknownID+"/progress"), "", s.owner, 404, "NOT_FOUND")
	// The guest of a branch still reads the estimates there.
	s.requireEstimate(t, branch, hidden.ID, "21")
	apiHTTP(t, a.base, "GET", s.path("work-items/"+hidden.ID), "", guest, 404, "NOT_FOUND")
}

func testEstimationRaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "estimation-races", "RACE")
	scale, _ := s.scale(t, s.owner, "Contested", "CUSTOM", `[{"label":"A"},{"label":"B"}]`, 201, "")
	edit := `{"updatedAt":"` + written(scale.UpdatedAt) + `",`
	path := "estimation-scales/" + scale.ID
	if got := s.race(t, [2]sent{{"PATCH", path, edit + `"name":"First"}`}, {"PATCH", path, edit + `"name":"Second"}`}}); got != [2]int{200, 409} {
		t.Errorf("edits from one state = %v, want 200 and 409", got)
	}
	s.chooseScale(t, s.project.ID, scale.ID)
	scale = s.scales(t)[5]
	// Either the value goes and nobody can take it any more, or a work item has it and it stays.
	taking := sent{"POST", "work-items", `{"listId":"` + s.list.ID + `","title":"Taker",` + estimate(scale.value(t, "A")) + `}`}
	dropping := sent{"PATCH", path, `{"updatedAt":"` + written(scale.UpdatedAt) + `","values":[{"id":"` + scale.value(t, "B") + `","label":"B"}]}`}
	if got := s.race(t, [2]sent{taking, dropping}); got != [2]int{201, 409} && got != [2]int{400, 200} {
		t.Errorf("a new estimate and the end of its value = %v, want one of them refused", got)
	}
}
