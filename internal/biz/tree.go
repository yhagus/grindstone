package biz

import (
	"slices"
	"strings"
)

// ReachedNode is a folder or list with what the user who asked may do there.
type ReachedNode struct {
	Node
	// Restricted is false for a list, which follows the scope it is in.
	Restricted bool
	// Permissions are the names of the permissions that the user holds at
	// Node.ScopeID without a condition, in the order of the catalog.
	Permissions []string
	// Ancestors lead from the project down to the parent.
	Ancestors []NodeAncestor
}

// NodeAncestor is a project or folder that contains a node.
type NodeAncestor struct {
	ID   string
	Kind ScopeKind
	// PathOnly is NavigationScope.PathOnly. Name and Identifier are empty then.
	PathOnly bool
	Name     string
	// Identifier is empty for a folder.
	Identifier string
}

// WorkspaceTree is what one user finds in the projects of a workspace.
type WorkspaceTree struct {
	// Projects are in order of their names, with the paths last.
	Projects []TreeProject
	// Nodes follow their parent, and those with the same parent are in their
	// order.
	Nodes []TreeNode
	// Pages follow what they lie in, and those with the same parent are in their order.
	Pages []TreePage
}

// TreeProject is a project in a WorkspaceTree. With PathOnly, which is
// NavigationScope.PathOnly, only its ID is set, unless it is Limited, which
// AccessState.intakeProject describes.
type TreeProject struct {
	ReachedProject
	PathOnly bool
	// Lists counts the lists that the user sees in the project at any depth.
	Lists int
}

// TreeNode is a folder or list in a WorkspaceTree. With PathOnly, which is
// NavigationScope.PathOnly, only its ID, kind and place are set.
type TreeNode struct {
	Node
	PathOnly, Restricted bool
	Permissions          []string
	// Lists counts the lists that the user sees in a folder at any depth.
	Lists int
}

// actorTree holds projects with all their nodes, and finds what one actor may see
// of them.
type actorTree struct {
	actorID  string
	catalog  WorkspaceCatalog
	access   AccessState
	projects []Project
	nodes    map[string]Node
	// scopes are those of AccessState.navigation, by ID.
	scopes map[string]NavigationScope
	// held are the nodes that a project or folder directly contains, by its ID.
	held map[string][]Node
}

// newActorTree expects nodes with the same parent in their order, and every scope
// of the workspace in access.
// holding are the scopes that lead to something else the actor finds, as Navigation
// describes.
func newActorTree(actorID string, catalog WorkspaceCatalog, access AccessState, projects []Project, nodes []Node, holding []string) actorTree {
	t := actorTree{actorID: actorID, catalog: catalog, access: access, projects: projects,
		nodes: map[string]Node{}, scopes: map[string]NavigationScope{}, held: map[string][]Node{}}
	for _, scope := range access.navigation(actorID, holding) {
		t.scopes[scope.ID] = scope
	}
	for _, n := range nodes {
		t.nodes[n.ID] = n
		t.held[n.HolderID()] = append(t.held[n.HolderID()], n)
	}
	return t
}

// reaches reports whether the actor reaches the scope, as Decision.Reaches
// describes.
func (t actorTree) reaches(scopeID string) bool {
	scope, found := t.scopes[scopeID]
	return found && !scope.PathOnly
}

// sees reports whether the actor may open the node. A path does not count.
func (t actorTree) sees(n Node) bool { return t.reaches(n.ScopeID()) }

// project returns the project of n, which has to be in the tree.
func (t actorTree) project(n Node) Project {
	i := slices.IndexFunc(t.projects, func(p Project) bool { return p.ID == n.ProjectID })
	return t.projects[i]
}

func (t actorTree) allows(scopeID, permission string) bool {
	return t.access.Decide(t.actorID, scopeID).Allows(permission)
}

func (t actorTree) permissions(scopeID string) []string {
	return t.catalog.unconditional(t.access.Decide(t.actorID, scopeID), scopeResource(t.access.Scopes[scopeID]))
}

// restricted reports whether n is a restricted folder. A list never is one.
func (t actorTree) restricted(n Node) bool {
	return n.Kind == FolderNode && t.access.Scopes[n.ID].Restricted
}

// folder returns the folder with id if it is in the tree and the actor reaches it.
func (t actorTree) folder(id string) (Node, bool) {
	n, found := t.nodes[id]
	return n, found && n.Kind == FolderNode && t.sees(n)
}

// below returns the nodes that the scope with holderID contains at any depth,
// each before its own and in the order of the tree.
func (t actorTree) below(holderID string) []Node {
	var found []Node
	for _, n := range t.held[holderID] {
		found = append(found, n)
		if n.Kind == FolderNode {
			found = append(found, t.below(n.ID)...)
		}
	}
	return found
}

