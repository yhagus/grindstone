package biz

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// ChoiceKind names a catalog of a workspace from which work items take a value. The
// kinds share their rules, and choiceRules holds what differs.
type ChoiceKind string

const (
	// TypeChoice is the kind of work that an item is.
	TypeChoice ChoiceKind = "work_item_type"
	// PriorityChoice is how urgent an item is. The first of them is the most urgent.
	PriorityChoice ChoiceKind = "work_item_priority"
)

// WorkItemChoice is a work item type or priority of a workspace. Its name confers
// nothing.
type WorkItemChoice struct {
	ID, WorkspaceID, Name, Color string
	// Icon is empty for the default one.
	Icon string
	// Description is always empty for a priority.
	Description string
	CreatedAt   time.Time
	// UpdatedAt is later after every change of the choice itself. Another place in
	// the order leaves it as it is.
	UpdatedAt time.Time
}

// choiceRules are what a kind does not share with the others.
type choiceRules struct {
	// limit is how many a workspace can have. The request that orders them has room
	// for no more.
	limit                     int
	changed, nameTaken, inUse Failure
	// detail names the ID of a choice in the audit trail.
	detail                          string
	create, update, reorder, delete AuditAction
	// seeds are what a workspace starts with, in order.
	seeds []WorkItemChoice
}

func (k ChoiceKind) rules() choiceRules {
	if k == PriorityChoice {
		return choiceRules{
			limit: 50, changed: PriorityChanged, nameTaken: PriorityNameTaken, inUse: PriorityInUse, detail: "priority_id",
			create: AuditPriorityCreate, update: AuditPriorityUpdate, reorder: AuditPriorityReorder, delete: AuditPriorityDelete,
			seeds: []WorkItemChoice{
				{Name: "Urgent", Icon: "octagon-alert", Color: "#e5484d"},
				{Name: "High", Icon: "signal-high", Color: "#f76b15"},
				{Name: "Medium", Icon: "signal-medium", Color: "#f5a524"},
				{Name: "Low", Icon: "signal-low", Color: "#3e63dd"},
				{Name: "None", Icon: "minus", Color: "#8b8d98"},
			},
		}
	}
	return choiceRules{
		limit: 100, changed: WorkItemTypeChanged, nameTaken: WorkItemTypeNameTaken, inUse: WorkItemTypeInUse, detail: "type_id",
		create: AuditWorkItemTypeCreate, update: AuditWorkItemTypeUpdate, reorder: AuditWorkItemTypeReorder, delete: AuditWorkItemTypeDelete,
		seeds: []WorkItemChoice{
			{Name: "Task", Icon: "list-checks", Color: "#3e63dd"},
			{Name: "Bug", Icon: "bug", Color: "#e5484d"},
			{Name: "Feature", Icon: "star", Color: "#30a46c"},
			{Name: "Epic", Icon: "layers", Color: "#8e4ec6"},
			{Name: "Improvement", Icon: "wrench", Color: "#0091ff"},
			{Name: "Research", Icon: "lightbulb", Color: "#f5a524"},
		},
	}
}

// NameTaken returns the failure for a name that another choice of the kind has.
func (k ChoiceKind) NameTaken() Failure { return k.rules().nameTaken }

// newWorkItemChoice gives a choice to store a new UUIDv7.
func newWorkItemChoice(c WorkItemChoice) (WorkItemChoice, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return WorkItemChoice{}, err
	}
	c.ID = id.String()
	return c, nil
}

// workItemChoiceReader reads the catalogs of a workspace.
type workItemChoiceReader interface {
	// WorkItemChoices returns all choices of the kind in the workspace, in their order.
	WorkItemChoices(ctx context.Context, kind ChoiceKind, workspaceID string) ([]WorkItemChoice, error)
}

// workItemChoiceInserter adds a choice to a workspace.
type workItemChoiceInserter interface {
	// InsertWorkItemChoice stores c as the last of its kind in its workspace. It returns
	// the NameTaken of the kind when the workspace has one of that name.
	InsertWorkItemChoice(ctx context.Context, kind ChoiceKind, c WorkItemChoice) error
}

// choiceSeeder stores the catalogs that a workspace starts with.
type choiceSeeder interface {
	workItemChoiceReader
	workItemChoiceInserter
	relationshipKindSeeder
	// MarkWorkItemCatalogsSeeded keeps later seeds away from the catalogs of the
	// workspace.
	MarkWorkItemCatalogsSeeded(ctx context.Context, workspaceID string) error
}

// seedWorkItemCatalogs adds the starting types, priorities and kinds of relationships to the
// workspace, which is locked or new. It leaves out the types and priorities whose name is
// there already.
func seedWorkItemCatalogs(ctx context.Context, w choiceSeeder, workspaceID string) error {
	for _, kind := range []ChoiceKind{TypeChoice, PriorityChoice} {
		existing, err := w.WorkItemChoices(ctx, kind, workspaceID)
		if err != nil {
			return err
		}
		taken := map[string]bool{}
		for _, c := range existing {
			taken[c.Name] = true
		}
		for _, c := range kind.rules().seeds {
			if taken[c.Name] {
				continue
			}
			c.WorkspaceID = workspaceID
			if c, err = newWorkItemChoice(c); err != nil {
				return err
			}
			if err := w.InsertWorkItemChoice(ctx, kind, c); err != nil {
				return err
			}
		}
	}
	if err := seedRelationshipKinds(ctx, w, workspaceID); err != nil {
		return err
	}
	return w.MarkWorkItemCatalogsSeeded(ctx, workspaceID)
}

// WorkItemChoiceRepo stores the types and priorities of workspaces.
type WorkItemChoiceRepo interface {
	memberWorkspaceReader
	workItemChoiceReader
	WithWorkItemChoiceTransaction(context.Context, func(WorkItemChoiceWriter) error) error
}

// WorkItemChoiceWriter changes types and priorities inside one transaction, with the
// workspace locked.
type WorkItemChoiceWriter interface {
	workspaceLocker
	workItemChoiceReader
	workItemChoiceInserter
	// WorkItemChoice returns the choice with id of the workspace, or NotFound.
	WorkItemChoice(ctx context.Context, kind ChoiceKind, workspaceID, id string) (WorkItemChoice, error)
	// UpdateWorkItemChoice stores the name, icon, color and description of c. It fails
	// as InsertWorkItemChoice does.
	UpdateWorkItemChoice(ctx context.Context, kind ChoiceKind, c WorkItemChoice) error
	// ArrangeWorkItemChoices gives the choices the order of ids, which name every one
	// of the kind in the workspace.
	ArrangeWorkItemChoices(ctx context.Context, kind ChoiceKind, workspaceID string, ids []string) error
	// IsOnlyTypeOfProject reports whether a restricted project, also one in the Trash,
	// offers no other type.
	IsOnlyTypeOfProject(ctx context.Context, workspaceID, typeID string) (bool, error)
	// IsWorkItemChoiceUsed reports whether a work item, also one in the Trash, has the
	// choice.
	IsWorkItemChoiceUsed(ctx context.Context, kind ChoiceKind, workspaceID, id string) (bool, error)
	// DeleteWorkItemChoice removes a choice that nothing needs. A restricted project
	// no longer offers it.
	DeleteWorkItemChoice(ctx context.Context, kind ChoiceKind, workspaceID, id string) error
}
