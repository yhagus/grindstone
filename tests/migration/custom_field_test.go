package migration_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// customField is a custom field of a workspace as its members see it.
type customField struct {
	ID, Key, Name, Description, Type string
	Config                           fieldConfig
	CreatedAt, UpdatedAt             time.Time
}

type fieldConfig struct {
	Options            []fieldOption
	Currency, Min, Max string
	Decimals           *int
}

type fieldOption struct{ ID, Name, Color string }

// option returns the ID of the option with this name.
func (f customField) option(t *testing.T, name string) string {
	t.Helper()
	for _, o := range f.Config.Options {
		if o.Name == name {
			return o.ID
		}
	}
	t.Fatalf("no option %s in %+v", name, f)
	return ""
}

// testCustomFields defines custom fields on a server of its own.
func testCustomFields(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("every type", func(t *testing.T) { testFieldTypes(t, a) })
	t.Run("editing", func(t *testing.T) { testFieldEdits(t, a) })
	t.Run("options", func(t *testing.T) { testFieldOptions(t, a) })
	t.Run("refused definitions", func(t *testing.T) { testRefusedFields(t, a) })
	t.Run("the most fields", func(t *testing.T) { testFieldLimit(t, a) })
	t.Run("deletion", func(t *testing.T) { testFieldDeletion(t, a) })
	t.Run("grants of a deleted field", func(t *testing.T) { testDeletedFieldGrants(t, a) })
	t.Run("the currency of a default", func(t *testing.T) { testFieldCurrency(t, a) })
	t.Run("who may use the operations", func(t *testing.T) { testFieldAuthority(t, a) })
	t.Run("their page as a favorite", func(t *testing.T) { testFavoriteCustomFields(t, a) })
	t.Run("races", func(t *testing.T) { testFieldRaces(t, a) })
}

// define asks for a new custom field as the owner of token. body is the whole request.
func (s team) define(t *testing.T, token, body string, status int, code string) (customField, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("custom-fields"), body, token, status, code)
	return decoded[customField](t, b), b
}

// field adds a custom field as the owner. config is its JSON, or empty for none.
func (s team) field(t *testing.T, key, name, kind, config string) customField {
	t.Helper()
	if config == "" {
		config = "{}"
	}
	f, _ := s.define(t, s.owner, `{"key":"`+key+`","name":"`+name+`","type":"`+kind+`","config":`+config+`}`, 201, "")
	return f
}

// redefine asks for changes, written as JSON members, of the field that the owner of
// token last saw in from.
func (s team) redefine(t *testing.T, token string, from customField, changes string, status int, code string) (customField, []byte) {
	t.Helper()
	body := `{"updatedAt":"` + written(from.UpdatedAt) + `",` + changes + `}`
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("custom-fields/"+from.ID), body, token, status, code)
	return decoded[customField](t, b), b
}

func (s team) undefine(t *testing.T, token, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path("custom-fields/"+id), "", token, status, code)
}

func (s team) customFields(t *testing.T, token string) []customField {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("custom-fields"), "", token, 200, "")
	return decoded[[]customField](t, b)
}

// requireCustomFields requires these fields in this order, in the list and alone.
func (s team) requireCustomFields(t *testing.T, want ...customField) {
	t.Helper()
	if got := s.customFields(t, s.owner); len(got) != len(want) || len(want) > 0 && !reflect.DeepEqual(got, want) {
		t.Errorf("fields = %+v, want %+v", got, want)
	}
	for _, f := range want {
		b, _ := apiHTTP(t, s.base, "GET", s.path("custom-fields/"+f.ID), "", s.owner, 200, "")
		if got := decoded[customField](t, b); !reflect.DeepEqual(got, f) {
			t.Errorf("the field is %+v, want %+v", got, f)
		}
	}
}

