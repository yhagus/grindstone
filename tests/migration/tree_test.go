package migration_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// node is a folder or list as those who reach it see it.
type node struct {
	ID, Kind, ProjectID, ParentID, Name, Icon string
	Restricted                                *bool
	// WorkflowID is absent for a folder, and empty for a list that follows its project.
	WorkflowID           *string
	Permissions          []string
	Ancestors            []nodeAncestor
	CreatedAt, UpdatedAt time.Time
}

type nodeAncestor struct {
	ID, Kind         string
	PathOnly         bool
	Name, Identifier *string
}

// workspaceTree is the answer with all projects, folders and lists.
type workspaceTree struct {
	Projects []struct {
		ID, Name, Identifier string
		PathOnly             bool
		Permissions          []string
		ListCount            *int
	}
	Nodes []struct {
		ID, Kind, ProjectID, ParentID, Name string
		PathOnly                            bool
		Permissions                         []string
		ListCount                           *int
	}
}

// testTree nests, reads and moves folders and lists on a server of its own.
func testTree(t *testing.T) {
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("nesting", func(t *testing.T) { testNesting(t, a) })
	t.Run("what a member may do", func(t *testing.T) { testTreePermissions(t, a) })
	t.Run("editing", func(t *testing.T) { testNodeEdits(t, a) })
	t.Run("refused creations", func(t *testing.T) { testRefusedNodes(t, a) })
	t.Run("moves", func(t *testing.T) { testNodeMoves(t, a) })
	t.Run("order", func(t *testing.T) { testNodeOrder(t, a) })
	t.Run("refused moves", func(t *testing.T) { testRefusedMoves(t, a) })
	t.Run("paths", func(t *testing.T) { testTreePaths(t, a) })
	t.Run("access after a move", func(t *testing.T) { testMovedAccess(t, a) })
	t.Run("access lost during a move", func(t *testing.T) { testAccessLostDuringMove(t, a) })
	t.Run("order of every read", func(t *testing.T) { testLastingOrder(t, a) })
	t.Run("races", func(t *testing.T) { testTreeRaces(t, a) })
}

// add creates a folder or list as the owner of token. An empty parentID names no
// parent.
func (s team) add(t *testing.T, token, kind, projectID, name, parentID string, status int, code string) (node, []byte) {
	t.Helper()
	body := `{"name":"` + name + `"}`
	if parentID != "" {
		body = `{"name":"` + name + `","parentId":"` + parentID + `"}`
	}
	b, _ := apiHTTP(t, s.base, "POST", s.path("projects/"+projectID+"/"+kind+"s"), body, token, status, code)
	return decoded[node](t, b), b
}

func (s team) folder(t *testing.T, p project, name, parentID string) node {
	t.Helper()
	n, _ := s.add(t, s.owner, "folder", p.ID, name, parentID, 201, "")
	return n
}

func (s team) list(t *testing.T, p project, name, parentID string) node {
	t.Helper()
	n, _ := s.add(t, s.owner, "list", p.ID, name, parentID, 201, "")
	return n
}

// node reads a folder or list at its own address as the owner of token.
func (s team) node(t *testing.T, token string, n node, status int, code string) (node, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path(n.Kind+"s/"+n.ID), "", token, status, code)
	return decoded[node](t, b), b
}

// place writes where n is, from the project down, as breadcrumbs show it.
func (n node) place() string {
	names := []string{}
	for _, a := range n.Ancestors {
		name := "(" + a.Kind + ")"
		if a.Name != nil {
			name = *a.Name
		}
		names = append(names, name)
	}
	return strings.Join(append(names, n.Name), " / ")
}

// tree returns what the owner of token sees, with a line for each project,
// folder and list below its parent. A project or folder shows its number of
// lists, and only its kind in brackets when it is no more than a path.
func (s team) tree(t *testing.T, token string) []string {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("tree"), "", token, 200, "")
	tree := decoded[workspaceTree](t, b)
	line := func(name, kind string, pathOnly bool, count *int) string {
		switch {
		case pathOnly:
			return "(" + kind + ")"
		case count != nil:
			return name + " " + strconv.Itoa(*count)
		default:
			return name
		}
	}
	lines, shown := []string{}, 0
	var below func(projectID, parentID, indent string)
	below = func(projectID, parentID, indent string) {
		for _, n := range tree.Nodes {
			if n.ProjectID == projectID && n.ParentID == parentID {
				shown++
				lines = append(lines, indent+line(n.Name, n.Kind, n.PathOnly, n.ListCount))
				if n.Kind == "folder" {
					below(projectID, n.ID, indent+"  ")
				}
			}
		}
	}
	for _, p := range tree.Projects {
		lines = append(lines, line(p.Identifier, "project", p.PathOnly, p.ListCount))
		below(p.ID, "", "  ")
	}
	if shown != len(tree.Nodes) {
		t.Errorf("%d of the %d nodes hang below a project: %s", shown, len(tree.Nodes), b)
	}
	return lines
}

