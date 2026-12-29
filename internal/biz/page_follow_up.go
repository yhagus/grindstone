package biz

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
)

// PageFollowUpUsecase leads from the text of a page to work items, and back. Everything needs a view of
// the page, and returns NotFound without one.
type PageFollowUpUsecase struct {
	Items    WorkItemUsecase
	Contents PageContents
}

// SourcePassage is the piece of a page from which a work item was created. Its page can have changed
// since: PageFollowUpUsecase.Passage tells where the text is now.
type SourcePassage struct {
	ID    string
	Page  NamedReference
	Quote string
}

// CreateItem creates the work item that n describes from the selected text of the page, as
// WorkItemUsecase.Create does and with every failure of it, and links the two. The page stays as it
// is, so it takes no more than a view of it. References in the description that lead nowhere at the new
// work item become words. It returns PassageLimit and UnknownPassage.
//
// The key belongs to one creation on the page: a repeated call with it creates nothing and returns the
// work item of the first one, whatever else it says, or NotFound when the actor may not view that
// any more.
func (uc PageFollowUpUsecase) CreateItem(ctx context.Context, actor Actor, workspaceID, pageID, key string, selection PageAnchor, n NewWorkItem) (saved ReachedWorkItem, err error) {
	n, key, pageID = n.canonicalized(), strings.ToLower(key), strings.ToLower(pageID)
	n.losesReferences = true
	event := AuditEvent{Action: AuditWorkItemCreate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"list_id": n.ListID, "page_id": pageID}}
	defer func() { uc.Items.auditRefusal(ctx, event, err) }()
	if err := requireBounded(n.CustomFields); err != nil {
		return ReachedWorkItem{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return ReachedWorkItem{}, err
	}
	err = uc.Items.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		workspace, err := lockAround(ctx, w, actor, workspaceID, n.ListID, n.people()...)
		if err != nil {
			return err
		}
		page, _, err := RequirePage(ctx, w, actor, workspace.ID, pageID)
		if err != nil {
			return err
		}
		// The lock of the workspace is held, so a concurrent call with the key is over.
		former, err := w.CreatedPassage(ctx, page.ID, key)
		switch {
		case err == nil:
			saved, err = reachConverted(ctx, w, actor, workspace.ID, former.ItemID)
			return err
		case !errors.Is(err, NotFound):
			return err
		}
		if err := requireRoomForPassage(ctx, w, page.ID, false); err != nil {
			return err
		}
		open, err := uc.Contents.openText(ctx, w, page.ID)
		if err != nil {
			return err
		}
		passage, err := open.selected(selection)
		if err != nil {
			return err
		}
		created, err := uc.Items.create(ctx, w, actor, workspace.ID, n)
		if err != nil {
			return err
		}
		passage.ID, passage.WorkspaceID, passage.PageID, passage.CreationKey, passage.ItemID = id.String(), workspace.ID, page.ID, key, created.ID
		if err := w.InsertPassage(ctx, passage); err != nil {
			return err
		}
		saved, err = created.detailed(ctx, w, actor)
		return err
	})
	if err != nil {
		return ReachedWorkItem{}, err
	}
	return saved, nil
}

// Passage returns the passage of the page with id, which is that of a SourcePassage or the ID of the
// comment that started a thread, with the place where it is now.
func (uc PageFollowUpUsecase) Passage(ctx context.Context, actor Actor, workspaceID, pageID, id string) (reached ReachedPassage, err error) {
	err = uc.Items.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		page, _, err := RequirePage(ctx, r, actor, workspaceID, strings.ToLower(pageID))
		if err != nil {
			return err
		}
		passage, err := r.Passage(ctx, page.ID, strings.ToLower(id))
		if err != nil {
			return err
		}
		open, err := uc.Contents.openText(ctx, r, page.ID)
		if err != nil {
			return err
		}
		reached, err = open.reach(passage)
		return err
	})
	return reached, err
}

// sourcePassage returns the passage from which i was created, or nil without one or when the actor may
// not view its page now.
func (i ReachedWorkItem) sourcePassage(ctx context.Context, r itemDetailReader, actor Actor) (*SourcePassage, error) {
	passage, err := r.ItemPassage(ctx, i.WorkspaceID, i.ID)
	if err != nil || passage == nil {
		return nil, err
	}
	pages, err := visiblePages(ctx, r, actor, i.WorkspaceID, []string{passage.PageID})
	if err != nil || len(pages) == 0 {
		return nil, err
	}
	return &SourcePassage{ID: passage.ID, Page: NamedReference{ID: pages[0].ID, Name: pages[0].Title}, Quote: passage.Quote}, nil
}

// Following reports whether the actor follows the page with id.
func (uc PageFollowUpUsecase) Following(ctx context.Context, actor Actor, workspaceID, id string) (following bool, err error) {
	err = uc.Items.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		page, _, err := RequirePage(ctx, r, actor, workspaceID, strings.ToLower(id))
		if err != nil {
			return err
		}
		following, err = r.IsFollowing(ctx, page.subject(), actor.UserID)
		return err
	})
	return following, err
}

// Follow makes the actor follow the page with id, or stop, and reports which.
func (uc PageFollowUpUsecase) Follow(ctx context.Context, actor Actor, workspaceID, id string, following bool) (bool, error) {
	err := uc.Items.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		page, _, err := RequirePage(ctx, w, actor, workspace.ID, strings.ToLower(id))
		if err != nil {
			return err
		}
		return w.SetFollowing(ctx, workspace.ID, page.subject(), actor.UserID, following)
	})
	return following && err == nil, err
}
