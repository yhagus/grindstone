package biz

import "context"

// subscriptionReader reads who follows a work item or a page.
type subscriptionReader interface {
	// IsFollowing reports whether the user follows the subject.
	IsFollowing(ctx context.Context, on Subject, userID string) (bool, error)
}

// subscriptionWriter changes who follows a work item or a page. Those who create one, are assigned to it
// or comment on it follow it from the same transaction on, without a call of SetFollowing, unless they stopped
// before.
type subscriptionWriter interface {
	// SetFollowing makes the user follow the subject or stop. Repeating either changes nothing.
	SetFollowing(ctx context.Context, workspaceID string, on Subject, userID string, following bool) error
}

// Follow makes the actor follow the work item with id, or stop, and reports which. It returns
// NotFound unless they may view the work item. One that is archived can be followed as well.
func (uc WorkItemUsecase) Follow(ctx context.Context, actor Actor, workspaceID, id string, following bool) (bool, error) {
	err := uc.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		i, err := w.WorkItem(ctx, workspace.ID, id)
		if err != nil {
			return err
		}
		if _, err := reachWorkItem(ctx, w, actor, i); err != nil {
			return err
		}
		return w.SetFollowing(ctx, workspace.ID, i.subject(), actor.UserID, following)
	})
	return following && err == nil, err
}
