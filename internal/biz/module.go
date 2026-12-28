package biz

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
)

// maxActiveModules is how many modules of a project a new one can join. Archived ones do not
// count, and a restored one always has room.
const maxActiveModules = 200

// ModuleStatus is what people say about a module. It follows from nothing.
type ModuleStatus string

// ModuleBacklog is the status of a new module. api/workspace/v1/module.proto names the others.
const ModuleBacklog ModuleStatus = "BACKLOG"

// ModuleLink leads to something about a module.
type ModuleLink struct{ Title, URL string }

// Module is a deliverable by which a project groups work. IDs are written as PostgreSQL
// returns them.
type Module struct {
	ID, WorkspaceID, ProjectID, Name, Description string
	// Lead is a member of the workspace, or empty. Members are ordered by name. Neither gives
	// any authority.
	Lead    NamedReference
	Members []NamedReference
	Status  ModuleStatus
	// StartDate and DueDate are written as YYYY-MM-DD, or empty.
	StartDate, DueDate string
	Links              []ModuleLink
	// ArchivedAt is nil unless the module is set aside. It keeps its work items meanwhile.
	ArchivedAt *time.Time
	CreatedAt  time.Time
	// UpdatedAt is later after every change of the module itself, so it tells two states
	// apart. Another work item is no such change.
	UpdatedAt time.Time
}

// validate returns InvalidStartDate, InvalidDueDate or InvalidModuleLink for what the rules of
// the request cannot refuse.
func (m Module) validate() error {
	if err := requireDates(m.StartDate, m.DueDate); err != nil {
		return err
	}
	for i, l := range m.Links {
		if !isWebLink(l.URL) {
			return RefusedEntry{ModuleLinkEntry, i, InvalidModuleLink}
		}
	}
	return nil
}

// requireUnarchived returns ModuleArchived when m is set aside. Then nothing but its deletion
// and its restoration changes it.
func (m Module) requireUnarchived() error {
	if m.ArchivedAt != nil {
		return ModuleArchived
	}
	return nil
}

// requirePeople returns ProjectLeadIneligible or ModuleMemberIneligible unless the lead and
// members of m are eligible in p, as eligiblePeople describes. Those of before may stay, also
// when they lost access since.
func (m Module) requirePeople(ctx context.Context, r staffReader, p Project, before Module) error {
	stays := func(member NamedReference) bool {
		return slices.ContainsFunc(before.Members, func(b NamedReference) bool { return b.ID == member.ID })
	}
	joining := slices.DeleteFunc(slices.Clone(m.Members), stays)
	newLead := m.Lead.ID != "" && m.Lead.ID != before.Lead.ID
	if !newLead && len(joining) == 0 {
		return nil
	}
	eligible, err := eligiblePeople(ctx, r, p)
	if err != nil {
		return err
	}
	if newLead && !eligible(m.Lead.ID) {
		return ProjectLeadIneligible
	}
	if slices.ContainsFunc(joining, func(member NamedReference) bool { return !eligible(member.ID) }) {
		return ModuleMemberIneligible
	}
	return nil
}

// ReachedModule is a module as one user finds it.
type ReachedModule struct {
	Module
	// Limited is set for a user who reaches only a part of the project. Leave out the
	// description, members and links then.
	Limited bool
	// Progress is about the work items whose modules the user may view.
	Progress ItemProgress
}

// moduleReader reads the modules of a project and decides who finds them.
type moduleReader interface {
	itemSetReader
	// Modules returns the modules of the project by name. They are the archived ones, or all
	// others.
	Modules(ctx context.Context, workspaceID, projectID string, archived bool) ([]Module, error)
	// Module returns the module with id of the project, or NotFound.
	Module(ctx context.Context, workspaceID, projectID, id string) (Module, error)
}

// ModuleReader reads the modules of a project with their work items at one moment.
type ModuleReader interface {
	memberWorkspaceReader
	moduleReader
	itemSetPageReader
}

// ModuleRepo stores the modules of projects.
type ModuleRepo interface {
	// WithModuleReader runs fn on one snapshot of the database.
	WithModuleReader(context.Context, func(ModuleReader) error) error
	WithModuleTransaction(context.Context, func(ModuleWriter) error) error
}

// ModuleWriter changes modules inside one transaction. Call its methods with the workspace
// locked.
type ModuleWriter interface {
	peopleLocker
	moduleReader
	moduleItemWriter
	staffReader
	// InsertModule stores m, which is not archived.
	InsertModule(ctx context.Context, m Module) error
	// UpdateModule stores everything about m but its archiving and makes its UpdatedAt later.
	UpdateModule(ctx context.Context, m Module) error
	// ArchiveModule stores since when m is set aside, nil for not at all, and makes its
	// UpdatedAt later.
	ArchiveModule(ctx context.Context, m Module, since *time.Time) error
	// DeleteModule removes the module and leaves its work items.
	DeleteModule(ctx context.Context, m Module) error
}

// newModule gives a module to store a new UUIDv7.
func newModule(m Module) (Module, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return Module{}, err
	}
	m.ID = id.String()
	return m, nil
}

// reachModules returns how the actor finds the modules of the project, as reachItemSets does.
func reachModules(ctx context.Context, r moduleReader, actor Actor, workspaceID, projectID string) (itemSetViewer, error) {
	return reachItemSets(ctx, r, actor, workspaceID, projectID, ModulesField)
}

// reachModule returns the module with id and how the actor finds the modules of the project. It
// returns NotFound unless they find this one.
func reachModule(ctx context.Context, r moduleReader, actor Actor, workspaceID, projectID, id string) (itemSetViewer, Module, error) {
	viewer, err := reachModules(ctx, r, actor, workspaceID, projectID)
	if err != nil {
		return itemSetViewer{}, Module{}, err
	}
	m, err := r.Module(ctx, viewer.project.WorkspaceID, viewer.project.ID, id)
	if err != nil {
		return itemSetViewer{}, Module{}, err
	}
	if !viewer.finds(m.ID) {
		return itemSetViewer{}, Module{}, NotFound
	}
	return viewer, m, nil
}

// reachedModules returns those of modules that the user finds, with how far each is for them.
func reachedModules(ctx context.Context, r moduleReader, viewer itemSetViewer, modules ...Module) ([]ReachedModule, error) {
	progress, err := viewer.progress(ctx, r)
	if err != nil {
		return nil, err
	}
	var found []ReachedModule
	for _, m := range modules {
		if viewer.finds(m.ID) {
			found = append(found, ReachedModule{Module: m, Limited: viewer.limited, Progress: progress(m.ID)})
		}
	}
	return found, nil
}

// readModule returns the module with id as the actor finds it, or NotFound.
func readModule(ctx context.Context, r moduleReader, actor Actor, workspaceID, projectID, id string) (ReachedModule, error) {
	viewer, m, err := reachModule(ctx, r, actor, workspaceID, projectID, id)
	if err != nil {
		return ReachedModule{}, err
	}
	reached, err := reachedModules(ctx, r, viewer, m)
	if err != nil {
		return ReachedModule{}, err
	}
	return reached[0], nil
}