func testFieldTypes(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-typing")
	two := 2
	kinds := []struct {
		kind, config string
		want         fieldConfig
	}{
		{"text", "", fieldConfig{}},
		{"long_text", "", fieldConfig{}},
		{"url", "", fieldConfig{}},
		{"email", "", fieldConfig{}},
		{"number", `{"decimals":2,"min":"-01.50","max":"10"}`, fieldConfig{Decimals: &two, Min: "-1.5", Max: "10"}},
		{"currency", `{"currency":"IDR","min":"0"}`, fieldConfig{Currency: "IDR", Min: "0"}},
		{"percentage", `{"max":"100"}`, fieldConfig{Max: "100"}},
		{"date", "", fieldConfig{}},
		{"date_time", "", fieldConfig{}},
		{"checkbox", "", fieldConfig{}},
		{"select", `{"options":[{"name":" Staging ","color":"#0091ff"},{"name":"Production","color":"#e5484d"}]}`,
			fieldConfig{Options: []fieldOption{{"", "Staging", "#0091ff"}, {"", "Production", "#e5484d"}}}},
		{"multi_select", `{"options":[{"name":"iOS","color":"#0091ff"}]}`, fieldConfig{Options: []fieldOption{{"", "iOS", "#0091ff"}}}},
		{"user", "", fieldConfig{}},
		{"users", "", fieldConfig{}},
		{"work_items", "", fieldConfig{}},
	}
	seen := a.audited(t)
	var created []customField
	var audited []string
	for i, k := range kinds {
		name := fmt.Sprintf("Field %02d", i)
		f := s.field(t, "a_"+k.kind, name, k.kind, k.config)
		created = append(created, f)
		audited = append(audited, "success "+s.w.ID+` {"key": "a_`+k.kind+`", "name": "`+name+`", "type": "`+k.kind+`", "field_id": "`+f.ID+`"}`)
		bare := f
		bare.Config.Options = nil
		for _, o := range f.Config.Options {
			if o.ID == "" {
				t.Errorf("an option of %+v has no ID", f)
			}
			bare.Config.Options = append(bare.Config.Options, fieldOption{"", o.Name, o.Color})
		}
		want := customField{ID: f.ID, Key: "a_" + k.kind, Name: name, Type: k.kind, Config: k.want, CreatedAt: f.CreatedAt, UpdatedAt: f.UpdatedAt}
		if !reflect.DeepEqual(bare, want) || f.ID == "" || f.CreatedAt.IsZero() || f.UpdatedAt.IsZero() {
			t.Errorf("created %+v, want %+v with an ID and dates", bare, want)
		}
	}
	s.requireCustomFields(t, created...)
	requireAudit(t, a, seen, "custom_field.create", audited...)
}

func testFieldEdits(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "field-editing"), a.newTeam(t, "field-editing-elsewhere")
	seen := a.audited(t)
	team, _ := s.define(t, s.owner, `{"key":"team","name":" Team ","description":" Who does it ","type":"text"}`, 201, "")
	if team.Name != "Team" || team.Description != "Who does it" {
		t.Errorf("created %+v, want the name and the description without spaces around them", team)
	}
	effort := s.field(t, "effort", "Effort", "number", `{"min":"1"}`)
	// Two fields can share a name, and workspaces a key.
	s.define(t, s.owner, `{"key":"team","name":"Squad","type":"date"}`, 409, "CUSTOM_FIELD_KEY_TAKEN")
	theirs := other.field(t, "team", "Team", "date", "")
	changed, _ := s.redefine(t, s.owner, effort, `"name":"Zeal","description":"In days","config":{"decimals":1}`, 200, "")
	one, want := 1, effort
	want.Name, want.Description, want.Config, want.UpdatedAt = "Zeal", "In days", fieldConfig{Options: []fieldOption{}, Decimals: &one}, changed.UpdatedAt
	if !reflect.DeepEqual(changed, want) || !changed.UpdatedAt.After(effort.UpdatedAt) {
		t.Errorf("changed to %+v, want %+v with a later update", changed, want)
	}
	// By name.
	s.requireCustomFields(t, team, changed)
	s.redefine(t, s.owner, effort, `"name":"Late"`, 409, "CUSTOM_FIELD_CHANGED")
	s.redefine(t, s.owner, theirs, `"name":"Foreign"`, 404, "NOT_FOUND")
	for _, member := range []string{"key", "type"} {
		_, b := s.redefine(t, s.owner, changed, `"`+member+`":"date"`, 400, "VALIDATION_FAILED")
		requireFields(t, b, member)
	}
	_, b := s.redefine(t, s.owner, changed, `"config":{"currency":"IDR"}`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "config.currency")
	s.requireCustomFields(t, team, changed)
	id := `"field_id": "` + effort.ID + `"`
	requireAudit(t, a, seen, "custom_field.update",
		"success "+s.w.ID+` {"name": "Zeal", `+id+`, "config_changed": true, "description_changed": true}`,
		"failure CUSTOM_FIELD_CHANGED "+s.w.ID+` {"name": "Late", `+id+`}`,
		"failure NOT_FOUND "+s.w.ID+` {"name": "Foreign", "field_id": "`+theirs.ID+`"}`,
		"failure INVALID_FIELD_CURRENCY "+s.w.ID+` {`+id+`, "config_changed": true}`)
}

