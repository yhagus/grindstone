package data

import (
	"context"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// itemSetMembers selects workspace_id, project_id, set_id and item_id of the work items that the
// item sets of each kind have now. biz says what an item set is and names the kinds.
var itemSetMembers = map[string]string{
	biz.CyclesField: `SELECT cycles.workspace_id, cycles.project_id, cycles.id AS set_id, cycle_memberships.item_id
		FROM cycle_memberships JOIN cycles ON cycles.id = cycle_memberships.cycle_id WHERE cycle_memberships.removed_at IS NULL`,
	biz.ModulesField: "SELECT workspace_id, project_id, module_id AS set_id, item_id FROM module_items",
}

// visibleSetItems selects set_id and item_id of the work items in item sets of which the actor
// may view the field. Narrow it down by "member".
func visibleSetItems(db *gorm.DB, actor biz.Actor, workspaceID, field string) *gorm.DB {
	access := RecordAccess{
		Table: workItemAccess.Table, View: workItemAccess.View, Creator: workItemAccess.Creator, Assignees: workItemAccess.Assignees,
		// The column is NULL for a work item of which the actor may not view the field.
		ViewField: biz.ViewWorkItemField, Fields: map[string]string{field: "true"},
	}
	return db.Table("("+itemSetMembers[field]+") AS member").Select("member.set_id, member.item_id").
		Joins("JOIN (?) AS visible ON visible.id = member.item_id AND visible."+field, VisibleRecords(db, actor, workspaceID, access)).
		Where("member.workspace_id = ?", workspaceID)
}

// VisibleItemSets implements biz.CycleReader and biz.ModuleReader.
func (s *Store) VisibleItemSets(ctx context.Context, actor biz.Actor, workspaceID, projectID, field string) ([]string, error) {
	db := s.db.WithContext(ctx)
	var ids []string
	err := db.Table("(?) AS listed", visibleSetItems(db, actor, workspaceID, field).Where("member.project_id = ?", projectID)).Distinct().Pluck("set_id", &ids).Error
	return ids, err
}

// TallyItemSets implements biz.CycleReader and biz.ModuleReader.
func (s *Store) TallyItemSets(ctx context.Context, actor biz.Actor, workspaceID, projectID, field string) (map[string]biz.ItemTally, error) {
	db := s.db.WithContext(ctx)
	return tallyItems(db, actor, workspaceID, visibleSetItems(db, actor, workspaceID, field).Where("member.project_id = ?", projectID))
}

// VisibleSetItems implements biz.CycleReader and biz.ModuleReader.
func (s *Store) VisibleSetItems(ctx context.Context, actor biz.Actor, workspaceID, field, id string, offset, limit int) ([]biz.WorkItem, int, error) {
	db := s.db.WithContext(ctx)
	visible := db.Table("(?) AS listed", visibleSetItems(db, actor, workspaceID, field).Where("member.set_id = ?", id)).
		Joins("JOIN work_items AS visible ON visible.id = listed.item_id AND visible.archived_at IS NULL").Session(&gorm.Session{})
	return pageOfWorkItems(db, visible, offset, limit)
}

func (w workspaceWriter) VisibleItemSets(ctx context.Context, actor biz.Actor, workspaceID, projectID, field string) ([]string, error) {
	return (&Store{db: w.tx}).VisibleItemSets(ctx, actor, workspaceID, projectID, field)
}

func (w workspaceWriter) TallyItemSets(ctx context.Context, actor biz.Actor, workspaceID, projectID, field string) (map[string]biz.ItemTally, error) {
	return (&Store{db: w.tx}).TallyItemSets(ctx, actor, workspaceID, projectID, field)
}

// ViewsWorkItemOf implements biz.CycleReader, biz.ModuleReader and biz.WorkItemSnapshot.
func (s *Store) ViewsWorkItemOf(ctx context.Context, actor biz.Actor, workspaceID, projectID string) (bool, error) {
	db := s.db.WithContext(ctx)
	access := workItemAccess
	access.Where, access.Args = "record.project_id = @project", map[string]any{"project": projectID}
	var views bool
	err := db.Raw("SELECT EXISTS (?)", VisibleRecords(db, actor, workspaceID, access)).Scan(&views).Error
	return views, err
}

func (w workspaceWriter) ViewsWorkItemOf(ctx context.Context, actor biz.Actor, workspaceID, projectID string) (bool, error) {
	return (&Store{db: w.tx}).ViewsWorkItemOf(ctx, actor, workspaceID, projectID)
}

// ItemSetProjects implements biz.WorkItemSnapshot.
func (s *Store) ItemSetProjects(ctx context.Context, workspaceID string, ids []string) (map[string]string, error) {
	var rows []struct{ ID, ProjectID string }
	err := s.db.WithContext(ctx).Raw(`SELECT id, project_id FROM cycles WHERE workspace_id = @workspace AND id = ANY(CAST(@ids AS uuid[]))
		UNION ALL SELECT id, project_id FROM modules WHERE workspace_id = @workspace AND id = ANY(CAST(@ids AS uuid[]))`,
		map[string]any{"workspace": workspaceID, "ids": anyOf(ids)}).Scan(&rows).Error
	projects := make(map[string]string, len(rows))
	for _, row := range rows {
		projects[row.ID] = row.ProjectID
	}
	return projects, err
}

// FormerProjects implements biz.WorkItemSnapshot.
func (s *Store) FormerProjects(ctx context.Context, workspaceID, itemID string) ([]string, error) {
	var ids []string
	// Each project that had the work item gave it a key.
	err := s.db.WithContext(ctx).Table("work_item_keys").Where("workspace_id = ? AND item_id = ? AND NOT is_current", workspaceID, itemID).
		Distinct().Pluck("project_id", &ids).Error
	return ids, err
}
