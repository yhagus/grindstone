package migration_test

import (
	"encoding/base64"
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// publicChoice is a value as a reader without an account sees it.
type publicChoice struct{ Name, Color, Effect string }

type publicColumn struct {
	Key, Kind, Name, Currency string
	IsPercentage              bool
}

type publicItem struct {
	Title  string
	Values map[string]struct {
		Text    string
		Flag    *bool
		Choices []publicChoice
	}
}

// String writes the title and then each value as "<key>=<value>", by key.
func (i publicItem) String() string {
	line := i.Title
	for _, key := range slices.Sorted(maps.Keys(i.Values)) {
		v, names := i.Values[key], []string{}
		for _, c := range v.Choices {
			names = append(names, c.Name)
		}
		line += " " + key + "=" + v.Text + strings.Join(names, "+")
		if v.Flag != nil {
			line += fmt.Sprint(*v.Flag)
		}
	}
	return line
}

type publicView struct {
	Name, Layout, GroupBy string
	Columns               []publicColumn
	Options               struct {
		Scale        string
		ColumnWidths map[string]int
	}
	Total  int
	Groups []struct {
		Value      string
		Choice     *publicChoice
		Count      int
		Items      []publicItem
		NextCursor string
	}
	Items      []publicItem
	NextCursor string
}

func (v publicView) columns() string {
	keys := []string{}
	for _, c := range v.Columns {
		keys = append(keys, c.Key)
	}
	return strings.Join(keys, " ")
}

// groups writes each group as "<name> <count>: <titles>".
func (v publicView) groups() []string {
	lines := []string{}
	for _, g := range v.Groups {
		name := g.Value
		if g.Choice != nil {
			name = g.Choice.Name
		}
		lines = append(lines, fmt.Sprintf("%s %d: %s", name, g.Count, strings.Join(publicTitles(g.Items), ", ")))
	}
	return lines
}

func publicTitles(items []publicItem) []string {
	titles := []string{}
	for _, i := range items {
		titles = append(titles, i.Title)
	}
	return titles
}

// readPublicView opens the view behind a link without an account. members are those of the request besides the token.
func readPublicView(t *testing.T, base, link string, members ...string) (publicView, string) {
	t.Helper()
	res, b := askPublic(t, base, "views/read", "{"+strings.Join(append([]string{`"token":"` + link + `"`}, members...), ",")+"}")
	if res.StatusCode != 200 {
		t.Fatalf("the public view = %d %s, want 200", res.StatusCode, b)
	}
	return decoded[publicView](t, b), string(b)
}

// requireNoView requires that the request answers like one with a token that nobody issued.
func requireNoView(t *testing.T, base, link string, members ...string) {
	t.Helper()
	res, b := askPublic(t, base, "views/read", "{"+strings.Join(append([]string{`"token":"` + link + `"`}, members...), ",")+"}")
	if res.StatusCode != 404 || !sameJSON(t, b, `{"statusCode":404,"errorCode":"NOT_FOUND","message":"Not found"}`) {
		t.Errorf("a closed view %q = %d %s, want 404", members, res.StatusCode, b)
	}
}

// publishTab publishes a view as the owner of token and returns the token of the link.
func (s team) publishTab(t *testing.T, token string, v itemTab, status int, code string) string {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-views/"+v.ID+"/publish"), "", token, status, code)
	return decoded[struct{ Publication publication }](t, b).Publication.Token
}

func (s team) withdrawTab(t *testing.T, token string, v itemTab, status int, code string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-item-views/"+v.ID+"/withdraw"), "", token, status, code)
	if got := decoded[struct{ Publication publication }](t, b).Publication; got.IsPublished || got.IsOpen || got.Token != "" {
		t.Errorf("a withdrawn view is %q", got)
	}
}

// requireTabPublication compares what the owner of token learns about the audience of a view, and what keeps it
// from being public.
func (s team) requireTabPublication(t *testing.T, token string, v itemTab, want string, problems ...string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-item-views/"+v.ID), "", token, 200, "")
	got := decoded[struct {
		Publication         publication
		PublicationProblems []string
	}](t, b)
	if got.Publication.String() != want || !slices.Equal(got.PublicationProblems, append([]string{}, problems...)) {
		t.Errorf("the publication of %s is %q with the problems %q, want %q and %q", v.Name, got.Publication, got.PublicationProblems, want, problems)
	}
}

// requirePublicColumns requires the keys of the columns that the public would see of a view.
func (s team) requirePublicColumns(t *testing.T, v itemTab, want string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-item-views/"+v.ID), "", s.owner, 200, "")
	if got := strings.Join(decoded[struct{ PublicColumns []string }](t, b).PublicColumns, " "); got != want {
		t.Errorf("the public would see %q of %s, want %q", got, v.Name, want)
	}
}

func (s team) requireTabPublications(t *testing.T, token string, v itemTab, want ...string) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-item-views/"+v.ID+"/publications"), "", token, 200, "")
	got := []string{}
	for _, e := range decoded[[]struct {
		Action string
		At     time.Time
		By     *person
	}](t, b) {
		line := e.Action
		if e.By != nil {
			line += " by " + e.By.Name
		}
		got = append(got, line)
	}
	if !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("the history is %q, want %q", got, want)
	}
}

func requirePublicGroups(t *testing.T, v publicView, total int, want ...string) {
	t.Helper()
	if got := v.groups(); v.Total != total || !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("a reader gets %d in %q, want %d in %q", v.Total, got, total, want)
	}
}

