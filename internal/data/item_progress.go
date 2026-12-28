package data

import (
	"context"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// estimatedItemAccess is workItemAccess with the estimate in the present scale of the
// project: the ID of a value, empty for none, and NULL for an actor who may not view it.
var estimatedItemAccess = RecordAccess{
	Table: workItemAccess.Table, View: workItemAccess.View, Creator: workItemAccess.Creator, Assignees: workItemAccess.Assignees,
	ViewField: biz.ViewWorkItemField,
	Fields: map[string]string{biz.EstimateField: `COALESCE((SELECT work_item_estimates.value_id::text FROM work_item_estimates
		JOIN projects ON projects.id = record.project_id AND projects.estimation_scale_id = work_item_estimates.scale_id
		WHERE work_item_estimates.item_id = record.id), '')`},
}

// tallyItems adds up sets of work items for the actor, who counts only what they may view,
// without the archived ones. sets selects set_id and item_id, one row for each work item of a
// set. A set of which the actor views nothing is missing in the result. Read the answer in the
// same Store.WithAccessSnapshot as the rest.
func tallyItems(db *gorm.DB, actor biz.Actor, workspaceID string, sets *gorm.DB) (map[string]biz.ItemTally, error) {
	var rows []struct {
		SetID string
		Tally biz.ItemTally `gorm:"embedded"`
	}
	err := db.Table("(?) AS listed", sets).
		Joins("JOIN (?) AS visible ON visible.id = listed.item_id", VisibleRecords(db, actor, workspaceID, estimatedItemAccess)).
		Joins("JOIN work_items ON work_items.id = visible.id AND work_items.archived_at IS NULL").
		Joins("JOIN workflow_statuses ON workflow_statuses.id = work_items.status_id").
		Joins("JOIN status_categories AS category ON category.id = workflow_statuses.category_id").
		Joins("LEFT JOIN estimation_values AS estimated ON estimated.id = NULLIF(visible.estimate, '')::uuid AND NOT category.is_cancelled").
		Select(`listed.set_id,
			count(*) FILTER (WHERE NOT (category.is_started OR category.is_completed OR category.is_cancelled)) AS not_started,
			count(*) FILTER (WHERE category.is_started) AS in_progress,
			count(*) FILTER (WHERE category.is_completed) AS completed,
			count(*) FILTER (WHERE category.is_cancelled) AS cancelled,
			count(visible.estimate) AS estimable,
			count(*) FILTER (WHERE visible.estimate = '' AND NOT category.is_cancelled) AS unestimated,
			trim_scale(COALESCE(sum(estimated.amount), 0))::text AS estimate_total,
			trim_scale(COALESCE(sum(estimated.amount) FILTER (WHERE category.is_completed), 0))::text AS estimate_completed`).
		Group("listed.set_id").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	tallies := make(map[string]biz.ItemTally, len(rows))
	for _, row := range rows {
		tallies[row.SetID] = row.Tally
	}
	return tallies, nil
}

// WithProgressSnapshot implements biz.ProgressRepo.
func (s *Store) WithProgressSnapshot(ctx context.Context, fn func(biz.ProgressSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// TallyProject implements biz.ProgressSnapshot.
func (s *Store) TallyProject(ctx context.Context, actor biz.Actor, workspaceID, projectID string) (biz.ItemTally, error) {
	db := s.db.WithContext(ctx)
	items := db.Table("work_items").Select("project_id AS set_id, id AS item_id").Where("workspace_id = ? AND project_id = ?", workspaceID, projectID)
	tallies, err := tallyItems(db, actor, workspaceID, items)
	return tallies[projectID], err
}
