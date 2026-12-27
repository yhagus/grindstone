package biz

import (
	"context"
	"time"
)

// Project is a group of related work within one workspace. Its ID is also that of
// its scope.
type Project struct {
	ID, WorkspaceID, Name, Description string
	// Identifier is the current one. Former ones lead to the project too.
	Identifier string
	// Icon is empty for the default one.
	Icon string
	// Private limits the project to people with a role in it.
	Private bool
	// LeadID and DefaultAssigneeID are users who are members, or empty. They give
	// no authority.
	LeadID, DefaultAssigneeID string
	// TimeZone is an IANA name.
	TimeZone string
	// FeatureSettings are what the project chose, see Features.
	FeatureSettings []FeatureSetting
	// CreatedBy is empty once the user is deleted.
	CreatedBy string
	// ArchivedAt is nil unless the project is set aside.
	ArchivedAt *time.Time
	CreatedAt  time.Time
	// UpdatedAt is later after every change, so it tells two states apart.
	UpdatedAt time.Time
}

// The values of the visibility of a project.
const (
	VisibleToWorkspace = "workspace"
	VisiblePrivately   = "private"
)

// Visibility returns the name of what Private says.
func (p Project) Visibility() string { return visibility(p.Private) }

func visibility(private bool) string {
	if private {
		return VisiblePrivately
	}
	return VisibleToWorkspace
}

// Features returns every feature in the order of the project.
func (p Project) Features() []ProjectFeature { return arrangeFeatures(p.FeatureSettings) }

// ReachedProject is a project with what the user who asked may do in it.
type ReachedProject struct {
	Project
	// Permissions are the names of the permissions that the user holds in the
	// project without a condition, in the order of the catalog.
	Permissions []string
}

// NodeKind tells what a node in the tree of a project is.
type NodeKind string

const (
	FolderNode NodeKind = "folder"
	ListNode   NodeKind = "list"
)

// Node is a folder or list in the tree of a project.
type Node struct {
	ID, WorkspaceID, ProjectID string
	Kind                       NodeKind
	// ParentID is the folder that holds the node, empty at the root.
	ParentID string
	// Position orders the nodes with the same parent.
	Position   int
	Name, Icon string
	CreatedBy  string
}

// ProjectReader reads the projects of a workspace. It does not ask whether the
// caller may see them.
type ProjectReader interface {
	accessReader
	// Project returns the project with id of the workspace, or NotFound.
	Project(ctx context.Context, workspaceID, id string) (Project, error)
}

// ProjectSnapshot reads projects and what decides access to them at one moment.
type ProjectSnapshot interface {
	ProjectReader
	navigationReader
	memberWorkspaceReader
	// ProjectAt returns the project with the current or former identifier, or
	// NotFound.
	ProjectAt(ctx context.Context, workspaceID, identifier string) (Project, error)
	// Projects returns limit of the projects with ids after offset, by name, and
	// how many there are. It leaves out the archived ones, or all others.
	Projects(ctx context.Context, workspaceID string, ids []string, archived bool, offset, limit int) ([]Project, int64, error)
}

// ProjectRepo stores projects with their identifiers and trees.
type ProjectRepo interface {
	WithProjectSnapshot(context.Context, func(ProjectSnapshot) error) error
	WithProjectTransaction(context.Context, func(ProjectWriter) error) error
}

// ProjectWriter changes projects inside one transaction. Call its methods with
// the workspace locked.
type ProjectWriter interface {
	workspaceLocker
	restrictionWriter
	ProjectReader
	// InsertScope stores the scope of a new project or folder.
	InsertScope(ctx context.Context, workspaceID string, s Scope) error
	// InsertProject stores p, whose scope exists, with its identifier. It returns
	// ProjectIdentifierTaken when another project of the workspace has or had the
	// identifier.
	InsertProject(ctx context.Context, p Project) error
	// UpdateProject stores p, except whether it is private, and makes its
	// identifier the current one, keeping the former. It fails as InsertProject
	// does.
	UpdateProject(ctx context.Context, p Project) error
	// InsertNode adds a folder or list to the tree of a project.
	InsertNode(ctx context.Context, n Node) error
}