func (s team) requireTree(t *testing.T, token string, want ...string) {
	t.Helper()
	if got := s.tree(t, token); !slices.Equal(got, want) {
		t.Errorf("the tree is\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func testNesting(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "tree-nesting")
	p, _ := s.project(t, s.owner, "NEST", "", 201, "")
	top := s.folder(t, p, " One ", "")
	parent := top
	for _, name := range []string{"Two", "Three", "Four", "Five", "Six"} {
		parent = s.folder(t, p, name, parent.ID)
	}
	deep := s.list(t, p, "Deep", parent.ID)
	s.list(t, p, "Middle", parent.Ancestors[3].ID)
	s.list(t, p, "Root", "")
	s.requireTree(t, s.owner,
		"NEST 4",
		"  General",
		"  One 2",
		"    Two 2",
		"      Three 2",
		"        Four 1",
		"          Five 1",
		"            Six 1",
		"              Deep",
		"        Middle",
		"  Root")
	if top.Name != "One" || top.Kind != "folder" || top.ProjectID != p.ID || top.ParentID != "" || top.Restricted == nil || *top.Restricted {
		t.Errorf("created %+v, want the open folder One at the root", top)
	}
	if deep.Kind != "list" || deep.ParentID != parent.ID || deep.Restricted != nil {
		t.Errorf("created %+v, want the list Deep in Six", deep)
	}
	read, _ := s.node(t, s.owner, deep, 200, "")
	if !reflect.DeepEqual(read, deep) || read.place() != "NEST / One / Two / Three / Four / Five / Six / Deep" {
		t.Errorf("Deep reads as %+v at %s, want it below Six", read, read.place())
	}
	if first := read.Ancestors[0]; first.ID != p.ID || first.Kind != "project" || first.Identifier == nil || *first.Identifier != "NEST" {
		t.Errorf("the first ancestor is %+v, want the project", first)
	}

	// The project enumerates the lists of every depth in the order of the tree.
	b, _ := apiHTTP(t, a.base, "GET", s.path("projects/"+p.ID+"/lists"), "", s.owner, 200, "")
	page := decoded[pageOf[node]](t, b)
	places := []string{}
	for _, n := range page.Items {
		places = append(places, n.place())
	}
	if want := []string{"NEST / General", "NEST / One / Two / Three / Four / Five / Six / Deep", "NEST / One / Two / Three / Middle", "NEST / Root"}; page.Total != 4 || !slices.Equal(places, want) {
		t.Errorf("the lists are %q of %d, want %q", places, page.Total, want)
	}
	b, _ = apiHTTP(t, a.base, "GET", s.path("projects/"+p.ID+"/lists?page=2&limit=3"), "", s.owner, 200, "")
	if page := decoded[pageOf[node]](t, b); page.Total != 4 || page.Page != 2 || page.Limit != 3 || len(page.Items) != 1 || page.Items[0].Name != "Root" {
		t.Errorf("the second page is %s, want Root alone of 4", b)
	}
	b, _ = apiHTTP(t, a.base, "GET", s.path("projects/"+p.ID+"/lists?page=2147483647&limit=100"), "", s.owner, 200, "")
	if page := decoded[pageOf[node]](t, b); page.Total != 4 || len(page.Items) != 0 {
		t.Errorf("a page beyond the end is %s, want none of 4", b)
	}
	b, _ = apiHTTP(t, a.base, "GET", s.path("projects/"+p.ID+"/lists?limit=101"), "", s.owner, 400, "VALIDATION_FAILED")
	requireField(t, b, "limit")
	apiHTTP(t, a.base, "GET", s.path("projects/"+unknownID+"/lists"), "", s.owner, 404, "NOT_FOUND")
}

// written is the time as the API writes it, with three or six digits after the
// second, or none.
func written(at time.Time) string {
	s := at.Format("2006-01-02T15:04:05.000000Z")
	s = strings.Replace(s, ".000000Z", "Z", 1)
	if at.Nanosecond() != 0 && strings.HasSuffix(s, "000Z") {
		return strings.TrimSuffix(s, "000Z") + "Z"
	}
	return s
}

// testTreePermissions requires whole answers, so that nothing is added to them
// unnoticed.
func testTreePermissions(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "tree-permitting")
	b, _ := apiHTTP(t, a.base, "POST", s.path("projects"), `{"name":"Atlas","identifier":"ATL","icon":"map"}`, s.owner, 201, "")
	p := decoded[project](t, b)
	const features = `"features":[{"key":"intake","enabled":true},{"key":"work_items","enabled":true},{"key":"cycles","enabled":false},{"key":"modules","enabled":true},{"key":"views","enabled":true},{"key":"analytics","enabled":true}]`
	p, _ = s.patch(t, s.owner, p, features, 200, "")
	seen := a.audited(t)
	b, _ = apiHTTP(t, a.base, "POST", s.path("projects/"+p.ID+"/folders"), `{"name":"Design","icon":"palette"}`, s.owner, 201, "")
	f := decoded[node](t, b)
	l := s.list(t, p, "Sketches", strings.ToUpper(f.ID))
	requireAudit(t, a, seen, "folder.create", "success "+s.w.ID+` {"name": "Design", "folder_id": "`+f.ID+`", "parent_id": "", "project_id": "`+p.ID+`"}`)
	requireAudit(t, a, seen, "list.create", "success "+s.w.ID+` {"name": "Sketches", "list_id": "`+l.ID+`", "parent_id": "`+f.ID+`", "project_id": "`+p.ID+`"}`)
	_, guest := s.member(t, "tree-permitting-guest", s.roles(t)["Guest"])
	const may = `["folder.view","page.view","page.comment","comment.create","work_item.view","work_item.view_field"]`
	b, _ = apiHTTP(t, a.base, "GET", s.path("projects/"+p.ID+"/lists"), "", guest, 200, "")
	general := decoded[pageOf[node]](t, b).Items[0]
	b, _ = apiHTTP(t, a.base, "GET", s.path("tree"), "", guest, 200, "")
	want := `{"projects":[{"id":"` + p.ID + `","pathOnly":false,"name":"Atlas","identifier":"ATL","icon":"map","visibility":"workspace","updatedAt":"` + written(p.UpdatedAt) + `","permissions":` + may + `,"listCount":2,
		"features":[{"key":"intake","enabled":true,"available":false},{"key":"work_items","enabled":true,"available":true},{"key":"cycles","enabled":false,"available":true},
			{"key":"modules","enabled":true,"available":true},{"key":"views","enabled":true,"available":false},{"key":"analytics","enabled":true,"available":false}]}],
		"nodes":[{"id":"` + general.ID + `","kind":"list","projectId":"` + p.ID + `","parentId":"","pathOnly":false,"name":"General","icon":"","updatedAt":"` + written(general.UpdatedAt) + `","permissions":` + may + `,"workflowId":""},
		{"id":"` + f.ID + `","kind":"folder","projectId":"` + p.ID + `","parentId":"","pathOnly":false,"name":"Design","icon":"palette","restricted":false,"updatedAt":"` + written(f.UpdatedAt) + `","permissions":` + may + `,"listCount":1},
		{"id":"` + l.ID + `","kind":"list","projectId":"` + p.ID + `","parentId":"` + f.ID + `","pathOnly":false,"name":"Sketches","icon":"","updatedAt":"` + written(l.UpdatedAt) + `","permissions":` + may + `,"workflowId":""}],"pages":[]}`
	if !sameJSON(t, b, want) {
		t.Errorf("the tree is %s, want %s", b, want)
	}
	_, b = s.node(t, guest, l, 200, "")
	want = `{"id":"` + l.ID + `","kind":"list","projectId":"` + p.ID + `","parentId":"` + f.ID + `","name":"Sketches","icon":"","workflowId":"","permissions":` + may + `,
		"ancestors":[{"id":"` + p.ID + `","kind":"project","pathOnly":false,"name":"Atlas","identifier":"ATL"},{"id":"` + f.ID + `","kind":"folder","pathOnly":false,"name":"Design"}],
		"createdAt":"` + written(l.CreatedAt) + `","updatedAt":"` + written(l.UpdatedAt) + `"}`
	if !sameJSON(t, b, want) {
		t.Errorf("the list is %s, want %s", b, want)
	}
	hush, _ := s.project(t, s.owner, "HUSH", `"visibility":"private"`, 201, "")
	b, _ = apiHTTP(t, a.base, "GET", s.path("tree"), "", s.owner, 200, "")
	visible := map[string]string{}
	for _, p := range decoded[struct {
		Projects []struct{ Identifier, Visibility string }
	}](t, b).Projects {
		visible[p.Identifier] = p.Visibility
	}
	if want := map[string]string{"ATL": "workspace", "HUSH": "private"}; !reflect.DeepEqual(visible, want) {
		t.Errorf("the tree tells the visibility %v, want %v", visible, want)
	}
	s.purge(t, s.owner, s.discard(t, s.owner, "project", hush.ID), 204, "")
	// An archived project stays in the tree and says so.
	s.archive(t, s.owner, p, true, 200, "")
	b, _ = apiHTTP(t, a.base, "GET", s.path("tree"), "", guest, 200, "")
	if !strings.Contains(string(b), `"archivedAt":"`) {
		t.Errorf("the tree is %s, want the archived project with its date", b)
	}
	_, blind := s.member(t, "tree-permitting-blind")
	b, _ = apiHTTP(t, a.base, "GET", s.path("tree"), "", blind, 200, "")
	if !sameJSON(t, b, `{"projects":[],"nodes":[],"pages":[]}`) {
		t.Errorf("a member without roles finds %s, want nothing", b)
	}
	a.create(t, "tree-permitting-stranger")
	apiHTTP(t, a.base, "GET", s.path("tree"), "", a.signIn(t, "tree-permitting-stranger").AccessToken, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.path("tree"), "", a.token, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", s.path("tree"), "", "", 401, "AUTH_UNAUTHENTICATED")
}

// change edits a folder or list as the owner of token last saw it in from.
func (s team) change(t *testing.T, token string, from node, changes string, status int, code string) (node, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.path(from.Kind+"s/"+from.ID), `{"updatedAt":"`+written(from.UpdatedAt)+`",`+changes+`}`, token, status, code)
	return decoded[node](t, b), b
}

func testNodeEdits(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "tree-editing")
	p, _ := s.project(t, s.owner, "EDIT", "", 201, "")
	_, guest := s.member(t, "tree-editing-guest", s.roles(t)["Guest"])
	for _, created := range []node{s.folder(t, p, "Plans", ""), s.list(t, p, "Plans", "")} {
		t.Run(created.Kind, func(t *testing.T) {
			seen := a.audited(t)
			edited, _ := s.change(t, s.owner, created, `"name":" Drafts ","icon":"pencil"`, 200, "")
			want := created
			want.Name, want.Icon, want.UpdatedAt = "Drafts", "pencil", edited.UpdatedAt
			if !reflect.DeepEqual(edited, want) || !edited.UpdatedAt.After(created.UpdatedAt) {
				t.Errorf("edited to %+v, want %+v and a later update", edited, want)
			}
			requireAudit(t, a, seen, created.Kind+".update", "success "+s.w.ID+` {"icon": "pencil", "name": "Drafts", "`+created.Kind+`_id": "`+created.ID+`", "project_id": "`+p.ID+`"}`)
			s.change(t, s.owner, created, `"name":"Late"`, 409, "TREE_CHANGED")
			s.change(t, guest, edited, `"name":"Mine"`, 403, "AUTH_FORBIDDEN")
			for changes, field := range map[string]string{`"name":" "`: "name", `"icon":"A b"`: "icon", `"parentId":""`: "parentId"} {
				_, b := s.change(t, s.owner, edited, changes, 400, "VALIDATION_FAILED")
				requireField(t, b, field)
			}
			if got, _ := s.node(t, s.owner, created, 200, ""); !reflect.DeepEqual(got, want) {
				t.Errorf("refused edits left %+v, want %+v", got, want)
			}
			// An ID leads to its own kind only.
			other := created
			other.Kind = map[string]string{"folder": "list", "list": "folder"}[created.Kind]
			s.node(t, s.owner, other, 404, "NOT_FOUND")
			s.change(t, s.owner, other, `"name":"Other"`, 404, "NOT_FOUND")
			apiHTTP(t, a.base, "GET", s.path(created.Kind+"s/here"), "", s.owner, 400, "BAD_REQUEST")
		})
	}
}

