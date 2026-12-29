package biz

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
)

// maxLabels is how many a project can have.
const maxLabels = 500

// Label marks work items of one project. Other projects do not know it.
type Label struct {
	ID, WorkspaceID, ProjectID, Name, Color string
	CreatedAt                               time.Time
	// UpdatedAt is later after every change, so it tells two states apart.
	UpdatedAt time.Time
}

// newLabel gives a label to store a new UUIDv7.
func newLabel(l Label) (Label, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return Label{}, err
	}
	l.ID = id.String()
	return l, nil
}

// TypeSelection is which work item types a project offers.
type TypeSelection struct {
	// Restricted is false while the project offers every type of the workspace, also
	// later ones.
	Restricted bool
	// TypeIDs are the offered types of a restricted project, at least one. They are
	// empty otherwise.
	TypeIDs []string
}

// Offers reports whether a new work item of the project can have the type of the
// workspace.
func (s TypeSelection) Offers(typeID string) bool {
	return !s.Restricted || slices.Contains(s.TypeIDs, typeID)
}

// validate returns InvalidTypeSelection unless s names types among those of the
// workspace, at least one for a restriction and none without it.
func (s TypeSelection) validate(types []WorkItemChoice) error {
	if s.Restricted != (len(s.TypeIDs) > 0) {
		return InvalidTypeSelection
	}
	for _, id := range s.TypeIDs {
		if !slices.ContainsFunc(types, func(t WorkItemChoice) bool { return t.ID == id }) {
			return InvalidTypeSelection
		}
	}
	return nil
}

// WorkItemSettings are what the work items of a project can be.
type WorkItemSettings struct {
	Selection TypeSelection
	// Types are all of the workspace. Selection says which of them the project offers.
	Types []WorkItemChoice
	// Priorities are all of the workspace, the most urgent first.
	Priorities []WorkItemChoice
	// Labels are those of the project by name.
	Labels []Label
	// Scale is what the project estimates with, nil while it does not.
	Scale *EstimationScale
	// ProjectUpdatedAt is the UpdatedAt of the project, from which another selection
	// starts.
	ProjectUpdatedAt time.Time
}

// workItemSettingsReader reads what the work items of a project can be.
type workItemSettingsReader interface {
	ProjectReader
	workItemChoiceReader
	estimationScaleReader
	// TypeSelection returns which types the project offers.
	TypeSelection(ctx context.Context, workspaceID, projectID string) (TypeSelection, error)
	// Labels returns the labels of the project by name.
	Labels(ctx context.Context, workspaceID, projectID string) ([]Label, error)
}

// WorkItemSettingsSnapshot reads the settings and what decides access to them at one
// moment.
type WorkItemSettingsSnapshot interface {
	memberWorkspaceReader
	workItemSettingsReader
}

// WorkItemSettingsRepo stores what the work items of projects can be.
type WorkItemSettingsRepo interface {
	WithWorkItemSettingsSnapshot(context.Context, func(WorkItemSettingsSnapshot) error) error
	WithWorkItemSettingsTransaction(context.Context, func(WorkItemSettingsWriter) error) error
}

// WorkItemSettingsWriter changes the settings inside one transaction, with the workspace
// locked.
type WorkItemSettingsWriter interface {
	workspaceLocker
	approvalKeeper
	workItemSettingsReader
	// SelectTypes stores which types the project offers and gives the project a later
	// UpdatedAt.
	SelectTypes(ctx context.Context, workspaceID, projectID string, s TypeSelection) error
	// SelectEstimationScale stores the scale of the project, empty for none, and gives the
	// project a later UpdatedAt.
	SelectEstimationScale(ctx context.Context, workspaceID, projectID, scaleID string) error
	// Label returns the label with id of the project, or NotFound.
	Label(ctx context.Context, workspaceID, projectID, id string) (Label, error)
	// InsertLabel stores l. It returns LabelNameTaken when the project has a label of
	// that name.
	InsertLabel(ctx context.Context, l Label) error
	// UpdateLabel stores the name and color of l. It fails as InsertLabel does.
	UpdateLabel(ctx context.Context, l Label) error
	// DeleteLabel removes the label from its project.
	DeleteLabel(ctx context.Context, l Label) error
}
