package migration_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// fieldConfiguration is which custom fields the work items of a project or list have, as
// its reader sees it.
type fieldConfiguration struct {
	Revision string
	Fields   []struct {
		Field                 customField
		Source                string
		IsEnabled, IsRequired bool
		DefaultValue          any
	}
}

// lines describes each field in order as its key and source, with "off", "required" and
// the JSON of the default where they apply.
func (c fieldConfiguration) lines(t *testing.T) []string {
	t.Helper()
	lines := []string{}
	for _, f := range c.Fields {
		line := f.Field.Key + " " + f.Source
		if !f.IsEnabled {
			line += " off"
		}
		if f.IsRequired {
			line += " required"
		}
		if f.DefaultValue != nil {
			value, err := json.Marshal(f.DefaultValue)
			if err != nil {
				t.Fatal(err)
			}
			line += " " + string(value)
		}
		lines = append(lines, line)
	}
	return lines
}

// activation writes one entry of a configuration. value is the JSON of its default, or
// empty to leave it out.
func activation(f customField, enabled, required bool, value string) string {
	entry := fmt.Sprintf(`{"fieldId":"%s","isEnabled":%t,"isRequired":%t`, f.ID, enabled, required)
	if value != "" {
		entry += `,"defaultValue":` + value
	}
	return entry + "}"
}

// testFieldActivations enables custom fields in projects and lists on a server of its own.
func testFieldActivations(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("one list of two", func(t *testing.T) { testFieldsOfOneList(t, a) })
	t.Run("a list over its project", func(t *testing.T) { testFieldsOfProject(t, a) })
	t.Run("defaults", func(t *testing.T) { testFieldDefaults(t, a) })
	t.Run("refused defaults", func(t *testing.T) { testRefusedDefaults(t, a) })
	t.Run("people as defaults", func(t *testing.T) { testPeopleAsDefaults(t, a) })
	t.Run("refused changes", func(t *testing.T) { testRefusedActivations(t, a) })
	t.Run("hidden fields", func(t *testing.T) { testHiddenActivations(t, a) })
	t.Run("fields in use", func(t *testing.T) { testFieldsInUse(t, a) })
	t.Run("who may use the operations", func(t *testing.T) { testActivationAuthority(t, a) })
	t.Run("an archived project", func(t *testing.T) { testArchivedFields(t, a) })
	t.Run("races", func(t *testing.T) { testActivationRaces(t, a) })
}

// fieldsOf returns the fields at place, such as "lists/<ID>", as the owner of token.
func (s team) fieldsOf(t *testing.T, token, place string) fieldConfiguration {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path(place+"/fields"), "", token, 200, "")
	return decoded[fieldConfiguration](t, b)
}

// activate asks for entries as the only ones of place, as the owner of token, who last
// saw that revision.
func (s team) activate(t *testing.T, token, place, revision string, entries []string, status int, code string) (fieldConfiguration, []byte) {
	t.Helper()
	body := `{"revision":"` + revision + `","fields":[` + strings.Join(entries, ",") + `]}`
	b, _ := apiHTTP(t, s.base, "PUT", s.path(place+"/fields"), body, token, status, code)
	return decoded[fieldConfiguration](t, b), b
}

// enable makes entries the only ones of place as the owner.
func (s team) enable(t *testing.T, place string, entries ...string) fieldConfiguration {
	t.Helper()
	c, _ := s.activate(t, s.owner, place, s.fieldsOf(t, s.owner, place).Revision, entries, 200, "")
	return c
}

// requireFieldsOf requires what fieldConfiguration.lines writes for place.
func (s team) requireFieldsOf(t *testing.T, token, place string, want ...string) {
	t.Helper()
	if got := s.fieldsOf(t, token, place).lines(t); !slices.Equal(got, want) {
		t.Errorf("%s has %q, want %q", place, got, want)
	}
}