// testViewPublications publishes boards and other views on a server of its own, and leaves public sharing off.
func testViewPublications(t *testing.T) {
	addr, _, stop := startServer(t, append([]string{"LOG_LEVEL=debug"}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	a.allowPublic(t, true, 0)
	var secret string
	t.Run("one board", func(t *testing.T) { secret = testPublishedBoard(t, a) })
	t.Run("hidden work and fields", func(t *testing.T) { testPublishedRows(t, a) })
	t.Run("columns", func(t *testing.T) { testPublicColumns(t, a) })
	t.Run("what cannot be public", func(t *testing.T) { testUnpublishableViews(t, a) })
	t.Run("search", func(t *testing.T) { testPublicSearch(t, a) })
	t.Run("pages", func(t *testing.T) { testPublicPages(t, a) })
	t.Run("later edits", func(t *testing.T) { testEditedPublicViews(t, a) })
	t.Run("rights", func(t *testing.T) { testViewPublishingRights(t, a) })
	t.Run("places", func(t *testing.T) { testPublicPlaces(t, a) })
	t.Run("lifecycle", func(t *testing.T) { testPublicViewLifecycle(t, a) })
	a.allowPublic(t, false, 0)
	if logs := stop(); secret == "" || strings.Contains(logs, secret) {
		t.Error("the log has the token of a link")
	}
	t.Run("limit", func(t *testing.T) { testPublicViewLimit(t) })
}

// testPublishedBoard returns the token that it got.
func testPublishedBoard(t *testing.T, a identityAdmin) string {
	s := a.newWorkplace(t, "public-board", "PUBOARD")
	item := s.newItem(t, s.list.ID, "Visible", "")
	board := s.newTab(t, s.owner, "Roadmap", `"projectId":"`+s.project.ID+`","visibility":"shared"`)
	board, _ = s.editTab(t, s.owner, board, `"layout":"board"`, 200, "")
	other := s.newTab(t, s.owner, "Neighbor", `"projectId":"`+s.project.ID+`","visibility":"shared"`)
	_, member := s.member(t, "public-board-member", s.roles(t)["Member"])
	s.requireTabPublication(t, s.owner, board, "sharing may-publish")
	s.requireTabPublications(t, s.owner, board)

	a.allowPublic(t, false, 0)
	s.publishTab(t, s.owner, board, 409, "PUBLIC_SHARING_DISABLED")
	s.withdrawTab(t, s.owner, board, 200, "")
	a.allowPublic(t, true, 0)
	s.requireTabPublications(t, s.owner, board)
	watching, seen := watch(t, a.base, member, s.w.ID), a.audited(t)
	link := s.publishTab(t, s.owner, board, 200, "")
	watching.expect(t, `{"type":"views","workspaceId":"`+s.w.ID+`"}`)
	requireAudit(t, a, seen, "saved_view.publish", `success `+s.w.ID+` {"view_id": "`+board.ID+`"}`)
	if len(link) != 43 {
		t.Errorf("the token has %d characters, want 43 for 256 bits", len(link))
	}
	view, raw := readPublicView(t, a.base, link)
	if view.Name != "Roadmap" || view.Layout != "board" || view.GroupBy != "status" || view.columns() != "title status type priority due_date list" {
		t.Errorf("a reader gets %s", raw)
	}
	requirePublicGroups(t, view, 1, "Pending 1: Visible")
	if c := view.Groups[0].Choice; *c != (publicChoice{"Pending", "#8b8d98", "not_started"}) {
		t.Errorf("the group is called %+v, want Pending, #8b8d98 and not_started", *c)
	}
	for _, hidden := range []string{"Neighbor", "public-board", "PUBOARD", s.w.ID, s.w.OwnerID, s.project.ID, s.list.ID, board.ID, item.ID} {
		if strings.Contains(raw, hidden) {
			t.Errorf("a reader learns %s", hidden)
		}
	}

	s.requireTabPublication(t, s.owner, board, "sharing published open may-publish may-withdraw token dated by public-board")
	s.requireTabPublication(t, member, board, "sharing published open dated by public-board")
	s.requireTabPublications(t, member, board, "published by public-board")
	s.requireTabPublication(t, s.owner, other, "sharing may-publish")
	if again := s.publishTab(t, s.owner, board, 200, ""); again != link {
		t.Error("publishing a published view made another link")
	}
	// Each view has a link of its own, and a link opens one kind of resource. No file comes with a view.
	second := s.publishTab(t, s.owner, other, 200, "")
	requireClosed(t, a.base, link)
	s.withdrawTab(t, s.owner, other, 200, "")
	requireNoView(t, a.base, second)
	readPublicView(t, a.base, link)

	a.allowPublic(t, false, 1)
	requireNoView(t, a.base, link)
	s.requireTabPublication(t, s.owner, board, "published may-publish may-withdraw token dated by public-board")
	a.allowPublic(t, true, 1)
	readPublicView(t, a.base, link)
	seen = a.audited(t)
	s.withdrawTab(t, s.owner, board, 200, "")
	requireAudit(t, a, seen, "saved_view.withdraw", `success `+s.w.ID+` {"view_id": "`+board.ID+`"}`)
	requireNoView(t, a.base, link)
	s.withdrawTab(t, s.owner, board, 200, "")
	if again := s.publishTab(t, s.owner, board, 200, ""); again == link {
		t.Error("a new publication has the former link")
	}
	requireNoView(t, a.base, link)
	s.requireTabPublications(t, member, board, "published by public-board", "withdrawn by public-board", "published by public-board")
	s.withdrawTab(t, s.owner, board, 200, "")
	for _, unknown := range []string{"", "a", board.ID, strings.Repeat("A", 43), `\u0000`} {
		requireNoView(t, a.base, unknown)
	}

	stranger := a.newTeam(t, "public-board-stranger")
	for _, path := range []string{"/publish", "/withdraw"} {
		apiHTTP(t, a.base, "POST", s.path("work-item-views/"+board.ID+path), "", stranger.owner, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "POST", stranger.path("work-item-views/"+board.ID+path), "", stranger.owner, 404, "NOT_FOUND")
		apiHTTP(t, a.base, "POST", s.path("work-item-views/"+board.ID+path), "", "", 401, "AUTH_UNAUTHENTICATED")
	}
	apiHTTP(t, a.base, "GET", s.path("work-item-views/"+board.ID+"/publications"), "", stranger.owner, 404, "NOT_FOUND")
	return link
}

// testPublishedRows compares what a member and a reader without an account get from the same board, where work items in
// hidden places and values in hidden fields would change the rows, the numbers and the headings.
func testPublishedRows(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "public-rows", "PUBROWS")
	priorities := s.choices(t, priorityCatalog)
	urgent, low := `"priorityId":"`+priorities[0].ID+`"`, `"priorityId":"`+priorities[3].ID+`"`
	salary := s.field(t, "salary", "Salary", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(salary, true, false, ""))
	open := s.team.list(t, s.project, "Open list", s.folder(t, s.project, "Open", "").ID)
	vault := s.folder(t, s.project, "Vault", "")
	closed := s.team.list(t, s.project, "Closed list", s.folder(t, s.project, "Inside", vault.ID).ID)
	s.restrict(t, s.owner, vault, true, 200, "")
	elsewhere, _ := s.team.project(t, s.owner, "PUBELSE", selects(s.flow.ID), 201, "")
	parent := s.newItem(t, closed.ID, "Hidden parent", urgent)

	first := s.newItem(t, s.list.ID, "First", urgent+`,"description":"Hidden words","reviewLink":"https://hidden.example.test","parentId":"`+parent.ID+`","customFields":{"salary":"Hidden pay"},`+assignment("", s.w.OwnerID))
	s.newItem(t, open.ID, "Second", low+`,"dueDate":"2026-03-04"`)
	s.newItem(t, s.team.list(t, elsewhere, "Else", "").ID, "Of another project", low)
	// Only hidden work items are done.
	done := s.newItem(t, closed.ID, "Hidden done", urgent)
	s.deliver(t, done, "Done")
	s.discard(t, s.owner, "work_item", s.newItem(t, s.list.ID, "Deleted", low).ID)
	shelved := s.newItem(t, s.list.ID, "Shelved", low)
	apiHTTP(t, a.base, "POST", s.path("work-items/"+shelved.ID+"/archive"), `{"updatedAt":"`+written(shelved.UpdatedAt)+`"}`, s.owner, 200, "")
	trashed := s.folder(t, s.project, "Trashed", "")
	s.newItem(t, s.team.list(t, s.project, "Trashed list", trashed.ID).ID, "In the Trash", low)
	s.discard(t, s.owner, "folder", trashed.ID)
	s.said(t, s.owner, first.ID, "", "Hidden remark")

	board := s.newTab(t, s.owner, "Board", `"projectId":"`+s.project.ID+`","visibility":"shared","definition":{"groupBy":"status","sorts":[{"field":"priority"}],
		"properties":["priority","due_date","assignees","primary_assignee","created_by","parent","description","review_link","cycles","modules","project","updated_at","salary"]}`)
	member := s.query(t, s.owner, queryOf(t, board))
	if got := member.groups(map[string]string{s.flow.status(t, "Pending"): "Pending", s.flow.status(t, "Done"): "Done"}); member.Total != 4 || got != "Pending 3, Done 1" {
		t.Fatalf("a member gets %d in %s, want 4 in Pending 3, Done 1", member.Total, got)
	}
	link := s.publishTab(t, s.owner, board, 200, "")
	view, raw := readPublicView(t, a.base, link)
	requirePublicGroups(t, view, 2, "Pending 2: First, Second")
	if got := view.columns(); got != "title priority due_date status" {
		t.Errorf("the columns are %s, want title priority due_date status", got)
	}
	want := []string{"First priority=Urgent status=Pending", "Second due_date=2026-03-04 priority=Low status=Pending"}
	for i, item := range view.Groups[0].Items {
		if item.String() != want[i] {
			t.Errorf("a reader gets %q, want %q", item, want[i])
		}
	}
	for _, hidden := range []string{"idden", "Vault", "Closed", "Deleted", "Shelved", "Trash", "Done", "another", "alary", "PUBROWS", "public-rows", s.w.OwnerID, first.ID} {
		if strings.Contains(raw, hidden) {
			t.Errorf("a reader learns %s", hidden)
		}
	}
	// Nobody can ask for a group that the view did not name, whether hidden work items have it or nothing is in it.
	for _, status := range []string{"Pending", "Done", "Ready to Test"} {
		requireNoView(t, a.base, link, `"group":"`+s.flow.status(t, status)+`"`)
	}
	// A reader cannot ask for anything but a group and a page. The refusal is the same without a publication.
	for _, member := range []string{`"filter":{"all":[]}`, `"archived":true`, `"query":"First"`, `"sorts":[{"field":"title"}]`, `"groupBy":"assignees"`, `"fields":["salary"]`, `"projectId":"` + elsewhere.ID + `"`, `"limit":1`} {
		for _, token := range []string{link, "x"} {
			res, b := askPublic(t, a.base, "views/read", `{"token":"`+token+`",`+member+`}`)
			expect(t, res, b, 400, "VALIDATION_FAILED")
		}
	}

	// Who published it does not matter later, and neither do the roles of anybody.
	adminID, admin := s.member(t, "public-rows-admin", s.roles(t)["Admin"])
	s.withdrawTab(t, s.owner, board, 200, "")
	link = s.publishTab(t, admin, board, 200, "")
	s.replace(t, s.owner, s.w.ID, adminID, []workspaceRole{s.role(t, "Nothing at all")}, []workspaceRole{s.roles(t)["Admin"]}, 200, "")
	s.assign(t, vault.ID, adminID, s.roles(t)["Admin"])
	view, _ = readPublicView(t, a.base, link)
	requirePublicGroups(t, view, 2, "Pending 2: First, Second")
	s.withdrawTab(t, s.owner, board, 200, "")
}

// testPublicColumns shows every field that readers can have, and leaves out the others.
func testPublicColumns(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "public-columns", "PUBCOLS")
	types, priorities := s.choices(t, typeCatalog), s.choices(t, priorityCatalog)
	red, _ := s.label(t, s.owner, s.project.ID, `{"name":"Red","color":"#e5484d"}`, 201, "")
	stage := s.field(t, "stage", "Stage", "select", `{"options":[{"name":"Early","color":"#0091ff"}]}`)
	areas := s.field(t, "areas", "Areas", "multi_select", `{"options":[{"name":"North","color":"#0091ff"},{"name":"South","color":"#30a46c"}]}`)
	entries, keys := []string{}, []string{"status", "status.effect", "type", "priority", "labels", "start_date", "due_date", "list", "created_at", "stage", "areas"}
	entries = append(entries, activation(stage, true, false, ""), activation(areas, true, false, ""))
	for _, f := range []struct{ key, kind, config string }{{"cost", "currency", `{"currency":"IDR"}`}, {"score", "number", ""}, {"share", "percentage", ""}, {"held", "date", ""}, {"met", "date_time", ""}, {"agreed", "checkbox", ""},
		{"words", "text", ""}, {"prose", "long_text", ""}, {"site", "url", ""}, {"mail", "email", ""}, {"one", "user", ""}, {"many", "users", ""}, {"others", "work_items", ""}} {
		entries, keys = append(entries, activation(s.field(t, f.key, "Field "+f.key, f.kind, f.config), true, false, "")), append(keys, f.key)
	}
	s.enable(t, "projects/"+s.project.ID, entries...)
	other := s.newItem(t, s.list.ID, "Other", "")
	full := s.newItem(t, s.list.ID, "Full", `"typeId":"`+types[0].ID+`","priorityId":"`+priorities[0].ID+`","labelIds":["`+red.ID+`"],"startDate":"2026-03-01","dueDate":"2026-03-04","customFields":{
		"stage":"`+stage.option(t, "Early")+`","areas":["`+areas.option(t, "South")+`","`+areas.option(t, "North")+`"],"cost":"12.5","score":"3","share":"40","held":"2026-01-02","met":"2026-01-02T03:04:05Z","agreed":false,
		"words":"Secret","prose":"Secret","site":"https://secret.example.test","mail":"secret@example.test","one":"`+s.w.OwnerID+`","many":["`+s.w.OwnerID+`"],"others":["`+other.ID+`"]}`)
	v := s.newTab(t, s.owner, "Everything", `"listId":"`+s.list.ID+`","visibility":"shared","definition":{"sorts":[{"field":"cost"}],"properties":`+jsonList(keys)+`,
		"options":{"spreadsheet":{"columnWidths":{"title":300,"cost":120,"words":90}}}}`)
	v, _ = s.editTab(t, s.owner, v, `"layout":"spreadsheet"`, 200, "")
	view, raw := readPublicView(t, a.base, s.publishTab(t, s.owner, v, 200, ""))
	if want := "title status status.effect type priority labels start_date due_date list created_at stage areas cost score share held met agreed"; view.columns() != want {
		t.Errorf("the columns are %s, want %s", view.columns(), want)
	}
	if view.Total != 2 || len(view.Groups) != 0 || len(view.Items) != 2 {
		t.Fatalf("a reader gets %s", raw)
	}
	if want := "Full agreed=false areas=North+South cost=12.5 created_at=" + full.CreatedAt.UTC().Format(time.RFC3339) +
		" due_date=2026-03-04 held=2026-01-02 labels=Red list=List met=2026-01-02T03:04:05Z priority=Urgent score=3 share=40 stage=Early start_date=2026-03-01 status=Pending status.effect=not_started type=" + types[0].Name; view.Items[0].String() != want {
		t.Errorf("a reader gets\n%s, want\n%s", view.Items[0], want)
	}
	if got := view.Options.ColumnWidths; !maps.Equal(got, map[string]int{"title": 300, "cost": 120}) {
		t.Errorf("the widths are %v, want those of title and cost", got)
	}
	for key, want := range map[string]publicColumn{"title": {Key: "title", Kind: "text"}, "score": {Key: "score", Kind: "number", Name: "Field score"},
		"cost": {Key: "cost", Kind: "number", Name: "Field cost", Currency: "IDR"}, "share": {Key: "share", Kind: "number", Name: "Field share", IsPercentage: true}} {
		if i := slices.IndexFunc(view.Columns, func(c publicColumn) bool { return c.Key == key }); view.Columns[i] != want {
			t.Errorf("the column is %+v, want %+v", view.Columns[i], want)
		}
	}
	s.requirePublicColumns(t, v, view.columns())
	for _, hidden := range []string{"ecret", s.w.OwnerID, "words", "prose", "site", "mail", other.ID, "PUBCOLS"} {
		if strings.Contains(raw, hidden) {
			t.Errorf("a reader learns %s", hidden)
		}
	}
	s.withdrawTab(t, s.owner, v, 200, "")

	// Members learn that before anybody publishes the view, also where a layout or a place decides.
	inProject, inList := `"projectId":"`+s.project.ID+`"`, `"listId":"`+s.list.ID+`"`
	s.requirePublicColumns(t, s.newTab(t, s.owner, "Plain", inProject), "title status type priority due_date list")
	s.requirePublicColumns(t, s.newTab(t, s.owner, "Of a list", inList), "title status type priority due_date")
	calendar := s.newTab(t, s.owner, "Calendar", inList+`,"definition":{"properties":["assignees","words","cost"]}`)
	calendar, _ = s.editTab(t, s.owner, calendar, `"layout":"calendar"`, 200, "")
	s.requirePublicColumns(t, calendar, "title cost start_date due_date")

	// The headings of each kind of group.
	in := `"listId":"` + s.list.ID + `","visibility":"shared","definition":{"properties":[],"groupBy":`
	for _, c := range []struct {
		by   string
		want []string
	}{
		{"labels", []string{"Red 1: Full", " 1: Other"}}, {"areas", []string{"North 1: Full", "South 1: Full", " 1: Other"}}, {"due_date", []string{"2026-03-04 1: Full", " 1: Other"}},
		{"agreed", []string{"false 1: Full", " 1: Other"}}, {"status.effect", []string{"not_started 2: Full, Other"}}, {"list", []string{"List 2: Full, Other"}}, {"priority", []string{"Urgent 1: Full", "None 1: Other"}},
	} {
		v := s.newTab(t, s.owner, "By "+c.by, in+`"`+c.by+`"}`)
		view, _ := readPublicView(t, a.base, s.publishTab(t, s.owner, v, 200, ""))
		if view.columns() != "title "+c.by {
			t.Errorf("grouped by %s the columns are %s", c.by, view.columns())
		}
		requirePublicGroups(t, view, 2, c.want...)
		s.dropTab(t, s.owner, v.ID, 204, "")
	}
	a.allowPublic(t, true, 0)
}