func testRefusedNodes(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "tree-refusing"), a.newTeam(t, "tree-refusing-elsewhere")
	p, _ := s.project(t, s.owner, "HERE", "", 201, "")
	sibling, _ := s.project(t, s.owner, "THERE", "", 201, "")
	foreign, _ := other.project(t, other.owner, "HERE", "", 201, "")
	list, there, elsewhere := s.list(t, p, "List", ""), s.folder(t, sibling, "There", ""), other.folder(t, foreign, "Elsewhere", "")
	_, guest := s.member(t, "tree-refusing-guest", s.roles(t)["Guest"])
	before := a.state.ProjectRows(t)
	for _, kind := range []string{"folder", "list"} {
		for name, parent := range map[string]string{"unknown": unknownID, "a list": list.ID, "another project": there.ID, "another workspace": elsewhere.ID, "malformed": "root"} {
			t.Run(kind+" in "+name, func(t *testing.T) {
				_, b := s.add(t, s.owner, kind, p.ID, "Lost", parent, 400, "VALIDATION_FAILED")
				requireField(t, b, "parentId")
			})
		}
		_, b := s.add(t, s.owner, kind, p.ID, " ", "", 400, "VALIDATION_FAILED")
		requireField(t, b, "name")
		s.add(t, guest, kind, p.ID, "Mine", "", 403, "AUTH_FORBIDDEN")
		s.add(t, other.owner, kind, p.ID, "Mine", "", 404, "NOT_FOUND")
		s.add(t, s.owner, kind, foreign.ID, "Lost", "", 404, "NOT_FOUND")
		s.add(t, s.owner, kind, unknownID, "Lost", "", 404, "NOT_FOUND")
	}
	repair := a.state.FailRows(t, "INSERT", "project_nodes")
	s.add(t, s.owner, "folder", p.ID, "Half", "", 500, "INTERNAL_ERROR")
	repair()
	if got := a.state.ProjectRows(t); got != before {
		t.Errorf("refused creations changed the records from %+v to %+v", before, got)
	}
}