func testFieldsOfOneList(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-listing")
	p, _ := s.project(t, s.owner, "ATLAS", "", 201, "")
	list, other := "lists/"+s.list(t, p, "Release", "").ID, "lists/"+s.list(t, p, "Ideas", "").ID
	reviewerID, _ := s.member(t, "field-listing-reviewer", s.roles(t)["Member"])
	environment := s.field(t, "environment", "Environment", "select", `{"options":[{"name":"Staging","color":"#0091ff"}]}`)
	reviewer := s.field(t, "reviewer", "Reviewer", "user", "")
	before, seen := s.fieldsOf(t, s.owner, list), a.audited(t)
	if before.Revision == "" || before.Fields == nil || len(before.Fields) != 0 {
		t.Errorf("a new list has %+v, want a revision and an empty list", before)
	}
	saved := s.enable(t, list, activation(environment, true, true, ""), activation(reviewer, true, false, `"`+reviewerID+`"`))
	want := []string{"environment list required", `reviewer list "` + reviewerID + `"`}
	if got := saved.lines(t); !slices.Equal(got, want) || saved.Revision == before.Revision {
		t.Errorf("enabled %q with the revision %s, want %q with another one than %s", got, saved.Revision, want, before.Revision)
	}
	if got := saved.Fields[0].Field; got.ID != environment.ID || !slices.Equal(got.Config.Options, environment.Config.Options) || got.Name != "Environment" {
		t.Errorf("the first field is %+v, want the definition %+v", got, environment)
	}
	s.requireFieldsOf(t, s.owner, list, want...)
	if got := s.fieldsOf(t, s.owner, list).Revision; got != saved.Revision {
		t.Errorf("the revision is %s after a reload, want %s", got, saved.Revision)
	}
	s.requireFieldsOf(t, s.owner, other)
	s.requireFieldsOf(t, s.owner, "projects/"+p.ID)
	requireAudit(t, a, seen, "list.fields_update",
		"success "+s.w.ID+` {"fields": [{"field_id": "`+environment.ID+`", "is_enabled": true, "has_default": false, "is_required": true}, {"field_id": "`+
			reviewer.ID+`", "is_enabled": true, "has_default": true, "is_required": false}], "list_id": "`+strings.TrimPrefix(list, "lists/")+`", "project_id": "`+p.ID+`"}`)
}

func testFieldsOfProject(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-inheriting")
	p, _ := s.project(t, s.owner, "ATLAS", "", 201, "")
	folder := s.folder(t, p, "Folder", "")
	project, list, other := "projects/"+p.ID, "lists/"+s.list(t, p, "Release", folder.ID).ID, "lists/"+s.list(t, p, "Ideas", "").ID
	one, two, three := s.field(t, "one", "One", "text", ""), s.field(t, "two", "Two", "text", ""), s.field(t, "three", "Three", "text", "")
	seen := a.audited(t)
	s.enable(t, project, activation(two, true, true, `"ours"`), activation(one, true, false, ""))
	s.requireFieldsOf(t, s.owner, list, `two project required "ours"`, "one project")
	// What the list decides wins for that field alone and keeps its place.
	s.enable(t, list, activation(three, true, false, ""), activation(two, false, false, ""))
	s.requireFieldsOf(t, s.owner, list, "two list off", "one project", "three list")
	s.requireFieldsOf(t, s.owner, other, `two project required "ours"`, "one project")
	s.requireFieldsOf(t, s.owner, project, `two project required "ours"`, "one project")
	// A change of the project reaches the fields that the list leaves to it, and a change
	// of the list starts from both.
	stale := s.fieldsOf(t, s.owner, list).Revision
	s.enable(t, project, activation(two, true, false, ""), activation(one, false, true, `"later"`))
	s.requireFieldsOf(t, s.owner, list, "two list off", `one project off required "later"`, "three list")
	s.activate(t, s.owner, list, stale, nil, 409, "FIELD_CONFIGURATION_CHANGED")
	s.enable(t, list)
	s.requireFieldsOf(t, s.owner, list, "two project", `one project off required "later"`)
	s.enable(t, project)
	s.requireFieldsOf(t, s.owner, list)
	entry := func(f customField, enabled, required, value bool) string {
		return fmt.Sprintf(`{"field_id": "%s", "is_enabled": %t, "has_default": %t, "is_required": %t}`, f.ID, enabled, value, required)
	}
	requireAudit(t, a, seen, "project.fields_update",
		"success "+s.w.ID+` {"fields": [`+entry(two, true, true, true)+", "+entry(one, true, false, false)+`], "project_id": "`+p.ID+`"}`,
		"success "+s.w.ID+` {"fields": [`+entry(two, true, false, false)+", "+entry(one, false, true, true)+`], "project_id": "`+p.ID+`"}`,
		"success "+s.w.ID+` {"fields": [], "project_id": "`+p.ID+`"}`)
}