// testUnpublishableViews tries views that would tell something that they do not show.
func testUnpublishableViews(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "public-refused", "PUBREF")
	words := s.field(t, "words", "Words", "text", "")
	s.enable(t, "projects/"+s.project.ID, activation(words, true, false, ""))
	low := s.choices(t, priorityCatalog)[3].ID
	list := `"listId":"` + s.list.ID + `",`
	overdue := condition("due_date", "before", `{"relativeDate":{"unit":"day","offset":0}}`)
	for _, c := range []struct {
		name, members string
		problems      []string
	}{
		{"personal", list, []string{"visibility"}},
		{"of the workspace", shared, []string{"place"}},
		{"of My Work", `"inMyWork":true,`, []string{"visibility", "place"}},
		{"archived", list + shared + `"definition":{"archived":true}`, []string{"definition.archived"}},
		{"my work in a list", list + shared + `"definition":{"myWork":"today"}`, []string{"definition.myWork"}},
		// The same field is fine while it is a column.
		{"filter by a field that is not shown", list + shared + `"definition":{"properties":["status"],"filter":` + allOf(condition("status.effect", "is_any_of", word("completed")), anyOf(condition("priority", "is_any_of", word(low)))) + `}`,
			[]string{"definition.filter.all.1.any.0.condition.field"}},
		{"sort by a field that is not shown", list + shared + `"definition":{"properties":["status"],"sorts":[{"field":"status"},{"field":"due_date"}]}`, []string{"definition.sorts.1.field"}},
		{"what readers never see", list + shared + `"definition":{"properties":["assignees","words"],"groupBy":"assignees","filter":` + condition("words", "contains", word("x")) + `,"sorts":[{"field":"updated_at"}]}`,
			[]string{"definition.filter.condition.field", "definition.sorts.0.field", "definition.groupBy"}},
		{"what belongs to the viewer", list + shared + `"definition":{"filter":` + condition("assignees", "is_any_of", `{"me":true}`) + `}`, []string{"definition.filter.condition.field"}},
		{"shown", list + shared + `"definition":{"sorts":[{"field":"due_date"},{"field":"title"}],"filter":` + allOf(condition("priority", "is_any_of", word(low)), overdue) + `}`, nil},
	} {
		v := s.newTab(t, s.owner, c.name, strings.TrimSuffix(c.members, ","))
		s.requireTabPublication(t, s.owner, v, "sharing may-publish", c.problems...)
		if len(c.problems) > 0 {
			s.publishTab(t, s.owner, v, 409, "SAVED_VIEW_NOT_PUBLISHABLE")
		} else {
			readPublicView(t, a.base, s.publishTab(t, s.owner, v, 200, ""))
		}
		s.requireTabPublications(t, s.owner, v, map[bool][]string{true: {"published by public-refused"}}[len(c.problems) == 0]...)
		s.dropTab(t, s.owner, v.ID, 204, "")
	}
}

