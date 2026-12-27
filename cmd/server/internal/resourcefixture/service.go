// Package resourcefixture has operations on work items that only tests use. A
// server built with the tag resourcefixture registers them. The decisions, the
// lock and the transaction are those of the product; only the items are not.
package resourcefixture

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
	"grindstone/internal/data"
	"grindstone/internal/service"
)

// Service serves the operations of FixtureService.
type Service struct {
	Store  *data.Store
	Outbox *biz.Outbox
}

func currentActor(ctx context.Context) biz.Actor {
	caller := service.Current(ctx)
	return biz.Actor{UserID: caller.Profile.ID, Identity: caller.Active}
}

// GetItem returns the item to those who may view it.
func (s *Service) GetItem(ctx context.Context, in *GetItemRequest) (*ItemView, error) {
	var views []*ItemView
	err := s.withVisibleItems(ctx, in.WorkspaceId, func(tx, visible *gorm.DB) error {
		var found []visibleItem
		if err := tx.Table("(?) AS item", visible).Where("item.id = ?", in.Id).Scan(&found).Error; err != nil {
			return err
		}
		if len(found) == 0 {
			return biz.NotFound
		}
		var err error
		views, err = viewItems(tx, visible, found)
		return err
	})
	if err != nil {
		return nil, err
	}
	return views[0], nil
}

// withVisibleItems runs fn on one snapshot. visible are the items of the
// workspace that the caller may view.
func (s *Service) withVisibleItems(ctx context.Context, workspaceID string, fn func(tx, visible *gorm.DB) error) error {
	actor := currentActor(ctx)
	return s.Store.WithAccessSnapshot(ctx, func(tx *gorm.DB, snapshot *data.Store) error {
		workspace, err := snapshot.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		return fn(tx, data.VisibleRecords(tx, actor, workspace.ID, itemAccess))
	})
}

// ListItems returns a page of the items that match among those that the caller
// may view.
func (s *Service) ListItems(ctx context.Context, in *ListItemsRequest) (*ListItemsResponse, error) {
	out := &ListItemsResponse{Page: *in.Page, Limit: *in.Limit}
	err := s.withVisibleItems(ctx, in.WorkspaceId, func(tx, visible *gorm.DB) error {
		matching := func() *gorm.DB {
			query := tx.Table("(?) AS item", visible)
			if in.Title != nil {
				query = query.Where("item.title = ?", *in.Title)
			}
			if in.Estimate != nil {
				query = query.Where("item.estimate = ?", *in.Estimate)
			}
			if in.Status != nil {
				query = query.Where("item.status = ?", *in.Status)
			}
			return query
		}
		var total int64
		if err := matching().Count(&total).Error; err != nil {
			return err
		}
		out.Total = int32(total)
		page := matching()
		if in.Group != nil {
			page = page.Order(orderBy(*in.Group))
			var groups []struct {
				Value *string
				Count int32
			}
			field := clause.Column{Table: "item", Name: *in.Group}
			err := matching().Select("CAST(? AS text) AS value, count(*) AS count", field).Group(*in.Group).Order(orderBy(*in.Group)).Scan(&groups).Error
			if err != nil {
				return err
			}
			for _, g := range groups {
				out.Groups = append(out.Groups, &ListItemsResponse_Group{Value: g.Value, Count: g.Count})
			}
		}
		if in.Sort != nil {
			page = page.Order(orderBy(*in.Sort))
		}
		var found []visibleItem
		if err := page.Order("item.id").Limit(int(*in.Limit)).Offset(int(*in.Page-1) * int(*in.Limit)).Scan(&found).Error; err != nil {
			return err
		}
		var err error
		out.Items, err = viewItems(tx, visible, found)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// orderBy sorts by a field, from high to low after a "-". The rules of the request
// admit only names of fields. Items without a value that the caller may view come
// last either way, so their place tells nothing.
func orderBy(key string) string {
	if field, descending := strings.CutPrefix(key, "-"); descending {
		return "item." + field + " DESC NULLS LAST"
	}
	return "item." + key + " ASC NULLS LAST"
}

// ChangeItem applies every part of the request or, when the caller may not make
// one of them, none.
func (s *Service) ChangeItem(ctx context.Context, in *ChangeItemRequest) (*ChangeItemResponse, error) {
	err := s.Store.WithAccessTransaction(ctx, func(tx *gorm.DB, w biz.AccessWriter) error {
		return s.change(ctx, tx, w, currentActor(ctx), in)
	})
	if err != nil {
		return nil, err
	}
	return &ChangeItemResponse{}, nil
}

// change applies the request for the actor and records the event of it.
func (s *Service) change(ctx context.Context, tx *gorm.DB, w biz.AccessWriter, actor biz.Actor, in *ChangeItemRequest) error {
	workspace, err := biz.LockForChange(ctx, w, actor, in.WorkspaceId)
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
		if err := replaceLinks(tx, stored.ID, subItem, in.SubItemIds.Values); err != nil {
			return err
		}
	}
	_, err = s.Outbox.Record(ctx, w, biz.OutboxMessage{Kind: itemChanged, Payload: []byte(stored.ID)})
	return err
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
	out := &GetNavigationResponse{}
	err := s.Store.WithAccessSnapshot(ctx, func(tx *gorm.DB, snapshot *data.Store) error {
		workspace, err := snapshot.MemberWorkspace(ctx, in.WorkspaceId, actor.UserID)
		if err != nil {
			return err
		}
		var holding []string
		visible := data.VisibleRecords(tx, actor, workspace.ID, itemAccess)
		if err := tx.Table("(?) AS item", visible).Distinct().Pluck("item.scope_id", &holding).Error; err != nil {
			return err
		}
		scopes, err := biz.Navigation(ctx, snapshot, actor, workspace.ID, holding)
		if err != nil {
			return err
		}
		for _, scope := range scopes {
			out.Items = append(out.Items, &GetNavigationResponse_Scope{Id: scope.ID, Kind: string(scope.Kind), ParentId: scope.ParentID, PathOnly: scope.PathOnly})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