// everyField adds a field of each type except work_items, by the name of the type.
func (s team) everyField(t *testing.T) map[string]customField {
	t.Helper()
	fields := map[string]customField{}
	for kind, config := range map[string]string{
		"text": "", "long_text": "", "url": "", "email": "", "percentage": "", "date": "", "date_time": "", "checkbox": "", "user": "", "users": "",
		"number":       `{"decimals":2,"min":"-5","max":"1000"}`,
		"currency":     `{"currency":"IDR","decimals":0}`,
		"select":       `{"options":[{"name":"One","color":"#111111"},{"name":"Two","color":"#222222"}]}`,
		"multi_select": `{"options":[{"name":"One","color":"#111111"},{"name":"Two","color":"#222222"}]}`,
	} {
		fields[kind] = s.field(t, "a_"+kind, kind, kind, config)
	}
	return fields
}

func testFieldDefaults(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-defaulting")
	p, _ := s.project(t, s.owner, "ATLAS", "", 201, "")
	fields, place := s.everyField(t), "projects/"+p.ID
	ownerID := s.w.OwnerID
	one, two := fields["multi_select"].option(t, "One"), fields["multi_select"].option(t, "Two")
	single := fields["select"].option(t, "Two")
	for _, c := range []struct{ kind, sent, stored string }{
		{"text", `" As it is "`, `" As it is "`},
		{"text", `"` + strings.Repeat("ä", 1000) + `"`, `"` + strings.Repeat("ä", 1000) + `"`},
		{"text", `"  "`, ""},
		{"text", `null`, ""},
		{"long_text", `"One\nTwo"`, `"One\nTwo"`},
		{"long_text", `"` + strings.Repeat("ä", 50000) + `"`, `"` + strings.Repeat("ä", 50000) + `"`},
		{"url", `"https://example.test/a?b=c"`, `"https://example.test/a?b=c"`},
		{"email", `"someone@example.test"`, `"someone@example.test"`},
		{"number", `"0012.50"`, `"12.5"`},
		{"number", `"-5"`, `"-5"`},
		{"number", `"-0.00"`, `"0"`},
		{"number", `"1000"`, `"1000"`},
		{"currency", `"123456789012345"`, `"123456789012345"`},
		{"percentage", `"33.333333"`, `"33.333333"`},
		{"date", `"2028-02-29"`, `"2028-02-29"`},
		{"date_time", `"2026-03-01T01:30:00+07:00"`, `"2026-02-28T18:30:00Z"`},
		{"date_time", `"2026-03-01T01:30:00.123456789Z"`, `"2026-03-01T01:30:00.123456Z"`},
		{"checkbox", `true`, `true`},
		{"checkbox", `false`, `false`},
		{"select", `"` + strings.ToUpper(single) + `"`, `"` + single + `"`},
		{"multi_select", `["` + two + `","` + strings.ToUpper(one) + `"]`, `["` + two + `","` + one + `"]`},
		{"multi_select", `[]`, ""},
		{"user", `"` + strings.ToUpper(ownerID) + `"`, `"` + ownerID + `"`},
		{"users", `["` + ownerID + `"]`, `["` + ownerID + `"]`},
	} {
		s.enable(t, place, activation(fields[c.kind], true, false, c.sent))
		s.requireFieldsOf(t, s.owner, place, strings.TrimSpace("a_"+c.kind+" project "+c.stored))
	}
}

