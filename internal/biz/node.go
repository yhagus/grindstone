package biz

import (
	"context"
	"time"
)

// NodeKind tells what a node in the tree of a project is.
type NodeKind string

const (
	FolderNode NodeKind = "folder"
	ListNode   NodeKind = "list"
)

// nodeOperations are the permissions and audit actions for one kind of node.
type nodeOperations struct {
	create, update, delete                           string
	auditCreate, auditUpdate, auditMove, auditDelete AuditAction
}

func (k NodeKind) operations() nodeOperations {
	if k == FolderNode {
		return nodeOperations{create: CreateFolder, update: UpdateFolder, delete: DeleteFolder,
			auditCreate: AuditFolderCreate, auditUpdate: AuditFolderUpdate, auditMove: AuditFolderMove, auditDelete: AuditFolderDelete}
	}
	return nodeOperations{create: CreateList, update: UpdateList, delete: DeleteList,
		auditCreate: AuditListCreate, auditUpdate: AuditListUpdate, auditMove: AuditListMove, auditDelete: AuditListDelete}
}

// Node is a folder or list in the tree of a project. A folder is also a scope
// with the same ID.
type Node struct {
	ID, WorkspaceID, ProjectID string
	Kind                       NodeKind
	// ParentID is the folder that holds the node, empty at the root.
	ParentID   string
	Name, Icon string
	// WorkflowID is the workflow that a list has instead of that of its project,
	// empty for none and for a folder.
	WorkflowID string
	CreatedBy  string
	CreatedAt  time.Time
	// UpdatedAt is later after every change of the node itself, a move included.
	// Its neighbors keep theirs when it moves.
	UpdatedAt time.Time
}

// HolderID returns the ID of the scope that directly contains the node: its
// parent folder, or the project.
func (n Node) HolderID() string {
	if n.ParentID == "" {
		return n.ProjectID
	}
	return n.ParentID
}

// ScopeID returns the ID of the scope that decides who may do what with the node:
// a folder itself, and what holds a list.
func (n Node) ScopeID() string {
	if n.Kind == FolderNode {
		return n.ID
	}
	return n.HolderID()
}

// nodeReader reads one node. One in the Trash does not exist for it.
type nodeReader interface {
	// Node returns the node of that kind with id of the workspace, or NotFound.
	Node(ctx context.Context, workspaceID string, kind NodeKind, id string) (Node, error)
}

// treeReader reads the trees of a workspace and what decides access to them. What
// is in the Trash does not exist for it. It does not ask whether the caller may see
// the rest.
type treeReader interface {
	ProjectReader
	navigationReader
	workflowReader
	nodeReader
	// Nodes returns the nodes of the project, or of the whole workspace when
	// projectID is empty. Those with the same parent are in their order.
	Nodes(ctx context.Context, workspaceID, projectID string) ([]Node, error)
}

// TreeSnapshot reads trees and what decides access to them at one moment.
type TreeSnapshot interface {
	treeReader
	impactReader
	memberWorkspaceReader
	relationshipKindReader
	workItemReader
	approvalReader
	projectLister
	// Pages returns every page of the workspace that is not in the Trash. Those with
	// the same parent are in their order.
	Pages(ctx context.Context, workspaceID string) ([]Page, error)
}

type projectLister interface {
	// AllProjects returns every project of the workspace by name.
	AllProjects(ctx context.Context, workspaceID string) ([]Project, error)
}

// TreeRepo stores the folders and lists of projects.
type TreeRepo interface {
	WithTreeSnapshot(context.Context, func(TreeSnapshot) error) error
	WithTreeTransaction(context.Context, func(TreeWriter) error) error
}

type nodeInserter interface {
	// InsertNode adds a folder or list to the tree of a project, a folder with its
	// scope. It is last among the nodes with the same parent.
	InsertNode(ctx context.Context, n Node) error
}

// TreeWriter changes trees inside one transaction. Call its methods with the
// workspace locked.
type TreeWriter interface {
	peopleLocker
	treeReader
	impactWriter
	restrictionWriter
	nodeInserter
	// UpdateNode stores the name, the icon and the workflow of n.
	UpdateNode(ctx context.Context, n Node) error
	nodePlacer
}

type nodePlacer interface {
	// PlaceNode stores the parent of n and moves the scope of a folder with it.
	// siblings are the IDs of all nodes with that parent in their new order, n
	// among them. Those in the Trash are not, and stay behind the neighbor that they
	// followed, so that a restore returns them there. Call it with the users locked
	// whom PeopleAround returns, because it changes the neighbors too.
	PlaceNode(ctx context.Context, n Node, siblings []string) error
}
