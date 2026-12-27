package resourcefixture

import (
	"context"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// historyEntry is one change of the status of an item. It holds names, not IDs, so that
// nothing that happens to a status later changes it.
type historyEntry struct {
	ItemID, FromStatus, ToStatus, ActorID string
	ChangedAt                             time.Time
}

func (historyEntry) TableName() string { return "fixture_item_history" }

// GetItemHistory returns the history of the item to those who may view it.
func (s *Service) GetItemHistory(ctx context.Context, in *GetItemHistoryRequest) (*GetItemHistoryResponse, error) {
	out := &GetItemHistoryResponse{}
	err := s.withVisibleItems(ctx, in.WorkspaceId, func(tx, visible *gorm.DB) error {
		var found []visibleItem
		if err := tx.Table("(?) AS item", visible).Where("item.id = ?", in.Id).Scan(&found).Error; err != nil {
			return err
		}
		if len(found) == 0 {
			return biz.NotFound
		}
		var entries []historyEntry
		if err := tx.Where("item_id = ?", in.Id).Order("changed_at").Find(&entries).Error; err != nil {
			return err
		}
		for _, e := range entries {
			out.Items = append(out.Items, &GetItemHistoryResponse_Entry{FromStatus: e.FromStatus, ToStatus: e.ToStatus, ActorId: e.ActorID, ChangedAt: timestamppb.New(e.ChangedAt)})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Statuses reaches the statuses of the items inside the transaction Tx.
type Statuses struct{ Tx *gorm.DB }

// CountItems implements biz.WorkItems.
func (s Statuses) CountItems(ctx context.Context, workspaceID string, listIDs []string) ([]biz.ItemCount, error) {
	var counts []biz.ItemCount
	err := s.Tx.WithContext(ctx).Model(&item{}).Select("list_id, status AS status_id, count(*) AS items").
		Where("workspace_id = ? AND list_id IN ?", workspaceID, listIDs).Group("list_id, status").Scan(&counts).Error
	return counts, err
}

// ReplaceStatuses implements biz.WorkItems.
func (s Statuses) ReplaceStatuses(ctx context.Context, m biz.StatusMapping) error {
	tx := s.Tx.WithContext(ctx)
	for _, status := range m.Statuses {
		moved := func() *gorm.DB {
			return tx.Model(&item{}).Where("workspace_id = ? AND list_id IN ? AND status = ?", m.WorkspaceID, m.ListIDs, status.From.ID)
		}
		entries := moved().Select("id, ?::text, ?::text, ?::uuid, ?::timestamptz", status.From.Name, status.To.Name, m.ActorID, m.At)
		if err := tx.Exec("INSERT INTO fixture_item_history(item_id, from_status, to_status, actor_id, changed_at) ?", entries).Error; err != nil {
			return err
		}
		if err := moved().Update("status", status.To.ID).Error; err != nil {
			return err
		}
	}
	return nil
}