func testRefusedDefaults(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-doubting")
	p, _ := s.project(t, s.owner, "ATLAS", "", 201, "")
	fields, place := s.everyField(t), "projects/"+p.ID
	fields["work_items"] = s.field(t, "a_work_items", "Related", "work_items", "")
	kept := s.enable(t, place, activation(fields["text"], true, false, `"Kept"`))
	first := s.field(t, "first", "First", "text", "")
	option, foreign := fields["multi_select"].option(t, "One"), fields["select"].option(t, "One")
	ids := make([]string, 51)
	for i := range ids {
		ids[i] = fmt.Sprintf(`"01930000-0000-7000-8000-%012d"`, i)
	}
	refused := map[string][]string{
		"text":         {`1`, `true`, `["a"]`, `{"a":"b"}`, `"` + strings.Repeat("a", 1001) + `"`, `"a\u0000b"`},
		"long_text":    {`1`, `"` + strings.Repeat("a", 50001) + `"`},
		"url":          {`""`, `"example.test"`, `"ftp://example.test"`, `"javascript:alert(1)"`, `"https://"`, `"https://example.test/` + strings.Repeat("a", 2048) + `"`},
		"email":        {`"someone"`, `"Someone <someone@example.test>"`, `"a@b.test, c@d.test"`},
		"number":       {`12`, `"twelve"`, `"1e3"`, `"+1"`, `" 1"`, `"1.234"`, `"-5.01"`, `"1000.01"`, `"NaN"`, `""`},
		"currency":     {`"1.5"`, `"1234567890123456"`, `"IDR 1"`},
		"percentage":   {`"33.3333333"`, `"5%"`},
		"date":         {`"2026-02-29"`, `"2026-2-1"`, `"2026-02-01T00:00:00Z"`, `"0000-01-01"`},
		"date_time":    {`"2026-02-01"`, `"2026-02-01T00:00:00"`, `"2026-13-01T00:00:00Z"`, `"9999-12-31T23:59:59-07:00"`},
		"checkbox":     {`"true"`, `1`, `[]`},
		"select":       {`"` + unknownID + `"`, `"` + option + `"`, `"One"`, `["` + foreign + `"]`},
		"multi_select": {`"` + option + `"`, `["` + option + `","` + unknownID + `"]`, `["` + option + `","` + option + `"]`, `[1]`, `["` + foreign + `"]`, `[null]`},
		"user":         {`"` + unknownID + `"`, `"owner"`, `["` + s.w.OwnerID + `"]`},
		"users":        {`["` + s.w.OwnerID + `","` + unknownID + `"]`, `"` + s.w.OwnerID + `"`, `[` + strings.Join(ids, ",") + `]`, `["` + s.w.OwnerID + `","` + s.w.OwnerID + `"]`},
		// Nothing can be referred to before there are work items.
		"work_items": {`["` + unknownID + `"]`, `"` + unknownID + `"`},
	}
	for kind, values := range refused {
		for _, value := range values {
			_, b := s.activate(t, s.owner, place, kept.Revision, []string{activation(first, true, false, ""), activation(fields[kind], true, false, value)}, 400, "VALIDATION_FAILED")
			requireFields(t, b, "fields.1.defaultValue")
		}
	}
	s.requireFieldsOf(t, s.owner, place, `a_text project "Kept"`)
	if got := s.fieldsOf(t, s.owner, place).Revision; got != kept.Revision {
		t.Errorf("the revision is %s after the refusals, want %s", got, kept.Revision)
	}
}