// move asks for a place as the owner of token last saw the node in from. An empty
// beforeID is not sent.
func (s team) move(t *testing.T, token string, from node, parentID, beforeID string, status int, code string) (node, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path(from.Kind+"s/"+from.ID+"/move"), moveBody(from, parentID, beforeID), token, status, code)
	return decoded[node](t, b), b
}

func moveBody(from node, parentID, beforeID string) string {
	body := `{"updatedAt":"` + written(from.UpdatedAt) + `","parentId":"` + parentID + `"`
	if beforeID != "" {
		body += `,"beforeId":"` + beforeID + `"`
	}
	return body + "}"
}

func testNodeMoves(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "tree-moving")
	p, _ := s.project(t, s.owner, "MOVE", "", 201, "")
	docs := s.folder(t, p, "Docs", "")
	old := s.folder(t, p, "Old", docs.ID)
	list := s.list(t, p, "Notes", old.ID)
	target := s.folder(t, p, "Target", "")
	inner := s.folder(t, p, "Inner", target.ID)

	seen := a.audited(t)
	moved, _ := s.move(t, s.owner, list, inner.ID, "", 200, "")
	if moved.ID != list.ID || moved.ParentID != inner.ID || moved.place() != "MOVE / Target / Inner / Notes" || !moved.UpdatedAt.After(list.UpdatedAt) {
		t.Errorf("moved to %+v at %s, want the same list in Inner", moved, moved.place())
	}
	if read, _ := s.node(t, s.owner, list, 200, ""); !reflect.DeepEqual(read, moved) {
		t.Errorf("the former address shows %+v, want %+v", read, moved)
	}
	requireAudit(t, a, seen, "list.move", "success "+s.w.ID+` {"list_id": "`+list.ID+`", "parent_id": "`+inner.ID+`", "project_id": "`+p.ID+`", "former_parent_id": "`+old.ID+`"}`)
	s.requireTree(t, s.owner, "MOVE 2", "  General", "  Docs 0", "    Old 0", "  Target 1", "    Inner 1", "      Notes")

	// A folder takes everything in it along.
	seen = a.audited(t)
	folder, _ := s.move(t, s.owner, target, strings.ToUpper(old.ID), "", 200, "")
	if folder.ID != target.ID || folder.place() != "MOVE / Docs / Old / Target" {
		t.Errorf("moved to %+v at %s, want the same folder in Old", folder, folder.place())
	}
	requireAudit(t, a, seen, "folder.move", "success "+s.w.ID+` {"folder_id": "`+target.ID+`", "parent_id": "`+old.ID+`", "project_id": "`+p.ID+`", "former_parent_id": ""}`)
	s.requireTree(t, s.owner, "MOVE 2", "  General", "  Docs 1", "    Old 1", "      Target 1", "        Inner 1", "          Notes")
	read, _ := s.node(t, s.owner, list, 200, "")
	if read.place() != "MOVE / Docs / Old / Target / Inner / Notes" || !read.UpdatedAt.Equal(moved.UpdatedAt) {
		t.Errorf("Notes is at %s, updated %s, want it below Old and not changed itself", read.place(), read.UpdatedAt)
	}
	b, _ := apiHTTP(t, a.base, "GET", s.path("projects/"+p.ID+"/lists"), "", s.owner, 200, "")
	if page := decoded[pageOf[node]](t, b); page.Total != 2 || page.Items[1].ID != list.ID {
		t.Errorf("the project lists %s, want General and Notes", b)
	}
	back, _ := s.move(t, s.owner, moved, "", "", 200, "")
	if back.place() != "MOVE / Notes" || back.ParentID != "" {
		t.Errorf("moved to %+v, want the root", back)
	}
}

