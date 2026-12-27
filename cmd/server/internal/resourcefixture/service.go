// Package resourcefixture has operations on work items that only tests use. A
// server built with the tag resourcefixture registers them. The decisions, the
// lock and the transaction are those of the product; only the items are not.
package resourcefixture

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"grindstone/internal/biz"
	"grindstone/internal/data"
	"grindstone/internal/service"
)

// Service serves the operations of FixtureService.
type Service struct {
	Store *data.Store
	Items Items
}

func currentActor(ctx context.Context) biz.Actor {
	caller := service.Current(ctx)
	return biz.Actor{UserID: caller.Profile.ID, Identity: caller.Active}
}

// GetItem returns the item to those who may view it.
func (s *Service) GetItem(ctx context.Context, in *GetItemRequest) (*ItemView, error) {
	actor := currentActor(ctx)
	workspace, err := s.Store.MemberWorkspace(ctx, in.WorkspaceId, actor.UserID)
	if err != nil {
		return nil, err
	}
	var view *ItemView
	err = s.Store.WithAccessTransaction(ctx, func(tx *gorm.DB, w biz.AccessWriter) error {
		found, resource, err := findItem(tx, workspace.ID, in.Id)
		if err != nil {
			return err
		}
		if err := biz.RequireActions(ctx, w, actor, workspace.ID, resource, biz.Action{Permission: biz.ViewWorkItem}); err != nil {
			return err
		}
		view = &ItemView{Id: found.ID, ScopeId: found.ScopeID, Title: found.Title, Estimate: found.Estimate, Status: found.Status}
		if view.RelatedIds, err = findLinks(tx, found.ID, relationship); err != nil {
			return err
		}
		view.SubItemIds, err = findLinks(tx, found.ID, subItem)
		return err
	})
	if err != nil {
		return nil, err
	}
	return view, nil
}

// ChangeItem applies every part of the request or, when the caller may not make
// one of them, none.
func (s *Service) ChangeItem(ctx context.Context, in *ChangeItemRequest) (*ChangeItemResponse, error) {
	actor := currentActor(ctx)
	err := s.Store.WithAccessTransaction(ctx, func(tx *gorm.DB, w biz.AccessWriter) error {
		workspace, err := w.LockWorkspace(ctx, in.WorkspaceId, actor.UserID)
		if err != nil {
			return err
		}
		stored, resource, err := findItem(tx, workspace.ID, in.Id)
		if err != nil {
			return err
		}
		changed, change := applyChange(stored, in)
		if err := biz.RequireActions(ctx, w, actor, workspace.ID, resource, change.Actions()...); err != nil {
			return err
		}
		if err := tx.Select("*").Updates(&changed).Error; err != nil {
			return err
		}
		if change.Relationships {
			if err := replaceLinks(tx, stored.ID, relationship, in.RelatedIds.Values); err != nil {
				return err
			}
		}
		if change.SubItems {
			return replaceLinks(tx, stored.ID, subItem, in.SubItemIds.Values)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &ChangeItemResponse{}, nil
}

// applyChange returns the item after the change and which parts it has.
func applyChange(i item, in *ChangeItemRequest) (item, biz.WorkItemChange) {
	change := biz.WorkItemChange{Relationships: in.RelatedIds != nil, SubItems: in.SubItemIds != nil, FromStatus: i.Status, ToStatus: i.Status}
	if in.Title != nil {
		change.Fields = append(change.Fields, "title")
		i.Title = *in.Title
	}
	if in.Estimate != nil {
		change.Fields = append(change.Fields, "estimate")
		i.Estimate = *in.Estimate
	}
	if in.Status != nil {
		change.ToStatus = *in.Status
		i.Status = *in.Status
	}
	return i, change
}

// DeleteItem fails, because the policy lets nobody call it.
func (s *Service) DeleteItem(context.Context, *DeleteItemRequest) (*DeleteItemResponse, error) {
	return nil, errors.New("an operation without an access policy was reached")
}

// GetNavigation lists the scopes that the caller reaches and those above them.
func (s *Service) GetNavigation(ctx context.Context, in *GetNavigationRequest) (*GetNavigationResponse, error) {
	actor := currentActor(ctx)
	workspace, err := s.Store.MemberWorkspace(ctx, in.WorkspaceId, actor.UserID)
	if err != nil {
		return nil, err
	}
	scopes, err := biz.Navigation(ctx, s.Store, actor, workspace.ID)
	if err != nil {
		return nil, err
	}
	out := &GetNavigationResponse{}
	for _, scope := range scopes {
		out.Items = append(out.Items, &GetNavigationResponse_Scope{Id: scope.ID, Kind: string(scope.Kind), ParentId: scope.ParentID, PathOnly: scope.PathOnly})
	}
	return out, nil
}