func testPeopleAsDefaults(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-assigning")
	p, _ := s.project(t, s.owner, "ATLAS", "", 201, "")
	secret := s.folder(t, p, "Secret", "")
	place, inside := "projects/"+p.ID, "lists/"+s.list(t, p, "Inside", secret.ID).ID
	reviewer := s.field(t, "reviewer", "Reviewer", "user", "")
	team := s.field(t, "team", "Team", "users", "")
	memberID, _ := s.member(t, "field-assigning-member", s.roles(t)["Member"])
	// Whoever would view the item once it is theirs can be assigned.
	narrow := s.role(t, "Narrow", all("folder.view")...)
	s.storeGrants(t, narrow, grant("view", "ASSIGNED_TO_ME", ""))
	narrowID, _ := s.member(t, "field-assigning-narrow", narrow)
	creators := s.role(t, "Creators", all("folder.view")...)
	s.storeGrants(t, creators, grant("view", "CREATED_BY_ME", ""))
	creatorID, _ := s.member(t, "field-assigning-creator", creators)
	blankID, _ := s.member(t, "field-assigning-blank")
	strangerID := a.create(t, "field-assigning-stranger").ID
	from := s.fieldsOf(t, s.owner, place).Revision
	for name, id := range map[string]string{"creator": creatorID, "blank": blankID, "stranger": strangerID} {
		_, b := s.activate(t, s.owner, place, from, []string{activation(reviewer, true, false, `"`+id+`"`)}, 400, "VALIDATION_FAILED")
		requireFields(t, b, "fields.0.defaultValue")
		_, b = s.activate(t, s.owner, place, from, []string{activation(team, true, false, `["`+memberID+`","`+id+`"]`)}, 400, "VALIDATION_FAILED")
		if requireFields(t, b, "fields.0.defaultValue"); t.Failed() {
			t.Fatalf("the %s was no reason to refuse", name)
		}
	}
	s.enable(t, place, activation(reviewer, true, true, `"`+memberID+`"`), activation(team, true, false, `["`+narrowID+`","`+memberID+`"]`))
	complete := []string{`reviewer project required "` + memberID + `"`, `team project ["` + narrowID + `","` + memberID + `"]`}
	s.requireFieldsOf(t, s.owner, place, complete...)
	s.requireFieldsOf(t, s.owner, inside, complete...)

	// A default that somebody could not have any more is left out, and returns with them.
	without := []string{"reviewer project required", "team project"}
	s.state.SetIdentityEnabled(t, memberID, "staff", false)
	s.requireFieldsOf(t, s.owner, place, without...)
	s.state.SetIdentityEnabled(t, memberID, "staff", true)
	s.requireFieldsOf(t, s.owner, place, complete...)
	// It depends on the place: only the owner reaches the restricted folder.
	s.restrict(t, s.owner, secret, true, 200, "")
	s.requireFieldsOf(t, s.owner, place, complete...)
	s.requireFieldsOf(t, s.owner, inside, without...)
	_, b := s.activate(t, s.owner, inside, s.fieldsOf(t, s.owner, inside).Revision, []string{activation(reviewer, true, false, `"`+memberID+`"`)}, 400, "VALIDATION_FAILED")
	requireFields(t, b, "fields.0.defaultValue")
}

func testRefusedActivations(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "field-disabling"), a.newTeam(t, "field-disabling-elsewhere")
	p, _ := s.project(t, s.owner, "ATLAS", "", 201, "")
	place := "projects/" + p.ID
	text, foreign := s.field(t, "text", "Text", "text", ""), other.field(t, "text", "Text", "text", "")
	kept := s.enable(t, place, activation(text, true, false, ""))
	send := func(members string) []byte {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "PUT", s.path(place+"/fields"), "{"+members+"}", s.owner, 400, "VALIDATION_FAILED")
		return b
	}
	revision := `"revision":"` + kept.Revision + `"`
	requireFields(t, send(""), "fields", "revision")
	// Leaving them out must not remove those that are there.
	requireFields(t, send(revision), "fields")
	requireFields(t, send(`"revision":"","fields":[]`), "revision")
	requireFields(t, send(revision+`,"fields":[{"fieldId":"`+text.ID+`","isRequired":true}]`), "fields")
	requireFields(t, send(revision+`,"fields":[`+activation(text, true, true, "")+","+activation(text, false, true, "")+`]`), "fields")
	requireFields(t, send(revision+`,"fields":[{"fieldId":"`+text.ID+`","isEnabled":true,"isRequired":true,"isHidden":true}]`), "fields.0.isHidden")
	for _, id := range []string{foreign.ID, unknownID} {
		requireFields(t, send(revision+`,"fields":[`+activation(text, true, true, "")+","+activation(customField{ID: id}, true, true, "")+`]`), "fields.1.fieldId")
	}
	s.requireFieldsOf(t, s.owner, place, "text project")
	s.activate(t, s.owner, place, strings.Repeat("0", 64), nil, 409, "FIELD_CONFIGURATION_CHANGED")
	s.requireFieldsOf(t, s.owner, place, "text project")
}