func testNodeOrder(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "tree-ordering")
	b, _ := apiHTTP(t, a.base, "POST", s.path("projects"), `{"name":"Order","identifier":"ORD","listName":"1"}`, s.owner, 201, "")
	p := decoded[project](t, b)
	two, three, four := s.folder(t, p, "2", ""), s.list(t, p, "3", ""), s.folder(t, p, "4", "")
	in, last := s.list(t, p, "in 2", two.ID), s.list(t, p, "last in 2", two.ID)

	four, _ = s.move(t, s.owner, four, "", two.ID, 200, "")
	s.requireTree(t, s.owner, "ORD 4", "  1", "  4 0", "  2 2", "    in 2", "    last in 2", "  3")
	s.move(t, s.owner, two, "", "", 200, "")
	s.requireTree(t, s.owner, "ORD 4", "  1", "  4 0", "  3", "  2 2", "    in 2", "    last in 2")
	three, _ = s.move(t, s.owner, three, two.ID, strings.ToUpper(last.ID), 200, "")
	s.requireTree(t, s.owner, "ORD 4", "  1", "  4 0", "  2 3", "    in 2", "    3", "    last in 2")
	s.move(t, s.owner, three, "", four.ID, 200, "")
	s.requireTree(t, s.owner, "ORD 4", "  1", "  3", "  4 0", "  2 2", "    in 2", "    last in 2")
	s.list(t, p, "5", "")
	s.requireTree(t, s.owner, "ORD 5", "  1", "  3", "  4 0", "  2 2", "    in 2", "    last in 2", "  5")
	// Only what moved has a new revision.
	for _, n := range []node{in, last, four} {
		if read, _ := s.node(t, s.owner, n, 200, ""); !read.UpdatedAt.Equal(n.UpdatedAt) {
			t.Errorf("%s was updated at %s, want still %s", n.Name, read.UpdatedAt, n.UpdatedAt)
		}
	}
}

