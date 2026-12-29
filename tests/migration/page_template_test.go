package migration_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

// wikiTemplate is what new pages can start with.
type wikiTemplate struct {
	ID, ProjectID, Name, Description string
	UpdatedAt                        time.Time
}

// templateContent is what is on a template as one reader may know it.
type templateContent struct {
	UpdatedAt  time.Time
	Content    json.RawMessage
	References []pageReference
}

// testPageTemplates makes templates from pages, and pages from templates.
func testPageTemplates(t *testing.T) {
	store := startStorage(t)
	settings := []string{"STORAGE_WORKSPACE_QUOTA_MB=1", "STORAGE_ALLOWED_TYPES=text/plain", "STORAGE_CLEANUP_INTERVAL=1s", "PAGE_MAX_SIZE_KB=16"}
	addr, _, _ := startServer(t, append(settings, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	t.Run("changes", func(t *testing.T) { testPageTemplateChanges(t, a) })
	t.Run("refused changes", func(t *testing.T) { testRefusedPageTemplates(t, a) })
	t.Run("limit", func(t *testing.T) { testPageTemplateLimit(t, a) })
	t.Run("authority", func(t *testing.T) { testPageTemplateAuthority(t, a) })
	t.Run("copies", func(t *testing.T) { testPageCopies(t, a) })
	t.Run("files", func(t *testing.T) { testPageTemplateFiles(t, a, store) })
	t.Run("private references", func(t *testing.T) { testPageTemplateReferences(t, a) })
	t.Run("archived project", func(t *testing.T) { testArchivedPageTemplates(t, a) })
}

// onTemplate makes a request about templates. rest follows their path.
func (s team) onTemplate(t *testing.T, token, method, rest, body string, status int, code string) []byte {
	t.Helper()
	b, _ := apiHTTP(t, s.base, method, s.path("page-templates"+rest), body, token, status, code)
	return b
}

// newTemplate adds a template with members besides its name.
func (s team) newTemplate(t *testing.T, token, name, members string) wikiTemplate {
	t.Helper()
	return decoded[wikiTemplate](t, s.onTemplate(t, token, "POST", "", strings.TrimSuffix(`{"name":"`+name+`",`+members, ",")+"}", 201, ""))
}

// amendTemplate changes a template as the caller last saw it in from.
func (s team) amendTemplate(t *testing.T, token string, from wikiTemplate, changes string, status int, code string) (wikiTemplate, []byte) {
	t.Helper()
	b := s.onTemplate(t, token, "PATCH", "/"+from.ID, `{"updatedAt":"`+written(from.UpdatedAt)+`",`+changes+`}`, status, code)
	return decoded[wikiTemplate](t, b), b
}

func ofPage(p wikiPage) string           { return `"pageId":"` + p.ID + `"` }
func ofProject(p project) string         { return `"projectId":"` + p.ID + `"` }
func fromTemplate(t wikiTemplate) string { return `,"templateId":"` + t.ID + `"` }

// startAt is the query for what a page in the place can start with.
func startAt(kind, id string) string { return "?parentKind=" + kind + "&parentId=" + id }

func (s team) requirePageTemplates(t *testing.T, token, query string, want ...string) {
	t.Helper()
	names := []string{}
	for _, found := range decoded[[]wikiTemplate](t, s.onTemplate(t, token, "GET", query, "", 200, "")) {
		names = append(names, found.Name)
	}
	if !slices.Equal(names, append([]string{}, want...)) {
		t.Errorf("with %q the templates are %q, want %q", query, names, want)
	}
}

// readTemplate returns what is on a template.
func (s team) readTemplate(t *testing.T, token string, from wikiTemplate, query string) templateContent {
	t.Helper()
	return decoded[templateContent](t, s.onTemplate(t, token, "GET", "/"+from.ID+"/content"+query, "", 200, ""))
}

// requireOnTemplate compares what is on a template that the owner manages with the JSON of its blocks.
func (s team) requireOnTemplate(t *testing.T, from wikiTemplate, blocks string) {
	t.Helper()
	var got, want any
	content := s.readTemplate(t, s.owner, from, "").Content
	if err := json.Unmarshal(content, &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"type":"doc","content":[`+blocks+`]}`), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the template has %s, want the blocks %s", content, blocks)
	}
}

func testPageTemplateChanges(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "templates-changing")
	ada := s.openEditor(t, a.base, s.owner, s.page)
	ada.save(t, nodes(t, words("Goal")))
	seen := a.audited(t)
	general, own := s.newTemplate(t, s.owner, "Requirements", `"description":"For features",`+ofPage(s.page)), s.newTemplate(t, s.owner, "Blank", ofProject(s.project))
	if general.ProjectID != "" || general.Name != "Requirements" || general.Description != "For features" || own.ProjectID != s.project.ID || own.Description != "" {
		t.Errorf("created %+v and %+v, want one of the workspace and one of the project", general, own)
	}
	s.requireOnTemplate(t, general, words("Goal"))
	if got := compact(t, string(s.readTemplate(t, s.owner, own, "").Content)); got != `{"type":"doc"}` {
		t.Errorf("the empty template has %s", got)
	}

	// The template keeps what it copied.
	ada.save(t, nodes(t, words("Later")))
	s.requireOnTemplate(t, general, words("Goal"))
	renamed, _ := s.amendTemplate(t, s.owner, general, `"name":"Needs"`, 200, "")
	if renamed.Name != "Needs" || renamed.Description != "For features" || !renamed.UpdatedAt.After(general.UpdatedAt) {
		t.Errorf("changed to %+v, want Needs with a later time", renamed)
	}
	s.requireOnTemplate(t, general, words("Goal"))
	s.amendTemplate(t, s.owner, general, `"name":"Late"`, 409, "PAGE_TEMPLATE_CHANGED")
	renamed, _ = s.amendTemplate(t, s.owner, renamed, ofPage(s.page), 200, "")
	s.requireOnTemplate(t, general, words("Goal")+","+words("Later"))
	table := `{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","attrs":{"colwidth":[120]},"content":[` + words("Cell") + `]}]}]}`
	renamed, _ = s.amendTemplate(t, s.owner, renamed, `"description":"","content":{"type":"doc","content":[`+table+`]}`, 200, "")
	s.requireOnTemplate(t, general, table)
	if renamed.Description != "" || renamed.Name != "Needs" {
		t.Errorf("changed to %+v, want Needs without a description", renamed)
	}
	s.requireContent(t, s.page, 2, "Goal\nLater")
	s.requirePageTemplates(t, s.owner, "", "Blank", "Needs")
	s.onTemplate(t, s.owner, "DELETE", "/"+own.ID, "", 204, "")
	s.onTemplate(t, s.owner, "DELETE", "/"+own.ID, "", 404, "NOT_FOUND")
	s.amendTemplate(t, s.owner, own, `"name":"Gone"`, 404, "NOT_FOUND")
	s.onTemplate(t, s.owner, "GET", "/"+own.ID+"/content", "", 404, "NOT_FOUND")
	s.requirePageTemplates(t, s.owner, "", "Needs")

	target := " " + s.w.ID + " "
	requireAudit(t, a, seen, "page_template.create", "success"+target+`{"name": "Requirements", "page_id": "`+s.page.ID+`", "template_id": "`+general.ID+`"}`,
		"success"+target+`{"name": "Blank", "project_id": "`+s.project.ID+`", "template_id": "`+own.ID+`"}`)
	requireAudit(t, a, seen, "page_template.update", "success"+target+`{"name": "Needs", "template_id": "`+general.ID+`"}`,
		"failure PAGE_TEMPLATE_CHANGED"+target+`{"name": "Late", "template_id": "`+general.ID+`"}`,
		"success"+target+`{"page_id": "`+s.page.ID+`", "template_id": "`+general.ID+`", "content_changed": true}`,
		"success"+target+`{"template_id": "`+general.ID+`", "content_changed": true, "description_changed": true}`,
		"failure NOT_FOUND"+target+`{"name": "Gone", "template_id": "`+own.ID+`"}`)
	requireAudit(t, a, seen, "page_template.delete", "success"+target+`{"name": "Blank", "template_id": "`+own.ID+`"}`,
		"failure NOT_FOUND"+target+`{"template_id": "`+own.ID+`"}`)
}

func testRefusedPageTemplates(t *testing.T, a identityAdmin) {
	s, other := a.newPageTeam(t, "templates-refusing"), a.newPageTeam(t, "templates-refusing-other")
	next, _ := s.team.project(t, s.owner, "NEXT", "", 201, "")
	hidden := s.newPage(t, s.member, "Hidden", inProject(s.project)+`,"visibility":"private"`)
	general, foreign := s.newTemplate(t, s.owner, "General", ""), s.newTemplate(t, s.owner, "Next", ofProject(next))
	away := other.newTemplate(t, other.owner, "Away", "")
	kept := words("Kept")
	general, _ = s.amendTemplate(t, s.owner, general, `"content":{"type":"doc","content":[`+kept+`]}`, 200, "")
	for _, c := range []struct{ name, members, field string }{
		{"a page that the manager cannot open", ofPage(hidden), "pageId"},
		{"a page of another workspace", ofPage(other.page), "pageId"},
		{"no page", ofPage(wikiPage{ID: unknownID}), "pageId"},
		{"a wrong page", `"pageId":"here"`, "pageId"},
		{"a long name", `"name":"` + strings.Repeat("n", 101) + `"`, "name"},
		{"a long description", `"description":"` + strings.Repeat("d", 2001) + `"`, "description"},
	} {
		t.Run(c.name, func(t *testing.T) {
			body := `{` + c.members + `}`
			if c.field != "name" {
				body = `{"name":"Refused",` + c.members + `}`
			}
			requireField(t, s.onTemplate(t, s.owner, "POST", "", body, 400, "VALIDATION_FAILED"), c.field)
			_, b := s.amendTemplate(t, s.owner, general, c.members, 400, "VALIDATION_FAILED")
			requireField(t, b, c.field)
		})
	}
	for name, content := range map[string]string{
		"an unknown node":       `"content":{"type":"doc","content":[{"type":"script"}]}`,
		"no document":           `"content":{"type":"paragraph"}`,
		"another object":        `"content":{"content":"text"}`,
		"a mention with a name": `"content":{"type":"doc","content":[` + inLine(`{"type":"mention","attrs":{"id":"`+unknownID+`","label":"Ada"}}`) + `]}`,
		"more than a page has":  `"content":{"type":"doc","content":[` + words(strings.Repeat("x", 17000)) + `]}`,
		"a page and a content":  `"content":{"type":"doc"},` + ofPage(s.page),
	} {
		t.Run(name, func(t *testing.T) {
			_, b := s.amendTemplate(t, s.owner, general, content, 400, "VALIDATION_FAILED")
			requireField(t, b, "content")
		})
	}
	s.onTemplate(t, s.owner, "POST", "", `{"name":"Unknown","projectId":"`+unknownID+`"}`, 404, "NOT_FOUND")
	s.onTemplate(t, s.owner, "POST", "", `{"name":"Elsewhere",`+ofProject(other.project)+`}`, 404, "NOT_FOUND")
	s.amendTemplate(t, s.owner, away, `"name":"Mine"`, 404, "NOT_FOUND")
	s.requirePageTemplates(t, s.owner, "", "General", "Next")
	s.requireOnTemplate(t, general, kept)

	// A page takes only what its place offers.
	for _, id := range []string{foreign.ID, away.ID, unknownID} {
		_, b := s.write(t, s.owner, "Refused", inProject(s.project)+`,"templateId":"`+id+`"`, 400, "VALIDATION_FAILED")
		requireField(t, b, "templateId")
	}
	s.requirePageTree(t, s.owner, "WRITE: Plan")
}

func testPageTemplateLimit(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "templates-many")
	for i := range 100 {
		s.newTemplate(t, s.owner, fmt.Sprintf("Template %d", i), "")
	}
	requireField(t, s.onTemplate(t, s.owner, "POST", "", `{"name":"One more"}`, 400, "VALIDATION_FAILED"), "name")
	// Each project has room of its own.
	s.newTemplate(t, s.owner, "Of the project", ofProject(s.project))
}

func testPageTemplateAuthority(t *testing.T, a identityAdmin) {
	s, other := a.newPageTeam(t, "templates-authority"), a.newTeam(t, "templates-authority-other")
	secluded, _ := s.team.project(t, s.owner, "SECLUDED", `"visibility":"private"`, 201, "")
	general, own := s.newTemplate(t, s.owner, "General", ""), s.newTemplate(t, s.owner, "Own", ofProject(s.project))
	hidden := s.newTemplate(t, s.owner, "Hidden", ofProject(secluded))
	guestID, guest := s.team.member(t, "templates-guest", s.roles(t)["Guest"])
	_, updater := s.team.member(t, "templates-updater", s.role(t, "Updater", all("folder.view", "workspace.update")...))
	leaderID, leader := s.team.member(t, "templates-leader", s.roles(t)["Guest"])
	s.assign(t, s.project.ID, leaderID, s.role(t, "Leader", all("folder.view", "project.update")...))

	here := startAt("project", s.project.ID)
	s.requirePageTemplates(t, s.member, here, "General", "Own")
	s.requirePageTemplates(t, s.owner, startAt("project", strings.ToUpper(secluded.ID)), "General", "Hidden")
	s.requirePageTemplates(t, s.member, startAt("page", s.page.ID), "General", "Own")
	s.requirePageTemplates(t, s.owner, "", "General", "Hidden", "Own")
	s.requirePageTemplates(t, updater, "", "General")
	s.requirePageTemplates(t, leader, "", "Own")
	s.requirePageTemplates(t, s.member, "")
	s.onTemplate(t, guest, "GET", here, "", 403, "AUTH_FORBIDDEN")
	for _, query := range []string{startAt("project", secluded.ID), startAt("folder", s.project.ID), "?parentKind=project", "?parentId=" + s.project.ID} {
		requireField(t, s.onTemplate(t, s.member, "GET", query, "", 400, "VALIDATION_FAILED"), "parentId")
	}
	// Whoever is selected to edit a page can start one below it, without any role there.
	s.share(t, s.owner, s.page, "restricted", []string{selecting(guestID, "page.edit")}, 200, "")
	s.requirePageTemplates(t, guest, startAt("page", s.page.ID), "General", "Own")
	s.newPage(t, guest, "By a guest", inPage(s.page)+fromTemplate(own))

	// What the list lacks cannot be read either.
	s.readTemplate(t, s.member, own, here)
	s.onTemplate(t, s.member, "GET", "/"+own.ID+"/content", "", 404, "NOT_FOUND")
	s.onTemplate(t, s.member, "GET", "/"+hidden.ID+"/content"+here, "", 404, "NOT_FOUND")
	s.onTemplate(t, guest, "GET", "/"+own.ID+"/content"+here, "", 403, "AUTH_FORBIDDEN")
	s.readTemplate(t, leader, own, "")
	s.onTemplate(t, leader, "GET", "/"+general.ID+"/content", "", 404, "NOT_FOUND")

	// Changes need workspace.update, or project.update in the project.
	for _, token := range []string{s.member, guest, leader} {
		s.onTemplate(t, token, "POST", "", `{"name":"No"}`, 403, "AUTH_FORBIDDEN")
		s.amendTemplate(t, token, general, `"name":"No"`, 403, "AUTH_FORBIDDEN")
		s.onTemplate(t, token, "DELETE", "/"+general.ID, "", 403, "AUTH_FORBIDDEN")
		s.amendTemplate(t, token, hidden, `"name":"No"`, 404, "NOT_FOUND")
	}
	for _, token := range []string{s.member, updater} {
		s.onTemplate(t, token, "POST", "", `{"name":"No",`+ofProject(s.project)+`}`, 403, "AUTH_FORBIDDEN")
		s.amendTemplate(t, token, own, `"name":"No"`, 403, "AUTH_FORBIDDEN")
		s.onTemplate(t, token, "DELETE", "/"+own.ID, "", 403, "AUTH_FORBIDDEN")
	}
	for _, c := range []struct {
		token, code string
		status      int
	}{{other.owner, "NOT_FOUND", 404}, {a.token, "AUTH_FORBIDDEN", 403}, {"", "AUTH_UNAUTHENTICATED", 401}} {
		s.onTemplate(t, c.token, "GET", "", "", c.status, c.code)
		s.onTemplate(t, c.token, "POST", "", `{"name":"No"}`, c.status, c.code)
		s.onTemplate(t, c.token, "GET", "/"+general.ID+"/content", "", c.status, c.code)
	}
	s.requirePageTemplates(t, s.owner, "", "General", "Hidden", "Own")
	s.amendTemplate(t, updater, general, `"name":"Renamed"`, 200, "")
	s.amendTemplate(t, leader, own, `"name":"Led"`, 200, "")
	s.requirePageTemplates(t, s.owner, "", "Hidden", "Led", "Renamed")
}

func testPageCopies(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "templates-copying")
	next, _ := s.team.project(t, s.owner, "NEXT", "", 201, "")
	s.openEditor(t, a.base, s.owner, s.page).save(t, nodes(t, words("Goal")+","+words("Scope")))
	for _, c := range []struct {
		name, members string
		second        project
	}{{"workspace", ofPage(s.page), next}, {"project", ofPage(s.page) + "," + ofProject(s.project), s.project}} {
		t.Run(c.name, func(t *testing.T) {
			from := s.newTemplate(t, s.owner, "Requirements of the "+c.name, c.members)
			seen := a.audited(t)
			first := s.newPage(t, s.member, "First", inProject(s.project)+fromTemplate(from))
			requireAudit(t, a, seen, "page.create", "success "+s.w.ID+` {"page_id": "`+first.ID+`", "parent_id": "`+s.project.ID+`", "project_id": "`+s.project.ID+
				`", "visibility": "inherited", "parent_kind": "project", "template_id": "`+from.ID+`"}`)
			second := s.newPage(t, s.member, "Second", inProject(c.second)+`,"visibility":"private"`+fromTemplate(from))
			if first.Title != "First" || first.may() != everyPageRight || second.Visibility != "private" {
				t.Errorf("created %+v and %+v", first, second)
			}
			s.requireContent(t, first, 1, "Goal\nScope")

			// Two editors of the copies never meet.
			ada, bo := s.openEditor(t, a.base, s.member, first), s.openEditor(t, a.base, s.member, second)
			ada.save(t, typed(0, 4, " apart"))
			bo.save(t, nodes(t, words("Only here")))
			s.requireContent(t, first, 2, "Goal apart\nScope")
			if got := s.contentOf(t, s.member, second); got.Text != "Goal\nScope\nOnly here" || got.Revision != 2 {
				t.Errorf("the second copy has %q at revision %d", got.Text, got.Revision)
			}
			s.requireContent(t, s.page, 1, "Goal\nScope")
			s.requireOnTemplate(t, from, words("Goal")+","+words("Scope"))

			// Neither do later changes of the template reach them, nor its end.
			s.amendTemplate(t, s.owner, from, `"content":{"type":"doc","content":[`+words("New")+`]}`, 200, "")
			s.requireContent(t, first, 2, "Goal apart\nScope")
			s.requireContent(t, s.newPage(t, s.owner, "Third", inProject(s.project)+fromTemplate(from)), 1, "New")
			s.onTemplate(t, s.owner, "DELETE", "/"+from.ID, "", 204, "")
			s.requireContent(t, first, 2, "Goal apart\nScope")
			s.awaitFound(t, s.owner, "apart", "First")
			s.purge(t, s.owner, s.discard(t, s.member, "page", first.ID), 204, "")
		})
	}
}

// attachmentIn returns the ID of the only file to which a content refers.
func attachmentIn(t *testing.T, content json.RawMessage) string {
	t.Helper()
	_, after, _ := strings.Cut(string(content), `"attachmentId":"`)
	id, _, found := strings.Cut(strings.ReplaceAll(after, " ", ""), `"`)
	if !found || strings.Contains(after, "attachmentId") {
		t.Fatalf("%s refers to no file or to several", content)
	}
	return id
}

func testPageTemplateFiles(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newPageTeam(t, "templates-files")
	file := s.attachToPage(t, s.owner, s.page, "map.txt", "a map")
	s.attachToPage(t, s.owner, s.page, "unused.txt", "never shown")
	key := a.state.PageObjectKey(t, file.ID)
	s.openEditor(t, a.base, s.owner, s.page).save(t, nodes(t, media("image", file.ID)))
	from := s.newTemplate(t, s.owner, "With a map", ofPage(s.page))
	here := startAt("project", s.project.ID)

	// The template and each copy have attachments of their own, which share the bytes.
	content := s.readTemplate(t, s.member, from, here)
	if got := described(content.References); !slices.Equal(got, []string{"attachment map.txt text/plain 5"}) {
		t.Errorf("the template refers to %q, want the map", got)
	}
	inTemplate := attachmentIn(t, content.Content)
	place := `{"parentKind":"project","parentId":"` + s.project.ID + `"}`
	download := func(token, id, body string, status int, code string) []byte {
		t.Helper()
		return s.onTemplate(t, token, "POST", "/"+from.ID+"/attachments/"+id+"/download-link", body, status, code)
	}
	if got := bytesAt(t, decoded[struct{ URL string }](t, download(s.member, inTemplate, place, 200, "")).URL); got != "a map" {
		t.Errorf("the file of the template has %q", got)
	}
	download(s.owner, inTemplate, "{}", 200, "")
	download(s.member, inTemplate, "{}", 404, "NOT_FOUND")
	download(s.owner, file.ID, "{}", 404, "NOT_FOUND")
	_, guest := s.team.member(t, "templates-files-guest", s.roles(t)["Guest"])
	download(guest, inTemplate, place, 403, "AUTH_FORBIDDEN")

	first, second := s.newPage(t, s.member, "First", inProject(s.project)+fromTemplate(from)), s.newPage(t, s.member, "Second", inProject(s.project)+fromTemplate(from))
	ids := []string{file.ID, inTemplate, attachmentIn(t, s.contentOf(t, s.owner, first).Content), attachmentIn(t, s.contentOf(t, s.owner, second).Content)}
	if slices.Sort(ids); len(slices.Compact(ids)) != 4 {
		t.Errorf("the attachments are %q, want one for the page, the template and each copy", ids)
	}
	s.requirePageFiles(t, s.member, first, 1048560, "map.txt")

	// The copies outlive what they came from, and the bytes the last copy alone.
	s.purge(t, s.owner, s.discard(t, s.owner, "page", s.page.ID), 204, "")
	support.Poll(t, reclaimLimit, "the room of the other file", func() bool {
		return decoded[attachments](t, s.onFile(t, s.owner, "GET", first, "", "", 200, "")).Limits.AvailableBytes == 1048571
	})
	requireBytes(t, store, key, "a map")
	third := s.newPage(t, s.member, "Third", inProject(s.project)+fromTemplate(from))
	s.requirePageFile(t, s.owner, third, attachmentIn(t, s.contentOf(t, s.owner, third).Content), "a map")
	kept, _ := s.amendTemplate(t, s.owner, from, `"content":{"type":"doc","content":[`+media("file", inTemplate)+`]}`, 200, "")
	download(s.owner, inTemplate, "{}", 200, "")
	s.amendTemplate(t, s.owner, kept, `"content":{"type":"doc"}`, 200, "")
	download(s.owner, inTemplate, "{}", 404, "NOT_FOUND")
	s.requirePageFile(t, s.owner, first, attachmentIn(t, s.contentOf(t, s.owner, first).Content), "a map")
	s.onTemplate(t, s.owner, "DELETE", "/"+from.ID, "", 204, "")
	for _, p := range []wikiPage{first, third} {
		s.purge(t, s.owner, s.discard(t, s.member, "page", p.ID), 204, "")
	}
	requireBytes(t, store, key, "a map")
	s.requirePageFile(t, s.owner, second, attachmentIn(t, s.contentOf(t, s.owner, second).Content), "a map")
	s.purge(t, s.owner, s.discard(t, s.member, "page", second.ID), 204, "")
	awaitGone(t, store, key)
}

// testPageTemplateReferences makes a template from a page that refers to what its maker may not see.
func testPageTemplateReferences(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "templates-private")
	leaderID, leader := s.team.member(t, "templates-private-leader", s.roles(t)["Member"])
	s.assign(t, s.project.ID, leaderID, s.roles(t)["Admin"])
	secret := s.newPage(t, s.owner, "Secret", inProject(s.project)+`,"visibility":"private"`)
	foreign := s.attachToPage(t, s.owner, secret, "secret.txt", "hidden")
	s.openEditor(t, a.base, s.owner, s.page).save(t, nodes(t, inLine(refer("mention", leaderID), refer("pageReference", secret.ID))+`,`+media("file", foreign.ID)))
	from := s.newTemplate(t, leader, "From a leader", ofPage(s.page)+","+ofProject(s.project))
	copied := s.newPage(t, leader, "Copy", inProject(s.project)+fromTemplate(from))
	unseen := []string{"user templates-private-leader", "page -", "attachment -"}
	b := s.onTemplate(t, leader, "GET", "/"+from.ID+"/content", "", 200, "")
	if got := described(decoded[templateContent](t, b).References); !slices.Equal(got, unseen) || strings.Contains(string(b), "ecret") {
		t.Errorf("the template tells its maker %s", b)
	}
	s.requireReferences(t, leader, copied, unseen...)
	s.requirePageFiles(t, leader, copied, 1048570)
	s.onFile(t, leader, "POST", copied, "/"+foreign.ID+"/download-link", "", 404, "NOT_FOUND")
	// Whoever may see the page still finds it there, but the file belongs to another one.
	s.requireReferences(t, s.owner, copied, "user templates-private-leader", "page Secret", "attachment -")
}