// testHiddenActivations lets people configure fields who may not view all of them.
func testHiddenActivations(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-hiding")
	p, _ := s.project(t, s.owner, "ATLAS", "", 201, "")
	other, _ := s.project(t, s.owner, "OTHER", "", 201, "")
	project, list := "projects/"+p.ID, "lists/"+s.list(t, other, "Release", "").ID
	one, salary, two := s.field(t, "one", "One", "text", ""), s.field(t, "salary", "Salary", "number", ""), s.field(t, "two", "Two", "text", "")
	entries := []string{activation(one, true, false, ""), activation(salary, true, true, `"4321"`), activation(two, true, false, "")}
	s.enable(t, project, entries...)
	s.enable(t, list, entries...)
	lead := s.role(t, "Lead", all("folder.view", "project.update", "list.update")...)
	s.storeGrants(t, lead, grant("view_field", "ALL", "one"), grant("view_field", "ALL", "two"), grant("view_field", "CREATED_BY_ME", "salary"))
	_, leading := s.member(t, "field-hiding-lead", lead)
	_, managing := s.member(t, "field-hiding-manager", s.role(t, "Manager", all("folder.view", "field.manage")...))
	for place, source := range map[string]string{project: "project", list: "list"} {
		complete := []string{"one " + source, "salary " + source + ` required "4321"`, "two " + source}
		s.requireFieldsOf(t, s.owner, place, complete...)
		s.requireFieldsOf(t, managing, place, complete...)
		b, _ := apiHTTP(t, a.base, "GET", s.path(place+"/fields"), "", leading, 200, "")
		seen := decoded[fieldConfiguration](t, b)
		if got := seen.lines(t); !slices.Equal(got, []string{"one " + source, "two " + source}) || strings.Contains(string(b), "alary") || strings.Contains(string(b), "4321") {
			t.Errorf("the lead reads %s, want the two others alone", b)
		}
		// Naming it says no more than naming a field that does not exist.
		_, refused := s.activate(t, leading, place, seen.Revision, []string{activation(salary, true, false, "")}, 400, "VALIDATION_FAILED")
		_, unknown := s.activate(t, leading, place, seen.Revision, []string{activation(customField{ID: unknownID}, true, false, "")}, 400, "VALIDATION_FAILED")
		if requireFields(t, refused, "fields.0.fieldId"); string(refused) != string(unknown) {
			t.Errorf("the refusal is %s, want %s", refused, unknown)
		}
		// Replacing the others neither removes nor shows it.
		after, b := s.activate(t, leading, place, seen.Revision, []string{activation(two, true, false, ""), activation(one, true, true, "")}, 200, "")
		if got := after.lines(t); !slices.Equal(got, []string{"two " + source, "one " + source + " required"}) || strings.Contains(string(b), "alary") {
			t.Errorf("the lead gets %s, want the two others alone", b)
		}
		s.requireFieldsOf(t, s.owner, place, "two "+source, "salary "+source+` required "4321"`, "one "+source+" required")
	}
}