// lists returns the lists that the actor sees in the scope at any depth, in the
// order of the tree.
func (t actorTree) lists(holderID string) []Node {
	return slices.DeleteFunc(t.below(holderID), func(n Node) bool { return n.Kind != ListNode || !t.sees(n) })
}

// contains reports whether the folder is n or contains it at any depth.
func (t actorTree) contains(folder, n Node) bool {
	for found := true; found; n, found = t.nodes[n.ParentID] {
		if n.ID == folder.ID {
			return true
		}
	}
	return false
}

// arrange returns the IDs of the nodes that share the parent of moved, in the order
// after it was put before the one with beforeID, or last without one. It returns
// TreeChanged when the actor does not see that one there. All others keep their
// order, also those that the actor does not see.
func (t actorTree) arrange(moved Node, beforeID string) ([]string, error) {
	var ids []string
	for _, n := range t.held[moved.HolderID()] {
		ids = append(ids, n.ID)
	}
	ordered, found := placeBefore(ids, moved.ID, beforeID)
	if !found || beforeID != "" && !t.sees(t.nodes[beforeID]) {
		return nil, TreeChanged
	}
	return ordered, nil
}

// placeBefore returns ids with movedID, whether they had it or not, before beforeID, or
// last when that is empty. found is false when beforeID is none of the others.
func placeBefore(ids []string, movedID, beforeID string) (ordered []string, found bool) {
	others := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return id == movedID })
	if beforeID == "" {
		return append(others, movedID), true
	}
	at := slices.Index(others, beforeID)
	if at < 0 {
		return nil, false
	}
	return slices.Insert(others, at, movedID), true
}

// reached returns n, which the actor sees, with its ancestors.
func (t actorTree) reached(n Node) ReachedNode {
	return ReachedNode{Node: n, Restricted: t.restricted(n),
		Permissions: t.permissions(n.ScopeID()), Ancestors: t.ancestors(n)}
}

func (t actorTree) ancestors(n Node) []NodeAncestor {
	var found []NodeAncestor
	for parent, inFolder := t.nodes[n.ParentID]; inFolder; parent, inFolder = t.nodes[parent.ParentID] {
		a := NodeAncestor{ID: parent.ID, Kind: FolderScope, PathOnly: !t.sees(parent)}
		if !a.PathOnly {
			a.Name = parent.Name
		}
		found = append(found, a)
	}
	for _, p := range t.projects {
		if p.ID != n.ProjectID {
			continue
		}
		a := NodeAncestor{ID: p.ID, Kind: ProjectScope, PathOnly: !t.reaches(p.ID)}
		if !a.PathOnly {
			a.Name, a.Identifier = p.Name, p.Identifier
		}
		found = append(found, a)
	}
	slices.Reverse(found)
	return found
}

// whole returns everything that the actor finds.
func (t actorTree) whole() WorkspaceTree {
	var tree WorkspaceTree
	var paths []TreeProject
	for _, p := range t.projects {
		_, found := t.scopes[p.ID]
		limited, usesIntake := t.access.intakeProject(t.actorID, t.catalog, p)
		switch {
		case t.reaches(p.ID):
			tree.Projects = append(tree.Projects, TreeProject{ReachedProject: ReachedProject{Project: p, Permissions: t.permissions(p.ID)}, Lists: len(t.lists(p.ID))})
		case usesIntake:
			paths = append(paths, TreeProject{ReachedProject: limited, PathOnly: true})
		case found:
			paths = append(paths, TreeProject{ReachedProject: ReachedProject{Project: Project{ID: p.ID}}, PathOnly: true})
		}
	}
	// The order must not tell about the names.
	slices.SortFunc(paths, func(a, b TreeProject) int { return strings.Compare(a.ID, b.ID) })
	tree.Projects = append(tree.Projects, paths...)
	for _, p := range tree.Projects {
		for _, n := range t.below(p.ID) {
			_, onPath := t.scopes[n.ID]
			switch {
			case t.sees(n):
				found := TreeNode{Node: n, Restricted: t.restricted(n), Permissions: t.permissions(n.ScopeID())}
				if n.Kind == FolderNode {
					found.Lists = len(t.lists(n.ID))
				}
				tree.Nodes = append(tree.Nodes, found)
			case onPath:
				tree.Nodes = append(tree.Nodes, TreeNode{Node: Node{ID: n.ID, Kind: n.Kind, ProjectID: n.ProjectID, ParentID: n.ParentID}, PathOnly: true})
			}
		}
	}
	return tree
}
