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
	// WorkflowID is the workflow of the lists that have none of their own, empty for
	// none.
	WorkflowID string
	// EstimationScaleID is what the work items are estimated with, empty while they are not.
	EstimationScaleID string
	// AllowsParallelCycles lets cycles overlap and several be active.
	AllowsParallelCycles bool
	// TimeTracking lets people record the time that they spend on the work items.
	TimeTracking bool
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

// requireActive returns ProjectArchived when p is set aside. Every change of the
// project or in it asks this after the rights, except a deletion and an assignment
// of roles.
func (p Project) requireActive() error {
	if p.ArchivedAt != nil {
		return ProjectArchived
	}
	return nil
}

// Features returns every feature in the order of the project.
func (p Project) Features() []ProjectFeature { return arrangeFeatures(p.FeatureSettings) }

// ReachedProject is a project with what the user who asked may do in it.
type ReachedProject struct {
	Project
	// Permissions are the names of the permissions that the user holds in the
	// project without a condition, in the order of the catalog.
	Permissions []string
	// WorkItems counts those in the project that the user may view and that are not
	// archived. Only ProjectUsecase.Project and ProjectAt set it.
	WorkItems int
	// Limited is set for somebody who does not reach the project but may use its intake. Then only
	// what names the project is there, and Permissions are those of intake.
	Limited bool
}

// ProjectReader reads the projects of a workspace. One in the Trash does not exist
// for it. It does not ask whether the caller may see the others.
type ProjectReader interface {
	accessReader
	// Project returns the project with id of the workspace, or NotFound.
	Project(ctx context.Context, workspaceID, id string) (Project, error)
}

// ProjectSnapshot reads projects and what decides access to them at one moment.
type ProjectSnapshot interface {
	ProjectReader
	impactReader
	memberWorkspaceReader
	// ProjectAt returns the project with the current or former identifier, or
	// NotFound.
	ProjectAt(ctx context.Context, workspaceID, identifier string) (Project, error)
	// Projects returns limit of the projects with ids after offset, by name, and
	// how many there are. It leaves out the archived ones, or all others.
	Projects(ctx context.Context, workspaceID string, ids []string, archived bool, offset, limit int) ([]Project, int64, error)
	// CountVisibleWorkItems returns how many work items of the project the actor may view,
	// without the archived ones.
	CountVisibleWorkItems(ctx context.Context, actor Actor, workspaceID, projectID string) (int, error)
}

// ProjectRepo stores projects with their identifiers and trees.
type ProjectRepo interface {
	WithProjectSnapshot(context.Context, func(ProjectSnapshot) error) error
	WithProjectTransaction(context.Context, func(ProjectWriter) error) error
}

// ProjectWriter changes projects inside one transaction. Call its methods with
// the workspace locked.
type ProjectWriter interface {
	peopleLocker
	restrictionWriter
	ProjectReader
	impactWriter
	// InsertScope stores the scope of a new project. InsertNode does it for a
	// folder.
	InsertScope(ctx context.Context, workspaceID string, s Scope) error
	// InsertProject stores p, whose scope exists, with its identifier. It returns
	// ProjectIdentifierTaken when another project of the workspace has or had the
	// identifier.
	InsertProject(ctx context.Context, p Project) error
	// UpdateProject stores p, except whether it is private, and makes its
	// identifier the current one, keeping the former. It fails as InsertProject
	// does. The running timers in a project that is archived or does not track time pause. Call
	// it with the users locked whom PeopleAround returns.
	UpdateProject(ctx context.Context, p Project) error
	nodeInserter
}