func testRefusedMoves(t *testing.T, a identityAdmin) {
	s, other := a.newTeam(t, "tree-staying"), a.newTeam(t, "tree-staying-elsewhere")
	p, _ := s.project(t, s.owner, "STAY", "", 201, "")
	sibling, _ := s.project(t, s.owner, "NEAR", "", 201, "")
	foreign, _ := other.project(t, other.owner, "FAR", "", 201, "")
	near, far := s.folder(t, sibling, "Near", ""), other.folder(t, foreign, "Far", "")
	top := s.folder(t, p, "Top", "")
	mid := s.folder(t, p, "Mid", top.ID)
	low := s.folder(t, p, "Low", mid.ID)
	list := s.list(t, p, "List", mid.ID)
	side := s.folder(t, p, "Side", "")
	stale := side
	side, _ = s.change(t, s.owner, side, `"icon":"flag"`, 200, "")

	// The editor may change what is in Mid, and look at the rest.
	id, editor := s.member(t, "tree-staying-editor", s.roles(t)["Guest"])
	s.assign(t, mid.ID, id, s.role(t, "Editor", all("folder.view", "folder.create", "folder.update", "list.create", "list.update")...))
	// The adder may create everywhere and change nothing.
	_, adder := s.member(t, "tree-staying-adder", s.role(t, "Adder", all("folder.view", "folder.create", "list.create")...))
	// Others see the project STAY only, and nothing of Side.
	id, blinded := s.member(t, "tree-staying-blinded")
	s.assign(t, p.ID, id, s.roles(t)["Member"])
	s.assign(t, side.ID, id, s.role(t, "Nothing"))

	want := []string{"NEAR 1", "  General", "  Near 0", "STAY 2", "  General", "  Top 1", "    Mid 1", "      Low 0", "      List", "  Side 0"}
	s.requireTree(t, s.owner, want...)
	for _, c := range []struct {
		name, token    string
		n              node
		parent, before string
		status         int
		code           string
	}{
		{"into itself", s.owner, top, top.ID, "", 409, "MOVE_INTO_DESCENDANT"},
		{"into a child", s.owner, top, mid.ID, "", 409, "MOVE_INTO_DESCENDANT"},
		{"into a deeper descendant", s.owner, top, low.ID, "", 409, "MOVE_INTO_DESCENDANT"},
		{"a folder to another project", s.owner, top, near.ID, "", 409, "MOVE_OUTSIDE_PROJECT"},
		{"a list to another project", s.owner, list, near.ID, "", 409, "MOVE_OUTSIDE_PROJECT"},
		{"to a hidden project", blinded, list, near.ID, "", 400, "VALIDATION_FAILED"},
		{"to another workspace", s.owner, list, far.ID, "", 400, "VALIDATION_FAILED"},
		{"into a list", s.owner, side, list.ID, "", 400, "VALIDATION_FAILED"},
		{"into an unknown folder", s.owner, side, unknownID, "", 400, "VALIDATION_FAILED"},
		{"into a hidden folder", blinded, list, side.ID, "", 400, "VALIDATION_FAILED"},
		{"into a malformed parent", s.owner, side, "root", "", 400, "VALIDATION_FAILED"},
		{"from an earlier state", s.owner, stale, top.ID, "", 409, "TREE_CHANGED"},
		{"before an unknown sibling", s.owner, side, "", unknownID, 409, "TREE_CHANGED"},
		{"before something elsewhere", s.owner, side, "", low.ID, 409, "TREE_CHANGED"},
		{"before itself", s.owner, side, "", side.ID, 409, "TREE_CHANGED"},
		{"before a hidden sibling", blinded, list, "", side.ID, 409, "TREE_CHANGED"},
		{"without a right to change it", adder, list, "", "", 403, "AUTH_FORBIDDEN"},
		{"without a right to reorder", adder, list, mid.ID, low.ID, 403, "AUTH_FORBIDDEN"},
		{"without a right where it leaves", editor, mid, low.ID, "", 403, "AUTH_FORBIDDEN"},
		{"without a right where it goes", editor, list, side.ID, "", 403, "AUTH_FORBIDDEN"},
		{"without a right at the root", editor, low, "", "", 403, "AUTH_FORBIDDEN"},
		{"something hidden", blinded, side, "", "", 404, "NOT_FOUND"},
		{"from outside", other.owner, list, "", "", 404, "NOT_FOUND"},
		{"as Administrator", a.token, list, "", "", 403, "AUTH_FORBIDDEN"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, b := s.move(t, c.token, c.n, c.parent, c.before, c.status, c.code)
			if c.status == 400 {
				requireField(t, b, "parentId")
			}
			s.requireTree(t, s.owner, want...)
		})
	}
	for body, field := range map[string]string{
		`{"parentId":""}`: "updatedAt", `{"updatedAt":"` + written(side.UpdatedAt) + `"}`: "parentId", moveBody(side, "", "last"): "beforeId",
	} {
		b, _ := apiHTTP(t, a.base, "POST", s.path("folders/"+side.ID+"/move"), body, s.owner, 400, "VALIDATION_FAILED")
		requireField(t, b, field)
	}

	t.Run("audited", func(t *testing.T) {
		seen := a.audited(t)
		s.move(t, s.owner, top, low.ID, "", 409, "MOVE_INTO_DESCENDANT")
		s.move(t, blinded, side, "", unknownID, 404, "NOT_FOUND")
		requireAudit(t, a, seen, "folder.move",
			"failure MOVE_INTO_DESCENDANT "+s.w.ID+` {"folder_id": "`+top.ID+`", "parent_id": "`+low.ID+`", "project_id": "`+p.ID+`", "former_parent_id": ""}`,
			"failure NOT_FOUND "+s.w.ID+` {"before_id": "`+unknownID+`", "folder_id": "`+side.ID+`", "parent_id": ""}`)
	})
	t.Run("a hidden sibling answers like an unknown one", func(t *testing.T) {
		_, hidden := s.move(t, blinded, list, "", side.ID, 409, "TREE_CHANGED")
		_, unknown := s.move(t, blinded, list, "", unknownID, 409, "TREE_CHANGED")
		_, folder := s.move(t, blinded, list, side.ID, "", 400, "VALIDATION_FAILED")
		_, nowhere := s.move(t, blinded, list, unknownID, "", 400, "VALIDATION_FAILED")
		if string(hidden) != string(unknown) || string(folder) != string(nowhere) {
			t.Errorf("answers are %s and %s, want those for unknown ones, %s and %s", hidden, folder, unknown, nowhere)
		}
	})
	t.Run("a failure at the last step", func(t *testing.T) {
		id, guest := s.member(t, "tree-staying-guest")
		s.assign(t, side.ID, id, s.roles(t)["Guest"])
		repair := a.state.FailRows(t, "UPDATE", "project_nodes")
		s.move(t, s.owner, low, side.ID, "", 500, "INTERNAL_ERROR")
		repair()
		s.requireTree(t, s.owner, want...)
		// Access did not move either.
		s.requireTree(t, guest, "(project)", "  Side 0")
	})
	t.Run("hidden siblings keep their order", func(t *testing.T) {
		moved, _ := s.move(t, blinded, list, "", top.ID, 200, "")
		s.requireTree(t, blinded, "STAY 2", "  General", "  List", "  Top 0", "    Mid 0", "      Low 0")
		s.move(t, blinded, moved, "", "", 200, "")
		s.requireTree(t, s.owner, "NEAR 1", "  General", "  Near 0", "STAY 2", "  General", "  Top 0", "    Mid 0", "      Low 0", "  Side 0", "  List")
	})
}

// objects returns the projects, folders and lists of a tree as they were sent.
func objects(t *testing.T, b []byte) []json.RawMessage {
	t.Helper()
	tree := decoded[struct{ Projects, Nodes []json.RawMessage }](t, b)
	return append(tree.Projects, tree.Nodes...)
}

