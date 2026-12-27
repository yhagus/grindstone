package resourcefixture

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"grindstone/internal/biz"
	"grindstone/internal/service"
)

// SubmitTransition changes the status of an item if its stored state and the workflow
// of its list allow that now.
func (s *Service) SubmitTransition(ctx context.Context, in *SubmitTransitionRequest) (*SubmitTransitionResponse, error) {
	err := s.Store.WithAccessTransaction(ctx, func(tx *gorm.DB, w biz.AccessWriter) error {
		actor := service.CurrentActor(ctx)
		workspace, err := biz.LockForChange(ctx, w, actor, in.WorkspaceId)
		if err != nil {
			return err
		}
		stored, resource, err := findItem(tx, workspace.ID, in.Id)
		if err != nil {
			return err
		}
		if stored.ListID == nil {
			return biz.NotFound
		}
		children, err := findSubItems(tx, stored.ID)
		if err != nil {
			return err
		}
		err = biz.RequireTransition(ctx, w, actor, workspace.ID, biz.SubmittedTransition{Resource: resource, ListID: *stored.ListID,
			StatusID: stored.Status, ExpectedStatusID: in.ExpectedStatusId, ToStatusID: in.StatusId, Confirmed: in.GetConfirmed(),
			Item: biz.TransitionItem{Fields: stored.Fields, CustomFields: stored.CustomFields, Relationships: stored.Relationships,
				ReviewLink: stored.ReviewLink, SubItems: children}})
		if err != nil {
			return err
		}
		if err := tx.Model(&item{}).Where("id = ?", stored.ID).Update("status", strings.ToLower(in.StatusId)).Error; err != nil {
			return err
		}
		if err := recordTransition(tx, stored, strings.ToLower(in.StatusId), actor); err != nil {
			return err
		}
		_, err = s.Outbox.Record(ctx, w, biz.OutboxMessage{Kind: itemChanged, Payload: []byte(stored.ID)})
		return err
	})
	if err != nil {
		return nil, err
	}
	return &SubmitTransitionResponse{}, nil
}

// recordTransition adds the change of the status to the history of the item, with the
// names that the statuses have now.
func recordTransition(tx *gorm.DB, stored item, toStatusID string, actor biz.Actor) error {
	return tx.Exec(`INSERT INTO fixture_item_history(item_id, from_status, to_status, actor_id, changed_at)
		SELECT ?, former.name, next.name, ?, clock_timestamp() FROM workflow_statuses AS former, workflow_statuses AS next
		WHERE former.id = ? AND next.id = ?`, stored.ID, actor.UserID, stored.Status, toStatusID).Error
}

// findSubItems returns the sub-items of the item with what their statuses count as, each
// in its own workflow.
func findSubItems(tx *gorm.DB, itemID string) ([]biz.SubItem, error) {
	var rows []struct {
		Title, Status                       string
		IsStarted, IsCompleted, IsCancelled bool
	}
	err := tx.Table("fixture_item_links AS link").
		Select("child.title, child.status, category.is_started, category.is_completed, category.is_cancelled").
		Joins("JOIN fixture_items AS child ON child.id = link.other_id").
		Joins("LEFT JOIN workflow_statuses AS status ON status.id::text = child.status").
		Joins("LEFT JOIN status_categories AS category ON category.id = status.category_id").
		Where("link.item_id = ? AND link.kind = ?", itemID, subItem).Order("child.id").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	children := make([]biz.SubItem, len(rows))
	for i, row := range rows {
		category := biz.StatusCategory{IsStarted: row.IsStarted, IsCompleted: row.IsCompleted, IsCancelled: row.IsCancelled}
		children[i] = biz.SubItem{Title: row.Title, StatusID: row.Status, Effect: category.Effect()}
	}
	return children, nil
}