// testPublicSearch searches a view for the key of a work item, which readers do not see.
func testPublicSearch(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "public-search", "PUBKEY")
	s.newItem(t, s.list.ID, "Alpha", "")
	s.newItem(t, s.list.ID, "About pubkey-1", "")
	s.newItem(t, s.list.ID, "Gamma", "")
	v := s.newTab(t, s.owner, "Search", `"listId":"`+s.list.ID+`","visibility":"shared","definition":{"query":"PUBKEY-1"}`)
	s.requireShown(t, s.owner, v, "About pubkey-1", "Alpha")
	view, _ := readPublicView(t, a.base, s.publishTab(t, s.owner, v, 200, ""))
	if got := publicTitles(view.Items); view.Total != 1 || !slices.Equal(got, []string{"About pubkey-1"}) {
		t.Errorf("a reader finds %q of %d, want the title with the text alone", got, view.Total)
	}
	s.dropTab(t, s.owner, v.ID, 204, "")
}

// testPublicPages follows the cursors of a group and of a view without groups.
func testPublicPages(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "public-pages", "PUBPAGE")
	for n := range 51 {
		s.newItem(t, s.list.ID, fmt.Sprintf("Row %02d", n), "")
	}
	in := `"listId":"` + s.list.ID + `","visibility":"shared","definition":{"sorts":[{"field":"title"}]`
	flat, grouped := s.newTab(t, s.owner, "Flat", in+"}"), s.newTab(t, s.owner, "Grouped", in+`,"groupBy":"priority"}`)
	flatLink, groupedLink := s.publishTab(t, s.owner, flat, 200, ""), s.publishTab(t, s.owner, grouped, 200, "")
	twin := s.newTab(t, s.owner, "Twin", in+`,"groupBy":"priority"}`)
	twinLink := s.publishTab(t, s.owner, twin, 200, "")
	requireRows := func(items []publicItem, from, to int) {
		t.Helper()
		if len(items) != to-from || items[0].Title != fmt.Sprintf("Row %02d", from) || items[len(items)-1].Title != fmt.Sprintf("Row %02d", to-1) {
			t.Errorf("a page has %q, want the rows %d to %d", publicTitles(items), from, to-1)
		}
	}
	view, raw := readPublicView(t, a.base, flatLink)
	requireOpaque(t, raw, view.NextCursor)
	requireRows(view.Items, 0, 50)
	next, _ := readPublicView(t, a.base, flatLink, `"cursor":"`+view.NextCursor+`"`)
	requireRows(next.Items, 50, 51)
	if next.Total != 51 || next.NextCursor != "" {
		t.Errorf("the last page says %d and %q, want 51 and no cursor", next.Total, next.NextCursor)
	}

	start, raw := readPublicView(t, a.base, groupedLink)
	group := start.Groups[0].Value
	requireOpaque(t, raw, group, start.Groups[0].NextCursor)
	if again, _ := readPublicView(t, a.base, groupedLink); again.Groups[0].Value != group {
		t.Error("the value of a group changes between two readings")
	}
	requireRows(start.Groups[0].Items, 0, 20)
	cursor := `"cursor":"` + start.Groups[0].NextCursor + `"`
	later, _ := readPublicView(t, a.base, groupedLink, `"group":"`+group+`"`, cursor)
	requireRows(later.Items, 20, 51)
	if later.Groups[0].Count != 51 || len(later.Groups[0].Items) != 0 {
		t.Errorf("the page of a group comes with %+v", later.Groups)
	}
	// A cursor belongs to one link and one group, and nothing else leads anywhere.
	requireNoView(t, a.base, flatLink, cursor)
	requireNoView(t, a.base, groupedLink, `"cursor":"`+view.NextCursor+`"`)
	requireNoView(t, a.base, groupedLink, cursor)
	requireNoView(t, a.base, groupedLink, `"group":"`+s.choices(t, priorityCatalog)[0].ID+`"`, cursor)
	requireNoView(t, a.base, groupedLink, `"group":"x"`)
	requireNoView(t, a.base, groupedLink, `"group":"`+s.choices(t, priorityCatalog)[4].ID+`"`)
	// What one link names means nothing to another one, also of the same work items.
	requireNoView(t, a.base, twinLink, `"group":"`+group+`"`)
	requireNoView(t, a.base, twinLink, `"group":"`+group+`"`, cursor)
	requireNoView(t, a.base, groupedLink, `"group":"`+start.Groups[0].NextCursor+`"`)
	requireNoView(t, a.base, groupedLink, `"group":"`+group+`"`, `"cursor":"`+group+`"`)
	altered := map[bool]string{true: "B", false: "A"}[group[0] == 'A'] + group[1:]
	requireNoView(t, a.base, groupedLink, `"group":"`+altered+`"`)
	s.withdrawTab(t, s.owner, grouped, 200, "")
	groupedLink = s.publishTab(t, s.owner, grouped, 200, "")
	requireNoView(t, a.base, groupedLink, `"group":"`+group+`"`)
	requireNoView(t, a.base, groupedLink, `"group":"`+group+`"`, cursor)
	requireNoView(t, a.base, flatLink, `"group":""`)
	requireNoView(t, a.base, flatLink, `"cursor":"x"`)
	s.dropTab(t, s.owner, flat.ID, 204, "")
	s.dropTab(t, s.owner, grouped.ID, 204, "")
	s.dropTab(t, s.owner, twin.ID, 204, "")
	requireNoView(t, a.base, flatLink)
	a.allowPublic(t, true, 0)
}