func testFieldOptions(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-choosing")
	f := s.field(t, "environment", "Environment", "select", `{"options":[{"name":"Staging","color":"#0091ff"},{"name":"Production","color":"#e5484d"}]}`)
	staging, production := f.option(t, "Staging"), f.option(t, "Production")
	// Another name, color and place keep the ID, also when it is written in capitals.
	changed, _ := s.redefine(t, s.owner, f, `"config":{"options":[{"name":"Testing","color":"#000000"},{"id":"`+strings.ToUpper(production)+`","name":"Live","color":"#111111"},{"id":"`+staging+`","name":"Production","color":"#0091ff"}]}`, 200, "")
	want := []fieldOption{{changed.option(t, "Testing"), "Testing", "#000000"}, {production, "Live", "#111111"}, {staging, "Production", "#0091ff"}}
	if !slices.Equal(changed.Config.Options, want) || want[0].ID == staging || want[0].ID == production {
		t.Errorf("options = %+v, want %+v", changed.Config.Options, want)
	}
	left, _ := s.redefine(t, s.owner, changed, `"config":{"options":[{"id":"`+staging+`","name":"Production","color":"#0091ff"}]}`, 200, "")
	for name, c := range map[string]struct{ config, field string }{
		"a removed option":   {`{"options":[{"id":"` + production + `","name":"Live","color":"#111111"}]}`, "config.options.0.id"},
		"one twice":          {`{"options":[{"id":"` + staging + `","name":"A","color":"#111111"},{"id":"` + staging + `","name":"B","color":"#111111"}]}`, "config.options.1.id"},
		"a name twice":       {`{"options":[{"name":"A","color":"#111111"},{"name":"A","color":"#111111"}]}`, "config.options.1.name"},
		"no option":          {`{"options":[]}`, "config.options"},
		"an unknown member":  {`{"options":[{"name":"A","color":"#111111","icon":"flag"}]}`, "config.options.0.icon"},
		"a color by name":    {`{"options":[{"name":"A","color":"blue"}]}`, "config.options.0.color"},
		"a name of nothing":  {`{"options":[{"name":" ","color":"#111111"}]}`, "config.options.0.name"},
		"an ID of no option": {`{"options":[{"id":"live","name":"A","color":"#111111"}]}`, "config.options.0.id"},
	} {
		t.Run(name, func(t *testing.T) {
			_, b := s.redefine(t, s.owner, left, `"config":`+c.config, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.field)
		})
	}
	s.requireCustomFields(t, left)
}