// testTreePaths gives roles at folders alone. What leads there shows as a path.
func testTreePaths(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "tree-leading")
	b, _ := apiHTTP(t, a.base, "POST", s.path("projects"), `{"name":"Secret","identifier":"SEC","icon":"lock"}`, s.owner, 201, "")
	p := decoded[project](t, b)
	open, _ := s.project(t, s.owner, "ZOO", "", 201, "")
	b, _ = apiHTTP(t, a.base, "POST", s.path("projects/"+p.ID+"/folders"), `{"name":"Hush","icon":"moon"}`, s.owner, 201, "")
	hush := decoded[node](t, b)
	quiet := s.list(t, p, "Quiet", hush.ID)
	shared := s.folder(t, p, "Shared", hush.ID)
	s.folder(t, p, "Silent", hush.ID)
	list := s.list(t, p, "Tasks", shared.ID)
	id, client := s.member(t, "tree-leading-client")
	roles := s.roles(t)
	s.assign(t, shared.ID, id, roles["Member"])
	s.assign(t, open.ID, id, roles["Guest"])

	s.requireTree(t, client, "ZOO 1", "  General", "(project)", "  (folder)", "    Shared 1", "      Tasks")
	b, _ = apiHTTP(t, a.base, "GET", s.path("tree"), "", client, 200, "")
	for _, path := range []string{
		`{"id":"` + p.ID + `","pathOnly":true,"permissions":[],"features":[]}`,
		`{"id":"` + hush.ID + `","kind":"folder","projectId":"` + p.ID + `","parentId":"","pathOnly":true,"permissions":[]}`,
	} {
		if !slices.ContainsFunc(objects(t, b), func(got json.RawMessage) bool { return sameJSON(t, got, path) }) {
			t.Errorf("the tree is %s, want %s in it", b, path)
		}
	}
	_, read := s.node(t, client, list, 200, "")
	for _, answer := range [][]byte{b, read} {
		for _, secret := range []string{"Secret", "SEC", "lock", "Hush", "moon", "Quiet", "Silent"} {
			if strings.Contains(string(answer), secret) {
				t.Errorf("the answer %s tells about %s", answer, secret)
			}
		}
	}
	if got := decoded[node](t, read); got.place() != "(project) / (folder) / Shared / Tasks" || !got.Ancestors[0].PathOnly || !got.Ancestors[1].PathOnly || got.Ancestors[2].PathOnly {
		t.Errorf("Tasks is at %s with %+v, want two paths and Shared", got.place(), got.Ancestors)
	}

	t.Run("a path answers like an unknown one", func(t *testing.T) {
		nowhere := hush
		nowhere.ID = unknownID
		_, unknown := s.node(t, client, nowhere, 404, "NOT_FOUND")
		_, path := s.node(t, client, hush, 404, "NOT_FOUND")
		_, hidden := s.node(t, client, quiet, 404, "NOT_FOUND")
		if string(path) != string(unknown) || string(hidden) != string(unknown) {
			t.Errorf("answers are %s and %s, want %s", path, hidden, unknown)
		}
		s.requireHidden(t, client, p)
		apiHTTP(t, a.base, "GET", s.path("projects/"+p.ID+"/lists"), "", client, 404, "NOT_FOUND")
		s.change(t, client, hush, `"name":"Loud"`, 404, "NOT_FOUND")
		s.move(t, client, hush, "", "", 404, "NOT_FOUND")
	})
	t.Run("a role at the folder is enough in it", func(t *testing.T) {
		inner, _ := s.add(t, client, "folder", p.ID, "Inner", shared.ID, 201, "")
		if inner.place() != "(project) / (folder) / Shared / Inner" {
			t.Errorf("created at %s, want Shared below two paths", inner.place())
		}
		s.move(t, client, list, inner.ID, "", 200, "")
		s.requireTree(t, client, "ZOO 1", "  General", "(project)", "  (folder)", "    Shared 1", "      Inner 1", "        Tasks")
		for _, kind := range []string{"folder", "list"} {
			s.add(t, client, kind, p.ID, "Mine", "", 404, "NOT_FOUND")
			s.add(t, client, kind, p.ID, "Mine", hush.ID, 404, "NOT_FOUND")
		}
		s.move(t, client, inner, "", "", 403, "AUTH_FORBIDDEN")
		_, b := s.move(t, client, inner, hush.ID, "", 400, "VALIDATION_FAILED")
		requireField(t, b, "parentId")
		s.move(t, client, shared, hush.ID, "", 403, "AUTH_FORBIDDEN")
	})
}

func testMovedAccess(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "tree-following")
	p, _ := s.project(t, s.owner, "FOLLOW", "", 201, "")
	open, closed := s.folder(t, p, "Open", ""), s.folder(t, p, "Closed", "")
	parcel := s.folder(t, p, "Parcel", closed.ID)
	list := s.list(t, p, "Letters", parcel.ID)
	guest := s.roles(t)["Guest"]
	readerID, reader := s.member(t, "tree-following-reader")
	s.assign(t, open.ID, readerID, guest)
	holderID, holder := s.member(t, "tree-following-holder")
	s.assign(t, parcel.ID, holderID, guest)

	s.requireTree(t, reader, "(project)", "  Open 0")
	s.requireTree(t, holder, "(project)", "  (folder)", "    Parcel 1", "      Letters")
	s.node(t, reader, list, 404, "NOT_FOUND")

	parcel, _ = s.move(t, s.owner, parcel, open.ID, "", 200, "")
	s.requireTree(t, reader, "(project)", "  Open 1", "    Parcel 1", "      Letters")
	s.requireTree(t, holder, "(project)", "  (folder)", "    Parcel 1", "      Letters")
	s.node(t, reader, list, 200, "")
	if p := s.preview(t, s.owner, readerID, "folder", parcel.ID); p.DecidingScope == nil || p.DecidingScope.ID != open.ID {
		t.Errorf("the reader is decided at %+v, want Open", p.DecidingScope)
	}

	s.move(t, s.owner, parcel, closed.ID, "", 200, "")
	s.requireTree(t, reader, "(project)", "  Open 0")
	s.node(t, reader, list, 404, "NOT_FOUND")
	s.node(t, holder, list, 200, "")
	s.requireHeld(t, "tree-following "+s.w.ID+" Owner", "tree-following-reader "+open.ID+" Guest", "tree-following-holder "+parcel.ID+" Guest")

	// A list follows the folder it is in.
	list, _ = s.node(t, s.owner, list, 200, "")
	s.move(t, s.owner, list, open.ID, "", 200, "")
	s.requireTree(t, reader, "(project)", "  Open 1", "    Letters")
	s.requireTree(t, holder, "(project)", "  (folder)", "    Parcel 0")
}