// requireOpaque requires that neither the reply nor what it names for another request has an ID or another value in it.
func requireOpaque(t *testing.T, reply string, named ...string) {
	t.Helper()
	if id := uuidPattern.FindString(reply); id != "" {
		t.Errorf("a reader learns the ID %s", id)
	}
	for _, text := range named {
		decoded, err := base64.RawURLEncoding.DecodeString(text)
		if err != nil || len(decoded) == 0 {
			t.Errorf("%q is no opaque text", text)
		}
		if uuidPattern.Match(decoded) || strings.Contains(string(decoded), "Row") {
			t.Errorf("a reader learns %q", decoded)
		}
	}
}

var uuidPattern = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// testEditedPublicViews changes views after somebody published them.
func testEditedPublicViews(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "public-edits", "PUBEDIT")
	low := s.choices(t, priorityCatalog)[3].ID
	stage := s.field(t, "stage", "Stage", "select", `{"options":[{"name":"Early","color":"#0091ff"}]}`)
	s.enable(t, "projects/"+s.project.ID, activation(stage, true, false, ""))
	s.newItem(t, s.list.ID, "Low", `"priorityId":"`+low+`"`)
	s.newItem(t, s.list.ID, "None", "")
	editorID, editor := s.member(t, "public-edits-editor", s.roles(t)["Member"])
	narrow := `"definition":{"properties":["status"],"filter":` + condition("status.effect", "is_any_of", word("completed")) + `}`
	v := s.newTab(t, s.owner, "View", `"listId":"`+s.list.ID+`","visibility":"shared",`+narrow)
	link := s.publishTab(t, s.owner, v, 200, "")
	const open, closed = "sharing published open may-publish may-withdraw token dated by public-edits", "sharing published may-publish may-withdraw token dated by public-edits"

	// Somebody who may change the view and not publish it opens nothing.
	if view, _ := readPublicView(t, a.base, link); view.Total != 0 {
		t.Errorf("a reader gets %d work items, want none that are completed", view.Total)
	}
	v, _ = s.editTab(t, editor, v, `"name":"Renamed","definition":{"properties":["status"],"filter":`+condition("status.effect", "is_any_of", word("completed"))+`,"options":{"calendar":{"scale":"week"}}}`, 200, "")
	if view, _ := readPublicView(t, a.base, link); view.Name != "Renamed" {
		t.Errorf("a reader gets the name %q, want Renamed", view.Name)
	}
	for _, changes := range []string{`"definition":{"properties":["status"]}`, `"definition":{"properties":["status","due_date"],"filter":` + condition("status.effect", "is_any_of", word("completed")) + `}`, `"layout":"timeline"`} {
		v, _ = s.editTab(t, editor, v, changes, 200, "")
		requireNoView(t, a.base, link)
		s.requireTabPublication(t, s.owner, v, closed)
		// As it was published it is open again.
		v, _ = s.editTab(t, editor, v, `"layout":"list",`+narrow, 200, "")
		readPublicView(t, a.base, link)
	}
	// Their edit stays closed when somebody else changes another part.
	v, _ = s.editTab(t, editor, v, `"definition":{"properties":["status"]}`, 200, "")
	v, _ = s.editTab(t, s.owner, v, `"name":"Again"`, 200, "")
	v, _ = s.editTab(t, s.owner, v, `"definition":{"properties":["status","priority"]}`, 200, "")
	requireNoView(t, a.base, link)
	a.allowPublic(t, true, 0)
	again := s.publishTab(t, s.owner, v, 200, "")
	requireNoView(t, a.base, link)
	s.requireTabPublications(t, s.owner, v, "published by public-edits", "withdrawn by public-edits", "published by public-edits")

	// The edit of a publisher goes on with the link, unless the view cannot be public any more.
	v, _ = s.editTab(t, s.owner, v, `"layout":"board","definition":{"properties":["priority"],"groupBy":"priority"}`, 200, "")
	view, _ := readPublicView(t, a.base, again)
	requirePublicGroups(t, view, 2, "Low 1: Low", "None 1: None")
	v, _ = s.editTab(t, s.owner, v, `"definition":{"properties":["priority"],"groupBy":"priority","sorts":[{"field":"created_by"}]}`, 200, "")
	requireNoView(t, a.base, again)
	s.requireTabPublication(t, s.owner, v, closed, "definition.sorts.0.field")
	v, _ = s.editTab(t, s.owner, v, `"definition":{"properties":["priority","stage"],"groupBy":"stage"}`, 200, "")
	last := s.publishTab(t, s.owner, v, 200, "")

	// A custom field that is gone closes it, also after the repair of the view.
	s.enable(t, "projects/"+s.project.ID)
	s.undefine(t, s.owner, stage.ID, 204, "")
	requireNoView(t, a.base, last)
	s.requireTabPublication(t, s.owner, v, closed, "definition.groupBy")
	v, _ = s.editTab(t, s.owner, v, `"definition":{"properties":["priority","stage"]}`, 200, "")
	requireNoView(t, a.base, last)
	last = s.publishTab(t, s.owner, v, 200, "")
	if view, _ = readPublicView(t, a.base, last); view.columns() != "title priority status" {
		t.Errorf("the columns are %s, want title priority status", view.columns())
	}
	s.requireTabPublication(t, s.owner, v, open)
	// Another field with the same key is not the one that somebody published, or no field at all.
	pay := s.field(t, "stage", "Pay", "number", "")
	requireNoView(t, a.base, last)
	s.requireTabPublication(t, s.owner, v, closed)
	last = s.publishTab(t, s.owner, v, 200, "")
	if view, _ = readPublicView(t, a.base, last); view.columns() != "title priority stage status" {
		t.Errorf("the columns are %s, want title priority stage status", view.columns())
	}
	s.undefine(t, s.owner, pay.ID, 204, "")
	requireNoView(t, a.base, last)
	s.field(t, "stage", "Salary", "number", "")
	requireNoView(t, a.base, last)
	last = s.publishTab(t, s.owner, v, 200, "")

	// The owner of a view that is personal again would be the only one who could withdraw it.
	v, _ = s.editTab(t, s.owner, v, `"visibility":"personal"`, 200, "")
	requireNoView(t, a.base, last)
	history := slices.Repeat([]string{"withdrawn by public-edits", "published by public-edits"}, 6)
	s.requireTabPublications(t, s.owner, v, history...)
	v, _ = s.editTab(t, s.owner, v, `"visibility":"shared"`, 200, "")
	requireNoView(t, a.base, last)
	s.requireTabPublication(t, s.owner, v, "sharing may-publish")
	s.replace(t, s.owner, s.w.ID, editorID, []workspaceRole{s.roles(t)["Admin"]}, []workspaceRole{s.roles(t)["Member"]}, 200, "")
	s.publishTab(t, editor, v, 200, "")
	s.dropTab(t, s.owner, v.ID, 204, "")
}