func testFieldsInUse(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-using")
	p, _ := s.project(t, s.owner, "ATLAS", "", 201, "")
	release := s.list(t, p, "Release", "")
	project, list := "projects/"+p.ID, "lists/"+release.ID
	environment := s.field(t, "environment", "Environment", "select", `{"options":[{"name":"Staging","color":"#0091ff"},{"name":"Live","color":"#0091ff"}]}`)
	effort := s.field(t, "effort", "Effort", "number", `{"decimals":2,"min":"0","max":"10"}`)
	staging, live := environment.option(t, "Staging"), environment.option(t, "Live")
	s.enable(t, project, activation(environment, true, false, `"`+staging+`"`))
	// Also what is disabled has a default that may count again.
	s.enable(t, list, activation(effort, false, false, `"9.75"`), activation(environment, false, false, ""))
	seen := a.audited(t)
	refuse := func(t *testing.T) {
		t.Helper()
		s.redefine(t, s.owner, environment, `"config":{"options":[{"id":"`+live+`","name":"Live","color":"#0091ff"}]}`, 409, "CUSTOM_FIELD_IN_USE")
		for _, config := range []string{`{"decimals":1,"min":"0","max":"10"}`, `{"decimals":2,"min":"9.76","max":"10"}`, `{"decimals":2,"min":"0","max":"9.7"}`} {
			s.redefine(t, s.owner, effort, `"name":"Zeal","config":`+config, 409, "CUSTOM_FIELD_IN_USE")
		}
		s.undefine(t, s.owner, environment.ID, 409, "CUSTOM_FIELD_IN_USE")
		s.requireCustomFields(t, effort, environment)
	}
	refuse(t)
	requireAudit(t, a, seen, "custom_field.delete", "failure CUSTOM_FIELD_IN_USE "+s.w.ID+` {"key": "environment", "field_id": "`+environment.ID+`"}`)
	// The project can come back from the Trash.
	deletion := s.discard(t, s.owner, "project", p.ID)
	refuse(t)
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireFieldsOf(t, s.owner, list, "environment list off", `effort list off "9.75"`)

	// What nothing uses can go, and wider limits fit every value.
	environment, _ = s.redefine(t, s.owner, environment, `"config":{"options":[{"id":"`+staging+`","name":"Testing","color":"#0091ff"}]}`, 200, "")
	effort, _ = s.redefine(t, s.owner, effort, `"config":{"decimals":2,"min":"9.75","max":"9.75"}`, 200, "")
	s.requireFieldsOf(t, s.owner, project, `environment project "`+staging+`"`)
	// Only a disabled entry names it, which ends with the field.
	s.undefine(t, s.owner, effort.ID, 204, "")
	s.requireFieldsOf(t, s.owner, list, "environment list off")
	// The list that is gone for good uses nothing.
	s.enable(t, project)
	s.enable(t, list, activation(environment, true, false, `"`+staging+`"`))
	s.undefine(t, s.owner, environment.ID, 409, "CUSTOM_FIELD_IN_USE")
	s.purge(t, s.owner, s.discard(t, s.owner, "list", release.ID), 204, "")
	s.undefine(t, s.owner, environment.ID, 204, "")
}

