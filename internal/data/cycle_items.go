package data

import (
	"context"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// itemCycle is a cycle that a work item is in.
type itemCycle struct {
	ItemID, CycleID, Name string
	State                 biz.CycleState
}

// findItemCycles returns the cycles that have the work items with ids and are not closed, by
// their dates.
func findItemCycles(db *gorm.DB, itemIDs []string) ([]itemCycle, error) {
	var found []itemCycle
	err := db.Table("cycle_memberships AS membership").Select("membership.item_id, cycles.id AS cycle_id, cycles.name, cycles.state").
		Joins("JOIN cycles ON cycles.id = membership.cycle_id AND cycles.state <> ?", biz.CycleEnded).
		Where("membership.item_id = ANY(?::uuid[]) AND membership.removed_at IS NULL", anyOf(itemIDs)).
		Order("cycles.start_date, cycles.end_date, cycles.id").Scan(&found).Error
	return found, err
}

// VisibleCycleItems implements biz.CycleReader.
func (s *Store) VisibleCycleItems(ctx context.Context, actor biz.Actor, c biz.Cycle, offset, limit int) ([]biz.WorkItem, int, error) {
	db := s.db.WithContext(ctx)
	visible := db.Table("(?) AS listed", visibleCycleItems(db, actor, c.WorkspaceID).Where("cycles.id = ?", c.ID)).
		Joins("JOIN work_items ON work_items.id = listed.item_id AND work_items.archived_at IS NULL").Session(&gorm.Session{})
	return pageOfWorkItems(db, visible, offset, limit)
}

func (w workspaceWriter) CycleMembers(ctx context.Context, c biz.Cycle) ([]string, error) {
	var ids []string
	err := w.tx.WithContext(ctx).Table("cycle_memberships").Where("workspace_id = ? AND cycle_id = ? AND removed_at IS NULL", c.WorkspaceID, c.ID).Pluck("item_id", &ids).Error
	return ids, err
}

func (w workspaceWriter) ActiveElsewhere(ctx context.Context, c biz.Cycle, ids []string) ([]string, error) {
	var found []string
	err := w.tx.WithContext(ctx).Table("cycle_memberships").
		Where("workspace_id = ? AND cycle_id <> ? AND is_active AND removed_at IS NULL AND item_id = ANY(?::uuid[])", c.WorkspaceID, c.ID, anyOf(ids)).
		Pluck("item_id", &found).Error
	return found, err
}

func (w workspaceWriter) AddCycleItems(ctx context.Context, c biz.Cycle, ids []string, actorID string, at time.Time) error {
	return w.tx.WithContext(ctx).Exec(`INSERT INTO cycle_memberships (workspace_id, cycle_id, item_id, is_active, added_at, added_by)
		SELECT cycles.workspace_id, cycles.id, added.item_id, cycles.is_active, ?, ? FROM cycles, unnest(?::uuid[]) AS added (item_id)
		WHERE cycles.workspace_id = ? AND cycles.id = ?`, at, actorID, anyOf(ids), c.WorkspaceID, c.ID).Error
}

func (w workspaceWriter) RemoveCycleItem(ctx context.Context, c biz.Cycle, itemID, actorID string, at time.Time) error {
	return endCycleMemberships(w.tx.WithContext(ctx).Where("cycle_id = ? AND item_id = ?", c.ID, itemID), c.WorkspaceID, actorID, at)
}

func (w workspaceWriter) LeaveCycles(ctx context.Context, workspaceID string, ids []string, actorID string, at time.Time) error {
	return endCycleMemberships(w.tx.WithContext(ctx).Where("item_id = ANY(?::uuid[]) AND cycle_id IN (SELECT id FROM cycles WHERE state <> ?)", anyOf(ids), biz.CycleEnded),
		workspaceID, actorID, at)
}

// endCycleMemberships ends the memberships of the workspace that query selects and that nobody
// ended yet.
func endCycleMemberships(query *gorm.DB, workspaceID, actorID string, at time.Time) error {
	// The clock of another server can have been ahead when the work item came.
	return query.Table("cycle_memberships").Where("workspace_id = ? AND removed_at IS NULL", workspaceID).
		Updates(map[string]any{"removed_at": gorm.Expr("GREATEST(?::timestamptz, added_at)", at), "removed_by": actorID}).Error
}
