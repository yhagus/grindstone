package biz

import "context"

// workspaceSeeder stores what a workspace starts with.
type workspaceSeeder interface {
	presetWriter
	categorySeeder
}

// seedWorkspace adds the presets and the status categories to the workspace, which
// is locked or new, unless it received them before.
func seedWorkspace(ctx context.Context, w workspaceSeeder, workspace Workspace, catalog WorkspaceCatalog) error {
	if workspace.PresetsSeededAt == nil {
		if err := seedPresets(ctx, w, workspace, catalog); err != nil {
			return err
		}
	}
	if workspace.CategoriesSeededAt == nil {
		return seedCategories(ctx, w, workspace.ID)
	}
	return nil
}

// WorkspaceSeedRepo finds the workspaces that are older than something that
// workspaces start with.
type WorkspaceSeedRepo interface {
	// UnseededWorkspace returns a workspace that never received its presets or its
	// status categories, if there is one.
	UnseededWorkspace(ctx context.Context) (w Workspace, found bool, err error)
	WithWorkspaceTransaction(context.Context, func(WorkspaceWriter) error) error
}

// SeedWorkspaces adds the presets and the status categories to every workspace that
// never received them, each workspace in a transaction of its own. It leaves
// everything else as the members customized it.
func SeedWorkspaces(ctx context.Context, repo WorkspaceSeedRepo, catalog WorkspaceCatalog) error {
	for {
		next, found, err := repo.UnseededWorkspace(ctx)
		if err != nil || !found {
			return err
		}
		err = repo.WithWorkspaceTransaction(ctx, func(w WorkspaceWriter) error {
			if err := w.LockUsers(ctx, next.OwnerID); err != nil {
				return err
			}
			workspace, err := w.LockWorkspace(ctx, next.ID, next.OwnerID)
			if err != nil {
				return err
			}
			// A transfer came first, so look again.
			if workspace.OwnerID != next.OwnerID {
				return nil
			}
			return seedWorkspace(ctx, w, workspace, catalog)
		})
		if err != nil {
			return err
		}
	}
}
