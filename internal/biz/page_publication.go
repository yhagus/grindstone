package biz

import "context"

// pagePublications returns what somebody knows about the publications of pages that they may view, by the ID of
// the page. s covers the scopes of the pages.
func (s AccessState) pagePublications(ctx context.Context, r publicationReader, userID, workspaceID string, pages []Page) (map[string]PublicationState, error) {
	enabled, err := r.PublicSharing(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(pages))
	for i, p := range pages {
		ids[i] = p.ID
	}
	published, err := r.Publications(ctx, workspaceID, PagePublication, ids)
	if err != nil {
		return nil, err
	}
	states := make(map[string]PublicationState, len(pages))
	for _, p := range pages {
		var current *Publication
		if found, is := published[p.ID]; is {
			current = &found
		}
		states[p.ID] = newPublicationState(enabled, current, s.publishesPage(userID, p.PageAccess), s.withdrawsPage(userID, p.PageAccess))
	}
	return states, nil
}

// publishesPage reports whether the user, who may view the page, may publish it. That always needs PublishPage at
// its scope. Where an audience replaces the roles, only its owner can add everybody to it: whoever was
// selected there holds what the owner gave them, and nobody can give this. The owner of a page
// below such a one is no exception, because the audience above was not their choice.
func (s AccessState) publishesPage(userID string, a PageAccess) bool {
	return s.Decide(userID, a.ScopeID).Allows(PublishPage) && (a.Audience == nil || a.Audience.OwnerID == userID)
}

// withdrawsPage reports whether the user, who may view the page, may end its publication. This only takes readers
// away, so PublishPage is enough whatever the audience is, and the owners of the page and of its audience need nothing.
func (s AccessState) withdrawsPage(userID string, a PageAccess) bool {
	return a.OwnerID == userID || a.Audience != nil && a.Audience.OwnerID == userID || s.Decide(userID, a.ScopeID).Allows(PublishPage)
}

// Publish lets everybody who has the link read the page with id, without what is around it. publishesPage says
// who may. A page that is published stays so, with the same link. Publish returns PublicSharingDisabled while the
// installation lets nobody in.
func (uc PageUsecase) Publish(ctx context.Context, actor Actor, workspaceID, id string) (ReachedPage, error) {
	return uc.change(ctx, actor, workspaceID, id, pageChange{
		action: AuditPagePublish, permission: ViewPage, details: map[string]any{},
		apply: func(w PageWriter, page Page, _ PageRights) error {
			state, err := w.ActorAccess(ctx, actor, page.WorkspaceID, page.ScopeID)
			if err != nil {
				return err
			}
			if !state.publishesPage(actor.UserID, page.PageAccess) {
				return Forbidden
			}
			return publish(ctx, w, actor, Publication{WorkspaceID: page.WorkspaceID, Of: page.published(), AudienceID: page.audienceID(),
				PlaceAudienceID: state.audienceOf(page.ScopeID)})
		},
	})
}

// Withdraw ends the link to the page with id for good, also in an archived project and while public sharing is off.
// withdrawsPage says who may. A page that is not published stays as it is.
func (uc PageUsecase) Withdraw(ctx context.Context, actor Actor, workspaceID, id string) (ReachedPage, error) {
	return uc.change(ctx, actor, workspaceID, id, pageChange{
		action: AuditPageWithdraw, permission: ViewPage, whenArchived: true, details: map[string]any{},
		apply: func(w PageWriter, page Page, _ PageRights) error {
			state, err := w.ActorAccess(ctx, actor, page.WorkspaceID, page.ScopeID)
			if err != nil {
				return err
			}
			if !state.withdrawsPage(actor.UserID, page.PageAccess) {
				return Forbidden
			}
			return withdraw(ctx, w, actor, page.WorkspaceID, page.published())
		},
	})
}

// Publications returns who published and withdrew the page with id, the latest first. Whoever may view the page may
// know.
func (uc PageUsecase) Publications(ctx context.Context, actor Actor, workspaceID, id string) (history []PublicationEntry, err error) {
	err = uc.Repo.WithPageSnapshot(ctx, func(r PageSnapshot) error {
		page, _, err := RequirePage(ctx, r, actor, workspaceID, id)
		if err != nil {
			return err
		}
		publications, err := r.PublicationsOf(ctx, page.WorkspaceID, page.published())
		history = publicationHistory(publications)
		return err
	})
	return history, err
}
