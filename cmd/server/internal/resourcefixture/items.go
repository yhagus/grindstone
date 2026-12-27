package resourcefixture

import (
	"context"
	"errors"
	"maps"
	"slices"

	"gorm.io/gorm"

	"grindstone/internal/biz"
	"grindstone/internal/data"
)

// item is a work item in the table that tests/support creates.
type item struct {
	ID, WorkspaceID, ScopeID, CreatorID string
	Title, Status                       string
	Estimate                            int32
	// ListID is nil for an item that no test put into a list. The rest is what a
	// transition can require.
	ListID        *string
	Fields        map[string]string `gorm:"serializer:json"`
	CustomFields  map[string]string `gorm:"serializer:json"`
	Relationships []string          `gorm:"serializer:json"`
	ReviewLink    string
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

// finishedJob marks a queued change as made, so that a second delivery of its
// event changes nothing.
type finishedJob struct{ ID string }

func (finishedJob) TableName() string { return "fixture_item_jobs" }

// itemAccess tells what decides who may view an item and its fields.
var itemAccess = data.RecordAccess{
	Table: "fixture_items", View: biz.ViewWorkItem,
	Creator: "record.creator_id", Assignees: "SELECT user_id FROM fixture_item_assignees WHERE item_id = record.id",
	ViewField: biz.ViewWorkItemField,
	Fields:    map[string]string{"title": "record.title", "estimate": "record.estimate", "status": "record.status"},
}

// visibleItem is an item as an actor sees it. The fields that they may not view
// are nil.
type visibleItem struct {
	ID, ScopeID   string
	Title, Status *string
	Estimate      *int32
}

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

// viewItems returns the reply for each of items. visible are all items that the
// actor may view, and links to others are left out.
func viewItems(tx, visible *gorm.DB, items []visibleItem) ([]*ItemView, error) {
	views := make([]*ItemView, len(items))
	byID := map[string]*ItemView{}
	for i, found := range items {
		views[i] = &ItemView{Id: found.ID, ScopeId: found.ScopeID, Title: found.Title, Estimate: found.Estimate, Status: found.Status}
		byID[found.ID] = views[i]
	}
	var links []itemLink
	err := tx.Table("fixture_item_links AS link").Select("link.*").Joins("JOIN (?) AS other ON other.id = link.other_id", visible).
		Where("link.item_id IN ?", slices.Collect(maps.Keys(byID))).Order("link.other_id").Scan(&links).Error
	if err != nil {
		return nil, err
	}
	for _, link := range links {
		view := byID[link.ItemID]
		if link.Kind == relationship {
			view.RelatedIds = append(view.RelatedIds, link.OtherID)
		} else {
			view.SubItemIds = append(view.SubItemIds, link.OtherID)
		}
	}
	return views, nil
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