func testRefusedFields(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-refusing")
	many := make([]string, 101)
	for i := range many {
		many[i] = fmt.Sprintf(`{"name":"Option %d","color":"#111111"}`, i)
	}
	define := func(key, name, kind, config string) string {
		return `{"key":"` + key + `","name":"` + name + `","type":"` + kind + `","config":` + config + `}`
	}
	for _, c := range []struct {
		name, body string
		fields     []string
	}{
		{"nothing", `{}`, []string{"key", "name", "type"}},
		{"a key in capitals", define("Team", "Team", "text", "{}"), []string{"key"}},
		{"a key from a digit on", define("1st", "Team", "text", "{}"), []string{"key"}},
		{"a long key", define(strings.Repeat("k", 65), "Team", "text", "{}"), []string{"key"}},
		{"the key of the title", define("title", "Team", "text", "{}"), []string{"key"}},
		{"the key of the review link", define("review_link", "Team", "url", "{}"), []string{"key"}},
		{"the key of the list", define("list", "Team", "text", "{}"), []string{"key"}},
		{"the key of the cycles", define("cycles", "Team", "text", "{}"), []string{"key"}},
		{"the key of the modules", define("modules", "Team", "text", "{}"), []string{"key"}},
		{"the key of the estimate", define("estimate", "Team", "number", "{}"), []string{"key"}},
		{"the key of the due date", define("due_date", "Team", "date", "{}"), []string{"key"}},
		// An item shows something under each of these already.
		{"the key of the status", define("status", "Team", "text", "{}"), []string{"key"}},
		{"the key of the project", define("project", "Team", "text", "{}"), []string{"key"}},
		{"the key of the key", define("key", "Team", "text", "{}"), []string{"key"}},
		{"the key of the parent", define("parent", "Team", "text", "{}"), []string{"key"}},
		{"the key of the sub-items", define("sub_items", "Team", "text", "{}"), []string{"key"}},
		{"the key of the relationships", define("relationships", "Team", "text", "{}"), []string{"key"}},
		{"the key of the creator", define("created_by", "Team", "text", "{}"), []string{"key"}},
		{"the key of the creation", define("created_at", "Team", "text", "{}"), []string{"key"}},
		{"the key of the update", define("updated_at", "Team", "text", "{}"), []string{"key"}},
		{"the key of the archiving", define("archived_at", "Team", "text", "{}"), []string{"key"}},
		{"a long name", define("team", strings.Repeat("ä", 101), "text", "{}"), []string{"name"}},
		{"an unknown type", define("team", "Team", "formula", "{}"), []string{"type"}},
		{"an unknown member", define("team", "Team", "text", `{"length":3}`), []string{"config.length"}},
		{"options of a text", define("team", "Team", "text", `{"options":[`+many[0]+`]}`), []string{"config.options"}},
		{"everything for a checkbox", define("team", "Team", "checkbox", `{"options":[`+many[0]+`],"currency":"IDR","decimals":0,"min":"1","max":"2"}`),
			[]string{"config.currency", "config.decimals", "config.max", "config.min", "config.options"}},
		{"limits of a date", define("team", "Team", "date", `{"min":"1","max":"2"}`), []string{"config.max", "config.min"}},
		{"a select without options", define("team", "Team", "select", "{}"), []string{"config.options"}},
		{"too many options", define("team", "Team", "multi_select", `{"options":[`+strings.Join(many, ",")+`]}`), []string{"config.options"}},
		{"no currency", define("team", "Team", "currency", "{}"), []string{"config.currency"}},
		{"an unknown currency", define("team", "Team", "currency", `{"currency":"QQQ"}`), []string{"config.currency"}},
		{"a currency in small letters", define("team", "Team", "currency", `{"currency":"idr"}`), []string{"config.currency"}},
		{"a currency of a number", define("team", "Team", "number", `{"currency":"IDR"}`), []string{"config.currency"}},
		{"too many decimals", define("team", "Team", "number", `{"decimals":7}`), []string{"config.decimals"}},
		{"a limit in words", define("team", "Team", "number", `{"min":"one"}`), []string{"config.min"}},
		{"a limit finer than the decimals", define("team", "Team", "number", `{"decimals":0,"max":"1.5"}`), []string{"config.max"}},
		{"limits the wrong way round", define("team", "Team", "number", `{"min":"10","max":"9"}`), []string{"config.max"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, b := s.define(t, s.owner, c.body, 400, "VALIDATION_FAILED")
			requireFields(t, b, c.fields...)
		})
	}
	s.requireCustomFields(t)
}