func testArchivedPageTemplates(t *testing.T, a identityAdmin) {
	s := a.newPageTeam(t, "templates-shelving")
	general, own := s.newTemplate(t, s.owner, "General", ""), s.newTemplate(t, s.owner, "Own", ofProject(s.project))
	aside := s.archive(t, s.owner, s.refreshed(t, s.project), true, 200, "")
	s.onTemplate(t, s.owner, "POST", "", `{"name":"No",`+ofProject(s.project)+`}`, 409, "PROJECT_ARCHIVED")
	s.amendTemplate(t, s.owner, own, `"name":"No"`, 409, "PROJECT_ARCHIVED")
	s.onTemplate(t, s.owner, "DELETE", "/"+own.ID, "", 409, "PROJECT_ARCHIVED")
	s.write(t, s.owner, "No", inProject(s.project)+fromTemplate(general), 409, "PROJECT_ARCHIVED")
	s.requirePageTemplates(t, s.owner, "", "General", "Own")
	s.newTemplate(t, s.owner, "From the archive", ofPage(s.page))
	s.archive(t, s.owner, aside, false, 200, "")
	s.amendTemplate(t, s.owner, own, `"name":"Yes"`, 200, "")

	deletion := s.discard(t, s.owner, "project", s.project.ID)
	s.requirePageTemplates(t, s.owner, "", "From the archive", "General")
	s.amendTemplate(t, s.owner, own, `"name":"No"`, 404, "NOT_FOUND")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requirePageTemplates(t, s.owner, "", "From the archive", "General", "Yes")
	s.purge(t, s.owner, s.discard(t, s.owner, "project", s.project.ID), 204, "")
	s.requirePageTemplates(t, s.owner, "", "From the archive", "General")
}