func testViewPublishingRights(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "public-rights", "PUBRIGHT")
	inner := s.folder(t, s.project, "Inner", "")
	sight := all("folder.view", "work_item.view", "work_item.view_field")
	view := s.newTab(t, s.owner, "View", `"projectId":"`+s.project.ID+`","visibility":"shared"`)
	with := func(name string, grants ...roleGrant) (id, token string) {
		return s.member(t, "public-rights-"+name, s.role(t, name, grants...))
	}
	_, reader := with("reader", sight...)
	_, manager := with("manager", append(all("project.update"), sight...)...)
	_, publisher := with("publisher", append(all("view.publish"), sight...)...)
	// Whoever sees less than everybody would cannot show it to them.
	_, narrow := with("narrow", append(all("project.update", "view.publish", "folder.view"), grant("view", "ASSIGNED_TO_ME", ""), grant("view_field", "ALL", ""))...)
	_, blind := with("blind", append(all("project.update", "view.publish", "folder.view", "work_item.view"), grant("view_field", "ALL", "type"))...)
	bothID, both := with("both", append(all("project.update", "view.publish"), sight...)...)

	seen := a.audited(t)
	s.publishTab(t, manager, view, 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "saved_view.publish", `failure AUTH_FORBIDDEN `+s.w.ID+` {"view_id": "`+view.ID+`"}`)
	for _, token := range []string{reader, publisher, narrow, blind} {
		s.publishTab(t, token, view, 403, "AUTH_FORBIDDEN")
	}
	s.requireTabPublication(t, manager, view, "sharing")
	s.requireTabPublication(t, both, view, "sharing may-publish")
	// The place in the project where they see nothing counts too.
	hardly := s.role(t, "Hardly anything", all("folder.view")...)
	s.assign(t, inner.ID, bothID, hardly)
	s.publishTab(t, both, view, 403, "AUTH_FORBIDDEN")
	s.replace(t, s.owner, inner.ID, bothID, nil, []workspaceRole{hardly}, 200, "")
	first := s.publishTab(t, both, view, 200, "")
	s.requireTabPublication(t, reader, view, "sharing published open dated by public-rights-both")
	apiHTTP(t, a.base, "POST", s.path("work-item-views/"+view.ID+"/withdraw"), "", reader, 403, "AUTH_FORBIDDEN")

	// To take readers away, one of the two rights is enough.
	for _, token := range []string{manager, publisher} {
		s.requireTabPublication(t, token, view, "sharing published open may-withdraw token dated by public-rights-both")
		s.withdrawTab(t, token, view, 200, "")
		requireNoView(t, a.base, first)
		first = s.publishTab(t, both, view, 200, "")
	}
	// Without an account the publisher is gone, and the view is not.
	apiHTTP(t, a.base, "DELETE", "users/"+bothID, "", a.token, 204, "")
	readPublicView(t, a.base, first)
	s.requireTabPublication(t, reader, view, "sharing published open dated")
	s.dropTab(t, s.owner, view.ID, 204, "")
}