func testFieldLimit(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-limiting")
	for i := range 200 {
		s.field(t, fmt.Sprintf("field_%d", i), "Field", "text", "")
	}
	_, b := s.define(t, s.owner, `{"key":"one_more","name":"One more","type":"text"}`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "name")
}

func testFieldDeletion(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "field-deleting"), a.newTeam(t, "field-deleting-elsewhere")
	gone, theirs, seen := s.field(t, "gone", "Gone", "text", ""), other.field(t, "gone", "Gone", "text", ""), a.audited(t)
	kept := s.field(t, "kept", "Kept", "text", "")
	s.undefine(t, s.owner, strings.ToUpper(gone.ID), 204, "")
	s.undefine(t, s.owner, gone.ID, 404, "NOT_FOUND")
	s.undefine(t, s.owner, theirs.ID, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.path("custom-fields/"+gone.ID), "", s.owner, 404, "NOT_FOUND")
	s.redefine(t, s.owner, gone, `"name":"Back"`, 404, "NOT_FOUND")
	s.requireCustomFields(t, kept)
	other.requireCustomFields(t, theirs)
	requireAudit(t, a, seen, "custom_field.delete",
		"success "+s.w.ID+` {"key": "gone", "field_id": "`+gone.ID+`"}`,
		"failure NOT_FOUND "+s.w.ID+` {"field_id": "`+gone.ID+`"}`,
		"failure NOT_FOUND "+s.w.ID+` {"field_id": "`+theirs.ID+`"}`)
	// The key is free again.
	s.field(t, "gone", "Gone", "date", "")
}

// testDeletedFieldGrants ends the grants for the key of a deleted field, so that a later
// field with that key starts without any.
func testDeletedFieldGrants(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "field-revoking"), a.newTeam(t, "field-revoking-elsewhere")
	gone := s.field(t, "gone", "Gone", "text", "")
	s.field(t, "kept", "Kept", "text", "")
	lasting := []roleGrant{grant("edit_field", "ALL", "kept"), grant("view_field", "ALL", "title"), grant("view_field", "ASSIGNED_TO_ME", "")}
	both := s.role(t, "Both", append(slices.Clone(lasting), grant("edit_field", "CREATED_BY_ME", "gone"), grant("view_field", "ALL", "gone"))...)
	untouched := s.role(t, "Untouched", lasting...)
	theirs := other.role(t, "Theirs", grant("view_field", "ALL", "gone"))
	seen := a.audited(t)
	s.undefine(t, s.owner, gone.ID, 204, "")
	after := s.roles(t)
	requireGrants(t, after["Both"], lasting)
	if !after["Both"].UpdatedAt.After(both.UpdatedAt) {
		t.Error("the role that lost grants has its former revision, want a later one")
	}
	s.requireRole(t, untouched)
	other.requireRole(t, theirs)
	of := func(permission, condition string) string {
		return `{"target": "gone", "role_id": "` + both.ID + `", "condition": "` + condition + `", "permission": "` + permission + `"}`
	}
	requireAudit(t, a, seen, "custom_field.delete", "success "+s.w.ID+` {"key": "gone", "grants": [`+of("work_item.edit_field", "CREATED_BY_ME")+`, `+of("work_item.view_field", "ALL")+
		`], "field_id": "`+gone.ID+`"}`)
	s.field(t, "gone", "Gone", "date", "")
	requireGrants(t, s.roles(t)["Both"], lasting)
}