// testAccessLostDuringMove takes the project away from a member whose move waits.
func testAccessLostDuringMove(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "tree-losing")
	b, _ := apiHTTP(t, a.base, "POST", s.path("projects"), `{"name":"Secret","identifier":"LOSE","listName":"1"}`, s.owner, 201, "")
	p := decoded[project](t, b)
	folder, two, three := s.folder(t, p, "Folder", ""), s.list(t, p, "2", ""), s.list(t, p, "3", "")
	role := []workspaceRole{s.roles(t)["Member"]}
	id, token := s.member(t, "tree-losing-member")
	s.assign(t, p.ID, id, role...)
	three, _ = s.move(t, token, three, "", two.ID, 200, "")
	want := []string{"LOSE 3", "  1", "  Folder 0", "  3", "  2"}
	s.requireTree(t, token, want...)

	const gone = `{"statusCode":404,"errorCode":"NOT_FOUND","message":"Not found"}`
	revoke := call{method: "PUT", path: s.path("scopes/" + p.ID + "/assignments/" + id), body: assignmentBody(nil, role), token: s.owner, want: 200}
	move := func(parentID, beforeID string) call {
		return call{method: "POST", path: s.path("lists/" + three.ID + "/move"), body: moveBody(three, parentID, beforeID), token: token, want: 404, answer: gone}
	}
	a.together(t, a.state.HoldRow(t, "workspaces", s.w.ID), revoke, move("", folder.ID), move(folder.ID, ""), move(unknownID, ""))
	s.requireTree(t, token)
	s.requireTree(t, s.owner, want...)
	if kept, _ := s.node(t, s.owner, three, 200, ""); !kept.UpdatedAt.Equal(three.UpdatedAt) {
		t.Errorf("the list was updated at %s, want still %s", kept.UpdatedAt, three.UpdatedAt)
	}

	// With access again the member finds the last saved order and moves on.
	s.assign(t, p.ID, id, role...)
	s.requireTree(t, token, want...)
	s.move(t, token, three, "", folder.ID, 200, "")
	s.requireTree(t, token, "LOSE 3", "  1", "  3", "  Folder 0", "  2")
}

// testLastingOrder reads a saved order again and again, also after changes that
// are no moves.
func testLastingOrder(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "tree-lasting")
	b, _ := apiHTTP(t, a.base, "POST", s.path("projects"), `{"name":"Last","identifier":"LAST","listName":"1"}`, s.owner, 201, "")
	p := decoded[project](t, b)
	folder, two, three := s.folder(t, p, "Folder", ""), s.list(t, p, "2", ""), s.list(t, p, "3", "")
	first, second := s.list(t, p, "first", folder.ID), s.list(t, p, "second", folder.ID)
	s.move(t, s.owner, three, "", folder.ID, 200, "")
	s.move(t, s.owner, second, folder.ID, first.ID, 200, "")
	_, guest := s.member(t, "tree-lasting-guest", s.roles(t)["Guest"])

	for _, edited := range []node{{}, two, first, folder} {
		if edited.ID != "" {
			s.change(t, s.owner, edited, `"icon":"flag"`, 200, "")
		}
		for _, token := range []string{s.owner, guest, a.signIn(t, "tree-lasting").AccessToken} {
			s.requireTree(t, token, "LAST 5", "  1", "  3", "  Folder 2", "    second", "    first", "  2")
			b, _ := apiHTTP(t, a.base, "GET", s.path("projects/"+p.ID+"/lists"), "", token, 200, "")
			names := []string{}
			for _, list := range decoded[pageOf[node]](t, b).Items {
				names = append(names, list.Name)
			}
			if want := []string{"1", "3", "second", "first", "2"}; !slices.Equal(names, want) {
				t.Errorf("the lists are %v, want %v", names, want)
			}
		}
	}
}

func testTreeRaces(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "tree-racing")
	b, _ := apiHTTP(t, a.base, "POST", s.path("projects"), `{"name":"Race","identifier":"RACE","listName":"1"}`, s.owner, 201, "")
	p := decoded[project](t, b)
	b, _ = apiHTTP(t, a.base, "GET", s.path("projects/"+p.ID+"/lists"), "", s.owner, 200, "")
	one := decoded[pageOf[node]](t, b).Items[0]
	left, right := s.folder(t, p, "Left", ""), s.folder(t, p, "Right", "")
	move := func(n node, parentID, beforeID string, want int) call {
		return call{method: "POST", path: s.path(n.Kind + "s/" + n.ID + "/move"), body: moveBody(n, parentID, beforeID), token: s.owner, want: want}
	}
	const cycle = `{"statusCode":409,"errorCode":"MOVE_INTO_DESCENDANT","message":"Conflict"}`

	opposing := move(right, left.ID, "", 409)
	opposing.answer = cycle
	a.together(t, a.state.HoldRow(t, "workspaces", s.w.ID), move(left, right.ID, "", 200), opposing)
	s.requireTree(t, s.owner, "RACE 1", "  1", "  Right 0", "    Left 0")

	two, three := s.list(t, p, "2", ""), s.list(t, p, "3", "")
	a.together(t, a.state.HoldRow(t, "workspaces", s.w.ID), move(three, "", one.ID, 200), move(one, "", "", 200), move(two, "", three.ID, 200))
	s.requireTree(t, s.owner, "RACE 3", "  2", "  3", "  Right 0", "    Left 0", "  1")

	one, _ = s.node(t, s.owner, one, 200, "")
	a.together(t, a.state.HoldRow(t, "workspaces", s.w.ID), move(one, "", two.ID, 200), move(one, right.ID, "", 409))
	add := func(name string) call {
		return call{method: "POST", path: s.path("projects/" + p.ID + "/lists"), body: `{"name":"` + name + `"}`, token: s.owner, want: 201}
	}
	a.together(t, a.state.HoldRow(t, "workspaces", s.w.ID), add("4"), add("5"))
	s.requireTree(t, s.owner, "RACE 5", "  1", "  2", "  3", "  Right 0", "    Left 0", "  4", "  5")
}
