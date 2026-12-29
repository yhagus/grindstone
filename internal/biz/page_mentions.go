package biz

import "context"

// MentionableMembers returns limit of the members whom the page can mention after offset, by name,
// and how many there are: those with an enabled Staff identity who can view it now, as mentionable
// decides for its comments. query is a part of their name or address in any case. The actor has to
// be able to comment on the page or to edit it, because nobody else mentions anyone there.
func (uc PageUsecase) MentionableMembers(ctx context.Context, actor Actor, workspaceID, id, query string, offset, limit int) (found []Member, total int, err error) {
	err = uc.Repo.WithPageSnapshot(ctx, func(r PageSnapshot) error {
		page, rights, err := RequirePage(ctx, r, actor, workspaceID, id)
		if err != nil {
			return err
		}
		if !rights.Allows(CommentPage) && !rights.Allows(EditPage) {
			return Forbidden
		}
		found, total, err = findStaff(ctx, r, page.WorkspaceID, query, offset, limit, page.viewableBy)
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	return found, total, nil
}
