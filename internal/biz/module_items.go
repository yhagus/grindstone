package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
)

// ItemModule is a module as a work item in it knows it.
type ItemModule struct {
	NamedReference
	// Archived is set for one that is set aside, which the work item does not show.
	Archived bool
}

// moduleNames returns the modules that have i, also the archived ones. A history or a move
// that left these out would hide what a restored module has or lost.
func (i WorkItem) moduleNames() []NamedReference {
	names := make([]NamedReference, len(i.Modules))
	for n, m := range i.Modules {
		names[n] = m.NamedReference
	}
	return names
}

// moduleItemWriter changes which work items modules have.
type moduleItemWriter interface {
	itemSetWriter
	// ModuleItems returns the IDs of the work items that the module has, also of those in the
	// Trash.
	ModuleItems(ctx context.Context, m Module) ([]string, error)
	// AddModuleItems gives the module the work items with ids, none of which it has.
	AddModuleItems(ctx context.Context, m Module, ids []string) error
	// RemoveModuleItem takes the work item out of the module.
	RemoveModuleItem(ctx context.Context, m Module, itemID string) error
}

// Items returns limit of the work items of the module with id after offset, the newest
// first, and how many there are. It leaves out the archived ones and those of which the actor
// may not view the modules.
func (uc ModuleUsecase) Items(ctx context.Context, actor Actor, workspaceID, projectID, id string, offset, limit int) (page []ReachedWorkItem, total int, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r ModuleReader, workspaceID string) error {
		viewer, err := reachModules(ctx, r, actor, workspaceID, projectID)
		if err != nil {
			return err
		}
		m, err := findModule(ctx, r, viewer, id)
		if err != nil {
			return err
		}
		page, total, err = viewer.page(ctx, r, m.ID, offset, limit)
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	return page, total, nil
}

// AddItems adds the work items with ids to the module with id, all of them or none. One that
// the module has already stays there. It fails as changeItems does.
func (uc ModuleUsecase) AddItems(ctx context.Context, actor Actor, workspaceID, projectID, id string, ids []string) (_ ReachedModule, err error) {
	ids = canonicalIDs(ids)
	event := moduleEvent(AuditModuleAddItems, workspaceID, projectID, id)
	event.Details["item_ids"] = ids
	defer func() { auditRefusal(ctx, uc.Audit, event, err) }()
	var saved ReachedModule
	err = uc.changeItems(ctx, actor, workspaceID, projectID, id, ids, func(w ModuleWriter, m Module, items []WorkItem) error {
		present, err := w.ModuleItems(ctx, m)
		if err != nil {
			return err
		}
		added := slices.DeleteFunc(items, func(i WorkItem) bool { return slices.Contains(present, i.ID) })
		if len(added) > 0 {
			if err := w.AddModuleItems(ctx, m, workItemIDs(added)); err != nil {
				return err
			}
			if err := recordItemSets(ctx, w, uc.Outbox, actor, added); err != nil {
				return err
			}
		}
		saved, err = readModule(ctx, w, actor, m.WorkspaceID, m.ProjectID, m.ID)
		return err
	})
	if err != nil {
		return ReachedModule{}, err
	}
	return saved, nil
}

// RemoveItem takes the work item with itemID out of the module with id. It returns NotFound
// unless the module has the work item and the actor may view it, and otherwise fails as
// changeItems does.
func (uc ModuleUsecase) RemoveItem(ctx context.Context, actor Actor, workspaceID, projectID, id, itemID string) (err error) {
	itemID = strings.ToLower(itemID)
	event := moduleEvent(AuditModuleRemoveItem, workspaceID, projectID, id)
	event.Details["item_id"] = itemID
	defer func() { auditRefusal(ctx, uc.Audit, event, err) }()
	err = uc.changeItems(ctx, actor, workspaceID, projectID, id, []string{itemID}, func(w ModuleWriter, m Module, items []WorkItem) error {
		present, err := w.ModuleItems(ctx, m)
		if err != nil {
			return err
		}
		if !slices.Contains(present, itemID) {
			return NotFound
		}
		if err := w.RemoveModuleItem(ctx, m, itemID); err != nil {
			return err
		}
		return recordItemSets(ctx, w, uc.Outbox, actor, items)
	})
	if errors.Is(err, UnknownSetItem) {
		return NotFound
	}
	return err
}

// changeItems runs change with the module with id, which the actor has to find, and the work
// items with ids, with the workspace locked. It fails as itemSetViewer.choose does, with
// ModuleArchived for the module.
func (uc ModuleUsecase) changeItems(ctx context.Context, actor Actor, workspaceID, projectID, id string, ids []string, change func(w ModuleWriter, m Module, items []WorkItem) error) error {
	return uc.Repo.WithModuleTransaction(ctx, func(w ModuleWriter) error {
		workspace, err := lockAround(ctx, w, actor, workspaceID, projectID)
		if err != nil {
			return err
		}
		viewer, err := reachModules(ctx, w, actor, workspace.ID, projectID)
		if err != nil {
			return err
		}
		m, err := findModule(ctx, w, viewer, id)
		if err != nil {
			return err
		}
		items, err := viewer.choose(ctx, w, ids, m.requireUnarchived)
		if err != nil {
			return err
		}
		return change(w, m, items)
	})
}
