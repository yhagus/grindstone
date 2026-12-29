package editor_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"grindstone/tests/support"
)

// person is a user of a workspace with a session.
type person struct {
	support.Client
	id, email    string
	refreshToken string
}

// signIn opens another session of the person at the API.
func (p person) signIn(t *testing.T, base string) person {
	t.Helper()
	var login struct{ AccessToken, RefreshToken string }
	support.Client{Base: base}.Call(t, "POST", "auth/login", map[string]string{"email": p.email, "password": memberPassword}, 200, &login)
	p.Client, p.refreshToken = support.Client{Base: base, Token: login.AccessToken}, login.RefreshToken
	return p
}

// workspace has a project where Ada, its owner, and Bo, a Member, write pages that Cy, a Guest, reads.
type workspace struct {
	path        string
	projectID   string
	ada, bo, cy person
	// roles are the IDs by name.
	roles map[string]string
}

// newWorkspace creates the workspace and its people at the address slug, all through the API.
func newWorkspace(t *testing.T, base, slug string) workspace {
	t.Helper()
	administrator := support.SignIn(t, base, adminEmail, adminPassword)
	register := func(name string) person {
		p := person{email: name + "-" + slug + "@acme.internal"}
		var created struct{ ID string }
		administrator.Call(t, "POST", "users", map[string]any{"email": p.email, "name": name, "password": memberPassword, "emailVerified": true, "roleIds": []string{}}, 201, &created)
		p.id = created.ID
		return p.signIn(t, base)
	}
	w := workspace{ada: register("Ada"), bo: register("Bo"), cy: register("Cy"), roles: map[string]string{}}
	var created struct{ ID string }
	administrator.Call(t, "POST", "workspaces", map[string]any{"name": slug, "slug": slug, "ownerEmail": w.ada.email}, 201, &created)
	id := created.ID
	w.path = "workspaces/" + id

	var roles struct{ Items []struct{ ID, Name string } }
	w.ada.Call(t, "GET", w.path+"/roles?limit=100", nil, 200, &roles)
	for _, role := range roles.Items {
		w.roles[role.Name] = role.ID
	}
	for _, invited := range []struct {
		person
		role string
	}{{w.bo, "Member"}, {w.cy, "Guest"}} {
		w.ada.Call(t, "POST", w.path+"/invitations", map[string]any{"email": invited.email,
			"assignments": []map[string]any{{"scopeId": id, "roleIds": []string{w.roles[invited.role]}}}}, 201, &created)
		invited.Call(t, "POST", "workspace-invitations/"+created.ID+"/accept", nil, 200, nil)
	}
	w.ada.Call(t, "POST", w.path+"/projects", map[string]any{"name": "Atlas", "identifier": "ATL"}, 201, &created)
	w.projectID = created.ID
	return w
}

// changeRole gives Bo the role to in place of from, in the whole workspace.
func (w workspace) changeRole(t *testing.T, from, to string) {
	t.Helper()
	w.ada.Call(t, "PUT", w.path+"/scopes/"+w.path[len("workspaces/"):]+"/assignments/"+w.bo.id,
		map[string]any{"roleIds": []string{w.roles[to]}, "expectedRoleIds": []string{w.roles[from]}}, 200, nil)
}

// page is one of the workspace, by its path below /api/v1/.
type page struct {
	workspace
	path string
}

func (w workspace) newPage(t *testing.T, title string) page {
	t.Helper()
	var created struct{ ID string }
	w.ada.Call(t, "POST", w.path+"/pages", map[string]string{"title": title, "parentKind": "project", "parentId": w.projectID}, 201, &created)
	return page{workspace: w, path: w.path + "/pages/" + created.ID}
}

func (p page) id() string { return p.path[len(p.workspace.path+"/pages/"):] }

// content is what the API answers about the content of a page.
type content struct {
	Revision int
	Content  any
	Text     string
}

func (p page) read(t *testing.T) content {
	t.Helper()
	var c content
	p.ada.Call(t, "GET", p.path+"/content", nil, 200, &c)
	return c
}

// requireStored compares what the API has with the revision and the text.
func (p page) requireStored(t *testing.T, revision int, text string) {
	t.Helper()
	if got := p.read(t); got.Revision != revision || got.Text != text {
		t.Errorf("the API has the text %q at revision %d, want %q at %d", got.Text, got.Revision, text, revision)
	}
}

// document is the content of a page with these blocks, written in JSON.
func document(t *testing.T, blocks string) any {
	t.Helper()
	return parsed(t, `{"type":"doc","content":[`+blocks+`]}`)
}

func parsed(t *testing.T, written string) any {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(written), &value); err != nil {
		t.Fatalf("%v in %s", err, written)
	}
	return value
}

func requireSame(t *testing.T, who string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s has\n%s, want\n%s", who, written(t, got), written(t, want))
	}
}

func written(t *testing.T, value any) string {
	t.Helper()
	b, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