// testPublicPlaces publishes views of each place and closes, moves and opens these.
func testPublicPlaces(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "public-places", "PUBPLACE")
	outer, vault := s.folder(t, s.project, "Outer", ""), s.folder(t, s.project, "Vault", "")
	inner := s.folder(t, s.project, "Inner", outer.ID)
	list := s.team.list(t, s.project, "Inner list", inner.ID)
	deeper := s.team.list(t, s.project, "Deep list", s.folder(t, s.project, "Deep", inner.ID).ID)
	vault, _ = s.restrict(t, s.owner, vault, true, 200, "")
	s.newItem(t, s.list.ID, "Top", "")
	s.newItem(t, list.ID, "Inside", "")
	s.newItem(t, deeper.ID, "Deep", "")
	s.newItem(t, s.team.list(t, s.project, "Vault list", vault.ID).ID, "Locked", "")

	links := map[string]string{}
	for _, c := range []struct {
		name, kind, id string
		want           []string
	}{
		{"project", "projectId", s.project.ID, []string{"Deep", "Inside", "Top"}}, {"folder", "folderId", inner.ID, []string{"Deep", "Inside"}},
		{"list", "listId", list.ID, []string{"Inside"}}, {"vault", "folderId", vault.ID, []string{"Locked"}},
	} {
		v := s.newTab(t, s.owner, c.name, `"`+c.kind+`":"`+c.id+`","visibility":"shared"`)
		links[c.name] = s.publishTab(t, s.owner, v, 200, "")
		// Whoever published the restricted folder itself meant it.
		if view, _ := readPublicView(t, a.base, links[c.name]); view.Total != len(c.want) || !slices.Equal(publicTitles(view.Items), c.want) {
			t.Errorf("the view of the %s has %q of %d, want %q", c.name, publicTitles(view.Items), view.Total, c.want)
		}
	}
	requireOpen := func(names ...string) {
		t.Helper()
		a.allowPublic(t, true, len(names))
		for name, link := range links {
			if slices.Contains(names, name) {
				readPublicView(t, a.base, link)
			} else {
				requireNoView(t, a.base, link)
			}
		}
	}
	// A place that is closed to some members later is closed to the public too, and leaves the views above it.
	outer, _ = s.restrict(t, s.owner, outer, true, 200, "")
	requireOpen("project", "vault")
	if view, _ := readPublicView(t, a.base, links["project"]); !slices.Equal(publicTitles(view.Items), []string{"Top"}) {
		t.Errorf("the project has %q for the public, want what is not in a restricted folder", publicTitles(view.Items))
	}
	s.restrict(t, s.owner, outer, false, 200, "")
	requireOpen("project", "folder", "list", "vault")
	// A move changes the audience in the same way, and nothing else.
	inner, _ = s.move(t, s.owner, inner, vault.ID, "", 200, "")
	requireOpen("project", "vault")
	inner, _ = s.move(t, s.owner, inner, "", "", 200, "")
	requireOpen("project", "folder", "list", "vault")
	// Going on with a wider audience is what the publisher said already.
	vault, _ = s.restrict(t, s.owner, vault, false, 200, "")
	requireOpen("project", "folder", "list", "vault")
	s.restrict(t, s.owner, vault, true, 200, "")
	requireOpen("project", "folder", "list", "vault")

	for _, c := range []struct {
		kind, id string
		left     []string
	}{{"list", list.ID, []string{"project", "folder", "vault"}}, {"folder", inner.ID, []string{"project", "vault"}}, {"project", s.project.ID, nil}} {
		deletion := s.discard(t, s.owner, c.kind, c.id)
		requireOpen(c.left...)
		s.restore(t, s.owner, deletion, "", 204, "")
		requireOpen("project", "folder", "list", "vault")
	}
	s.purge(t, s.owner, s.discard(t, s.owner, "project", s.project.ID), 204, "")
	requireOpen()
}

