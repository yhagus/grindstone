package resourcefixture

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"grindstone/internal/biz"
	"grindstone/internal/data"
)

// item is a work item in the table that tests/support creates.
type item struct {
	ID, WorkspaceID, ScopeID, CreatorID string
	Title, Status                       string
	Estimate                            int32
}

func (item) TableName() string { return "fixture_items" }

type itemAssignee struct{ ItemID, UserID string }

func (itemAssignee) TableName() string { return "fixture_item_assignees" }

// linkKind tells how an item refers to another one.
type linkKind string

const (
	relationship linkKind = "relationship"
	subItem      linkKind = "sub_item"
)

type itemLink struct {
	ItemID string
	Kind   linkKind
	// OtherID is the related item or the sub-item.
	OtherID string
}

func (itemLink) TableName() string { return "fixture_item_links" }

// Items finds fixture items for the preview of effective permissions.
type Items struct{ Store *data.Store }

// Find implements biz.FindResource.
func (i Items) Find(ctx context.Context, workspaceID, id string) (biz.Resource, error) {
	var found biz.Resource
	err := i.Store.WithAccessTransaction(ctx, func(tx *gorm.DB, _ biz.AccessWriter) (err error) {
		_, found, err = findItem(tx, workspaceID, id)
		return err
	})
	return found, err
}

// findItem returns the item with id in the workspace and what decides access to
// it, or biz.NotFound.
func findItem(tx *gorm.DB, workspaceID, id string) (item, biz.Resource, error) {
	var found item
	err := tx.Where("workspace_id = ? AND id = ?", workspaceID, id).Take(&found).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return item{}, biz.Resource{}, biz.NotFound
	}
	if err != nil {
		return item{}, biz.Resource{}, err
	}
	resource := biz.Resource{Kind: biz.WorkItemResource, ID: found.ID, ScopeID: found.ScopeID, CreatorID: found.CreatorID}
	err = tx.Model(&itemAssignee{}).Where("item_id = ?", found.ID).Order("user_id").Pluck("user_id", &resource.AssigneeIDs).Error
	return found, resource, err
}

func findLinks(tx *gorm.DB, itemID string, kind linkKind) ([]string, error) {
	var ids []string
	err := tx.Model(&itemLink{}).Where("item_id = ? AND kind = ?", itemID, kind).Order("other_id").Pluck("other_id", &ids).Error
	return ids, err
}

// replaceLinks makes others the only links of that kind.
func replaceLinks(tx *gorm.DB, itemID string, kind linkKind, others []string) error {
	if err := tx.Where("item_id = ? AND kind = ?", itemID, kind).Delete(&itemLink{}).Error; err != nil {
		return err
	}
	for _, other := range others {
		if err := tx.Create(&itemLink{ItemID: itemID, Kind: kind, OtherID: other}).Error; err != nil {
			return err
		}
	}
	return nil
}