func testActivationAuthority(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "field-enabling"), a.newTeam(t, "field-enabling-elsewhere")
	p, _ := s.project(t, s.owner, "OWN", "", 201, "")
	folder := s.folder(t, p, "Folder", "")
	project, list := "projects/"+p.ID, "lists/"+s.list(t, p, "List", folder.ID).ID
	f := s.field(t, "text", "Text", "text", "")
	attempt := func(t *testing.T, s team, token, place string, status int, code string) {
		t.Helper()
		s.activate(t, token, place, strings.Repeat("0", 64), []string{activation(f, true, false, "")}, status, code)
	}
	read := func(t *testing.T, s team, token, place string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.path(place+"/fields"), "", token, status, code)
	}
	viewer := s.role(t, "Viewer", all("folder.view")...)
	// The right over definitions is none over projects.
	_, manager := s.member(t, "field-enabling-manager", s.role(t, "Manager", all("folder.view", "field.manage")...))
	_, blank := s.member(t, "field-enabling-blank", s.role(t, "Blank", all("project.update", "list.update")...))
	for _, place := range []string{project, list} {
		attempt(t, s, manager, place, 403, "AUTH_FORBIDDEN")
		read(t, s, manager, place, 200, "")
		attempt(t, s, blank, place, 404, "NOT_FOUND")
		read(t, s, blank, place, 404, "NOT_FOUND")
		attempt(t, s, other.owner, place, 404, "NOT_FOUND")
		read(t, s, other.owner, place, 404, "NOT_FOUND")
		attempt(t, other, other.owner, place, 404, "NOT_FOUND")
		read(t, other, other.owner, place, 404, "NOT_FOUND")
		attempt(t, s, a.token, place, 403, "AUTH_FORBIDDEN")
		attempt(t, s, "", place, 401, "AUTH_UNAUTHENTICATED")
	}
	read(t, s, s.owner, "lists/"+folder.ID, 404, "NOT_FOUND")
	read(t, s, s.owner, "projects/own", 400, "BAD_REQUEST")
	read(t, s, s.owner, "lists/list", 400, "BAD_REQUEST")
	s.requireFieldsOf(t, s.owner, list)

	// Whoever may change the list in its folder needs nothing in the project.
	id, editing := s.member(t, "field-enabling-editor")
	s.assign(t, folder.ID, id, s.role(t, "Editor", all("folder.view", "list.update")...))
	read(t, s, editing, project, 404, "NOT_FOUND")
	s.activate(t, editing, list, s.fieldsOf(t, editing, list).Revision, nil, 200, "")
	leadID, leading := s.member(t, "field-enabling-lead")
	s.assign(t, p.ID, leadID, viewer, s.role(t, "Lead", all("project.update")...))
	s.activate(t, leading, project, s.fieldsOf(t, leading, project).Revision, nil, 200, "")
	attempt(t, s, leading, list, 403, "AUTH_FORBIDDEN")
}

func testArchivedFields(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-archiving")
	p, _ := s.project(t, s.owner, "OLD", "", 201, "")
	project, list := "projects/"+p.ID, "lists/"+s.list(t, p, "List", "").ID
	f := s.field(t, "text", "Text", "text", "")
	s.enable(t, project, activation(f, true, false, ""))
	s.archive(t, s.owner, p, true, 200, "")
	for _, place := range []string{project, list} {
		s.activate(t, s.owner, place, s.fieldsOf(t, s.owner, place).Revision, nil, 409, "PROJECT_ARCHIVED")
		s.requireFieldsOf(t, s.owner, place, "text project")
	}
}

func testActivationRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-colliding")
	p, _ := s.project(t, s.owner, "RACE", "", 201, "")
	place := "projects/" + p.ID
	f := s.field(t, "text", "Text", "text", "")
	enabling := func(value string) sent {
		return sent{"PUT", place + "/fields", `{"revision":"` + s.fieldsOf(t, s.owner, place).Revision + `","fields":[` + activation(f, true, false, value) + `]}`}
	}
	if got := s.race(t, [2]sent{enabling(`"First"`), enabling(`"Second"`)}); got != [2]int{200, 409} {
		t.Errorf("changes from one state = %v, want 200 and 409", got)
	}
	s.requireFieldsOf(t, s.owner, place, `text project "First"`)
	s.enable(t, place)
	if got := s.race(t, [2]sent{enabling(""), {"DELETE", "custom-fields/" + f.ID, ""}}); got != [2]int{200, 409} {
		t.Errorf("an activation and a deletion of the field = %v, want 200 and 409", got)
	}
	s.enable(t, place)
	if got := s.race(t, [2]sent{{"DELETE", "custom-fields/" + f.ID, ""}, enabling("")}); got != [2]int{204, 400} {
		t.Errorf("a deletion and an activation of the field = %v, want 204 and 400", got)
	}
}
