package biz

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// CategoryEffect says how the work in the statuses of a category counts in reports.
type CategoryEffect string

const (
	EffectNotStarted CategoryEffect = "not_started"
	EffectInProgress CategoryEffect = "in_progress"
	EffectCompleted  CategoryEffect = "completed"
	EffectCancelled  CategoryEffect = "cancelled"
)

// maxStatusCategories is how many a workspace can have. The request that orders
// them has room for no more.
const maxStatusCategories = 100

// StatusCategory groups statuses of a workspace. Its flags alone decide what it
// means for reports, never its name.
type StatusCategory struct {
	ID, WorkspaceID, Name, Color string
	// At most one of these is set.
	IsStarted, IsCompleted, IsCancelled bool
	CreatedAt                           time.Time
	// UpdatedAt is later after every change of the category itself. Another place
	// in the order leaves it as it is.
	UpdatedAt time.Time
}

// newStatusCategory gives a category to store a new UUIDv7.
func newStatusCategory(c StatusCategory) (StatusCategory, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return StatusCategory{}, err
	}
	c.ID = id.String()
	return c, nil
}

// Effect returns what the flags of c mean.
func (c StatusCategory) Effect() CategoryEffect {
	switch {
	case c.IsStarted:
		return EffectInProgress
	case c.IsCompleted:
		return EffectCompleted
	case c.IsCancelled:
		return EffectCancelled
	default:
		return EffectNotStarted
	}
}

// requireOneEffect returns AmbiguousCategory when more than one flag is set.
func (c StatusCategory) requireOneEffect() error {
	if c.IsStarted && c.IsCompleted || c.IsStarted && c.IsCancelled || c.IsCompleted && c.IsCancelled {
		return AmbiguousCategory
	}
	return nil
}

// statusCategoryReader reads the categories of a workspace.
type statusCategoryReader interface {
	// StatusCategories returns all categories of the workspace in their order.
	StatusCategories(ctx context.Context, workspaceID string) ([]StatusCategory, error)
}

// statusCategoryInserter adds a category to a workspace.
type statusCategoryInserter interface {
	// InsertStatusCategory stores c as the last of its workspace. It returns
	// StatusCategoryNameTaken when the workspace has a category of that name.
	InsertStatusCategory(ctx context.Context, c StatusCategory) error
}

// categorySeeder stores the categories a workspace starts with.
type categorySeeder interface {
	statusCategoryReader
	statusCategoryInserter
	// MarkCategoriesSeeded keeps later seeds away from the categories of the
	// workspace.
	MarkCategoriesSeeded(ctx context.Context, workspaceID string) error
}

// seedCategories adds the starting categories to the workspace, which is locked or
// new. It leaves out those whose name a category has already.
func seedCategories(ctx context.Context, w categorySeeder, workspaceID string) error {
	existing, err := w.StatusCategories(ctx, workspaceID)
	if err != nil {
		return err
	}
	taken := map[string]bool{}
	for _, c := range existing {
		taken[c.Name] = true
	}
	for _, c := range []StatusCategory{
		{Name: "Backlog", Color: "#8b8d98"},
		{Name: "Unstarted", Color: "#3e63dd"},
		{Name: "Started", Color: "#f5a524", IsStarted: true},
		{Name: "Completed", Color: "#30a46c", IsCompleted: true},
		{Name: "Cancelled", Color: "#e5484d", IsCancelled: true},
	} {
		if taken[c.Name] {
			continue
		}
		c.WorkspaceID = workspaceID
		if c, err = newStatusCategory(c); err != nil {
			return err
		}
		if err := w.InsertStatusCategory(ctx, c); err != nil {
			return err
		}
	}
	return w.MarkCategoriesSeeded(ctx, workspaceID)
}

// StatusCategoryRepo stores the categories of workspaces.
type StatusCategoryRepo interface {
	memberWorkspaceReader
	statusCategoryReader
	WithStatusCategoryTransaction(context.Context, func(StatusCategoryWriter) error) error
}

// StatusCategoryWriter changes categories inside one transaction, with the
// workspace locked.
type StatusCategoryWriter interface {
	workspaceLocker
	statusCategoryReader
	statusCategoryInserter
	// StatusCategory returns the category with id of the workspace, or NotFound.
	StatusCategory(ctx context.Context, workspaceID, id string) (StatusCategory, error)
	// UpdateStatusCategory stores the name, color and flags of c. It fails as
	// InsertStatusCategory does.
	UpdateStatusCategory(ctx context.Context, c StatusCategory) error
	// ArrangeStatusCategories gives the categories the order of ids, which name
	// every category of the workspace.
	ArrangeStatusCategories(ctx context.Context, workspaceID string, ids []string) error
	// StatusCategoryInUse reports whether a status of any workflow is in the category.
	StatusCategoryInUse(ctx context.Context, workspaceID, id string) (bool, error)
	// DeleteStatusCategory removes a category that is not in use.
	DeleteStatusCategory(ctx context.Context, workspaceID, id string) error
}