func testPublicViewLifecycle(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "public-lifecycle", "PUBLIFE")
	s.newItem(t, s.list.ID, "Item", "")
	in := `"projectId":"` + s.project.ID + `","visibility":"shared"`
	v, other := s.newTab(t, s.owner, "View", in), s.newTab(t, s.owner, "Other", in)
	link := s.publishTab(t, s.owner, v, 200, "")
	// A copy is a view of its own, and personal.
	s.requireTabPublication(t, s.owner, s.copyTab(t, s.owner, v.ID, `{"name":"Copy"}`, 201, ""), "sharing may-publish", "visibility")

	apiHTTP(t, a.base, "POST", s.path("projects/"+s.project.ID+"/archive"), `{"updatedAt":"`+written(s.project.UpdatedAt)+`"}`, s.owner, 200, "")
	if view, _ := readPublicView(t, a.base, link); !slices.Equal(publicTitles(view.Items), []string{"Item"}) {
		t.Errorf("a reader gets %q of an archived project, want Item", publicTitles(view.Items))
	}
	s.publishTab(t, s.owner, other, 409, "PROJECT_ARCHIVED")
	a.allowPublic(t, false, 1)
	s.withdrawTab(t, s.owner, v, 200, "")
	a.allowPublic(t, true, 0)
	requireNoView(t, a.base, link)
}

// testPublicViewLimit sends more requests than one address may.
func testPublicViewLimit(t *testing.T) {
	addr, _, _ := startServer(t, "TRUST_PROXY=true", "PUBLIC_THROTTLE_READ=2/1m", "THROTTLE_LIMIT=1")
	for _, status := range []int{404, 404, 429} {
		res, b := send(t, "POST", "http://"+addr+"/api/v1/public/views/read", `{"token":"x"}`, "X-Forwarded-For", "203.0.113.94")
		code := "NOT_FOUND"
		if status == http.StatusTooManyRequests {
			code = "RATE_LIMITED"
		}
		expect(t, res, b, status, code)
	}
}