// testFieldCurrency keeps the currency of an amount that is stored.
func testFieldCurrency(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-currency")
	p, _ := s.project(t, s.owner, "MONEY", "", 201, "")
	budget := s.field(t, "budget", "Budget", "currency", `{"currency":"IDR"}`)
	s.enable(t, "projects/"+p.ID, activation(budget, true, false, ""))
	budget, _ = s.redefine(t, s.owner, budget, `"config":{"currency":"EUR"}`, 200, "")
	s.enable(t, "projects/"+p.ID, activation(budget, true, false, `"5"`))
	s.redefine(t, s.owner, budget, `"config":{"currency":"IDR"}`, 409, "CUSTOM_FIELD_IN_USE")
	budget, _ = s.redefine(t, s.owner, budget, `"config":{"currency":"EUR","max":"5"}`, 200, "")
	s.enable(t, "projects/"+p.ID, activation(budget, true, false, ""))
	s.redefine(t, s.owner, budget, `"config":{"currency":"IDR"}`, 200, "")
}

func testFieldAuthority(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "field-permitting"), a.newTeam(t, "field-permitting-elsewhere")
	f := s.field(t, "team", "Team", "text", "")
	attempt := func(t *testing.T, token string, status int, code string) {
		t.Helper()
		s.define(t, token, `{"key":"refused","name":"Refused","type":"text"}`, status, code)
		s.redefine(t, token, f, `"name":"Refused"`, status, code)
		s.undefine(t, token, f.ID, status, code)
	}
	read := func(t *testing.T, token string, status int, code string) {
		t.Helper()
		apiHTTP(t, a.base, "GET", s.path("custom-fields"), "", token, status, code)
		apiHTTP(t, a.base, "GET", s.path("custom-fields/"+f.ID), "", token, status, code)
	}
	// A definition says nothing about values, so every member may read it.
	_, configurer := s.member(t, "field-configurer", s.role(t, "Configurer", all("work_item.configure", "workflow.manage", "project.update")...))
	_, blank := s.member(t, "field-blank")
	for _, token := range []string{configurer, blank} {
		attempt(t, token, 403, "AUTH_FORBIDDEN")
		read(t, token, 200, "")
	}
	attempt(t, other.owner, 404, "NOT_FOUND")
	read(t, other.owner, 404, "NOT_FOUND")
	attempt(t, "", 401, "AUTH_UNAUTHENTICATED")
	attempt(t, a.token, 403, "AUTH_FORBIDDEN")
	s.undefine(t, s.owner, "team", 400, "BAD_REQUEST")
	s.requireCustomFields(t, f)

	_, manager := s.member(t, "field-manager", s.role(t, "Field manager", all("field.manage")...))
	added, _ := s.define(t, manager, `{"key":"added","name":"Added","type":"text"}`, 201, "")
	s.redefine(t, manager, added, `"name":"Renamed"`, 200, "")
	s.undefine(t, manager, added.ID, 204, "")
}

func testFieldRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "field-racing")
	creating := sent{"POST", "custom-fields", `{"key":"contested","name":"Contested","type":"text"}`}
	if got := s.race(t, [2]sent{creating, creating}); got != [2]int{201, 409} {
		t.Errorf("creations of a key = %v, want 201 and 409", got)
	}
	f := s.customFields(t, s.owner)[0]
	editing := func(name string) sent {
		return sent{"PATCH", "custom-fields/" + f.ID, `{"updatedAt":"` + written(f.UpdatedAt) + `","name":"` + name + `"}`}
	}
	if got := s.race(t, [2]sent{editing("First"), editing("Second")}); got != [2]int{200, 409} {
		t.Errorf("edits from one state = %v, want 200 and 409", got)
	}
	if got := s.customFields(t, s.owner)[0].Name; got != "First" {
		t.Errorf("the name is %q, want that of the first edit", got)
	}
}

// testFavoriteCustomFields keeps the page of the definitions among the favorites of those
// who may change them, and of nobody else.
func testFavoriteCustomFields(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "favorite-fields")
	pins := pinAll(pin("destination", "custom-fields"))
	id, token := s.member(t, "favorite-fields-member")
	a.refuse(t, token, s.w.ID, pins)
	s.assign(t, s.w.ID, id, s.role(t, "Only fields", all("field.manage")...))
	apiHTTP(t, a.base, "PATCH", navigationPath(s.w.ID), pins, token, 200, "")
}
